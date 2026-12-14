"""Crea la versión de noche de una foto: misma escena, luz de luna fría y focos incandescentes prendidos.

Uso: python noche.py originales/acceso-dia.jpg originales/acceso-noche.jpg
Las posiciones de los focos (FOCOS) son de la foto acceso-dia (2048×1152).
"""
import sys

import numpy as np
from PIL import Image, ImageFilter

# (x, y, radio de la luz que baña el entorno, intensidad)
FOCOS = [
    (1260, 318, 340, 1.35),  # foco sobre la puerta
    (593, 576, 300, 1.0),    # poste de luz
    (185, 797, 120, 0.7),    # casas del fondo
    (322, 797, 120, 0.7),
    (456, 786, 140, 0.8),
    (520, 772, 120, 0.6),
]
CALIDO = np.array([1.0, 0.55, 0.22])  # incandescente anaranjado (no amarillo)


def gauss(h, w, x, y, r):
    yy, xx = np.mgrid[0:h, 0:w]
    return np.exp(-(((xx - x) ** 2 + (yy - y) ** 2) / (2 * r * r)))


def main(src, dst):
    im = np.asarray(Image.open(src).convert("RGB")).astype(np.float32) / 255
    h, w, _ = im.shape
    lin = im ** 2.2
    # Luz de luna: poca, fría
    ambiente = np.array([0.006, 0.011, 0.03])
    # Cielo y nieve un poco más visibles: la luna aclara lo que ya era claro
    lum = lin.mean(axis=2, keepdims=True)
    luz = ambiente + 0.02 * lum * np.array([0.6, 0.8, 1.2])
    for x, y, r, k in FOCOS:
        luz = luz + (k * 0.45 * gauss(h, w, x, y, r))[..., None] * CALIDO
    out = lin * luz
    # Halo y núcleo de cada foco
    for x, y, r, k in FOCOS:
        halo = gauss(h, w, x, y, r * 0.18)[..., None] * CALIDO * 0.55 * k
        nucleo = gauss(h, w, x, y, max(4, r * 0.025))[..., None] * np.array([1.0, 0.85, 0.65]) * 1.4
        out = out + halo + nucleo
    # Cielo: azul marino profundo
    out = np.clip(out, 0, 1) ** (1 / 2.2)
    res = Image.fromarray((out * 255).astype(np.uint8))
    res = res.filter(ImageFilter.GaussianBlur(0.6))
    res.save(dst, quality=95)


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
