# ARA 870 — Beatmaking

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="logo ARA 870">

> **A MPC acende na mesa e o loop não sai da sala.** Step sequencer de
> 16 passos com swing, patterns por gênero e WAV sintetizado por código —
> sem samples, sem nuvem, sem conta. Go, só biblioteca padrão.

## O que faz

- **Step sequencer de 16 passos** (um compasso 4/4 em semicolcheias),
  tracks de kick, snare, clap, hat fechado/aberto e baixo com notas MIDI,
  velocidade por passo (0–127, ghost notes incluídas).
- **Swing de verdade**: passos ímpares atrasam uma fração do passo —
  a 90 BPM com swing 0,55 são 91,7 ms, o atraso que faz o pescoço balançar.
- **5 presets por gênero**: boom-bap (90 BPM, swing pesado), trap
  (140 BPM, hats em semicolcheia + 808), house (124, four-on-the-floor),
  techno (132, reto) e funk (130, sincopa de baile).
- **Análise de groove**: hits por track, densidade, sincopa (hits fora
  dos tempos) e veredito em português.
- **WAV do loop gerado por código**: kick é seno com pitch caindo,
  snare/clap/hats são ruído filtrado, baixo é seno + harmônico.
  Mono 44,1 kHz 16-bit, determinístico byte a byte.
- **MPC web local**: carcaça bege de sampler clássico, LCD verde, pads
  de borracha coloridos por track, knobs de BPM/swing, playhead que
  anda com swing e som sintetizado no navegador (WebAudio).

![print da MPC](assets/print.png)

![grade do loop](assets/grafico.svg)

## Demo (saída real)

```console
$ ./bin/ara870 demo
ARA 870 — Beatmaking · demo (referência fixa: 2026-12-16)
Pattern: "Poeira do Vinil" (boom-bap) · 90 BPM · swing 0.55 · loop de 2.667s

        1   2   3   4   (tempos)
        1234567890123456
Kick    X.....x...X.....  3 hits
Snare   ....X.......X...  2 hits
Hat     x.x.x.x.x.x.x.xg  9 hits
Baixo   X......x..X.....  3 hits

Total: 17 hits · densidade 0.266 · sincopa 0.529
Veredito: equilibrado — bolsão clássico, espaço p/ o sample; swing pesado, clima de MPC clássica
Render: 4 loops em WAV mono 44.1kHz = 962894 bytes (síntese por código, sem samples)
Swing: passo ímpar atrasa 91.7 ms — é esse atraso que faz o pescoço balançar.
```

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```console
./bin/ara870 demo                                  # pattern boom-bap analisado
./bin/ara870 serve                                 # MPC em http://127.0.0.1:8700
./bin/ara870 generos                               # lista os presets
./bin/ara870 analisar exemplo/pattern-demo.json    # parecer JSON do pattern
./bin/ara870 render trap loop.wav 8                # 8 loops de trap em WAV
./bin/ara870 render exemplo/pattern-demo.json meu.wav 4
./bin/ara870 grafico                               # regenera assets/grafico.svg
./bin/ara870 --version
```

Na MPC web: escolha o gênero, gire BPM/swing, clique nos pads para
ligar/desligar (segundo clique vira ghost note), aperte **TOCAR** e
baixe o **WAV do loop** renderizado pelo servidor local.

### Formato do pattern (JSON)

```json
{"nome":"Esquina da Saudade","genero":"boom-bap","bpm":92,"swing":0.5,
 "tracks":[{"nome":"Kick","tipo":"kick","passos":[120,0,0,0,0,0,90,0,0,0,115,0,0,0,0,0]}]}
```

Tipos: `kick`, `snare`, `clap`, `hat`, `ohat`, `bass` (este aceita
`notas` MIDI por passo). BPM 40–240, swing 0–0,75, 16 passos por track.

## API local

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara870","porta":8700}` |
| `GET /api/demo` | pattern boom-bap + análise + texto da demo |
| `GET /api/generos` | os 5 presets |
| `POST /api/analisar` | pattern JSON → análise de groove |
| `POST /api/render` | pattern JSON → WAV (4 loops) para download |

## Testes

```console
make check   # go vet + testes + grafico com diff + demo + analisar + render
```

8 testes cobrem presets, validação, matemática do swing, análise,
cabeçalho/duração/determinismo do WAV e o servidor (health, demo,
POST analisar/render, página).

## Privacidade

Tudo roda na sua máquina: o servidor escuta só em `127.0.0.1:8700`,
sem rede externa, sem CDN, sem telemetria. Seus beats são seus.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
