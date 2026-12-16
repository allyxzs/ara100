package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health: %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara100" || corpo["porta"] != float64(1000) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestPaginaEDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Lógica") ||
		!strings.Contains(rec.Body.String(), "celula") {
		t.Fatalf("página: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var demo DadosDemo
	if err := json.Unmarshal(rec.Body.Bytes(), &demo); err != nil {
		t.Fatal(err)
	}
	if demo.Placar.Exercicios != 6 || demo.Principal.Total != 8 {
		t.Fatalf("demo via API: %+v", demo.Placar)
	}
}

func TestPostAvaliar(t *testing.T) {
	corpo := strings.NewReader(`{"expressao":"¬(p ∧ q)","equivalente_a":"¬p ∨ ¬q"}`)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/avaliar", corpo))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST avaliar: %d %s", rec.Code, rec.Body.String())
	}
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.Equivalente == nil || !*a.Equivalente || a.Verdadeiras != 3 {
		t.Fatalf("análise inesperada: %+v", a)
	}
	// expressão inválida vira 400 com erro legível
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/avaliar",
		strings.NewReader(`{"expressao":"p ∧"}`)))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "erro") {
		t.Fatalf("POST inválido: %d", rec.Code)
	}
}
