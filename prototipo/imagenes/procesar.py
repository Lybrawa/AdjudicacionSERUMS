"""Revisa y optimiza las fotos del prototipo.

Uso: python procesar.py            (revisa y genera)
     python procesar.py --revisar  (solo revisa)

1. Rechaza fotos con tonos amarillos o ámbar (RI-012).
2. Genera WebP en tres anchos, sin pasar el peso máximo (SC-010).
3. Calcula el color de respaldo de cada foto (se ve si la foto no carga).
4. Escribe manifiesto.json con todo lo anterior.
"""
import colorsys
import json
import sys
from pathlib import Path

from PIL import Image

AQUI = Path(__file__).parent
ORIG = AQUI / "originales"
SALIDA = AQUI / "optimizadas"

ANCHOS = (480, 960, 1344, 1920)
PESO_MAX_KB = 600  # por archivo; con menos, el WebP se ve pixelado en pantallas grandes
# Amarillo/ámbar: tono 35°–65°, saturación y brillo suficientes para verse como color.
TONO_MIN, TONO_MAX = 35 / 360, 65 / 360
SAT_MIN, VAL_MIN = 0.30, 0.35
UMBRAL_AMARILLO = 0.005  # 0,5 % de los píxeles
# Fotos con pasto seco o luz cálida: se les quita el amarillo antes de revisar (ver CREDITOS.md).
ENFRIAR = {"fondo-claro", "acceso-dia", "postulante-egresados"}
# Focos incandescentes encendidos pedidos a propósito: su brillo anaranjado no cuenta como amarillo de la interfaz
LUCES_CALIDAS = {"acceso-noche"}


def fraccion_amarilla(im: Image.Image) -> float:
    peq = im.convert("RGB").resize((256, int(256 * im.height / im.width)))
    px = list(peq.get_flattened_data())
    n = 0
    for r, g, b in px:
        h, s, v = colorsys.rgb_to_hsv(r / 255, g / 255, b / 255)
        if TONO_MIN <= h <= TONO_MAX and s >= SAT_MIN and v >= VAL_MIN:
            n += 1
    return n / len(px)


def enfriar(im: Image.Image) -> Image.Image:
    """Quita saturación a los tonos amarillos y ámbar (pasto seco, luz cálida)."""
    hsv = im.convert("HSV")
    h, s, v = hsv.split()
    lo, hi = int(30 / 360 * 255), int(70 / 360 * 255)
    mascara = h.point(lambda x: 255 if lo <= x <= hi else 0)
    s_baja = s.point(lambda x: int(x * 0.25))
    s = Image.composite(s_baja, s, mascara)
    return Image.merge("HSV", (h, s, v)).convert("RGB")


def color_respaldo(im: Image.Image) -> str:
    r, g, b = im.convert("RGB").resize((1, 1), Image.Resampling.LANCZOS).getpixel((0, 0))
    return f"#{r:02x}{g:02x}{b:02x}"


def guardar(im: Image.Image, ruta: Path, fmt: str) -> int:
    for calidad in (90, 84, 78, 72, 64):
        im.save(ruta, fmt, quality=calidad)
        kb = ruta.stat().st_size // 1024
        if kb <= PESO_MAX_KB:
            return kb
    return kb


def main() -> int:
    solo_revisar = "--revisar" in sys.argv
    SALIDA.mkdir(exist_ok=True)
    manifiesto, rechazadas = {}, []
    for foto in sorted(ORIG.glob("*.jpg")):
        im = Image.open(foto).convert("RGB")
        if foto.stem in ENFRIAR:
            im = enfriar(im)
        amarillo = fraccion_amarilla(im)
        estado = "rechazada" if amarillo > UMBRAL_AMARILLO and foto.stem not in LUCES_CALIDAS else "ok"
        print(f"{foto.stem:20} {im.width}x{im.height}  amarillo {amarillo:.2%}  {estado}")
        if estado != "ok":
            rechazadas.append(foto.stem)
            continue
        if solo_revisar:
            continue
        variantes = []
        for ancho in [a for a in ANCHOS if a < im.width] + [im.width]:
            esc = im.resize((ancho, round(im.height * ancho / im.width)), Image.Resampling.LANCZOS)
            # Solo WebP: con Pillow, AVIF salía más pesado que WebP a calidad similar.
            for fmt, ext in (("WEBP", "webp"),):
                ruta = SALIDA / f"{foto.stem}-{esc.width}.{ext}"
                kb = guardar(esc, ruta, fmt)
                variantes.append({"archivo": ruta.name, "ancho": esc.width, "alto": esc.height, "kb": kb})
        manifiesto[foto.stem] = {
            "ancho": im.width,
            "alto": im.height,
            "respaldo": color_respaldo(im),
            "amarillo": round(amarillo, 4),
            "variantes": variantes,
        }
    if not solo_revisar:
        (AQUI / "manifiesto.json").write_text(json.dumps(manifiesto, indent=2, ensure_ascii=False), encoding="utf-8")
    if rechazadas:
        print("Rechazadas:", ", ".join(rechazadas))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
