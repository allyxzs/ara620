package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Servidor local do painel de caldeira. Só 127.0.0.1, sem rede externa.

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			erroJSON(w, http.StatusNotFound, "rota não encontrada")
			return
		}
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "use GET")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, paginaCaldeira)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "use GET")
			return
		}
		escreverJSON(w, map[string]any{
			"ok": true, "agente": "ara620", "nome": "Ponte IoT",
			"versao": versao, "porta": portaPadrao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "use GET")
			return
		}
		escreverJSON(w, relatorioDemo())
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			erroJSON(w, http.StatusMethodNotAllowed, "use POST")
			return
		}
		var corpo struct {
			Leituras string `json:"leituras"`
		}
		dec := json.NewDecoder(io.LimitReader(r.Body, 256<<10))
		if err := dec.Decode(&corpo); err != nil || corpo.Leituras == "" {
			erroJSON(w, http.StatusBadRequest, `esperado {"leituras":"<JSONL>"}`)
			return
		}
		reg, err := LerRegistro(registroDemo)
		if err != nil {
			erroJSON(w, http.StatusInternalServerError, "registro da demo inválido")
			return
		}
		escreverJSON(w, Analisar(reg, corpo.Leituras))
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"ok": false, "erro": msg})
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 620 · Ponte IoT — painel de caldeira em http://%s/ (Ctrl+C para sair)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
