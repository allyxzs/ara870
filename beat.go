package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Pattern é um loop de 16 passos (um compasso 4/4 em semicolcheias).
type Pattern struct {
	Nome   string  `json:"nome"`
	Genero string  `json:"genero"`
	BPM    float64 `json:"bpm"`
	Swing  float64 `json:"swing"` // 0..0.75, fração do passo p/ passos ímpares
	Tracks []Track `json:"tracks"`
}

type Track struct {
	Nome   string `json:"nome"`
	Tipo   string `json:"tipo"`            // kick|snare|clap|hat|ohat|bass
	Passos []int  `json:"passos"`          // 16 velocidades 0..127
	Notas  []int  `json:"notas,omitempty"` // MIDI por passo (bass)
}

const Passos = 16
const SampleRate = 44100

var tiposValidos = map[string]bool{"kick": true, "snare": true, "clap": true, "hat": true, "ohat": true, "bass": true}

func (p Pattern) Validar() error {
	if p.BPM < 40 || p.BPM > 240 {
		return fmt.Errorf("bpm %.1f fora de 40..240", p.BPM)
	}
	if p.Swing < 0 || p.Swing > 0.75 {
		return fmt.Errorf("swing %.2f fora de 0..0.75", p.Swing)
	}
	if len(p.Tracks) == 0 || len(p.Tracks) > 12 {
		return fmt.Errorf("tracks: %d (esperado 1..12)", len(p.Tracks))
	}
	for _, t := range p.Tracks {
		if !tiposValidos[t.Tipo] {
			return fmt.Errorf("track %q: tipo %q inválido", t.Nome, t.Tipo)
		}
		if len(t.Passos) != Passos {
			return fmt.Errorf("track %q: %d passos (esperado 16)", t.Nome, len(t.Passos))
		}
		for i, v := range t.Passos {
			if v < 0 || v > 127 {
				return fmt.Errorf("track %q passo %d: velocidade %d fora de 0..127", t.Nome, i, v)
			}
		}
		if len(t.Notas) != 0 && len(t.Notas) != Passos {
			return fmt.Errorf("track %q: notas deve ter 0 ou 16 itens", t.Nome)
		}
	}
	return nil
}

// DuracaoPasso em segundos (semicolcheia).
func (p Pattern) DuracaoPasso() float64 { return 60.0 / p.BPM / 4.0 }
func (p Pattern) DuracaoLoop() float64  { return p.DuracaoPasso() * Passos }

// InicioPasso devolve o instante (s) do passo dentro do loop, com swing:
// passos ímpares (o "e" da semicolcheia) atrasam swing*duração do passo.
func (p Pattern) InicioPasso(passo int) float64 {
	t := float64(passo) * p.DuracaoPasso()
	if passo%2 == 1 {
		t += p.Swing * p.DuracaoPasso()
	}
	return t
}

type Analise struct {
	Nome         string         `json:"nome"`
	Genero       string         `json:"genero"`
	BPM          float64        `json:"bpm"`
	Swing        float64        `json:"swing"`
	DuracaoLoopS float64        `json:"duracao_loop_s"`
	TotalHits    int            `json:"total_hits"`
	Densidade    float64        `json:"densidade"`  // hits / (tracks*16)
	Sincopacao   float64        `json:"sincopacao"` // fração de hits fora dos tempos
	HitsPorTrack map[string]int `json:"hits_por_track"`
	Veredito     string         `json:"veredito"`
}

func Analisar(p Pattern) Analise {
	a := Analise{Nome: p.Nome, Genero: p.Genero, BPM: p.BPM, Swing: p.Swing,
		DuracaoLoopS: math.Round(p.DuracaoLoop()*1000) / 1000, HitsPorTrack: map[string]int{}}
	fora := 0
	for _, t := range p.Tracks {
		for i, v := range t.Passos {
			if v > 0 {
				a.TotalHits++
				a.HitsPorTrack[t.Nome]++
				if i%4 != 0 {
					fora++
				}
			}
		}
	}
	if len(p.Tracks) > 0 {
		a.Densidade = math.Round(float64(a.TotalHits)/float64(len(p.Tracks)*Passos)*1000) / 1000
	}
	if a.TotalHits > 0 {
		a.Sincopacao = math.Round(float64(fora)/float64(a.TotalHits)*1000) / 1000
	}
	switch {
	case a.TotalHits == 0:
		a.Veredito = "silêncio: nenhum pad aceso"
	case a.Densidade < 0.25:
		a.Veredito = "espaçoso — muito ar entre os hits, groove respira"
	case a.Densidade < 0.5:
		a.Veredito = "equilibrado — bolsão clássico, espaço p/ o sample"
	default:
		a.Veredito = "denso — parede rítmica, cuidado p/ não embolar"
	}
	if p.Swing >= 0.5 {
		a.Veredito += "; swing pesado, clima de MPC clássica"
	} else if p.Swing >= 0.2 {
		a.Veredito += "; swing leve, balanço discreto"
	}
	return a
}

