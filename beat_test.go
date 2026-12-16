package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

func TestPresetsValidos(t *testing.T) {
	gs := Generos()
	if len(gs) != 5 {
		t.Fatalf("esperado 5 gêneros, veio %d", len(gs))
	}
	for _, p := range gs {
		if err := p.Validar(); err != nil {
			t.Errorf("%s inválido: %v", p.Genero, err)
		}
		if Analisar(p).TotalHits == 0 {
			t.Errorf("%s sem hits", p.Genero)
		}
	}
	if _, ok := Preset("BOOM-BAP"); !ok {
		t.Error("Preset deveria ignorar caixa")
	}
	if _, ok := Preset("forró"); ok {
		t.Error("gênero inexistente não deveria existir")
	}
}

func TestValidacaoRejeita(t *testing.T) {
	p, _ := Preset("house")
	p.BPM = 500
	if p.Validar() == nil {
		t.Error("BPM 500 deveria falhar")
	}
	p, _ = Preset("house")
	p.Swing = 0.9
	if p.Validar() == nil {
		t.Error("swing 0.9 deveria falhar")
	}
	p, _ = Preset("house")
	p.Tracks[0].Passos = p.Tracks[0].Passos[:15]
	if p.Validar() == nil {
		t.Error("15 passos deveria falhar")
	}
	p, _ = Preset("house")
	p.Tracks[0].Passos[0] = 200
	if p.Validar() == nil {
		t.Error("velocidade 200 deveria falhar")
	}
	p, _ = Preset("house")
	p.Tracks[0].Tipo = "triangulo"
	if p.Validar() == nil {
		t.Error("tipo inválido deveria falhar")
	}
}

func TestSwingAtrasaPassoImpar(t *testing.T) {
	p, _ := Preset("boom-bap") // 90 BPM, swing 0.55
	passo := 60.0 / 90 / 4
	if math.Abs(p.DuracaoPasso()-passo) > 1e-9 {
		t.Fatalf("duração do passo errada: %v", p.DuracaoPasso())
	}
	if got := p.InicioPasso(0); got != 0 {
		t.Errorf("passo 0 em %v", got)
	}
	esperado := passo + 0.55*passo
	if got := p.InicioPasso(1); math.Abs(got-esperado) > 1e-9 {
		t.Errorf("passo 1 com swing: %v, esperado %v", got, esperado)
	}
	if got := p.InicioPasso(2); math.Abs(got-2*passo) > 1e-9 {
		t.Errorf("passo par não atrasa: %v", got)
	}
	if math.Abs(p.DuracaoLoop()-16*passo) > 1e-9 {
		t.Errorf("loop: %v", p.DuracaoLoop())
	}
}

func TestAnaliseBoomBap(t *testing.T) {
	p, _ := Preset("boom-bap")
	a := Analisar(p)
	// kick 3 + snare 2 + hat 9 + baixo 3 = 17
	if a.TotalHits != 17 {
		t.Errorf("hits=%d esperado 17", a.TotalHits)
	}
	if a.HitsPorTrack["Snare"] != 2 || a.HitsPorTrack["Hat"] != 9 {
		t.Errorf("por track: %v", a.HitsPorTrack)
	}
	if a.Densidade <= 0 || a.Densidade >= 1 || a.Sincopacao <= 0 {
		t.Errorf("densidade/sincopa: %v %v", a.Densidade, a.Sincopacao)
	}
	if !strings.Contains(a.Veredito, "swing pesado") {
		t.Errorf("veredito sem swing: %q", a.Veredito)
	}
}

func TestRenderWAV(t *testing.T) {
	p, _ := Preset("trap")
	wav, err := RenderWAV(p, 2)
	if err != nil {
		t.Fatal(err)
	}
	if string(wav[:4]) != "RIFF" || string(wav[8:12]) != "WAVE" {
		t.Fatal("cabeçalho WAV inválido")
	}
	if sr := binary.LittleEndian.Uint32(wav[24:28]); sr != SampleRate {
		t.Errorf("sample rate %d", sr)
	}
	esperado := 44 + int((p.DuracaoLoop()*2+0.25)*SampleRate)*2
	if len(wav) != esperado {
		t.Errorf("tamanho %d esperado %d", len(wav), esperado)
	}
	// determinístico e não-silencioso
	wav2, _ := RenderWAV(p, 2)
	if !bytes.Equal(wav, wav2) {
		t.Error("render não determinístico")
	}
	maximo := 0
	for i := 44; i+1 < len(wav); i += 2 {
		v := int(int16(binary.LittleEndian.Uint16(wav[i:])))
		if v < 0 {
			v = -v
		}
		if v > maximo {
			maximo = v
		}
	}
	if maximo < 5000 {
		t.Errorf("WAV quase silencioso, pico %d", maximo)
	}
	if _, err := RenderWAV(p, 0); err == nil {
		t.Error("reps 0 deveria falhar")
	}
	// swing muda o áudio
	q := p
	q.Swing = 0.6
	wav3, _ := RenderWAV(q, 2)
	if bytes.Equal(wav, wav3) {
		t.Error("swing deveria mudar o render")
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	d := rodarDemo()
	if d != rodarDemo() {
		t.Error("demo não determinística")
	}
	for _, trecho := range []string{"Poeira do Vinil", "17 hits", "swing"} {
		if !strings.Contains(d, trecho) {
			t.Errorf("demo sem %q", trecho)
		}
	}
	g := graficoSVG()
	if g != graficoSVG() || !strings.HasPrefix(g, "<svg") {
		t.Error("grafico não determinístico ou inválido")
	}
	if strings.Count(g, "<rect") < 64 {
		t.Errorf("grafico com poucos pads: %d rects", strings.Count(g, "<rect"))
	}
}
