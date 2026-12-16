package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, PaginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, map[string]any{"ok": true, "agente": "ara772", "versao": versao, "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, RelatorioDemo())
	})
	mux.HandleFunc("/api/auditar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		corpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
		if err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		// Aceita {"manifests": "<json>"} ou os manifests crus.
		var envelope struct {
			Manifests string `json:"manifests"`
		}
		dados := corpo
		if json.Unmarshal(corpo, &envelope) == nil && envelope.Manifests != "" {
			dados = []byte(envelope.Manifests)
		}
		rel, err := Auditar(dados)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		jsonOut(w, rel)
	})
	return mux
}

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func Servir() error {
	fmt.Printf("ARA 772 Kubernetes Auditor em http://127.0.0.1:%d (só localhost)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), rotas())
}
