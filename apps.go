package main

/* Aplicativos embutidos (v0.7): conversor, monitor do sistema, SSH
   básico, correio (reusa o conector de e-mail) e Transfer (caixa com
   código de pareamento). Tudo local, sem dependência nova.

   Limites honestos:
   - PDF: extração simples de texto (streams sem compressão e
     FlateDecode, operadores Tj/TJ). Sem OCR; PDF com fonte CID/ToUnicode
     complexo pode sair ilegível.
   - QR: encoder próprio, modo byte, nível M, versões 1–10 (até ~213
     bytes). Acima disso, erro claro.
   - SSH: usa o binário ssh do sistema, só chave/agent (senha nunca é
     guardada). Listar arquivos é `ls` via ssh (sem SFTP nesta fase).
   - Transfer: caixa local com código e expiração; só funciona com o
     FreeCode aberto e na mesma rede (quem expõe a porta é o servidor
     principal/remoto — aqui não abrimos porta nova). */

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

func appDecode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<20)).Decode(v); err != nil {
		studioWriteError(w, 400, "JSON inválido no pedido.")
		return false
	}
	return true
}

func registerAppsRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/apps", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "apps": []map[string]any{
			{"id": "conversor", "name": "Conversor", "desc": "PDF→texto, imagem, JSON↔CSV, QR code, zip, base64, hash"},
			{"id": "monitor", "name": "Monitor do sistema", "desc": "CPU, memória, disco, uptime e processos"},
			{"id": "ssh", "name": "SSH", "desc": "Servidores salvos (só chave/agent) e comando com aprovação"},
			{"id": "correio", "name": "Correio", "desc": "Caixa de entrada e envio pelo conector Gmail/e-mail"},
			{"id": "transfer", "name": "Transfer", "desc": "Enviar texto/arquivo com código de pareamento (mesma rede, app aberto)"},
		}})
	})
	mux.HandleFunc("/api/apps/convert", func(w http.ResponseWriter, r *http.Request) { appConvert(w, r, s) })
	mux.HandleFunc("/api/apps/monitor", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, appMonitor())
	})
	registerSSHRoutes(mux, s)
	registerMailRoutes(mux, s)
	registerTransferRoutes(mux, s)
}

/* ---------- Conversor ---------- */

type appConvertIn struct {
	Kind    string         `json:"kind"`
	Content string         `json:"content"` // texto ou base64 (options.encoding="base64")
	Options map[string]any `json:"options"`
}

func (in *appConvertIn) bytes() ([]byte, error) {
	if argStr(in.Options, "encoding") == "base64" {
		return base64.StdEncoding.DecodeString(strings.TrimSpace(in.Content))
	}
	return []byte(in.Content), nil
}

