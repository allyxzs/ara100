#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 100 com PIL,
refletindo a UI real: azul profundo, vidro fosco, neon azul-céu,
pílula de navegação, placar-herói e tabela-verdade clicável."""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
FONTE = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
FONTE_B = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"

def f(tam, negrito=False):
    return ImageFont.truetype(FONTE_B if negrito else FONTE, tam)

def fundo(w, h):
    img = Image.new("RGB", (w, h))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(h):
        t = y / h
        d.line([(0, y), (w, y)], fill=(int(5 + 5 * t), int(15 + 21 * t), int(40 + 40 * t)))
    # brilhos neon
    for (cx, cy, r, cor) in [(w - 120, -40, 340, (56, 189, 248, 70)), (60, h + 30, 320, (37, 99, 235, 80))]:
        for rr in range(r, 0, -14):
            d.ellipse([cx - rr, cy - rr, cx + rr, cy + rr], fill=cor[:3] + (10,))
    return img

def cartao(d, xy, raio=26):
    d.rounded_rectangle(xy, raio, fill=(255, 255, 255, 18), outline=(125, 211, 252, 90), width=2)

# Linhas de p → q: (p, q, resultado)
LINHAS = [("V", "V", "V"), ("V", "F", "F"), ("F", "V", "V"), ("F", "F", "V")]

def cena(placar, reveladas, w=1200, h=675):
    img = fundo(w, h)
    d = ImageDraw.Draw(img, "RGBA")
    # pílula de navegação
    d.rounded_rectangle([370, 26, 830, 74], 24, fill=(255, 255, 255, 22), outline=(125, 211, 252, 110), width=2)
    d.rounded_rectangle([380, 33, 552, 67], 17, fill=(37, 99, 235, 255))
    d.text((466, 50), "Montar tabela", font=f(17, True), fill="white", anchor="mm")
    d.text((625, 50), "Trilha", font=f(17, True), fill=(188, 216, 247), anchor="mm")
    d.text((745, 50), "Expressão livre", font=f(17, True), fill=(188, 216, 247), anchor="mm")
    d.text((w // 2, 108), "ARA 100 · FUNDAMENTOS & APRENDIZADO", font=f(15, True), fill=(125, 211, 252), anchor="mm")
    d.text((w // 2, 152), "Lógica Básica", font=f(52, True), fill=(234, 244, 255), anchor="mm")
    # cartão placar-herói
    cartao(d, [70, 205, 400, 610])
    d.text((235, 242), "PLACAR DE EXERCÍCIOS", font=f(16, True), fill=(125, 211, 252), anchor="mm")
    d.text((235, 340), str(placar), font=f(120, True), fill=(125, 211, 252), anchor="mm")
    d.text((235, 425), "células certas até agora", font=f(17), fill=(157, 185, 221), anchor="mm")
    for i, (rot, val) in enumerate([("Exercícios na trilha", "6"), ("Linhas de tabela", "28"),
                                    ("Tautologias", "2"), ("Onde roda", "127.0.0.1:1000")]):
        y = 470 + i * 36
        d.line([(100, y - 14), (370, y - 14)], fill=(255, 255, 255, 40))
        d.text((100, y), rot, font=f(16), fill=(201, 226, 251))
        d.text((370, y), val, font=f(16, True), fill="white", anchor="ra")
    # cartão tabela
    cartao(d, [430, 205, 1130, 610])
    d.text((780, 240), "EXERCÍCIO 3 · PROMESSA", font=f(16, True), fill=(125, 211, 252), anchor="mm")
    d.text((780, 282), "p → q", font=f(40, True), fill="white", anchor="mm")
    d.text((780, 320), "A promessa só quebra quando p é V e q é F. Clique nas células!", font=f(16),
           fill=(157, 185, 221), anchor="mm")
    xs = [600, 720, 860]
    for x, cab in zip(xs, ["p", "q", "resultado"]):
        d.text((x, 356), cab, font=f(17, True), fill=(125, 211, 252), anchor="mm")
    for i, (p, q, r) in enumerate(LINHAS):
        y = 392 + i * 52
        for x, val in [(xs[0], p), (xs[1], q)]:
            d.rounded_rectangle([x - 42, y - 20, x + 42, y + 20], 12, fill=(255, 255, 255, 24))
            d.text((x, y), val, font=f(20, True), fill="white", anchor="mm")
        if i < reveladas:
            if r == "V":
                d.rounded_rectangle([xs[2] - 42, y - 20, xs[2] + 42, y + 20], 12, fill=(2, 132, 199, 255),
                                    outline=(74, 222, 128, 255), width=3)
                d.text((xs[2], y), "V", font=f(20, True), fill="white", anchor="mm")
            else:
                d.rounded_rectangle([xs[2] - 42, y - 20, xs[2] + 42, y + 20], 12, fill=(15, 23, 42, 230),
                                    outline=(74, 222, 128, 255), width=3)
                d.text((xs[2], y), "F", font=f(20, True), fill=(148, 163, 184), anchor="mm")
        else:
            d.rounded_rectangle([xs[2] - 42, y - 20, xs[2] + 42, y + 20], 12, fill=(56, 189, 248, 36),
                                outline=(125, 211, 252, 170), width=2)
            d.text((xs[2], y), "?", font=f(20, True), fill=(186, 230, 253), anchor="mm")
    # botão conferir
    d.rounded_rectangle([660, 548, 900, 592], 22, fill=(37, 99, 235, 255))
    d.text((780, 570), "Conferir respostas", font=f(17, True), fill="white", anchor="mm")
    return img

def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    cena(4, 4).save(os.path.join(ROOT, "assets", "print.png"))
    quadros = [cena(0, 0), cena(1, 1), cena(2, 2), cena(3, 3), cena(4, 4), cena(4, 4)]
    quadros[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=[700, 550, 550, 550, 1400, 400], loop=0)
    print("print.png e demo.gif gerados")

if __name__ == "__main__":
    main()
