package main

/* v1.6.0-beta — Modo Seguro (escolha 4 do Nick).
   Rodar código/comando suspeito isolado: pasta temporária própria,
   ambiente mínimo SEM chaves do usuário, HOME/TMP apontando pra
   pasta isolada, rede desligada por padrão (proxy morto + detecção
   de tentativas; ligar só com o usuário marcando explicitamente),
   limite de tempo e de memória (ulimit no Unix, best-effort),
   relatório do que tentou fazer.
   HONESTIDADE: isolamento por processo/pasta NÃO é máquina virtual
   nem sandbox do sistema — um programa malicioso de verdade ainda
   pode tentar sair da pasta. Nunca prometer segurança total. */

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

type v16SeguroResultado struct {
	ID          string   `json:"id"`
	Comando     string   `json:"comando"`
	CodigoSaida int      `json:"codigoSaida"`
	Saida       string   `json:"saida"`
	Erro        string   `json:"erro"`
	TempoMs     int64    `json:"tempoMs"`
	RedeLigada  bool     `json:"redeLigada"`
	Timeout     bool     `json:"timeout"`
	Tentativas  []string `json:"tentativas"`
	Relatorio   string   `json:"relatorio"`
	CriadoEm    int64    `json:"criadoEm"`
	Pasta       string   `json:"pasta"`
}

type v16SeguroStore struct {
	Itens []v16SeguroResultado `json:"itens,omitempty"`
}

var v16SeguroMu sync.Mutex

func v16SeguroPath() string { return filepath.Join(homeDir(), "seguro-historico.json") }

var (
	v16SeguroRedeRe   = regexp.MustCompile(`(?i)\b(curl|wget|fetch\(|requests\.|urllib|socket|net\.Dial|http\.get|https?://|ping|nc\s|telnet|ssh\s|ftp)`)
	v16SeguroForaRe   = regexp.MustCompile(`(?i)(\.\./|~/|%USERPROFILE%|\$HOME|/etc/|/root/|C:\\\\Windows|AppData|\.ssh|id_rsa|config\.json|\.env\b)`)
	v16SeguroApagarRe = regexp.MustCompile(`(?i)\b(rm\s+-rf|del\s+/|format\s|mkfs|dd\s+if=|shutdown|reboot|reg\s+delete)`)
)

// v16SeguroTentativas: o que o comando PARECE tentar (análise do
// texto + saída). É aviso, não prova — declarado no relatório.
func v16SeguroTentativas(comando, saida string, redeLigada bool) []string {
	out := []string{}
	texto := comando + "\n" + saida
	if v16SeguroRedeRe.MatchString(texto) {
		if redeLigada {
			out = append(out, "Usou (ou tentou usar) a rede — você ligou a rede nesta execução.")
		} else {
			out = append(out, "Tentou acessar a rede com a rede DESLIGADA (proxy morto no ambiente; conexões comuns falham, mas isso não é bloqueio de firewall).")
		}
	}
	if v16SeguroForaRe.MatchString(texto) {
		out = append(out, "Mencionou caminhos fora da pasta isolada (ex.: ~, ../, .env, config) — confira a saída; o ambiente não tinha suas chaves, mas o processo roda com seu usuário.")
	}
	if v16SeguroApagarRe.MatchString(texto) {
		out = append(out, "Comando com cara destrutiva (apagar/formatar/desligar) detectado no texto.")
	}
	if len(out) == 0 {
		out = append(out, "Nenhuma tentativa suspeita detectada no comando/saída (detecção é por padrões de texto, não é antivírus).")
	}
	return out
}

// v16SeguroEnv: ambiente mínimo, sem nenhuma chave/token do usuário.
func v16SeguroEnv(pasta string, redeLigada bool) []string {
	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + pasta,
		"USERPROFILE=" + pasta,
		"TMPDIR=" + pasta,
		"TEMP=" + pasta,
		"TMP=" + pasta,
		"LANG=C.UTF-8",
		"FREECODE_MODO_SEGURO=1",
	}
	if runtime.GOOS == "windows" {
		for _, k := range []string{"SystemRoot", "WINDIR", "COMSPEC", "PATHEXT"} {
			if v := os.Getenv(k); v != "" {
				env = append(env, k+"="+v)
			}
		}
	}
	if !redeLigada {
		// Proxy morto: ferramentas que respeitam proxy falham ao sair.
		// Não é firewall — declarado na tela e no relatório.
		env = append(env,
			"http_proxy=http://127.0.0.1:9", "https_proxy=http://127.0.0.1:9",
			"HTTP_PROXY=http://127.0.0.1:9", "HTTPS_PROXY=http://127.0.0.1:9",
			"all_proxy=http://127.0.0.1:9", "ALL_PROXY=http://127.0.0.1:9",
			"no_proxy=", "NO_PROXY=")
	}
	return env
}

type v16SeguroArquivo struct {
	Nome     string `json:"nome"`
	Conteudo string `json:"conteudo"`
}