func appConvert(w http.ResponseWriter, r *http.Request, s *server) {
	var in appConvertIn
	if !appDecode(w, r, &in) {
		return
	}
	if in.Options == nil {
		in.Options = map[string]any{}
	}
	out := map[string]any{"ok": true, "kind": in.Kind}
	fail := func(msg string) { studioWriteError(w, 400, msg) }

	switch in.Kind {
	case "pdf-text":
		data, err := in.bytes()
		if err != nil {
			fail("Conteúdo base64 inválido.")
			return
		}
		text := appPDFText(data)
		out["result"] = text
		out["note"] = "Extração simples (sem OCR): PDF escaneado ou com fonte CID pode sair vazio/ilegível."
	case "image":
		data, err := in.bytes()
		if err != nil {
			fail("Conteúdo base64 inválido.")
			return
		}
		img, format, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			fail("Não consegui ler a imagem (aceito PNG, JPEG e GIF).")
			return
		}
		target := strings.ToLower(argStr(in.Options, "format"))
		if target == "" {
			target = "png"
		}
		width := argInt(in.Options, "width", 0)
		height := argInt(in.Options, "height", 0)
		if width > 0 || height > 0 {
			img = appResize(img, width, height)
		}
		var buf bytes.Buffer
		switch target {
		case "png":
			err = png.Encode(&buf, img)
			out["mime"] = "image/png"
		case "jpeg", "jpg":
			err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 88})
			out["mime"] = "image/jpeg"
			target = "jpeg"
		case "gif":
			err = gif.Encode(&buf, img, nil)
			out["mime"] = "image/gif"
		default:
			fail("Formato de saída: png, jpeg ou gif.")
			return
		}
		if err != nil {
			fail("Falha ao converter a imagem.")
			return
		}
		out["contentBase64"] = base64.StdEncoding.EncodeToString(buf.Bytes())
		out["from"] = format
		out["to"] = target
		out["width"] = img.Bounds().Dx()
		out["height"] = img.Bounds().Dy()
	case "json-csv":
		var rows []map[string]any
		if json.Unmarshal([]byte(in.Content), &rows) != nil {
			fail("JSON precisa ser uma lista de objetos pra virar CSV.")
			return
		}
		cols := dbEmbeddedColumns(rows)
		var buf bytes.Buffer
		cw := csv.NewWriter(&buf)
		_ = cw.Write(cols)
		for _, row := range rows {
			rec := make([]string, len(cols))
			for i, c := range cols {
				rec[i] = dbCellString(row[c])
			}
			_ = cw.Write(rec)
		}
		cw.Flush()
		out["result"] = buf.String()
	case "csv-json":
		rows, err := dbParseCSV(in.Content)
		if err != nil {
			fail(err.Error())
			return
		}
		data, _ := json.MarshalIndent(rows, "", "  ")
		out["result"] = string(data)
	case "qr":
		text := in.Content
		if text == "" {
			fail("Informe o texto/link do QR code.")
			return
		}
		pngBytes, version, err := appQRPNG(text, argInt(in.Options, "scale", 8))
		if err != nil {
			fail(err.Error())
			return
		}
		out["contentBase64"] = base64.StdEncoding.EncodeToString(pngBytes)
		out["mime"] = "image/png"
		out["version"] = version
		out["note"] = "QR modo byte, nível M (versões 1–10, até ~213 bytes)."
	case "zip":
		files := map[string]string{}
		if raw, ok := in.Options["files"].(map[string]any); ok {
			for name, content := range raw {
				files[name] = fmt.Sprint(content)
			}
		}
		if len(files) == 0 {
			if in.Content == "" {
				fail("Informe options.files {nome: conteúdo} ou um conteúdo de texto.")
				return
			}
			name := argStr(in.Options, "name")
			if name == "" {
				name = "arquivo.txt"
			}
			files[name] = in.Content
		}
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		names := make([]string, 0, len(files))
		for n := range files {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, name := range names {
			fw, err := zw.Create(name)
			if err != nil {
				fail("Nome de arquivo inválido no zip: " + name)
				return
			}
			_, _ = fw.Write([]byte(files[name]))
		}
		if err := zw.Close(); err != nil {
			fail("Falha ao criar o zip.")
			return
		}
		out["contentBase64"] = base64.StdEncoding.EncodeToString(buf.Bytes())
		out["mime"] = "application/zip"
		out["files"] = names
	case "unzip":
		data, err := in.bytes()
		if err != nil {
			fail("Conteúdo base64 inválido.")
			return
		}
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			fail("Isso não parece um zip válido.")
			return
		}
		extractTo := argStr(in.Options, "extractTo")
		var listing []map[string]any
		contents := map[string]string{}
		for _, f := range zr.File {
			listing = append(listing, map[string]any{"name": f.Name, "size": f.UncompressedSize64, "dir": f.FileInfo().IsDir()})
			if f.FileInfo().IsDir() || f.UncompressedSize64 > 8<<20 {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				continue
			}
			content, _ := io.ReadAll(io.LimitReader(rc, 8<<20))
			rc.Close()
			contents[f.Name] = base64.StdEncoding.EncodeToString(content)
		}
		out["files"] = listing
		out["contentsBase64"] = contents
		if extractTo != "" {
			dest, inside := resolvePath(s.cfg.projectDir(), extractTo)
			if !v07Approve(s, ApprovalRequest{Kind: "apps", Title: "Extrair zip pra pasta do projeto",
				Detail: fmt.Sprintf("%d arquivos → %s", len(listing), dest), Inside: inside, Path: dest}) {
				fail("Você negou a extração.")
				return
			}
			extracted := 0
			for _, f := range zr.File {
				if f.FileInfo().IsDir() {
					continue
				}
				target := filepath.Join(dest, filepath.Clean("/"+f.Name)) // anti zip-slip
				if !strings.HasPrefix(target, dest+string(filepath.Separator)) {
					continue
				}
				rc, err := f.Open()
				if err != nil {
					continue
				}
				content, _ := io.ReadAll(io.LimitReader(rc, 64<<20))
				rc.Close()
				if os.MkdirAll(filepath.Dir(target), 0o755) == nil &&
					os.WriteFile(target, content, 0o644) == nil {
					extracted++
				}
			}
			out["extracted"] = extracted
			out["extractedTo"] = dest
		}
	case "base64":
		if argStr(in.Options, "mode") == "decode" {
			data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(in.Content))
			if err != nil {
				fail("Base64 inválido.")
				return
			}
			out["result"] = string(data)
			out["contentBase64"] = base64.StdEncoding.EncodeToString(data)
		} else {
			out["result"] = base64.StdEncoding.EncodeToString([]byte(in.Content))
		}
	case "hash":
		data, err := in.bytes()
		if err != nil {
			fail("Conteúdo base64 inválido.")
			return
		}
		s256 := sha256.Sum256(data)
		s1 := sha1.Sum(data)
		m5 := md5.Sum(data)
		out["sha256"] = hex.EncodeToString(s256[:])
		out["sha1"] = hex.EncodeToString(s1[:])
		out["md5"] = hex.EncodeToString(m5[:])
		out["result"] = out["sha256"]
	default:
		fail("Tipo de conversão desconhecido: " + in.Kind + " (pdf-text, image, json-csv, csv-json, qr, zip, unzip, base64, hash).")
		return
	}
	writeJSON(w, out)
}

func appResize(img image.Image, width, height int) image.Image {
	b := img.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if width <= 0 {
		width = sw * height / sh
	}
	if height <= 0 {
		height = sh * width / sw
	}
	if width <= 0 || height <= 0 || width > 8000 || height > 8000 {
		return img
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		sy := b.Min.Y + y*sh/height
		for x := 0; x < width; x++ {
			sx := b.Min.X + x*sw/width
			dst.Set(x, y, img.At(sx, sy))
		}
	}
	return dst
}

/* PDF: extração simples de texto dos content streams. */

