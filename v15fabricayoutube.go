package main

// v1.5 Fábrica de Shorts (portado de ~/workspace/fabrica-shorts/youtube.go, símbolos com prefixo fab).

// Conectar YouTube: OAuth oficial do Google com credenciais do próprio
// usuário, guardadas só neste PC. Login só na tela oficial do Google;
// nunca pedimos senha ou código. Sem conectar, exporta pacote manual.

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type fabYTConfig struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
}

type fabYTToken struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiraEm     time.Time `json:"expira_em"`
	Canal        string    `json:"canal,omitempty"`
}

func (s *fabServidor) fabYTDir() string { return filepath.Join(s.baseDir, "youtube") }

func (s *fabServidor) fabCarregarYTConfig() fabYTConfig {
	var c fabYTConfig
	dados, err := os.ReadFile(filepath.Join(s.fabYTDir(), "credenciais.json"))
	if err == nil {
		_ = json.Unmarshal(dados, &c)
	}
	return c
}

func (s *fabServidor) fabSalvarYTConfig(c fabYTConfig) error {
	if err := os.MkdirAll(s.fabYTDir(), 0o700); err != nil {
		return err
	}
	dados, _ := json.MarshalIndent(c, "", "  ")
	return os.WriteFile(filepath.Join(s.fabYTDir(), "credenciais.json"), dados, 0o600)
}

func (s *fabServidor) fabCarregarYTToken() (fabYTToken, bool) {
	var t fabYTToken
	dados, err := os.ReadFile(filepath.Join(s.fabYTDir(), "token.json"))
	if err != nil || json.Unmarshal(dados, &t) != nil || t.RefreshToken == "" {
		return t, false
	}
	return t, true
}

func (s *fabServidor) fabSalvarYTToken(t fabYTToken) error {
	if err := os.MkdirAll(s.fabYTDir(), 0o700); err != nil {
		return err
	}
	dados, _ := json.MarshalIndent(t, "", "  ")
	return os.WriteFile(filepath.Join(s.fabYTDir(), "token.json"), dados, 0o600)
}

func fabEstadoAleatorio() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// urlAutorizacao monta o link oficial do Google (escopo de upload).
func (s *fabServidor) fabURLAutorizacao(redirect string) (string, string, error) {
	c := s.fabCarregarYTConfig()
	if c.ClientID == "" {
		return "", "", fmt.Errorf("cole primeiro o Client ID e o Client Secret do seu projeto no Google Cloud (guia na tela YouTube)")
	}
	estado := fabEstadoAleatorio()
	s.estadoOAuth = estado
	q := url.Values{
		"client_id":     {c.ClientID},
		"redirect_uri":  {redirect},
		"response_type": {"code"},
		"scope":         {"https://www.googleapis.com/auth/youtube.upload https://www.googleapis.com/auth/youtube.readonly"},
		"access_type":   {"offline"},
		"prompt":        {"consent"},
		"state":         {estado},
	}
	return "https://accounts.google.com/o/oauth2/v2/auth?" + q.Encode(), estado, nil
}

func (s *fabServidor) fabTrocarCodigo(ctx context.Context, code, redirect string) error {
	c := s.fabCarregarYTConfig()
	form := url.Values{
		"code": {code}, "client_id": {c.ClientID}, "client_secret": {c.ClientSecret},
		"redirect_uri": {redirect}, "grant_type": {"authorization_code"},
	}
	resp, err := http.PostForm("https://oauth2.googleapis.com/token", form)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	dados, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return fmt.Errorf("Google recusou a conexão (%d). Confira Client ID/Secret e o redirect cadastrado.", resp.StatusCode)
	}
	var out struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if json.Unmarshal(dados, &out) != nil || out.RefreshToken == "" {
		return fmt.Errorf("resposta do Google sem refresh token — tente conectar de novo aceitando tudo")
	}
	t := fabYTToken{AccessToken: out.AccessToken, RefreshToken: out.RefreshToken,
		ExpiraEm: time.Now().Add(time.Duration(out.ExpiresIn) * time.Second)}
	// nome do canal conectado
	if nome := s.fabNomeCanalConectado(ctx, t.AccessToken); nome != "" {
		t.Canal = nome
	}
	return s.fabSalvarYTToken(t)
}

