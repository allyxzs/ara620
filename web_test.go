package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidorRotas(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var saude map[string]any
	json.NewDecoder(resp.Body).Decode(&saude)
	resp.Body.Close()
	if resp.StatusCode != 200 || saude["ok"] != true || saude["agente"] != "ara620" {
		t.Fatalf("health = %d %v", resp.StatusCode, saude)
	}

	resp, err = http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	corpo := make([]byte, 1<<20)
	n, _ := resp.Body.Read(corpo)
	resp.Body.Close()
	html := string(corpo[:n])
	if resp.StatusCode != 200 || !strings.Contains(html, "painel de caldeira") ||
		strings.Contains(html, "https://") || strings.Contains(html, "http://cdn") {
		t.Fatalf("página inesperada: %d", resp.StatusCode)
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var rel Relatorio
	json.NewDecoder(resp.Body).Decode(&rel)
	resp.Body.Close()
	if rel.Aceitas != 37 || len(rel.Sensores) != 8 {
		t.Fatalf("demo via API = %+v", rel)
	}

	resp, err = http.Post(srv.URL+"/api/analisar", "application/json",
		strings.NewReader(`{"leituras":"{\"dispositivo\":\"caldeira-01\",\"sensor\":\"pressao\",\"valor\":241,\"ts\":\"2026-12-15T11:00:00-03:00\"}"}`))
	if err != nil {
		t.Fatal(err)
	}
	json.NewDecoder(resp.Body).Decode(&rel)
	resp.Body.Close()
	if resp.StatusCode != 200 || rel.Aceitas != 1 {
		t.Fatalf("analisar = %d %+v", resp.StatusCode, rel)
	}

	resp, _ = http.Post(srv.URL+"/api/analisar", "application/json", strings.NewReader(`{}`))
	resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("corpo vazio deveria dar 400, deu %d", resp.StatusCode)
	}
	resp, _ = http.Get(srv.URL + "/nada")
	resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatalf("rota desconhecida deveria dar 404, deu %d", resp.StatusCode)
	}
	resp, _ = http.Post(srv.URL+"/api/demo", "application/json", strings.NewReader(`{}`))
	resp.Body.Close()
	if resp.StatusCode != 405 {
		t.Fatalf("POST em /api/demo deveria dar 405, deu %d", resp.StatusCode)
	}
}

func TestCLI(t *testing.T) {
	var b strings.Builder
	if err := executar([]string{"--version"}, &b); err != nil || !strings.Contains(b.String(), "ara620 1.0.0") {
		t.Fatalf("versão: %v %q", err, b.String())
	}
	b.Reset()
	if err := executar([]string{"demo"}, &b); err != nil ||
		!strings.Contains(b.String(), "268.00 kPa") || strings.Contains(b.String(), "iot-demo") {
		t.Fatalf("demo CLI: %v", err)
	}
	b.Reset()
	if err := executar([]string{"converter", "100", "C", "F"}, &b); err != nil ||
		!strings.Contains(b.String(), "212.0000") {
		t.Fatalf("converter CLI: %v %q", err, b.String())
	}
	if err := executar([]string{"coletar"}, &b); err == nil {
		t.Fatal("coletar sem URL deveria falhar (nada de rede implícita)")
	}
	if err := executar([]string{"inexistente"}, &b); err == nil {
		t.Fatal("comando desconhecido deveria falhar")
	}
}