var appPDFStreamRe = regexp.MustCompile(`(?s)stream\r?\n(.*?)\r?\nendstream`)

func appPDFText(data []byte) string {
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		return ""
	}
	var texts []string
	for _, m := range appPDFStreamRe.FindAllSubmatch(data, -1) {
		raw := m[1]
		content := raw
		if zr, err := zlib.NewReader(bytes.NewReader(raw)); err == nil {
			if inflated, err := io.ReadAll(io.LimitReader(zr, 16<<20)); err == nil {
				content = inflated
			}
			zr.Close()
		}
		if t := appPDFContentText(string(content)); strings.TrimSpace(t) != "" {
			texts = append(texts, t)
		}
	}
	return strings.TrimSpace(strings.Join(texts, "\n"))
}

func appPDFContentText(content string) string {
	var b strings.Builder
	i := 0
	for i < len(content) {
		switch content[i] {
		case '(':
			str, next := appPDFLiteralString(content, i)
			// só interessa se depois vem Tj/TJ/'/"
			rest := strings.TrimSpace(content[next:min(len(content), next+12)])
			if strings.HasPrefix(rest, "Tj") || strings.HasPrefix(rest, "'") || strings.HasPrefix(rest, "\"") {
				b.WriteString(str)
			} else if strings.HasPrefix(rest, "]") || true {
				// dentro de array TJ: [(a) 10 (b)] TJ — aceita e junta
				b.WriteString(str)
			}
			i = next
		case '<':
			if i+1 < len(content) && content[i+1] != '<' {
				end := strings.IndexByte(content[i:], '>')
				if end > 0 {
					hexStr := strings.Join(strings.Fields(content[i+1:i+end]), "")
					if decoded, err := hex.DecodeString(hexStr); err == nil {
						b.WriteString(appPDFDecodeTextBytes(decoded))
					}
					i += end + 1
					continue
				}
			}
			i++
		default:
			// quebra de linha nos operadores de posicionamento
			if strings.HasPrefix(content[i:], "T*") || strings.HasPrefix(content[i:], "Td") || strings.HasPrefix(content[i:], "TD") {
				b.WriteString("\n")
				i += 2
				continue
			}
			i++
		}
	}
	return b.String()
}

func appPDFLiteralString(s string, start int) (string, int) {
	var b strings.Builder
	depth := 1
	i := start + 1
	for i < len(s) && depth > 0 {
		c := s[i]
		switch c {
		case '\\':
			if i+1 < len(s) {
				n := s[i+1]
				switch n {
				case 'n':
					b.WriteByte('\n')
				case 'r':
					b.WriteByte('\r')
				case 't':
					b.WriteByte('\t')
				case '(', ')', '\\':
					b.WriteByte(n)
				default:
					if n >= '0' && n <= '7' {
						val, j := 0, i+1
						for j < len(s) && j < i+4 && s[j] >= '0' && s[j] <= '7' {
							val = val*8 + int(s[j]-'0')
							j++
						}
						b.WriteByte(byte(val))
						i = j
						continue
					}
					b.WriteByte(n)
				}
				i += 2
				continue
			}
			i++
		case '(':
			depth++
			b.WriteByte(c)
			i++
		case ')':
			depth--
			if depth > 0 {
				b.WriteByte(c)
			}
			i++
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String(), i
}

func appPDFDecodeTextBytes(b []byte) string {
	if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
		u16 := make([]uint16, 0, len(b)/2)
		for i := 2; i+1 < len(b); i += 2 {
			u16 = append(u16, uint16(b[i])<<8|uint16(b[i+1]))
		}
		return string(utf16.Decode(u16))
	}
	return string(b)
}

/* ---------- QR code (encoder próprio, byte mode, nível M, v1–10) ---------- */

type qrSpec struct {
	totalCW  int
	ecPerBlk int
	blocks   [][2]int // {quantidade, codewords de dados por bloco}
	align    []int
	remain   int
}

var qrSpecsM = []qrSpec{
	{26, 10, [][2]int{{1, 16}}, nil, 0},
	{44, 16, [][2]int{{1, 28}}, []int{6, 18}, 7},
	{70, 26, [][2]int{{1, 44}}, []int{6, 22}, 7},
	{100, 18, [][2]int{{2, 32}}, []int{6, 26}, 7},
	{134, 24, [][2]int{{2, 43}}, []int{6, 30}, 7},
	{172, 16, [][2]int{{4, 27}}, []int{6, 34}, 7},
	{196, 18, [][2]int{{4, 31}}, []int{6, 22, 38}, 0},
	{242, 22, [][2]int{{2, 38}, {2, 39}}, []int{6, 24, 42}, 0},
	{292, 22, [][2]int{{3, 36}, {2, 37}}, []int{6, 26, 46}, 0},
	{346, 26, [][2]int{{4, 43}, {1, 44}}, []int{6, 28, 50}, 0},
}

func qrDataCapacity(version int) int {
	total := 0
	for _, b := range qrSpecsM[version-1].blocks {
		total += b[0] * b[1]
	}
	return total
}

var qrGFExp [512]byte
var qrGFLog [256]byte

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		qrGFExp[i] = byte(x)
		qrGFLog[x] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11d
		}
	}
	for i := 255; i < 512; i++ {
		qrGFExp[i] = qrGFExp[i-255]
	}
}

func qrGFMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return qrGFExp[int(qrGFLog[a])+int(qrGFLog[b])]
}

