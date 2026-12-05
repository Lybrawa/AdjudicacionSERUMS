#!/usr/bin/env bash
# Verifica el encadenado y la firma de todas las filas de un proceso publicado
# (contracts/pagina-publica-huellas.md). Requiere jq, openssl y sha256sum.
#
# Uso: ./verificar.sh procesos/2026-II.json clave-publica.pem
set -euo pipefail

archivo="${1:?Uso: $0 procesos/<anio>-<periodo>.json clave-publica.pem}"
clave="${2:-clave-publica.pem}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

anterior="null"
total="$(jq 'length' "$archivo")"
for ((i = 0; i < total; i++)); do
  fila="$(jq -c ".[$i]" "$archivo")"
  secuencia="$(jq -r '.secuencia' <<<"$fila")"
  hash="$(jq -r '.hash' <<<"$fila")"
  hash_anterior="$(jq -r '.hash_anterior // "null"' <<<"$fila")"
  # 1. JSON canónico: claves ordenadas, sin espacios, UTF-8, sin hash ni firma.
  jq -cjS 'del(.hash, .firma)' <<<"$fila" >"$tmp/fila.json"
  # 2. Encadenado.
  calculado="$(sha256sum "$tmp/fila.json" | cut -d' ' -f1)"
  if [[ "$calculado" != "$hash" ]]; then
    echo "Fila $secuencia: el hash no coincide con su contenido" >&2
    exit 1
  fi
  if [[ "$hash_anterior" != "$anterior" ]]; then
    echo "Fila $secuencia: hash_anterior no coincide con la fila previa" >&2
    exit 1
  fi
  # 3. Firma Ed25519.
  jq -r '.firma' <<<"$fila" | base64 -d >"$tmp/fila.sig"
  if ! openssl pkeyutl -verify -pubin -inkey "$clave" -rawin -in "$tmp/fila.json" -sigfile "$tmp/fila.sig" >/dev/null; then
    echo "Fila $secuencia: la firma no verifica" >&2
    exit 1
  fi
  echo "Fila $secuencia: Signature Verified Successfully"
  anterior="$hash"
done
echo "Las $total filas de $archivo están encadenadas y firmadas correctamente."
