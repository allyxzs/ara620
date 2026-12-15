#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 620:
o painel de caldeira com manômetros de latão e dados reais da demo.
O GIF anima a agulha da pressão e a lâmpada de alerta."""
import math
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
W, H = 820, 460
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
SERIF_I = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Italic.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
MONO_B = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"


def fonte(caminho, tamanho):
    return ImageFont.truetype(caminho, tamanho)


# (rótulo, valor texto, fração da agulha 0-1, cor do estado)
MEDIDORES = [
    ("CALDEIRA · TEMP", "82.40 °C", 0.72, (127, 176, 105)),
    ("CALDEIRA · PRESSÃO", "268 kPa", 0.96, (214, 69, 69)),
    ("ESTUFA · UMIDADE", "84 %", 0.83, (224, 164, 88)),
    ("RACK · CO2", "910 ppm", 0.78, (127, 176, 105)),
]


def manometro(d, cx, cy, r, rotulo, valor, frac, cor):
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(242, 234, 210),
              outline=(154, 120, 56), width=7)
    # arco da faixa segura (verde) e ticks
    for i in range(25):
        a = math.radians(-210 + i * 10)  # -210°..30° em coords PIL
        x1, y1 = cx + (r - 14) * math.cos(a), cy + (r - 14) * math.sin(a)
        x2, y2 = cx + (r - 22) * math.cos(a), cy + (r - 22) * math.sin(a)
        d.line([x1, y1, x2, y2], fill=(90, 74, 42), width=2)
    d.arc([cx - r + 9, cy - r + 9, cx + r - 9, cy + r - 9],
          start=195, end=345, fill=(127, 176, 105), width=6)
    ang = math.radians(-210 + frac * 240)
    d.line([cx, cy, cx + (r - 24) * math.cos(ang), cy + (r - 24) * math.sin(ang)],
           fill=(163, 59, 46), width=5)
    d.ellipse([cx - 8, cy - 8, cx + 8, cy + 8], fill=(51, 58, 64),
              outline=(154, 120, 56), width=3)
    d.text((cx, cy + r + 14), rotulo, font=fonte(MONO_B, 14),
           fill=(201, 164, 92), anchor="ma")
    d.text((cx, cy + r + 36), valor, font=fonte(MONO_B, 19),
           fill=cor, anchor="ma")


def cena(fase=0.0):
    img = Image.new("RGB", (W, H), (23, 20, 15))
    d = ImageDraw.Draw(img)
    # chapa de ferro rebitada
    d.rounded_rectangle([18, 18, W - 18, H - 18], radius=18,
                        fill=(38, 44, 50), outline=(16, 19, 26), width=3)
    for x, y in [(40, 40), (W - 40, 40), (40, H - 40), (W - 40, H - 40)]:
        d.ellipse([x - 7, y - 7, x + 7, y + 7], fill=(138, 122, 92),
                  outline=(61, 54, 43), width=2)
    # plaqueta de latão
    d.rounded_rectangle([52, 44, 560, 116], radius=8, fill=(185, 148, 76),
                        outline=(109, 83, 34), width=3)
    d.text((76, 56), "ARA 620 · PONTE IoT", font=fonte(SERIF, 31), fill=(42, 31, 13))
    d.text((78, 92), "sensores e dispositivos sob o seu teto",
           font=fonte(SERIF_I, 16), fill=(74, 56, 20))
    # volante de válvula girando
    vx, vy, vr = 688, 84, 46
    giro = fase * math.pi * 2
    d.ellipse([vx - vr, vy - vr, vx + vr, vy + vr], outline=(163, 59, 46), width=9)
    for k in range(3):
        a = giro + k * 2 * math.pi / 3
        d.line([vx, vy, vx + vr * math.cos(a), vy + vr * math.sin(a)],
               fill=(163, 59, 46), width=8)
    d.ellipse([vx - 12, vy - 12, vx + 12, vy + 12], fill=(201, 164, 92),
              outline=(109, 83, 34), width=3)
    # manômetros (pressão oscila no GIF)
    xs = [128, 322, 516, 696]
    for i, (rotulo, valor, frac, cor) in enumerate(MEDIDORES):
        f = frac
        if i == 1:
            f = frac - 0.10 * (0.5 - 0.5 * math.cos(fase * math.pi * 2))
        manometro(d, xs[i], 240, 78, rotulo, valor, f, cor)
    # lâmpada de alerta piscando + linha de resumo
    acesa = (fase * 12) % 2 < 1
    cor_lamp = (255, 90, 70) if acesa else (110, 45, 38)
    d.ellipse([56, 392, 84, 420], fill=cor_lamp, outline=(20, 16, 12), width=3)
    d.text((96, 398), "pressão da caldeira crítica · umidade em alerta · pH do aquário parado",
           font=fonte(MONO, 15), fill=(230, 225, 211))
    d.text((56, 428), "demo offline · 39 leituras · 37 aceitas · tokens mascarados · 127.0.0.1:6200",
           font=fonte(MONO, 13), fill=(147, 165, 177))
    return img


def main():
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)
    cena(0.0).save(assets / "print.png")
    quadros = [cena(i / 12) for i in range(12)]
    quadros[0].save(assets / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("print.png e demo.gif gerados em", assets)


if __name__ == "__main__":
    main()