func qrRSGenerator(degree int) []byte {
	poly := []byte{1}
	for i := 0; i < degree; i++ {
		next := make([]byte, len(poly)+1)
		for j, c := range poly {
			next[j] ^= qrGFMul(c, qrGFExp[i])
			next[j+1] ^= c
		}
		poly = next
	}
	return poly // coeficientes do maior pro menor grau... (ver qrRSEncode)
}

func qrRSEncode(data []byte, ecLen int) []byte {
	gen := qrRSGenerator(ecLen)
	// gen[0] é o coeficiente de x^0 no nosso arranjo; monta divisor padrão
	rem := make([]byte, ecLen)
	for _, b := range data {
		factor := b ^ rem[0]
		copy(rem, rem[1:])
		rem[ecLen-1] = 0
		if factor != 0 {
			for i := 0; i < ecLen; i++ {
				// coeficiente de x^(ecLen-1-i) do gerador
				rem[i] ^= qrGFMul(gen[ecLen-1-i], factor)
			}
		}
	}
	return rem
}

type qrBits struct{ bits []bool }

func (b *qrBits) append(val, n int) {
	for i := n - 1; i >= 0; i-- {
		b.bits = append(b.bits, (val>>i)&1 == 1)
	}
}

func appQRMatrix(text string) ([][]bool, int, error) {
	data := []byte(text)
	version := 0
	for v := 1; v <= 10; v++ {
		lenBits := 8
		if v >= 10 {
			lenBits = 16
		}
		if 4+lenBits+len(data)*8 <= qrDataCapacity(v)*8 {
			version = v
			break
		}
	}
	if version == 0 {
		return nil, 0, fmt.Errorf("texto longo demais pro QR embutido (máx. ~213 bytes no nível M); encurte o link/texto")
	}
	spec := qrSpecsM[version-1]
	var bb qrBits
	bb.append(0b0100, 4) // byte mode
	if version >= 10 {
		bb.append(len(data), 16)
	} else {
		bb.append(len(data), 8)
	}
	for _, c := range data {
		bb.append(int(c), 8)
	}
	capacityBits := qrDataCapacity(version) * 8
	term := capacityBits - len(bb.bits)
	if term > 4 {
		term = 4
	}
	bb.append(0, term)
	for len(bb.bits)%8 != 0 {
		bb.append(0, 1)
	}
	pads := []int{0xEC, 0x11}
	for i := 0; len(bb.bits) < capacityBits; i++ {
		bb.append(pads[i%2], 8)
	}
	dataCW := make([]byte, capacityBits/8)
	for i, bit := range bb.bits {
		if bit {
			dataCW[i/8] |= 1 << (7 - i%8)
		}
	}
	// blocos + EC + interleave
	var dataBlocks, ecBlocks [][]byte
	pos := 0
	for _, blk := range spec.blocks {
		for k := 0; k < blk[0]; k++ {
			block := dataCW[pos : pos+blk[1]]
			pos += blk[1]
			dataBlocks = append(dataBlocks, block)
			ecBlocks = append(ecBlocks, qrRSEncode(block, spec.ecPerBlk))
		}
	}
	var final []byte
	maxLen := 0
	for _, b := range dataBlocks {
		if len(b) > maxLen {
			maxLen = len(b)
		}
	}
	for i := 0; i < maxLen; i++ {
		for _, b := range dataBlocks {
			if i < len(b) {
				final = append(final, b[i])
			}
		}
	}
	for i := 0; i < spec.ecPerBlk; i++ {
		for _, b := range ecBlocks {
			final = append(final, b[i])
		}
	}
	var fb qrBits
	for _, c := range final {
		fb.append(int(c), 8)
	}
	fb.append(0, spec.remain)

	size := 17 + 4*version
	// tenta as 8 máscaras e fica com a de menor penalidade (regras simples)
	var best [][]bool
	bestPenalty := -1
	for mask := 0; mask < 8; mask++ {
		m := qrBuildMatrix(size, version, spec, fb.bits, mask)
		p := qrPenalty(m)
		if bestPenalty < 0 || p < bestPenalty {
			best, bestPenalty = m, p
		}
	}
	return best, version, nil
}

