package main

/* Rotas HTTP da v0.8 (contrato com web/v08.js). */

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

func v08Err(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": msg})
}

func decodeV08(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(dst); err != nil {
		v08Err(w, 400, "pedido inválido")
		return false
	}
	return true
}

func registerV08Routes(mux *http.ServeMux, s *server) {
	cfg := s.cfg
	// gateway já ligado sobe junto com o app
	go func() { _ = startGateway(cfg) }()

	mux.HandleFunc("/api/v08/state", func(w http.ResponseWriter, r *http.Request) {
		st := loadV08(cfg)
		writeJSON(w, map[string]any{
			"ok": true, "version": Version,
			"themes": builtinThemes, "customThemes": st.CustomThemes, "activeTheme": st.ActiveTheme,
			"store": map[string]any{"catalogURL": st.CatalogURL, "favorites": st.Favorites,
				"ratings": st.Ratings, "installed": st.Installed},
			"gateway": gatewayStateView(st),
			"update": map[string]any{"current": Version, "channel": st.UpdChannel, "auto": st.UpdAuto,
				"state": st.UpdState, "message": st.UpdMessage, "latest": st.UpdLatest, "url": cfg.UpdateURL},
			"debug": map[string]any{"tools": debugToolsState()},
		})
	})

	/* temas */
	mux.HandleFunc("/api/v08/theme", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !decodeV08(w, r, &in) {
			return
		}
		st := loadV08(cfg)
		if mapped, ok := legacyThemeMigration[in.ID]; ok {
			in.ID = mapped // tema colorido antigo: aplica o monocromático do mesmo modo
		}
		for _, t := range allThemes(st) {
			if t.ID == in.ID {
				updateV08(cfg, func(s *v08State) { s.ActiveTheme = in.ID })
				writeJSON(w, map[string]any{"ok": true, "theme": t})
				return
			}
		}
		v08Err(w, 404, "tema não encontrado")
	})
	mux.HandleFunc("/api/v08/theme/custom", func(w http.ResponseWriter, r *http.Request) {
		var in themeDef
		if !decodeV08(w, r, &in) {
			return
		}
		in = normalizeTheme(in) // só tons de cinza, mesmo se vier colorido
		if msg := validateTheme(in); msg != "" {
			v08Err(w, 400, msg)
			return
		}
		in.ID = "personalizado-" + skillSlug(in.Name)
		if in.ID == "personalizado-" {
			in.ID = "personalizado-" + strconv.FormatInt(time.Now().Unix(), 36)
		}
		st := updateV08(cfg, func(s *v08State) {
			replaced := false
			for i := range s.CustomThemes {
				if s.CustomThemes[i].ID == in.ID {
					s.CustomThemes[i] = in
					replaced = true
				}
			}
			if !replaced {
				s.CustomThemes = append(s.CustomThemes, in)
			}
			s.ActiveTheme = in.ID
		})
		_ = st
		writeJSON(w, map[string]any{"ok": true, "theme": in})
	})
	mux.HandleFunc("/api/v08/theme/import", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Theme themeDef `json:"theme"`
		}
		if !decodeV08(w, r, &in) {
			return
		}
		in.Theme = normalizeTheme(in.Theme) // importado colorido vira cinza
		if msg := validateTheme(in.Theme); msg != "" {
			v08Err(w, 400, "tema importado inválido: "+msg)
			return
		}
		in.Theme.ID = "importado-" + skillSlug(in.Theme.Name)
		updateV08(cfg, func(s *v08State) {
			s.CustomThemes = append(s.CustomThemes, in.Theme)
			s.ActiveTheme = in.Theme.ID
		})
		writeJSON(w, map[string]any{"ok": true, "theme": in.Theme})
	})
	mux.HandleFunc("/api/v08/theme/export", func(w http.ResponseWriter, r *http.Request) {
		st := loadV08(cfg)
		want := r.URL.Query().Get("id")
		if mapped, ok := legacyThemeMigration[want]; ok {
			want = mapped
		}
		for _, t := range allThemes(st) {
			if t.ID == want {
				writeJSON(w, map[string]any{"ok": true, "theme": t})
				return
			}
		}
		v08Err(w, 404, "tema não encontrado")
	})

	/* loja */
	mux.HandleFunc("/api/v08/store", func(w http.ResponseWriter, r *http.Request) {
		st := loadV08(cfg)
		q := strings.ToLower(r.URL.Query().Get("q"))
		kind := r.URL.Query().Get("kind")
		cat := r.URL.Query().Get("category")
		var items []storeItem
		cats := map[string]bool{}
		for _, it := range storeCatalog(st) {
			cats[it.Category] = true
			if kind != "" && it.Kind != kind {
				continue
			}
			if cat != "" && it.Category != cat {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(it.Name+" "+it.Desc+" "+it.Category), q) {
				continue
			}
			it.Body = "" // corpo só no pacote/instalação
			items = append(items, it)
		}
		var catList []string
		for c := range cats {
			catList = append(catList, c)
		}
		sort.Strings(catList)
		writeJSON(w, map[string]any{"ok": true, "items": items, "categories": catList,
			"note": "Loja sem servidor central: catálogo embutido + pacotes da comunidade (Discord) + URL de catálogo opcional."})
	})
	mux.HandleFunc("/api/v08/store/install", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Kind, ID string }
		if !decodeV08(w, r, &in) {
			return
		}
		it := findStoreItem(loadV08(cfg), in.Kind, in.ID)
		if it == nil {
			v08Err(w, 404, "item não encontrado na loja")
			return
		}
		if err := installStoreItem(cfg, *it); err != nil {
			v08Err(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "message": it.Name + " instalado" + map[string]string{"skill": " (entra desligado; ative com /skill " + it.ID + ")"}[it.Kind]})
	})
	mux.HandleFunc("/api/v08/store/favorite", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Kind, ID string
			Favorite bool `json:"favorite"`
		}
		if !decodeV08(w, r, &in) {
			return
		}
		key := in.Kind + ":" + in.ID
		updateV08(cfg, func(s *v08State) {
			var out []string
			for _, k := range s.Favorites {
				if k != key {
					out = append(out, k)
				}
			}
			if in.Favorite {
				out = append(out, key)
			}
			s.Favorites = out
		})
		writeJSON(w, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/v08/store/rate", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Kind, ID string
			Stars    int `json:"stars"`
		}
		if !decodeV08(w, r, &in) {
			return
		}
		if in.Stars < 1 || in.Stars > 5 {
			v08Err(w, 400, "avaliação de 1 a 5 estrelas")
			return
		}
		updateV08(cfg, func(s *v08State) { s.Ratings[in.Kind+":"+in.ID] = in.Stars })
		writeJSON(w, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/v08/store/export", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Kind, ID string }
		if !decodeV08(w, r, &in) {
			return
		}
		it := findStoreItem(loadV08(cfg), in.Kind, in.ID)
		if it == nil {
			v08Err(w, 404, "item não encontrado")
			return
		}
		name, data, err := exportStorePackage(*it)
		if err != nil {
			v08Err(w, 500, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "filename": name, "base64": base64.StdEncoding.EncodeToString(data)})
	})
	mux.HandleFunc("/api/v08/store/import", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Filename string `json:"filename"`
			Base64   string `json:"base64"`
		}
		if !decodeV08(w, r, &in) {
			return
		}
		data, err := base64.StdEncoding.DecodeString(in.Base64)
		if err != nil {
			v08Err(w, 400, "arquivo inválido")
			return
		}
		it, err := importStorePackage(data)
		if err != nil {
			v08Err(w, 400, err.Error())
			return
		}
		updateV08(cfg, func(s *v08State) {
			replaced := false
			for i := range s.Imported {
				if s.Imported[i].Kind == it.Kind && s.Imported[i].ID == it.ID {
					s.Imported[i] = it
					replaced = true
				}
			}
			if !replaced {
				s.Imported = append(s.Imported, it)
			}
		})
		if err := installStoreItem(cfg, it); err != nil {
			v08Err(w, 400, err.Error())
			return
		}
		it.Body = ""
		writeJSON(w, map[string]any{"ok": true, "item": it, "message": it.Name + " importado e instalado"})
	})
	mux.HandleFunc("/api/v08/store/catalog", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			URL string `json:"url"`
		}
		if !decodeV08(w, r, &in) {
			return
		}
		updateV08(cfg, func(s *v08State) { s.CatalogURL = strings.TrimSpace(in.URL) })
		writeJSON(w, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/v08/store/refresh", func(w http.ResponseWriter, r *http.Request) {
		st := loadV08(cfg)
		if st.CatalogURL == "" {
			writeJSON(w, map[string]any{"ok": true, "message": "Sem URL de catálogo configurada; usando o catálogo embutido."})
			return
		}
		resp, err := http.Get(st.CatalogURL) //nolint: URL escolhida pelo usuário nas Configurações
		if err != nil {
			v08Err(w, 502, "não consegui baixar o catálogo dessa URL")
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		var parsed struct {
			Items []storeItem `json:"items"`
		}
		if json.Unmarshal(body, &parsed) != nil {
			var arr []storeItem
			if json.Unmarshal(body, &arr) != nil {
				v08Err(w, 400, "catálogo em formato inesperado (esperado {\"items\":[...]})")
				return
			}
			parsed.Items = arr
		}
		var clean []storeItem
		for _, it := range parsed.Items {
			if (it.Kind == "skill" || it.Kind == "assistant" || it.Kind == "team") && it.ID != "" && it.Name != "" {
				it.ID = skillSlug(it.ID)
				if it.Author == "" {
					it.Author = "Comunidade"
				}
				clean = append(clean, it)
			}
		}
		updateV08(cfg, func(s *v08State) { s.RemoteItems = clean })
		writeJSON(w, map[string]any{"ok": true, "count": len(clean), "message": fmt.Sprintf("Catálogo atualizado: %d itens.", len(clean))})
	})

	/* editor inteligente */
	editorPost := func(path string, fn func(in map[string]any) (map[string]any, error)) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			var in map[string]any
			if !decodeV08(w, r, &in) {
				return
			}
			out, err := fn(in)
			if err != nil {
				v08Err(w, 400, err.Error())
				return
			}
			out["ok"] = true
			writeJSON(w, out)
		})
	}
	str := func(in map[string]any, k string) string { v, _ := in[k].(string); return v }
	editorPost("/api/v08/editor/complete", func(in map[string]any) (map[string]any, error) {
		return map[string]any{"suggestions": editorComplete(cfg, str(in, "path"), str(in, "content"), str(in, "prefix"))}, nil
	})
	editorPost("/api/v08/editor/definition", func(in map[string]any) (map[string]any, error) {
		locs := projectSymbols(cfg)[str(in, "symbol")]
		return map[string]any{"locations": locs}, nil
	})
	editorPost("/api/v08/editor/references", func(in map[string]any) (map[string]any, error) {
		return map[string]any{"locations": editorReferences(cfg, str(in, "symbol"))}, nil
	})
	editorPost("/api/v08/editor/rename/preview", func(in map[string]any) (map[string]any, error) {
		files, err := renamePreview(cfg, str(in, "symbol"), str(in, "newName"))
		if err != nil {
			return nil, err
		}
		var view []map[string]any
		for _, f := range files {
			view = append(view, map[string]any{"path": f["path"], "count": f["count"], "diff": f["diff"]})
		}
		return map[string]any{"files": view}, nil
	})
	editorPost("/api/v08/editor/rename/apply", func(in map[string]any) (map[string]any, error) {
		if in["confirm"] != true {
			return nil, fmt.Errorf("renomear precisa da sua confirmação depois da prévia")
		}
		files, err := renamePreview(cfg, str(in, "symbol"), str(in, "newName"))
		if err != nil {
			return nil, err
		}
		if err := applyFileChanges(files); err != nil {
			return nil, err
		}
		return map[string]any{"message": fmt.Sprintf("Renomeado em %d arquivo(s). Desfaça com /undo se precisar.", len(files))}, nil
	})
	editorPost("/api/v08/editor/format", func(in map[string]any) (map[string]any, error) {
		content, formatter := formatCode(str(in, "path"), str(in, "content"))
		return map[string]any{"content": content, "formatter": formatter}, nil
	})
	editorPost("/api/v08/editor/diagnostics", func(in map[string]any) (map[string]any, error) {
		items, note := editorDiagnostics(cfg, str(in, "path"), str(in, "content"), in["runTools"] == true)
		return map[string]any{"items": items, "note": note}, nil
	})
	searchReplace := func(in map[string]any, apply bool) (map[string]any, error) {
		query, repl := str(in, "query"), str(in, "replacement")
		if query == "" {
			return nil, fmt.Errorf("digite o texto pra buscar")
		}
		var changes []map[string]any
		var view []map[string]any
		for _, f := range walkProjectText(cfg, 800) {
			count := strings.Count(f.Content, query)
			if count == 0 {
				continue
			}
			changes = append(changes, map[string]any{"abs": f.Abs, "newContent": strings.ReplaceAll(f.Content, query, repl)})
			view = append(view, map[string]any{"path": f.Rel, "count": count})
		}
		if apply {
			if in["confirm"] != true {
				return nil, fmt.Errorf("substituir precisa da sua confirmação depois da prévia")
			}
			if err := applyFileChanges(changes); err != nil {
				return nil, err
			}
			return map[string]any{"files": view, "message": fmt.Sprintf("Substituído em %d arquivo(s).", len(view))}, nil
		}
		return map[string]any{"files": view}, nil
	}
	editorPost("/api/v08/editor/search-replace/preview", func(in map[string]any) (map[string]any, error) { return searchReplace(in, false) })
	editorPost("/api/v08/editor/search-replace/apply", func(in map[string]any) (map[string]any, error) { return searchReplace(in, true) })
	mux.HandleFunc("/api/v08/editor/debug", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "tools": debugToolsState(),
			"note": "Breakpoint de verdade usa o depurador da linguagem quando instalado; sem ele, rode os testes e use a pilha de erro clicável no terminal."})
	})

	/* Best-of-N */
	mux.HandleFunc("/api/v08/best/run", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Task string `json:"task"`
			N    int    `json:"n"`
		}
		if !decodeV08(w, r, &in) {
			return
		}
		run, err := runBestOfN(cfg, in.Task, in.N)
		if err != nil {
			v08Err(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "id": run.ID, "results": run.Results, "winner": run.Winner,
			"winnerReason": "maior nota do juiz (correção, completude e qualidade); nada entra sem a sua aprovação"})
	})
	mux.HandleFunc("/api/v08/best/apply", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID      string `json:"id"`
			Index   int    `json:"index"`
			Confirm bool   `json:"confirm"`
		}
		if !decodeV08(w, r, &in) {
			return
		}
		if !in.Confirm {
			v08Err(w, 400, "aplicar o vencedor precisa da sua confirmação")
			return
		}
		if err := applyBest(cfg, in.ID, in.Index); err != nil {
			v08Err(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "message": "Vencedor aplicado com checkpoint (desfaça com /undo)."})
	})

	/* Modo Call */
	mux.HandleFunc("/api/v08/call/start", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Voice string  `json:"voice"`
			Rate  float64 `json:"rate"`
			Pitch float64 `json:"pitch"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		rec := callStart(cfg, in.Voice)
		writeJSON(w, map[string]any{"ok": true, "id": rec.ID})
	})
	mux.HandleFunc("/api/v08/call/turn", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ ID, Text string }
		if !decodeV08(w, r, &in) {
			return
		}
		out, err := callTurn(cfg, in.ID, in.Text)
		if err != nil {
			v08Err(w, 400, err.Error())
			return
		}
		out["ok"] = true
		writeJSON(w, out)
	})
	mux.HandleFunc("/api/v08/call/end", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ ID string }
		if !decodeV08(w, r, &in) {
			return
		}
		out, err := callEnd(cfg, in.ID)
		if err != nil {
			v08Err(w, 400, err.Error())
			return
		}
		out["ok"] = true
		writeJSON(w, out)
	})
	mux.HandleFunc("/api/v08/call/list", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "calls": loadV08(cfg).Calls})
	})
	mux.HandleFunc("/api/v08/call/delete", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ ID string }
		if !decodeV08(w, r, &in) {
			return
		}
		updateV08(cfg, func(s *v08State) {
			var out []callRecord
			for _, c := range s.Calls {
				if c.ID != in.ID {
					out = append(out, c)
				}
			}
			s.Calls = out
		})
		writeJSON(w, map[string]any{"ok": true})
	})

	/* gateway */
	mux.HandleFunc("/api/v08/gateway", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Enabled    bool `json:"enabled"`
			ExposeLAN  bool `json:"exposeLan"`
			Limit      int  `json:"limitPerMin"`
			RegenToken bool `json:"regenToken"`
		}
		if !decodeV08(w, r, &in) {
			return
		}
		token := ""
		st := updateV08(cfg, func(s *v08State) {
			s.GatewayOn = in.Enabled
			s.GatewayLAN = in.ExposeLAN
			if in.Limit > 0 {
				s.GatewayLimit = in.Limit
			}
			if in.RegenToken || (in.Enabled && s.GatewayHash == "") {
				raw := make([]byte, 24)
				_, _ = rand.Read(raw)
				token = "fcgw-" + hex.EncodeToString(raw)
				s.GatewayHash = gatewayTokenHash(token)
			}
		})
		stopGateway()
		if in.Enabled {
			if err := startGateway(cfg); err != nil {
				v08Err(w, 500, err.Error())
				return
			}
		}
		out := map[string]any{"ok": true, "gateway": gatewayStateView(st)}
		if token != "" {
			out["token"] = token
			out["tokenNote"] = "Guarde este token: ele só aparece agora. Outros programas usam como chave de API no gateway."
		}
		writeJSON(w, out)
	})

	/* atualização */
	mux.HandleFunc("/api/v08/update/check", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			URL     string `json:"url"`
			Channel string `json:"channel"`
			Auto    bool   `json:"auto"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if strings.TrimSpace(in.URL) != "" {
			cfg.UpdateURL = strings.TrimSpace(in.URL)
			_ = cfg.save()
		}
		updateV08(cfg, func(s *v08State) {
			if in.Channel != "" {
				s.UpdChannel = in.Channel
			}
			s.UpdAuto = in.Auto
		})
		man, err := fetchUpdateManifest(cfg)
		if err != nil {
			writeJSON(w, map[string]any{"ok": true, "current": Version, "updateAvailable": false, "message": err.Error()})
			return
		}
		avail := versionNewer(man.Version, Version)
		msg := "Você já está na versão mais nova (" + Version + ")."
		if avail {
			msg = "Tem versão nova: " + man.Version + " (você está na " + Version + ")."
		}
		updateV08(cfg, func(s *v08State) { s.UpdLatest, s.UpdMessage = man.Version, msg })
		writeJSON(w, map[string]any{"ok": true, "current": Version, "latest": man.Version,
			"updateAvailable": avail, "notes": man.Notes, "message": msg})
	})
	mux.HandleFunc("/api/v08/update/install", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Confirm bool `json:"confirm"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if !in.Confirm {
			v08Err(w, 400, "instalar atualização precisa da sua confirmação")
			return
		}
		out, err := installUpdate(cfg)
		if err != nil {
			v08Err(w, 400, err.Error())
			return
		}
		out["ok"] = true
		writeJSON(w, out)
	})
	mux.HandleFunc("/api/v08/update/rollback", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Confirm bool `json:"confirm"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if !in.Confirm {
			v08Err(w, 400, "rollback precisa da sua confirmação")
			return
		}
		if err := rollbackUpdate(cfg); err != nil {
			v08Err(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "message": "Voltei pra versão anterior. Reinicie o FreeCode."})
	})
	mux.HandleFunc("/api/v08/update/state", func(w http.ResponseWriter, r *http.Request) {
		st := loadV08(cfg)
		writeJSON(w, map[string]any{"ok": true, "current": Version, "channel": st.UpdChannel,
			"auto": st.UpdAuto, "state": st.UpdState, "message": st.UpdMessage, "latest": st.UpdLatest})
	})
}
