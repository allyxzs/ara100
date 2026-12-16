// web.go — servidor local do ARA 100, só em 127.0.0.1:1000.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const PortaPadrao = 1000
const Versao = "1.0.0"

func responderJSON(w http.ResponseWriter, status int, dados any) {
	corpo, _ := json.Marshal(dados)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(corpo)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			responderJSON(w, http.StatusNotFound, map[string]any{"ok": false, "erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara100", "porta": PortaPadrao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		demo, err := ExecutarDemo()
		if err != nil {
			responderJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, demo)
	})
	mux.HandleFunc("/api/avaliar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "erro": "use POST"})
			return
		}
		var pedido struct {
			Expressao string `json:"expressao"`
			Outra     string `json:"equivalente_a"`
		}
		dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
		if err := dec.Decode(&pedido); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "erro": "corpo precisa ser JSON com o campo expressao"})
			return
		}
		analise, err := Analisar(pedido.Expressao, pedido.Outra)
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, analise)
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 100 Lógica Básica em http://%s (Ctrl+C para parar)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