func qrBuildMatrix(size, version int, spec qrSpec, bits []bool, mask int) [][]bool {
	mod := make([][]bool, size)
	fn := make([][]bool, size) // módulo de função (não recebe dado/máscara)
	for i := range mod {
		mod[i] = make([]bool, size)
		fn[i] = make([]bool, size)
	}
	set := func(x, y int, dark bool) {
		if x >= 0 && x < size && y >= 0 && y < size {
			mod[y][x] = dark
			fn[y][x] = true
		}
	}
	// finders + separadores
	finder := func(cx, cy int) {
		// padrão 7x7 em dx,dy ∈ [-3,3] + separador branco em volta
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				ax, ay := abs(dx), abs(dy)
				dark := ax <= 3 && ay <= 3 && (ax == 3 || ay == 3 || (ax <= 1 && ay <= 1))
				set(cx+dx, cy+dy, dark)
			}
		}
	}
	finder(3, 3)
	finder(size-4, 3)
	finder(3, size-4)
	// timing
	for i := 0; i < size; i++ {
		if !fn[6][i] {
			set(i, 6, i%2 == 0)
		}
		if !fn[i][6] {
			set(6, i, i%2 == 0)
		}
	}
	// alinhamento
	for _, cy := range spec.align {
		for _, cx := range spec.align {
			first, last := spec.align[0], spec.align[len(spec.align)-1]
			if (cx == first && cy == first) || (cx == last && cy == first) || (cx == first && cy == last) {
				continue // canto de finder
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					set(cx+dx, cy+dy, max(abs(dx), abs(dy)) != 1)
				}
			}
		}
	}
	// reserva formato (preenche depois) + dark module
	for i := 0; i < 9; i++ {
		if !fn[8][i] {
			set(i, 8, false)
		}
		if !fn[i][8] {
			set(8, i, false)
		}
	}
	for i := 0; i < 8; i++ {
		set(size-1-i, 8, false)
		set(8, size-1-i, false)
	}
	set(8, size-8, true) // dark module
	// versão >= 7: informação de versão 6x3
	if version >= 7 {
		vbits := qrVersionBits(version)
		for i := 0; i < 18; i++ {
			bit := (vbits>>i)&1 == 1
			set(i/3, size-11+i%3, bit)
			set(size-11+i%3, i/3, bit)
		}
	}
	// dados em zigue-zague, da direita pra esquerda, pulando a coluna 6
	bitIdx := 0
	up := true
	for right := size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vert := 0; vert < size; vert++ {
			y := vert
			if up {
				y = size - 1 - vert
			}
			for _, x := range []int{right, right - 1} {
				if fn[y][x] {
					continue
				}
				bit := false
				if bitIdx < len(bits) {
					bit = bits[bitIdx]
					bitIdx++
				}
				if qrMaskBit(mask, x, y) {
					bit = !bit
				}
				mod[y][x] = bit
			}
		}
		up = !up
	}
	// formato: nível M (00) + máscara, BCH(15,5), XOR 0x5412
	fbits := qrFormatBits(mask)
	place := func(x, y, i int) { mod[y][x] = (fbits>>i)&1 == 1 }
	for i := 0; i <= 5; i++ {
		place(8, i, i)
	}
	place(8, 7, 6)
	place(8, 8, 7)
	place(7, 8, 8)
	for i := 9; i < 15; i++ {
		place(14-i, 8, i)
	}
	for i := 0; i < 8; i++ {
		place(size-1-i, 8, i)
	}
	for i := 8; i < 15; i++ {
		place(8, size-15+i, i)
	}
	mod[size-8][8] = true
	return mod
}

func qrFormatBits(mask int) int {
	data := mask // EC M = 00 nos 2 bits altos
	rem := data
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	return ((data << 10) | (rem & 0x3FF)) ^ 0x5412
}

func qrVersionBits(version int) int {
	rem := version
	for i := 0; i < 12; i++ {
		rem = (rem << 1) ^ ((rem >> 11) * 0x1F25)
	}
	return (version << 12) | (rem & 0xFFF)
}

func qrMaskBit(mask, x, y int) bool {
	switch mask {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return (y/2+x/3)%2 == 0
	case 5:
		return (x*y)%2+(x*y)%3 == 0
	case 6:
		return ((x*y)%2+(x*y)%3)%2 == 0
	default:
		return ((x+y)%2+(x*y)%3)%2 == 0
	}
}

func qrPenalty(m [][]bool) int {
	size := len(m)
	penalty := 0
	// sequências de 5+ iguais em linha/coluna
	for i := 0; i < size; i++ {
		for _, line := range []func(int) bool{
			func(j int) bool { return m[i][j] },
			func(j int) bool { return m[j][i] },
		} {
			run, prev := 1, line(0)
			for j := 1; j < size; j++ {
				if line(j) == prev {
					run++
					if run == 5 {
						penalty += 3
					} else if run > 5 {
						penalty++
					}
				} else {
					run, prev = 1, line(j)
				}
			}
		}
	}
	// blocos 2x2
	for y := 0; y < size-1; y++ {
		for x := 0; x < size-1; x++ {
			if m[y][x] == m[y][x+1] && m[y][x] == m[y+1][x] && m[y][x] == m[y+1][x+1] {
				penalty += 3
			}
		}
	}
	// proporção de escuros
	dark := 0
	for _, row := range m {
		for _, c := range row {
			if c {
				dark++
			}
		}
	}
	percent := dark * 100 / (size * size)
	dev := abs(percent-50) / 5
	penalty += dev * 10
	return penalty
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func appQRPNG(text string, scale int) ([]byte, int, error) {
	mod, version, err := appQRMatrix(text)
	if err != nil {
		return nil, 0, err
	}
	if scale <= 0 || scale > 40 {
		scale = 8
	}
	quiet := 4
	size := (len(mod) + quiet*2) * scale
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	white := color.RGBA{255, 255, 255, 255}
	black := color.RGBA{0, 0, 0, 255}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, white)
		}
	}
	for y, row := range mod {
		for x, dark := range row {
			if !dark {
				continue
			}
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.Set((x+quiet)*scale+dx, (y+quiet)*scale+dy, black)
				}
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, 0, err
	}
	return buf.Bytes(), version, nil
}

/* ---------- Monitor ---------- */

