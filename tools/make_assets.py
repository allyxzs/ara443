#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) da Forja com PIL.

A cena é a interface em miniatura: parede de pedra, bigorna com peça
incandescente, fole, brasas e o lote da seed 443 esfriando na bancada.
No GIF, o martelo bate, faíscas voam e as peças esfriam quadro a quadro.
"""
import math
import os
import random

from PIL import Image, ImageDraw, ImageFont

W, H = 820, 460
RAIZ = os.path.join(os.path.dirname(__file__), "..")
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
SERIF_R = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
MONO_B = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"

TEMPERAS = [(255, 243, 196), (255, 224, 138), (255, 210, 63), (255, 179, 71),
            (255, 140, 46), (240, 106, 36), (232, 72, 31), (194, 58, 23),
            (140, 43, 18), (93, 70, 58)]

PECAS = [
    ("FORJA-443-CLIENTE-001", "Wagner Moraes · 70 · Belém"),
    ("FORJA-443-CLIENTE-002", "Fabio Duarte · 86 · São Paulo"),
    ("FORJA-443-PRODUTO-001", "rebites · R$ 165,30 · estoque 121"),
    ("FORJA-443-PEDIDO-001", "cliente 5 · produto 105 · 2026-09-05"),
    ("FORJA-443-PEDIDO-008", "cliente 2 · produto 101 · 2026-02-18"),
]


def fonte(caminho, tamanho):
    return ImageFont.truetype(caminho, tamanho)


def parede(d):
    d.rectangle([0, 0, W, H], fill=(28, 18, 12))
    for y in range(0, H, 46):
        d.line([(0, y), (W, y)], fill=(18, 11, 7), width=2)
        desloc = 60 if (y // 46) % 2 else 0
        for x in range(desloc, W, 120):
            d.line([(x, y), (x, y + 46)], fill=(18, 11, 7), width=2)
    # clarão discreto da fornalha atrás da bigorna
    for r in range(190, 0, -14):
        t = 1 - r / 190
        d.ellipse([146 - r, 150 - r, 146 + r, 150 + r],
                  fill=(int(28 + 52 * t), int(18 + 22 * t), int(12 + 6 * t)))


def bigorna(d, martelo_y, faiscas, rng):
    # peça incandescente sobre a bigorna
    d.rounded_rectangle([96, 128, 196, 146], radius=4, fill=(255, 210, 63),
                        outline=(122, 45, 12), width=2)
    d.polygon([(36, 168), (120, 156), (196, 156), (252, 168), (196, 180),
               (168, 180), (162, 206), (128, 206), (122, 180), (70, 180)],
              fill=(74, 64, 56), outline=(10, 6, 3))
    d.rectangle([108, 206, 184, 222], fill=(58, 50, 43), outline=(10, 6, 3), width=2)
    d.rounded_rectangle([88, 222, 206, 244], radius=3, fill=(44, 37, 31),
                        outline=(10, 6, 3), width=2)
    # martelo descendo sobre a peça
    hx, hy = 196, martelo_y
    d.line([(hx + 52, hy - 30), (hx + 6, hy + 6)], fill=(122, 74, 38), width=11)
    d.rounded_rectangle([hx - 26, hy - 4, hx + 30, hy + 22], radius=4,
                        fill=(93, 86, 75), outline=(10, 6, 3), width=2)
    if faiscas:
        for _ in range(26):
            ang = rng.uniform(-2.6, -0.4)
            dist = rng.uniform(14, 74)
            x = 146 + math.cos(ang) * dist
            y = 132 + math.sin(ang) * dist * 0.7
            d.ellipse([x - 2, y - 2, x + 2, y + 2], fill=(255, 179, 71))


def fole(d):
    d.polygon([(566, 108), (690, 84), (742, 128), (690, 172), (566, 150)],
              fill=(122, 74, 38), outline=(42, 20, 5), width=3)
    for a, b in [((588, 106), (690, 94)), ((582, 128), (714, 128)), ((588, 150), (690, 162))]:
        d.line([a, b], fill=(74, 42, 18), width=3)
    d.rounded_rectangle([540, 120, 574, 136], radius=6, fill=(58, 42, 28),
                        outline=(10, 6, 3), width=2)
    d.polygon([(742, 128), (776, 134), (776, 144), (742, 140)],
              fill=(74, 64, 56), outline=(10, 6, 3))
    for x, y, r in [(764, 162, 4), (750, 178, 3), (778, 184, 2.6)]:
        d.ellipse([x - r, y - r, x + r, y + r], fill=(255, 140, 46))
    d.text((654, 192), "sopra a seed, sai o lote", font=fonte(MONO, 12),
           fill=(217, 185, 138), anchor="ma")


def brasas(d, quadro, rng):
    for i in range(30):
        x = (i * 97 + quadro * (6 + i % 5)) % W
        y = H - ((i * 61 + quadro * 26) % (H + 40))
        r = 1.4 + (i % 4) * 0.7
        d.ellipse([x - r, y - r, x + r, y + r], fill=(255, 179, 71))


def cena(quadro=0, total=1):
    img = Image.new("RGB", (W, H))
    d = ImageDraw.Draw(img)
    rng = random.Random(443 + quadro)
    parede(d)
    d.text((36, 26), "ARA 443 · Forja", font=fonte(SERIF, 40), fill=(247, 232, 205))
    d.text((38, 76), "Mesma seed, mesmo lote — peça por peça.",
           font=fonte(SERIF_R, 18), fill=(217, 185, 138))
    d.rounded_rectangle([612, 24, 784, 66], radius=3, outline=(140, 106, 63), width=2)
    d.text((698, 32), "100% LOCAL", font=fonte(MONO_B, 14), fill=(232, 207, 159), anchor="ma")
    d.text((698, 50), "127.0.0.1:4430", font=fonte(MONO, 12), fill=(201, 168, 124), anchor="ma")

    # martelo: sobe devagar, desce rápido (bate nos quadros 5 e 11 de 12)
    fase = quadro % 6
    martelo_y = 88 + (18 if fase == 5 else fase * 2)
    bigorna(d, martelo_y, faiscas=(fase == 5), rng=rng)
    fole(d)

    # bancada com as peças esfriando conforme o GIF avança
    d.rectangle([30, 272, 790, 282], fill=(58, 42, 28), outline=(10, 6, 3))
    d.text((36, 252), "o lote da seed 443 esfriando na bancada",
           font=fonte(MONO, 13), fill=(255, 207, 138))
    esfria = quadro / max(1, total - 1) if total > 1 else 0.35
    for i, (serie, detalhe) in enumerate(PECAS):
        x = 36 + i * 152
        t = min(len(TEMPERAS) - 1, int(i * 1.7 + esfria * 4))
        cor = TEMPERAS[t]
        d.rounded_rectangle([x, 296, x + 140, 372], radius=7, fill=cor,
                            outline=(10, 6, 3), width=2)
        for mx, my, mr in [(x + 22, 330, 7), (x + 108, 352, 6), (x + 66, 364, 5)]:
            d.ellipse([mx - mr, my - mr // 2, mx + mr, my + mr // 2],
                      fill=tuple(max(0, c - 46) for c in cor))
        d.text((x + 9, 306), serie.replace("FORJA-443-", ""), font=fonte(MONO_B, 11),
               fill=(42, 20, 5))
        d.line([(x + 9, 326), (x + 131, 326)], fill=(90, 42, 18), width=1)
        palavras = detalhe.split(" · ")
        for j, p in enumerate(palavras[:3]):
            d.text((x + 9, 334 + j * 13), p, font=fonte(MONO, 10.5), fill=(58, 30, 10))
    brasas(d, quadro, rng)
    d.text((36, 408), "19 peças · 3 moldes · sem trincas · sha256 2402a3d04e43de44…",
           font=fonte(MONO, 14), fill=(201, 168, 124))
    d.text((36, 432), "./bin/ara443 demo   ·   ./bin/ara443 serve",
           font=fonte(MONO_B, 14), fill=(255, 207, 138))
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(quadro=5, total=12).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(q, 12) for q in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=180, loop=0, optimize=True)
    print("print.png e demo.gif gerados (820x460)")


if __name__ == "__main__":
    main()