func (s *fabServidor) fabNomeCanalConectado(ctx context.Context, access string) string {
	req, _ := http.NewRequestWithContext(ctx, "GET",
		"https://www.googleapis.com/youtube/v3/channels?part=snippet&mine=true", nil)
	req.Header.Set("Authorization", "Bearer "+access)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var out struct {
		Items []struct {
			Snippet struct {
				Title string `json:"title"`
			} `json:"snippet"`
		} `json:"items"`
	}
	dados, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if json.Unmarshal(dados, &out) == nil && len(out.Items) > 0 {
		return out.Items[0].Snippet.Title
	}
	return ""
}

func (s *fabServidor) fabAccessTokenValido(ctx context.Context) (string, error) {
	t, ok := s.fabCarregarYTToken()
	if !ok {
		return "", fmt.Errorf("YouTube não conectado — conecte na tela YouTube ou exporte o pacote manual")
	}
	if time.Until(t.ExpiraEm) > time.Minute && t.AccessToken != "" {
		return t.AccessToken, nil
	}
	c := s.fabCarregarYTConfig()
	form := url.Values{
		"client_id": {c.ClientID}, "client_secret": {c.ClientSecret},
		"refresh_token": {t.RefreshToken}, "grant_type": {"refresh_token"},
	}
	resp, err := http.PostForm("https://oauth2.googleapis.com/token", form)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	dados, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("sessão do YouTube expirou — conecte de novo na tela YouTube")
	}
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if json.Unmarshal(dados, &out) != nil {
		return "", fmt.Errorf("resposta inválida do Google")
	}
	t.AccessToken = out.AccessToken
	t.ExpiraEm = time.Now().Add(time.Duration(out.ExpiresIn) * time.Second)
	_ = s.fabSalvarYTToken(t)
	return t.AccessToken, nil
}

// publicarYouTube sobe o MP4 pela API oficial (resumable), com agendamento opcional.
func (s *fabServidor) fabPublicarYouTube(ctx context.Context, caminhoVideo string, p fabPacote, agendarPara string) (string, error) {
	access, err := s.fabAccessTokenValido(ctx)
	if err != nil {
		return "", err
	}
	privacidade := "public"
	status := map[string]any{"privacyStatus": privacidade, "selfDeclaredMadeForKids": false}
	if agendarPara != "" {
		t, err := time.Parse(time.RFC3339, agendarPara)
		if err != nil {
			return "", fmt.Errorf("data de agendamento inválida")
		}
		status["privacyStatus"] = "private"
		status["publishAt"] = t.UTC().Format(time.RFC3339)
	}
	meta, _ := json.Marshal(map[string]any{
		"snippet": map[string]any{
			"title": p.Titulo, "description": p.Descricao,
			"tags": p.Tags, "categoryId": "24",
		},
		"status": status,
	})
	info, err := os.Stat(caminhoVideo)
	if err != nil {
		return "", err
	}
	req, _ := http.NewRequestWithContext(ctx, "POST",
		"https://www.googleapis.com/upload/youtube/v3/videos?uploadType=resumable&part=snippet,status",
		bytes.NewReader(meta))
	req.Header.Set("Authorization", "Bearer "+access)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Upload-Content-Type", "video/mp4")
	req.Header.Set("X-Upload-Content-Length", fmt.Sprint(info.Size()))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	uploadURL := resp.Header.Get("Location")
	resp.Body.Close()
	if uploadURL == "" {
		return "", fmt.Errorf("YouTube não abriu o upload (status %d) — confira cota da API e conexão", resp.StatusCode)
	}
	arquivo, err := os.Open(caminhoVideo)
	if err != nil {
		return "", err
	}
	defer arquivo.Close()
	req2, _ := http.NewRequestWithContext(ctx, "PUT", uploadURL, arquivo)
	req2.Header.Set("Content-Type", "video/mp4")
	req2.ContentLength = info.Size()
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		return "", err
	}
	defer resp2.Body.Close()
	dados, _ := io.ReadAll(io.LimitReader(resp2.Body, 1<<20))
	if resp2.StatusCode != 200 && resp2.StatusCode != 201 {
		return "", fmt.Errorf("upload recusado (%d): %s", resp2.StatusCode, strings.TrimSpace(string(dados)))
	}
	var out struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(dados, &out)
	if out.ID == "" {
		return "", fmt.Errorf("upload terminou sem ID de vídeo")
	}
	return "https://youtube.com/shorts/" + out.ID, nil
}