func appMonitor() map[string]any {
	out := map[string]any{"ok": true, "os": runtime.GOOS, "arch": runtime.GOARCH,
		"cpus": runtime.NumCPU(), "goVersion": runtime.Version()}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	out["appMemMB"] = ms.Alloc / (1024 * 1024)
	if runtime.GOOS == "windows" {
		out["note"] = "No Windows os números vêm do PowerShell (pode demorar um pouco); se falhar, só a memória do app é mostrada."
		if txt, err := connRunCmd(15*time.Second, "powershell", "-NoProfile", "-Command",
			"$os=Get-CimInstance Win32_OperatingSystem; $cpu=(Get-CimInstance Win32_Processor|Measure-Object LoadPercentage -Average).Average; "+
				"\"$cpu|$($os.TotalVisibleMemorySize)|$($os.FreePhysicalMemory)|$($os.LastBootUpTime)\""); err == nil {
			parts := strings.Split(strings.TrimSpace(txt), "|")
			if len(parts) >= 3 {
				out["cpuPercent"], _ = strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
				totalKB, _ := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
				freeKB, _ := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
				out["memTotalMB"] = int(totalKB / 1024)
				out["memUsedMB"] = int((totalKB - freeKB) / 1024)
			}
		}
		if txt, err := connRunCmd(15*time.Second, "powershell", "-NoProfile", "-Command",
			"Get-Process | Sort-Object WS -Descending | Select-Object -First 8 | ForEach-Object { \"$($_.ProcessName)|$([math]::Round($_.WS/1MB))\" }"); err == nil {
			var procs []map[string]any
			for _, line := range strings.Split(strings.TrimSpace(txt), "\n") {
				p := strings.Split(strings.TrimSpace(line), "|")
				if len(p) == 2 {
					mb, _ := strconv.Atoi(p[1])
					procs = append(procs, map[string]any{"name": p[0], "memMB": mb})
				}
			}
			out["processes"] = procs
		}
		return out
	}
	// Linux: /proc
	out["cpuPercent"] = appCPUPercent()
	if data, err := os.ReadFile("/proc/meminfo"); err == nil {
		var total, avail int64
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				v, _ := strconv.ParseInt(fields[1], 10, 64)
				switch fields[0] {
				case "MemTotal:":
					total = v
				case "MemAvailable:":
					avail = v
				}
			}
		}
		out["memTotalMB"] = total / 1024
		out["memUsedMB"] = (total - avail) / 1024
	}
	if data, err := os.ReadFile("/proc/uptime"); err == nil {
		if secs, err := strconv.ParseFloat(strings.Fields(string(data))[0], 64); err == nil {
			out["uptimeHours"] = secs / 3600
		}
	}
	if txt, err := connRunCmd(5*time.Second, "df", "-k", "/"); err == nil {
		lines := strings.Split(strings.TrimSpace(txt), "\n")
		if len(lines) >= 2 {
			f := strings.Fields(lines[1])
			if len(f) >= 4 {
				totalKB, _ := strconv.ParseInt(f[1], 10, 64)
				usedKB, _ := strconv.ParseInt(f[2], 10, 64)
				out["disk"] = map[string]any{"totalGB": totalKB / 1024 / 1024, "usedGB": usedKB / 1024 / 1024}
			}
		}
	}
	out["processes"] = appTopProcesses()
	return out
}

func appCPUPercent() float64 {
	read := func() (idle, total uint64) {
		data, err := os.ReadFile("/proc/stat")
		if err != nil {
			return 0, 0
		}
		fields := strings.Fields(strings.SplitN(string(data), "\n", 2)[0])
		for i, f := range fields[1:] {
			v, _ := strconv.ParseUint(f, 10, 64)
			total += v
			if i == 3 || i == 4 { // idle + iowait
				idle += v
			}
		}
		return
	}
	idle1, total1 := read()
	time.Sleep(120 * time.Millisecond)
	idle2, total2 := read()
	if total2 <= total1 {
		return 0
	}
	return 100 * (1 - float64(idle2-idle1)/float64(total2-total1))
}

func appTopProcesses() []map[string]any {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	type proc struct {
		name string
		rss  int64
		pid  string
	}
	var procs []proc
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		status, err := os.ReadFile(filepath.Join("/proc", e.Name(), "status"))
		if err != nil {
			continue
		}
		var name string
		var rss int64
		for _, line := range strings.Split(string(status), "\n") {
			if strings.HasPrefix(line, "Name:") {
				name = strings.TrimSpace(strings.TrimPrefix(line, "Name:"))
			}
			if strings.HasPrefix(line, "VmRSS:") {
				f := strings.Fields(line)
				if len(f) >= 2 {
					rss, _ = strconv.ParseInt(f[1], 10, 64)
				}
			}
		}
		if name != "" && rss > 0 {
			procs = append(procs, proc{name, rss, e.Name()})
		}
	}
	sort.Slice(procs, func(i, j int) bool { return procs[i].rss > procs[j].rss })
	var out []map[string]any
	for i, p := range procs {
		if i >= 8 {
			break
		}
		out = append(out, map[string]any{"name": p.name, "pid": p.pid, "memMB": p.rss / 1024})
	}
	return out
}

/* ---------- SSH básico ---------- */

type sshServer struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Host    string `json:"host"`
	User    string `json:"user"`
	Port    int    `json:"port,omitempty"`
	KeyPath string `json:"keyPath,omitempty"`
}

var sshMu sync.Mutex

func sshLoad() []sshServer {
	var list []sshServer
	studioReadJSON(studioStorePath("ssh.json"), &list)
	return list
}

