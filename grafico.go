package main

import (
	"fmt"
	"strings"
)

// graficoSVG desenha a grade 16 passos × tracks do preset boom-bap.
// Determinístico byte a byte (make check faz diff).
func graficoSVG() string {
	p, _ := Preset("boom-bap")
	cores := map[string]string{"kick": "#e4572e", "snare": "#f2a03d", "clap": "#f2a03d", "hat": "#2ea8a0", "ohat": "#7fd1c8", "bass": "#7a4fa3"}
	const x0, y0, cel, gap = 120, 70, 34, 4
	larg := x0 + Passos*(cel+gap) + 20
	alt := y0 + len(p.Tracks)*(cel+gap) + 56
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", larg, alt, larg, alt)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#1d1a24"/>`+"\n", larg, alt)
	fmt.Fprintf(&b, `<text x="20" y="34" font-family="monospace" font-size="19" fill="#f4ead8">ARA 870 · %s (%s, %.0f BPM, swing %.2f)</text>`+"\n", p.Nome, p.Genero, p.BPM, p.Swing)
	for i := 0; i < Passos; i++ {
		x := x0 + i*(cel+gap)
		cor := "#8d8496"
		if i%4 == 0 {
			cor = "#f4ead8"
		}
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="12" fill="%s" text-anchor="middle">%d</text>`+"\n", x+cel/2, y0-8, cor, i+1)
	}
	for ti, t := range p.Tracks {
		y := y0 + ti*(cel+gap)
		fmt.Fprintf(&b, `<text x="14" y="%d" font-family="monospace" font-size="14" fill="#f4ead8">%s</text>`+"\n", y+cel/2+5, t.Nome)
		for i, v := range t.Passos {
			x := x0 + i*(cel+gap)
			if v == 0 {
				fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="6" fill="#2c2736"/>`+"\n", x, y, cel, cel)
			} else {
				op := 0.35 + 0.65*float64(v)/127
				fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="6" fill="%s" fill-opacity="%.2f"/>`+"\n", x, y, cel, cel, cores[t.Tipo], op)
			}
		}
	}
	fmt.Fprintf(&b, `<text x="20" y="%d" font-family="monospace" font-size="12" fill="#8d8496">opacidade = velocidade · passo ímpar atrasa %.1f ms de swing</text>`+"\n", alt-16, p.Swing*p.DuracaoPasso()*1000)
	b.WriteString("</svg>\n")
	return b.String()
}
