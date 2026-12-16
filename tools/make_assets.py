#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): a MPC bege com
LCD verde e pads coloridos do pattern boom-bap (mesmas grades do
preset). No GIF o playhead varre os 16 passos acendendo a coluna."""
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FD = "/usr/share/fonts/truetype/dejavu/"
SANS_B = lambda t: ImageFont.truetype(FD + "DejaVuSans-Bold.ttf", t)  # noqa: E731
MONO_B = lambda t: ImageFont.truetype(FD + "DejaVuSansMono-Bold.ttf", t)  # noqa: E731
MONO = lambda t: ImageFont.truetype(FD + "DejaVuSansMono.ttf", t)  # noqa: E731

TRACKS = [
    ("Kick", (228, 87, 46), "X.....x...X....."),
    ("Snare", (242, 160, 61), "....X.......X..."),
    ("Hat", (46, 168, 160), "x.x.x.x.x.x.x.xg"),
    ("Baixo", (122, 79, 163), "X......x..X....."),
]


def cena(passo=-1):
    img = Image.new("RGB", (L, A), (36, 31, 26))
    d = ImageDraw.Draw(img, "RGBA")
    for x in range(0, L, 120):
        d.line([(x, 0), (x, A)], fill=(28, 24, 20), width=3)
    d.rounded_rectangle([36, 28, L - 36, A - 28], 20, fill=(216, 207, 192), outline=(43, 37, 25), width=3)
    d.text((58, 48), "ARA870", font=SANS_B(30), fill=(43, 37, 25))
    d.text((58, 84), "BEATMAKING · MPC LOCAL", font=MONO_B(13), fill=(90, 80, 62))
    d.rounded_rectangle([330, 46, 620, 104], 7, fill=(157, 179, 124), outline=(80, 95, 60), width=3)
    d.text((346, 54), "Poeira do Vinil · boom-bap", font=MONO_B(16), fill=(36, 48, 15))
    d.text((346, 78), "90 BPM · swing 0.55 · loop 2.67s", font=MONO(14), fill=(36, 48, 15))
    for cx, rot in [(672, "BPM"), (738, "SWING")]:
        d.ellipse([cx - 24, 48, cx + 24, 96], fill=(43, 37, 25))
        d.line([(cx, 72), (cx + 13, 56)], fill=(244, 234, 216), width=4)
        d.text((cx, 108), rot, font=MONO_B(11), fill=(90, 80, 62), anchor="ma")
    x0, y0, cel, gap = 128, 150, 36, 5
    for i in range(16):
        x = x0 + i * (cel + gap)
        cor = (43, 37, 25) if i % 4 == 0 else (140, 128, 106)
        d.text((x + cel // 2, y0 - 8), str(i + 1), font=MONO_B(12), fill=cor, anchor="mb")
    for ti, (nome, cor, grade) in enumerate(TRACKS):
        y = y0 + ti * (cel + gap + 8)
        d.text((x0 - 10, y + cel // 2), nome, font=SANS_B(14), fill=(43, 37, 25), anchor="rm")
        for i, c in enumerate(grade):
            x = x0 + i * (cel + gap)
            if c == ".":
                fill = (125, 114, 96) if i % 4 == 0 else (143, 132, 113)
            else:
                f = {"X": 1.0, "x": 0.75, "g": 0.45}[c]
                fill = tuple(int(143 + (v - 143) * f) for v in cor)
            d.rounded_rectangle([x, y + 4, x + cel, y + cel + 4], 8, fill=(90, 80, 62))
            d.rounded_rectangle([x, y, x + cel, y + cel], 8, fill=fill)
            if i == passo:
                d.rounded_rectangle([x - 2, y - 2, x + cel + 2, y + cel + 2], 10, outline=(255, 255, 255), width=3)
                if c != ".":
                    d.ellipse([x + 8, y + 8, x + cel - 8, y + cel - 8], outline=(255, 255, 255, 200), width=3)
    d.rounded_rectangle([58, A - 72, 190, A - 44], 8, fill=(200, 69, 27))
    d.text((124, A - 58), "▶ TOCAR", font=SANS_B(15), fill=(255, 255, 255), anchor="mm")
    d.text((L - 58, A - 58), "127.0.0.1:8700 · nada sai da sala", font=MONO(13), fill=(90, 80, 62), anchor="rm")
    return img


def main():
    (RAIZ / "assets").mkdir(exist_ok=True)
    cena(4).save(RAIZ / "assets/print.png")
    quadros = [cena(p) for p in range(16)]
    quadros[0].save(RAIZ / "assets/demo.gif", save_all=True, append_images=quadros[1:],
                    duration=110, loop=0)
    print("assets/print.png e assets/demo.gif gerados")


if __name__ == "__main__":
    main()
