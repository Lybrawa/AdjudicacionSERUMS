# Créditos de las fotos del prototipo

Todas las fotos y videos fueron **generados con IA**. No muestran personas reales: son personas
inventadas por el modelo (RI-011).

- **Inicio de sesión** (`acceso-dia`, `acceso-noche`): fotos generadas el 2026-12-12 con **Gemini**
  (Google, plan Pro). La versión de noche es una edición de la de día con Gemini, oscurecida después
  con un ajuste de color local. Los videos de fondo (`../videos/acceso-dia.mp4` y
  `../videos/acceso-noche.mp4`) los generó el responsable del proyecto el 2026-12-13 con las
  herramientas de video de Google a partir de esas fotos; se les quitó el audio y se comprimieron
  con ffmpeg. Los originales están en `originales/videos/`.
- **Fondos del personal y tarjeta del proceso**: generados el 2026-12-12 con el modelo abierto
  **Z-Image Turbo** (espacio gratuito `mcp-tools/Z-Image-Turbo` de Hugging Face).

El inicio de sesión cambia de foto y video según el tema (día en claro, noche en oscuro). El video
se pausa con su botón y no se reproduce si el sistema pide menos movimiento. El alto contraste no
usa fotos ni videos (RI-013).

Los prompts están en [prompts.md](prompts.md). Los originales están en `originales/` y las
versiones para la web en `optimizadas/`, generadas con `procesar.py`.

| Archivo | Dónde se usa | Edición posterior |
|---|---|---|
| `acceso-dia` | Inicio de sesión, tema claro (foto de respaldo del video) | Se le quitó saturación al amarillo (RI-012), en `procesar.py` |
| `acceso-noche` | Inicio de sesión, tema oscuro (foto de respaldo del video) | Oscurecida con un ajuste local; las luces cálidas de los focos quedan exentas del control de amarillo, en `procesar.py` |
| `fondo-claro` | Fondo de las pantallas del personal, tema claro | Se le quitó saturación al amarillo del pasto seco (RI-012), en `procesar.py` |
| `fondo-oscuro` | Fondo de las pantallas del personal, tema oscuro | Ninguna |
| `proceso-posta` | Tarjeta del proceso en el tablero | Ninguna |

Uso: solo para este prototipo académico. No son fotos de personal ni de postulantes reales.

## Fondo del personal: aurora andina (2026-12-13)

- `optimizadas/aurora-dia-1920.webp` y `optimizadas/aurora-noche-1920.webp`: generadas con Google Gemini (cuenta del equipo), escena inventada sin personas ni marcas. Originales en `originales/aurora-dia.jpeg` y `originales/aurora-noche.jpeg`. Instrucciones en `prompts.md`.

## Fondo del personal en video: valle andino (2026-12-13, reemplaza a la aurora)

- `../videos/personal-dia.mp4` y `../videos/personal-noche.mp4`: imágenes generadas con Google Gemini y animadas con su función de video (10 s, 1280×720). Se recortaron y fundieron final con inicio para un bucle sin salto (8,5 s), sin audio. Pósteres: `optimizadas/personal-dia.webp` y `optimizadas/personal-noche.webp`. Originales en `originales/videos/valle-dia.mp4` y `valle-noche.mp4`.

## Tablero del postulante (2026-12-16)

- `postulante-egresados` (saludo del tablero del postulante): generada con el modelo abierto **Z-Image Turbo** (espacio gratuito `mcp-tools/Z-Image-Turbo` de Hugging Face). Personas inventadas. Se le quita el amarillo en `procesar.py` (RI-012). Prompts en `prompts.md`.
