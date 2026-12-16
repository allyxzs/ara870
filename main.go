package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 870 — Beatmaking
A MPC acende na mesa e o loop não sai da sala: step sequencer de
16 passos com swing, patterns por gênero e WAV sintetizado por
código, 100% local (Go, só biblioteca padrão).

Uso:
  ara870 demo                            pattern boom-bap analisado
  ara870 serve [porta]                   MPC web em http://127.0.0.1:8700
  ara870 grafico [arquivo]               grade do loop em SVG
                                         (padrão: assets/grafico.svg)
  ara870 analisar <pattern.json>         parecer JSON do pattern
  ara870 render <pattern.json|genero> <saida.wav> [reps]
                                         sintetiza o loop em WAV
  ara870 generos                         lista os presets por gênero
  ara870 --version                       mostra a versão
  ara870 --help                          esta ajuda

Gêneros: boom-bap, trap, house, techno, funk.
Nada é enviado para a rede: o servidor escuta só em 127.0.0.1.
`

func falhar(codigo int, formato string, args ...any) {
	fmt.Fprintf(os.Stderr, "erro: "+formato+"\n", args...)
	os.Exit(codigo)
}

func lerPattern(caminho string) Pattern {
	if p, ok := Preset(caminho); ok {
		return p
	}
	dados, err := os.ReadFile(caminho)
	if err != nil {
		falhar(1, "%v", err)
	}
	var p Pattern
	if err := json.Unmarshal(dados, &p); err != nil {
		falhar(2, "JSON inválido em %s: %v", caminho, err)
	}
	if err := p.Validar(); err != nil {
		falhar(2, "pattern inválido: %v", err)
	}
	return p
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 870 Beatmaking %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "generos":
		for _, p := range Generos() {
			fmt.Printf("%-9s %-22s %5.0f BPM  swing %.2f  %d tracks\n", p.Genero, p.Nome, p.BPM, p.Swing, len(p.Tracks))
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(1, "%v", err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 8700
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				falhar(2, "porta inválida: %s", args[1])
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(1, "%v", err)
		}
	case "analisar", "analise":
		if len(args) != 2 {
			falhar(2, "uso: ara870 analisar <pattern.json|genero>")
		}
		p := lerPattern(args[1])
		b, _ := json.MarshalIndent(Analisar(p), "", "  ")
		fmt.Println(string(b))
	case "render", "renderizar":
		if len(args) < 3 || len(args) > 4 {
			falhar(2, "uso: ara870 render <pattern.json|genero> <saida.wav> [reps]")
		}
		reps := 4
		if len(args) == 4 {
			n, err := strconv.Atoi(args[3])
			if err != nil {
				falhar(2, "reps inválidas: %s", args[3])
			}
			reps = n
		}
		p := lerPattern(args[1])
		wav, err := RenderWAV(p, reps)
		if err != nil {
			falhar(2, "%v", err)
		}
		if err := os.WriteFile(args[2], wav, 0o644); err != nil {
			falhar(1, "%v", err)
		}
		fmt.Printf("%s: %d loops de %q a %.0f BPM (swing %.2f) = %.2fs, %d bytes\n",
			args[2], reps, p.Nome, p.BPM, p.Swing, p.DuracaoLoop()*float64(reps)+0.25, len(wav))
	default:
		falhar(2, "comando desconhecido %q (veja --help)", strings.Join(args, " "))
	}
}
