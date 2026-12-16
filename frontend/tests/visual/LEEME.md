# Regresión visual (T097, FR-008, SC-005)

`referencia.spec.ts` compara 12 pantallas de referencia en los 3 temas (claro, oscuro, alto) y en
2 anchos (1 280 y 360 px): 72 imágenes en `__screenshots__/`. Falla si una cambia más del 0,1 % de sus
píxeles.

- **Sin servidor**: las respuestas de la API salen de `har/` (grabadas una vez con datos
  sintéticos). Si falta una respuesta, la prueba lo dice (`[visual] … sin respuesta grabada`) y falla.
- **Quieto**: reloj fijo (2026-12-16 15:00 UTC), movimiento reducido (video en pausa en su póster),
  animaciones y cursor desactivados.
- **Misma imagen que el CI**: las capturas se generan en Linux, dentro de
  `mcr.microsoft.com/playwright:v1.65.1-noble`. En Windows las fuentes se dibujan distinto, así que
  no se comparan ahí.

## Comparar (lo mismo que hace el CI)

Con Docker en marcha, desde `frontend/`:

```bash
MSYS_NO_PATHCONV=1 bash scripts/visual-linux.sh
```

## Aceptar un cambio visual a propósito

Revise el informe del fallo (`playwright-report/`). Si el cambio es el buscado:

```bash
MSYS_NO_PATHCONV=1 bash scripts/visual-linux.sh --update-snapshots
```

Suba las imágenes nuevas en el mismo commit que el cambio de estilo.

## Volver a grabar las respuestas (`har/`)

Solo hace falta si cambia la API o los datos de prueba. Necesita la API de pruebas en :8080 (recién
levantada, sin el proceso 2026-II) y la web en desarrollo:

```bash
# backend/: E2E_SERVIDOR=1 E2E_DATOS=$PWD/testdata/generados/e2e go test ./tests/e2e -run TestServidorE2E -timeout 0
VISUAL_GRABAR=1 WEB_URL=http://localhost:5174 npx playwright test --project=visual
```

La grabación crea el proceso 2026-II, sube las cargas (oferta con errores, oferta válida, padrón
válido y un padrón con 3 diferencias), guarda los identificadores en `har/ids.json` y quita las
peticiones abortadas. Después regenere las imágenes con `--update-snapshots`.