// ---- presets por gênero ----

func track(nome, tipo, grade string, vel int) Track {
	// grade: 16 chars, 'X' forte, 'x' médio, '.' vazio, 'g' ghost
	t := Track{Nome: nome, Tipo: tipo, Passos: make([]int, Passos)}
	for i, c := range grade {
		switch c {
		case 'X':
			t.Passos[i] = vel
		case 'x':
			t.Passos[i] = vel * 3 / 4
		case 'g':
			t.Passos[i] = vel / 3
		}
	}
	return t
}

func bass(nome, grade string, notas []int) Track {
	t := track(nome, "bass", grade, 105)
	t.Notas = notas
	return t
}

// Generos devolve os presets em ordem fixa.
func Generos() []Pattern {
	la := []int{33, 33, 33, 33, 33, 33, 33, 36, 33, 33, 33, 33, 38, 36, 33, 31} // Lá1...
	return []Pattern{
		{Nome: "Poeira do Vinil", Genero: "boom-bap", BPM: 90, Swing: 0.55, Tracks: []Track{
			track("Kick", "kick", "X.....x...X.....", 120),
			track("Snare", "snare", "....X.......X...", 115),
			track("Hat", "hat", "x.x.x.x.x.x.x.xg", 80),
			bass("Baixo", "X......x..X.....", la),
		}},
		{Nome: "Neon na Madrugada", Genero: "trap", BPM: 140, Swing: 0.08, Tracks: []Track{
			track("Kick", "kick", "X......x..x.....", 125),
			track("Clap", "clap", "....X.......X...", 110),
			track("Hat", "hat", "xxxxxxxxxxxxxxxx", 75),
			track("Open Hat", "ohat", "..............x.", 70),
			bass("808", "X......x..x.....", la),
		}},
		{Nome: "Pista das Quatro", Genero: "house", BPM: 124, Swing: 0.12, Tracks: []Track{
			track("Kick", "kick", "X...X...X...X...", 122),
			track("Clap", "clap", "....X.......X...", 105),
			track("Hat", "hat", "..x...x...x...x.", 85),
			track("Open Hat", "ohat", "......x.......x.", 65),
			bass("Baixo", "..x...x...x...x.", la),
		}},
		{Nome: "Galpão", Genero: "techno", BPM: 132, Swing: 0.0, Tracks: []Track{
			track("Kick", "kick", "X...X...X...X...", 127),
			track("Hat", "hat", "..X...X...X...X.", 90),
			track("Snare", "snare", "....g...g...g..g", 70),
			bass("Baixo", "x.x.x.x.x.x.x.x.", la),
		}},
		{Nome: "Baile de Esquina", Genero: "funk", BPM: 130, Swing: 0.18, Tracks: []Track{
			track("Kick", "kick", "X..x..x...x..x..", 124),
			track("Snare", "snare", "..x...x...x...x.", 100),
			track("Hat", "hat", "x.x.x.x.x.x.x.x.", 78),
			bass("Baixo", "X..x..x...x..x..", la),
		}},
	}
}

func Preset(genero string) (Pattern, bool) {
	for _, p := range Generos() {
		if strings.EqualFold(p.Genero, genero) {
			return p, true
		}
	}
	return Pattern{}, false
}

func NomesGeneros() []string {
	var n []string
	for _, p := range Generos() {
		n = append(n, p.Genero)
	}
	sort.Strings(n)
	return n
}

// ---- síntese WAV (determinística, só stdlib) ----

type rng struct{ s uint32 }

func (r *rng) next() float64 { // LCG, ruído branco em [-1,1)
	r.s = r.s*1664525 + 1013904223
	return float64(int32(r.s)) / 2147483648.0
}

