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
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara772" || corpo["porta"] != float64(7720) {
		t.Fatal(corpo)
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var rel Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &rel); err != nil || rel.Recursos != 4 {
		t.Fatalf("%+v %v", rel, err)
	}
}

func TestAuditarEndpoint(t *testing.T) {
	corpo := `{"manifests":"[{\"kind\":\"Deployment\",\"metadata\":{\"name\":\"x\"},\"spec\":{\"replicas\":1,\"template\":{\"spec\":{\"containers\":[{\"name\":\"c\",\"image\":\"app:latest\"}]}}}}]"}`
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("POST", "/api/auditar", strings.NewReader(corpo)))
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code, rec.Body.String())
	}
	var rel Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &rel); err != nil || !temRegra(rel, "imagem-latest") {
		t.Fatalf("%+v %v", rel, err)
	}
	// manifests crus também funcionam; GET é recusado
	rec2 := httptest.NewRecorder()
	rotas().ServeHTTP(rec2, httptest.NewRequest("POST", "/api/auditar", strings.NewReader(ManifestsDemo)))
	if rec2.Code != http.StatusOK {
		t.Fatal(rec2.Code)
	}
	rec3 := httptest.NewRecorder()
	rotas().ServeHTTP(rec3, httptest.NewRequest("GET", "/api/auditar", nil))
	if rec3.Code != http.StatusMethodNotAllowed {
		t.Fatal(rec3.Code)
	}
}

func TestPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	html := rec.Body.String()
	for _, trecho := range []string{"ARA", "772", "radar", "Pista 09", "/api/auditar"} {
		if !strings.Contains(html, trecho) {
			t.Fatal("página sem", trecho)
		}
	}
}
