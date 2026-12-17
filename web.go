
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const porta = 13040

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1304", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		plan, _ := designProject(demoProject)
		writeJSON(w, 200, map[string]any{"input": demoProject, "result": plan})
	})
	mux.HandleFunc("/api/design", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		var in ProjectInput
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1_000_000))
		if err := dec.Decode(&in); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		plan, err := designProject(in)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, plan)
	})
	return mux
}

func serve() error {
	fmt.Printf("ARA 1304 at http://127.0.0.1:%d\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), handler())
}