func sshSave(list []sshServer) error {
	return studioWriteJSON(studioStorePath("ssh.json"), list) // 0600
}

var sshSafeRe = regexp.MustCompile(`^[A-Za-z0-9._@-]+$`)

func registerSSHRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/apps/ssh/servers", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			sshMu.Lock()
			list := sshLoad()
			sshMu.Unlock()
			if list == nil {
				list = []sshServer{}
			}
			_, sshErr := exec.LookPath("ssh")
			writeJSON(w, map[string]any{"ok": true, "servers": list, "sshAvailable": sshErr == nil,
				"note": "Só chave/agent: senha nunca é guardada. No Windows o cliente OpenSSH vem em Configurações → Recursos opcionais."})
			return
		}
		var in sshServer
		if !appDecode(w, r, &in) {
			return
		}
		if !sshSafeRe.MatchString(in.Host) || !sshSafeRe.MatchString(in.User) {
			studioWriteError(w, 400, "Host e usuário só com letras, números, ponto, hífen e @.")
			return
		}
		if in.Name == "" {
			in.Name = in.User + "@" + in.Host
		}
		if in.Port <= 0 || in.Port > 65535 {
			in.Port = 22
		}
		in.ID = studioNewID("ssh")
		sshMu.Lock()
		list := append(sshLoad(), in)
		err := sshSave(list)
		sshMu.Unlock()
		if err != nil {
			studioWriteError(w, 500, "Não consegui salvar o servidor.")
			return
		}
		writeJSON(w, map[string]any{"ok": true, "server": in, "servers": list})
	})

	mux.HandleFunc("/api/apps/ssh/delete", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !appDecode(w, r, &in) {
			return
		}
		sshMu.Lock()
		var kept []sshServer
		for _, srv := range sshLoad() {
			if srv.ID != in.ID {
				kept = append(kept, srv)
			}
		}
		err := sshSave(kept)
		sshMu.Unlock()
		if err != nil {
			studioWriteError(w, 500, "Não consegui apagar.")
			return
		}
		writeJSON(w, map[string]any{"ok": true, "servers": kept})
	})

	runSSH := func(srv sshServer, command string) (string, error) {
		if _, err := exec.LookPath("ssh"); err != nil {
			return "", fmt.Errorf("comando ssh não encontrado neste computador (no Windows: Configurações → Recursos opcionais → Cliente OpenSSH)")
		}
		args := []string{"-o", "BatchMode=yes", "-o", "ConnectTimeout=10", "-o", "StrictHostKeyChecking=accept-new",
			"-p", strconv.Itoa(srv.Port)}
		if srv.KeyPath != "" {
			args = append(args, "-i", srv.KeyPath)
		}
		args = append(args, srv.User+"@"+srv.Host, command)
		out, err := connRunCmd(60*time.Second, "ssh", args...)
		if err != nil {
			return out, fmt.Errorf("ssh falhou (chave/agent configurados? host alcançável?): %s", studioTruncate(strings.TrimSpace(out), 400))
		}
		return out, nil
	}
	find := func(id string) (sshServer, bool) {
		sshMu.Lock()
		defer sshMu.Unlock()
		for _, srv := range sshLoad() {
			if srv.ID == id {
				return srv, true
			}
		}
		return sshServer{}, false
	}

	mux.HandleFunc("/api/apps/ssh/run", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ServerID string `json:"serverId"`
			Command  string `json:"command"`
		}
		if !appDecode(w, r, &in) {
			return
		}
		srv, ok := find(in.ServerID)
		if !ok {
			studioWriteError(w, 404, "Servidor não encontrado.")
			return
		}
		if strings.TrimSpace(in.Command) == "" {
			studioWriteError(w, 400, "Comando vazio.")
			return
		}
		if !v07Approve(s, ApprovalRequest{Kind: "ssh", Title: "Rodar comando via SSH em " + srv.Name,
			Detail: in.Command, Inside: false}) {
			studioWriteError(w, 403, "Você negou o comando SSH.")
			return
		}
		out, err := runSSH(srv, in.Command)
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error(), "output": truncate(out, 4000)})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "output": truncate(out, 8000)})
	})

	mux.HandleFunc("/api/apps/ssh/list-files", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ServerID string `json:"serverId"`
			Path     string `json:"path"`
		}
		if !appDecode(w, r, &in) {
			return
		}
		srv, ok := find(in.ServerID)
		if !ok {
			studioWriteError(w, 404, "Servidor não encontrado.")
			return
		}
		path := in.Path
		if path == "" {
			path = "."
		}
		if strings.ContainsAny(path, ";|&$`\"'\\") {
			studioWriteError(w, 400, "Caminho com caracteres não permitidos.")
			return
		}
		out, err := runSSH(srv, "ls -la -- "+path)
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error(),
				"note": "Listagem via `ls` por SSH (SFTP fica pra outra fase)."})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "output": truncate(out, 8000),
			"note": "Listagem via `ls` por SSH (SFTP fica pra outra fase)."})
	})
}

/* ---------- Correio (reusa conector gmail/email-imap) ---------- */