// RenderWAV sintetiza reps loops em WAV mono 16-bit 44.1kHz (+cauda 0.25s).
func RenderWAV(p Pattern, reps int) ([]byte, error) {
	if err := p.Validar(); err != nil {
		return nil, err
	}
	if reps < 1 || reps > 64 {
		return nil, fmt.Errorf("repetições %d fora de 1..64", reps)
	}
	total := int((p.DuracaoLoop()*float64(reps) + 0.25) * SampleRate)
	buf := make([]float64, total)
	for rep := 0; rep < reps; rep++ {
		base := float64(rep) * p.DuracaoLoop()
		for ti, t := range p.Tracks {
			for passo, vel := range t.Passos {
				if vel == 0 {
					continue
				}
				inicio := int((base + p.InicioPasso(passo)) * SampleRate)
				nota := 33
				if len(t.Notas) == Passos && t.Notas[passo] > 0 {
					nota = t.Notas[passo]
				}
				sintetizar(buf, inicio, t.Tipo, float64(vel)/127.0, nota, uint32(ti*1000+passo*17+rep+1))
			}
		}
	}
	// normalização suave (tanh) e quantização
	var out bytes.Buffer
	dados := total * 2
	out.WriteString("RIFF")
	binary.Write(&out, binary.LittleEndian, uint32(36+dados))
	out.WriteString("WAVEfmt ")
	binary.Write(&out, binary.LittleEndian, uint32(16))
	binary.Write(&out, binary.LittleEndian, uint16(1)) // PCM
	binary.Write(&out, binary.LittleEndian, uint16(1)) // mono
	binary.Write(&out, binary.LittleEndian, uint32(SampleRate))
	binary.Write(&out, binary.LittleEndian, uint32(SampleRate*2))
	binary.Write(&out, binary.LittleEndian, uint16(2))
	binary.Write(&out, binary.LittleEndian, uint16(16))
	out.WriteString("data")
	binary.Write(&out, binary.LittleEndian, uint32(dados))
	for _, s := range buf {
		v := int16(math.Tanh(s*1.4) * 32000)
		binary.Write(&out, binary.LittleEndian, v)
	}
	return out.Bytes(), nil
}

func sintetizar(buf []float64, inicio int, tipo string, amp float64, nota int, seed uint32) {
	r := &rng{s: seed*2654435761 + 1}
	add := func(i int, v float64) {
		if inicio+i >= 0 && inicio+i < len(buf) {
			buf[inicio+i] += v
		}
	}
	switch tipo {
	case "kick": // seno com pitch caindo 150→45Hz
		fase := 0.0
		for i := 0; i < SampleRate/3; i++ {
			t := float64(i) / SampleRate
			f := 45 + 105*math.Exp(-t*30)
			fase += 2 * math.Pi * f / SampleRate
			add(i, amp*math.Sin(fase)*math.Exp(-t*9))
		}
	case "snare", "clap":
		dur, decay := 0.18, 22.0
		if tipo == "clap" {
			dur, decay = 0.25, 14.0
		}
		ant := 0.0
		for i := 0; i < int(dur*SampleRate); i++ {
			t := float64(i) / SampleRate
			n := r.next()
			hp := n - 0.7*ant // passa-alta simples
			ant = n
			corpo := 0.5 * math.Sin(2*math.Pi*190*t) * math.Exp(-t*45)
			add(i, amp*(0.8*hp*math.Exp(-t*decay)+corpo))
		}
	case "hat", "ohat":
		dur, decay := 0.05, 90.0
		if tipo == "ohat" {
			dur, decay = 0.35, 12.0
		}
		ant := 0.0
		for i := 0; i < int(dur*SampleRate); i++ {
			t := float64(i) / SampleRate
			n := r.next()
			hp := n - 0.92*ant
			ant = n
			add(i, amp*0.55*hp*math.Exp(-t*decay))
		}
	case "bass":
		f := 440 * math.Pow(2, float64(nota-69)/12)
		for i := 0; i < SampleRate/2; i++ {
			t := float64(i) / SampleRate
			s := math.Sin(2*math.Pi*f*t) + 0.35*math.Sin(4*math.Pi*f*t)
			add(i, amp*0.7*s*math.Exp(-t*6))
		}
	}
}
