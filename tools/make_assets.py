#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (torre de controle com radar)."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(ROOT, "assets")

FUNDO = (10, 26, 38)
PAINEL = (14, 42, 61)
BORDA = (29, 74, 99)
TEXTO = (217, 244, 255)
SUAVE = (143, 195, 217)
AMARELO = (245, 179, 1)
VERDE = (55, 214, 122)
VERMELHO = (255, 59, 48)
LARANJA = (255, 122, 26)
AMBAR = (255, 196, 0)


def fonte(tam, bold=False):
    nomes = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/liberation/LiberationSans-Bold.ttf" if bold
        else "/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
    ]
    for n in nomes:
        if os.path.exists(n):
            return ImageFont.truetype(n, tam)
    return ImageFont.load_default()


BLIPS = [  # (nome, raio_frac, angulo_graus, cor)
    ("checkout", 0.45, -40, VERDE),
    ("relatorios", 0.68, 130, VERMELHO),
    ("busca", 0.82, 35, AMBAR),
    ("checkout-lb", 0.30, 200, AMBAR),
]


def radar(d, cx, cy, r, angulo):
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(3, 23, 13), outline=(20, 83, 45), width=3)
    for frac in (0.25, 0.5, 0.75):
        rr = r * frac
        d.ellipse([cx - rr, cy - rr, cx + rr, cy + rr], outline=(20, 83, 45), width=2)
    d.line([cx - r, cy, cx + r, cy], fill=(20, 83, 45), width=2)
    d.line([cx, cy - r, cx, cy + r], fill=(20, 83, 45), width=2)
    for i in range(28):  # rastro da varredura
        a = math.radians(angulo - i * 1.6)
        alfa = max(0, 90 - i * 3)
        cor = (20 + alfa // 2, 90 + alfa, 45 + alfa // 2)
        d.line([cx, cy, cx + r * math.cos(a), cy + r * math.sin(a)], fill=cor, width=3)
    for nome, frac, graus, cor in BLIPS:
        a = math.radians(graus)
        x, y = cx + r * frac * math.cos(a), cy + r * frac * math.sin(a)
        d.ellipse([x - 8, y - 8, x + 8, y + 8], fill=cor)
        d.text((x + 12, y - 8), nome, font=fonte(15), fill=TEXTO)
    d.ellipse([cx - 5, cy - 5, cx + 5, cy + 5], fill=VERDE)


def cena(angulo):
    img = Image.new("RGB", (1280, 800), FUNDO)
    d = ImageDraw.Draw(img)
    # cabine envidraçada
    d.rectangle([0, 0, 1280, 92], fill=(18, 48, 67))
    d.rectangle([0, 92, 1280, 98], fill=AMARELO)
    d.text((28, 18), "ARA 772 — Kubernetes Auditor", font=fonte(32, True), fill=TEXTO)
    d.text((28, 58), "Torre de controle do cluster: segurança, custo e saúde", font=fonte(17), fill=SUAVE)
    for i in range(5):
        x = 980 + i * 56
        d.polygon([(x + 10, 18), (x + 50, 18), (x + 40, 74), (x, 74)], fill=(159, 216, 239))
    # radar
    d.rounded_rectangle([28, 122, 508, 640], 18, fill=(4, 20, 31), outline=BORDA, width=3)
    radar(d, 268, 352, 205, angulo)
    d.text((268, 578), "7/100", font=fonte(42, True), fill=AMARELO, anchor="mm")
    d.text((268, 616), "EMERGÊNCIA NO PÁTIO", font=fonte(16, True), fill=SUAVE, anchor="mm")
    # painel de voos
    d.rounded_rectangle([532, 122, 1252, 640], 14, fill=PAINEL, outline=BORDA, width=2)
    d.text((556, 140), "PAINEL DE VOOS (WORKLOADS)", font=fonte(18, True), fill=AMARELO)
    voos = [
        ("Deployment/checkout · ns=producao · x3", "0 ocorr. · R$ 81.00", VERDE),
        ("Deployment/relatorios · ns=— · x1", "11 ocorr. · R$ 27.00", VERMELHO),
        ("Deployment/busca · ns=producao · x2", "3 ocorr. · R$ 504.00", AMBAR),
        ("Service/checkout-lb · ns=producao · x1", "1 ocorr. · R$ 120.00", AMBAR),
    ]
    y = 176
    for nome, info, cor in voos:
        d.rounded_rectangle([556, y, 1228, y + 42], 6, fill=(10, 33, 51))
        d.rectangle([556, y, 564, y + 42], fill=cor)
        d.text((578, y + 11), nome, font=fonte(17), fill=TEXTO)
        d.text((1214, y + 11), info, font=fonte(16), fill=SUAVE, anchor="ra")
        y += 54
    d.text((556, y + 8), "OCORRÊNCIAS NO RADAR", font=fonte(18, True), fill=AMARELO)
    ocorr = [
        ("[CRITICA]", VERMELHO, "relatorios privileged — roda privileged"),
        ("[ALTA]", LARANJA, "relatorios host-network — rede do nó exposta"),
        ("[ALTA]", LARANJA, "relatorios sem-limits — sem limits cpu/memória"),
        ("[MEDIA]", AMBAR, "busca imagem-latest — imagem sem tag fixa"),
        ("[MEDIA]", AMBAR, "checkout-lb loadbalancer-custo — LB dedicado"),
        ("[BAIXA]", VERDE, "busca custo-cpu-alto — 2.0 CPU por réplica"),
    ]
    y += 46
    for sev, cor, txt in ocorr:
        d.text((556, y), sev, font=fonte(16, True), fill=cor)
        d.text((660, y), txt, font=fonte(16), fill=TEXTO)
        y += 30
    # pista
    d.rounded_rectangle([28, 662, 1252, 772], 12, fill=(34, 40, 45))
    for x in range(60, 1220, 92):
        d.rectangle([x, 712, x + 46, 720], fill=(90, 98, 105))
    d.text((52, 680), "PISTA 09 — cole os manifests JSON e autorize a auditoria", font=fonte(18, True), fill=(255, 255, 255))
    d.rounded_rectangle([52, 728, 300, 762], 8, fill=AMARELO)
    d.text((176, 745), "Autorizar auditoria", font=fonte(16, True), fill=(20, 20, 20), anchor="mm")
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    cena(-35).save(os.path.join(ASSETS, "print.png"))
    frames = [cena(a).resize((854, 534)) for a in range(0, 360, 15)]
    frames[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