func registerMailRoutes(mux *http.ServeMux, s *server) {
	mailConnector := func() (string, map[string]string, bool) {
		for _, id := range []string{"gmail", "email-imap"} {
			if fields, ok := connConnectedFields(id); ok {
				return id, fields, true
			}
		}
		return "", nil, false
	}
	mux.HandleFunc("/api/apps/mail/inbox", func(w http.ResponseWriter, r *http.Request) {
		id, fields, ok := mailConnector()
		if !ok {
			writeJSON(w, map[string]any{"ok": false, "connected": false,
				"error": "Nenhum e-mail conectado: conecte o Gmail ou E-mail (IMAP) em Conectores primeiro."})
			return
		}
		limit := 15
		if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 && n <= 30 {
			limit = n
		}
		out, err := connDoAction(s.cfg, id, "list_recent", map[string]any{"limit": float64(limit)}, fields)
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "connected": true, "error": connScrub(err.Error(), fields)})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "connected": true, "connector": id, "result": out})
	})
	mux.HandleFunc("/api/apps/mail/send", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			To      string `json:"to"`
			Subject string `json:"subject"`
			Text    string `json:"text"`
		}
		if !appDecode(w, r, &in) {
			return
		}
		id, fields, ok := mailConnector()
		if !ok {
			writeJSON(w, map[string]any{"ok": false, "connected": false,
				"error": "Nenhum e-mail conectado: conecte o Gmail ou E-mail (IMAP) em Conectores primeiro."})
			return
		}
		if !v07Approve(s, ApprovalRequest{Kind: "connector", Title: "Enviar e-mail pra " + in.To,
			Detail: "Assunto: " + in.Subject, Inside: true}) {
			studioWriteError(w, 403, "Você negou o envio.")
			return
		}
		out, err := connDoAction(s.cfg, id, "send",
			map[string]any{"to": in.To, "subject": in.Subject, "text": in.Text}, fields)
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": connScrub(err.Error(), fields)})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "result": out})
	})
}

/* ---------- Transfer (caixa com código) ---------- */

type transferItem struct {
	Name       string `json:"name,omitempty"`
	Text       string `json:"text,omitempty"`
	FileBase64 string `json:"fileBase64,omitempty"`
	At         string `json:"at"`
}
type transferBox struct {
	Created string         `json:"created"`
	Expires string         `json:"expires"`
	Items   []transferItem `json:"items"`
}

var transferMu sync.Mutex

func transferPath(code string) string {
	return filepath.Join(homeDir(), "transfer", code+".json")
}

func transferLoad(code string) (*transferBox, bool) {
	var box transferBox
	studioReadJSON(transferPath(code), &box)
	if box.Expires == "" {
		return nil, false
	}
	if exp, err := time.Parse(time.RFC3339, box.Expires); err != nil || time.Now().After(exp) {
		_ = os.Remove(transferPath(code))
		return nil, false
	}
	return &box, true
}

func registerTransferRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/apps/transfer/start", func(w http.ResponseWriter, r *http.Request) {
		const alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
		raw := make([]byte, 6)
		_, _ = rand.Read(raw)
		code := ""
		for _, b := range raw {
			code += string(alphabet[int(b)%len(alphabet)])
		}
		box := transferBox{Created: time.Now().Format(time.RFC3339),
			Expires: time.Now().Add(time.Hour).Format(time.RFC3339), Items: []transferItem{}}
		transferMu.Lock()
		err := studioWriteJSON(transferPath(code), box)
		transferMu.Unlock()
		if err != nil {
			studioWriteError(w, 500, "Não consegui criar a caixa de transferência.")
			return
		}
		writeJSON(w, map[string]any{"ok": true, "code": code, "expires": box.Expires,
			"note": "Vale por 1 hora, com o FreeCode aberto e na mesma rede. Quem tem o código consegue enviar e baixar."})
	})

	mux.HandleFunc("/api/apps/transfer/push", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Code       string `json:"code"`
			Text       string `json:"text"`
			Name       string `json:"name"`
			FileBase64 string `json:"fileBase64"`
		}
		if !appDecode(w, r, &in) {
			return
		}
		code := strings.ToUpper(strings.TrimSpace(in.Code))
		if len(in.FileBase64) > 16<<20 {
			studioWriteError(w, 400, "Arquivo grande demais pra caixa (máx. ~12MB).")
			return
		}
		transferMu.Lock()
		box, ok := transferLoad(code)
		if !ok {
			transferMu.Unlock()
			studioWriteError(w, 404, "Código inválido ou expirado.")
			return
		}
		box.Items = append(box.Items, transferItem{Name: in.Name, Text: in.Text,
			FileBase64: in.FileBase64, At: time.Now().Format(time.RFC3339)})
		err := studioWriteJSON(transferPath(code), box)
		transferMu.Unlock()
		if err != nil {
			studioWriteError(w, 500, "Não consegui guardar na caixa.")
			return
		}
		writeJSON(w, map[string]any{"ok": true, "items": len(box.Items)})
	})

	mux.HandleFunc("/api/apps/transfer/pull", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Code string `json:"code"`
		}
		if r.Method == http.MethodGet {
			in.Code = r.URL.Query().Get("code")
		} else if !appDecode(w, r, &in) {
			return
		}
		code := strings.ToUpper(strings.TrimSpace(in.Code))
		transferMu.Lock()
		box, ok := transferLoad(code)
		transferMu.Unlock()
		if !ok {
			studioWriteError(w, 404, "Código inválido ou expirado.")
			return
		}
		writeJSON(w, map[string]any{"ok": true, "code": code, "expires": box.Expires, "items": box.Items})
	})
}