func v16RodarSeguro(comando string, arquivos []v16SeguroArquivo, redeLigada bool, timeoutSeg int) (v16SeguroResultado, error) {
	comando = strings.TrimSpace(comando)
	if comando == "" {
		return v16SeguroResultado{}, fmt.Errorf("escreva o comando pra rodar no Modo Seguro")
	}
	if timeoutSeg <= 0 {
		timeoutSeg = 30
	}
	if timeoutSeg > 600 {
		timeoutSeg = 600
	}
	id := studioNewID("seguro")
	pasta := filepath.Join(homeDir(), "seguro", id)
	if err := os.MkdirAll(pasta, 0o700); err != nil {
		return v16SeguroResultado{}, err
	}
	for _, a := range arquivos {
		nome := filepath.Clean(strings.TrimSpace(a.Nome))
		if nome == "." || filepath.IsAbs(nome) || strings.HasPrefix(nome, "..") {
			return v16SeguroResultado{}, fmt.Errorf("nome de arquivo inválido no Modo Seguro: %s (só dentro da pasta isolada)", a.Nome)
		}
		if len(a.Conteudo) > 1<<20 {
			return v16SeguroResultado{}, fmt.Errorf("arquivo %s grande demais pro Modo Seguro (máx. 1 MB)", a.Nome)
		}
		dest := filepath.Join(pasta, nome)
		if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
			return v16SeguroResultado{}, err
		}
		if err := os.WriteFile(dest, []byte(a.Conteudo), 0o600); err != nil {
			return v16SeguroResultado{}, err
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeg)*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = hiddenCmdContext(ctx, "cmd", "/C", comando)
	} else {
		// Limites best-effort: CPU (segundos) e memória virtual (~1 GB).
		limitado := fmt.Sprintf("ulimit -t %d 2>/dev/null; ulimit -v 1048576 2>/dev/null; ulimit -f 65536 2>/dev/null; exec sh -c %s",
			timeoutSeg+5, v16ShellQuote(comando))
		cmd = hiddenCmdContext(ctx, "sh", "-c", limitado)
	}
	cmd.Dir = pasta
	cmd.Env = v16SeguroEnv(pasta, redeLigada)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &limitedWriter{buf: &stdout, max: 64 << 10}
	cmd.Stderr = &limitedWriter{buf: &stderr, max: 64 << 10}
	inicio := time.Now()
	err := cmd.Run()
	tempo := time.Since(inicio)
	codigo := 0
	timeout := ctx.Err() == context.DeadlineExceeded
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			codigo = ee.ExitCode()
		} else {
			codigo = -1
		}
	}
	saida, erroTxt := stdout.String(), stderr.String()
	tentativas := v16SeguroTentativas(comando, saida+"\n"+erroTxt, redeLigada)
	rel := fmt.Sprintf("Rodou isolado em %s por %d ms (limite %ds), rede %s, ambiente sem suas chaves, HOME/TMP na pasta isolada. Código de saída %d.%s\nLimite honesto: isolamento por pasta/processo, NÃO é máquina virtual nem sandbox do sistema — programa malicioso de verdade ainda pode tentar sair da pasta (roda com seu usuário). Não rode o que você não rodaria de jeito nenhum.",
		pasta, tempo.Milliseconds(), timeoutSeg,
		map[bool]string{true: "LIGADA por você", false: "desligada (proxy morto; não é firewall)"}[redeLigada],
		codigo, map[bool]string{true: " Estourou o tempo e foi encerrado.", false: ""}[timeout])
	res := v16SeguroResultado{ID: id, Comando: comando, CodigoSaida: codigo,
		Saida: saida, Erro: erroTxt, TempoMs: tempo.Milliseconds(),
		RedeLigada: redeLigada, Timeout: timeout, Tentativas: tentativas,
		Relatorio: rel, CriadoEm: time.Now().Unix(), Pasta: pasta}

	v16SeguroMu.Lock()
	var st v16SeguroStore
	studioReadJSON(v16SeguroPath(), &st)
	st.Itens = append(st.Itens, res)
	if len(st.Itens) > 50 {
		st.Itens = st.Itens[len(st.Itens)-50:]
	}
	_ = studioWriteJSON(v16SeguroPath(), st)
	v16SeguroMu.Unlock()
	return res, nil
}

func v16ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

type limitedWriter struct {
	buf *bytes.Buffer
	max int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.buf.Len() < w.max {
		rest := w.max - w.buf.Len()
		if len(p) > rest {
			w.buf.Write(p[:rest])
			w.buf.WriteString("\n…(saída cortada no limite do Modo Seguro)")
		} else {
			w.buf.Write(p)
		}
	}
	return len(p), nil
}

func registerV16SeguroRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("POST /api/v16/seguro/rodar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Comando    string             `json:"comando"`
			Arquivos   []v16SeguroArquivo `json:"arquivos"`
			Rede       bool               `json:"rede"`
			TimeoutSeg int                `json:"timeoutSeg"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		res, err := v16RodarSeguro(in.Comando, in.Arquivos, in.Rede, in.TimeoutSeg)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "resultado": res})
	})
	mux.HandleFunc("GET /api/v16/seguro/historico", func(w http.ResponseWriter, r *http.Request) {
		v16SeguroMu.Lock()
		var st v16SeguroStore
		studioReadJSON(v16SeguroPath(), &st)
		v16SeguroMu.Unlock()
		itens := st.Itens
		sort.Slice(itens, func(a, b int) bool { return itens[a].CriadoEm > itens[b].CriadoEm })
		if itens == nil {
			itens = []v16SeguroResultado{}
		}
		writeJSON(w, map[string]any{"ok": true, "itens": itens})
	})
}
