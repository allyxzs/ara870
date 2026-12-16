package main

import (
	"fmt"
	"strings"
)

// rodarDemo: saída determinística do preset boom-bap (data fixa de referência).
func rodarDemo() string {
	p, _ := Preset("boom-bap")
	a := Analisar(p)
	wav, _ := RenderWAV(p, 4)
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 870 — Beatmaking · demo (referência fixa: 2026-12-16)\n")
	fmt.Fprintf(&b, "Pattern: %q (%s) · %.0f BPM · swing %.2f · loop de %.3fs\n\n", p.Nome, p.Genero, p.BPM, p.Swing, a.DuracaoLoopS)
	b.WriteString("        1   2   3   4   (tempos)\n")
	b.WriteString("        1234567890123456\n")
	for _, t := range p.Tracks {
		fmt.Fprintf(&b, "%-7s ", t.Nome)
		for _, v := range t.Passos {
			switch {
			case v >= 100:
				b.WriteByte('X')
			case v >= 50:
				b.WriteByte('x')
			case v > 0:
				b.WriteByte('g')
			default:
				b.WriteByte('.')
			}
		}
		fmt.Fprintf(&b, "  %d hits\n", a.HitsPorTrack[t.Nome])
	}
	fmt.Fprintf(&b, "\nTotal: %d hits · densidade %.3f · sincopa %.3f\n", a.TotalHits, a.Densidade, a.Sincopacao)
	fmt.Fprintf(&b, "Veredito: %s\n", a.Veredito)
	fmt.Fprintf(&b, "Render: 4 loops em WAV mono 44.1kHz = %d bytes (síntese por código, sem samples)\n", len(wav))
	fmt.Fprintf(&b, "Swing: passo ímpar atrasa %.1f ms — é esse atraso que faz o pescoço balançar.\n", p.Swing*p.DuracaoPasso()*1000)
	return b.String()
}
