#!/usr/bin/env bash
# Corre la regresión visual (T097) dentro de la imagen oficial de Playwright, que es donde se
# generaron las imágenes de referencia: las fuentes y el dibujo cambian entre sistemas.
# Uso (desde frontend/): bash scripts/visual-linux.sh            → compara
#                        bash scripts/visual-linux.sh --update-snapshots → regenera
# El CI ya corre dentro de esta imagen y usa `npm run visual` directamente.
set -euo pipefail
IMAGEN="mcr.microsoft.com/playwright:v1.65.1-noble"
cd "$(dirname "$0")/.."
docker run --rm --ipc=host \
  -v "$PWD:/web" -v /web/node_modules -w /web \
  "$IMAGEN" bash -c "npm ci --no-audit --no-fund >/dev/null && \
    (npx vite --host 127.0.0.1 --port 5173 --strictPort >/tmp/vite.log 2>&1 &) && \
    node -e \"const t=Date.now();(function f(){fetch('http://127.0.0.1:5173').then(()=>process.exit(0),()=>Date.now()-t>60000?process.exit(1):setTimeout(f,500))})()\" && \
    WEB_URL=http://127.0.0.1:5173 npx playwright test --project=visual $*"
