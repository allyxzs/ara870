package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func lerCorpoPattern(w http.ResponseWriter, r *http.Request) (Pattern, bool) {
	var p Pattern
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&p); err != nil {
		http.Error(w, `{"erro":"JSON inválido"}`, http.StatusBadRequest)
		return p, false
	}
	if err := p.Validar(); err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"erro": err.Error()})
		return p, false
	}
	return p, true
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{"ok": true, "agente": "ara870", "porta": 8700})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		p, _ := Preset("boom-bap")
		escreverJSON(w, map[string]any{"pattern": p, "analise": Analisar(p), "texto": rodarDemo()})
	})
	mux.HandleFunc("/api/generos", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, Generos())
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		if p, ok := lerCorpoPattern(w, r); ok {
			escreverJSON(w, Analisar(p))
		}
	})
	mux.HandleFunc("/api/render", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		p, ok := lerCorpoPattern(w, r)
		if !ok {
			return
		}
		wav, err := RenderWAV(p, 4)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("Content-Disposition", `attachment; filename="ara870-loop.wav"`)
		w.Write(wav)
	})
	return mux
}

func servir(porta int) error {
	fmt.Printf("ARA 870 Beatmaking em http://127.0.0.1:%d (Ctrl+C p/ parar)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), novoMux())
}
