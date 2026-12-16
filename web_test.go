package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	r, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var h map[string]any
	json.NewDecoder(r.Body).Decode(&h)
	if h["ok"] != true || h["agente"] != "ara870" || h["porta"] != float64(8700) {
		t.Errorf("health: %v", h)
	}
	r, _ = http.Get(srv.URL + "/api/demo")
	var d struct {
		Pattern Pattern `json:"pattern"`
		Analise Analise `json:"analise"`
	}
	json.NewDecoder(r.Body).Decode(&d)
	if d.Pattern.Genero != "boom-bap" || d.Analise.TotalHits != 17 {
		t.Errorf("demo api: %+v", d.Analise)
	}
	r, _ = http.Get(srv.URL + "/")
	buf := new(bytes.Buffer)
	buf.ReadFrom(r.Body)
	if !strings.Contains(buf.String(), "BEATMAKING") || !strings.Contains(buf.String(), "pad") {
		t.Error("página sem a MPC")
	}
}

func TestPostAnalisarERender(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	p, _ := Preset("funk")
	corpo, _ := json.Marshal(p)
	r, err := http.Post(srv.URL+"/api/analisar", "application/json", bytes.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	var a Analise
	json.NewDecoder(r.Body).Decode(&a)
	if a.Genero != "funk" || a.TotalHits == 0 {
		t.Errorf("analisar: %+v", a)
	}
	r, err = http.Post(srv.URL+"/api/render", "application/json", bytes.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	buf := new(bytes.Buffer)
	buf.ReadFrom(r.Body)
	if r.Header.Get("Content-Type") != "audio/wav" || string(buf.Bytes()[:4]) != "RIFF" {
		t.Errorf("render: ct=%s inicio=%q", r.Header.Get("Content-Type"), buf.Bytes()[:4])
	}
	// inválido -> 400
	r, _ = http.Post(srv.URL+"/api/analisar", "application/json", strings.NewReader(`{"bpm":9999,"tracks":[]}`))
	if r.StatusCode != http.StatusBadRequest {
		t.Errorf("inválido deveria dar 400, deu %d", r.StatusCode)
	}
	r, _ = http.Get(srv.URL + "/api/generos")
	var gs []Pattern
	json.NewDecoder(r.Body).Decode(&gs)
	if len(gs) != 5 {
		t.Errorf("generos: %d", len(gs))
	}
}
