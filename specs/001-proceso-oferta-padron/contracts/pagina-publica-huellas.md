# Contrato: página pública de huellas

Formato de lo que se publica fuera del sistema (FR-067 a FR-070, FR-078; R-21). Lo lee cualquier
persona sin iniciar sesión. No contiene datos personales ni huellas de registros individuales
(RN-042).

## Dónde se publica

- Repositorio público de GitHub dedicado, desplegado en Cloudflare Pages.
- `index.html`: página estática que lista los procesos y sus filas.
- `procesos/<anio>-<periodo>.json`: todas las filas de un proceso, en orden de secuencia.
- `clave-publica.pem`: clave pública Ed25519 para verificar las firmas.
- `_headers`: cabeceras de seguridad (HSTS, CSP `default-src 'self'`, `frame-ancestors 'none'`,
  `X-Content-Type-Options: nosniff`).

Las filas solo se agregan; nunca se edita ni se borra una anterior (RN-043). El historial de Git
del repositorio es la copia externa.

## Fila

```json
{
  "proceso": "2026-II",
  "secuencia": 2,
  "tipo": "CORRECCION",
  "fecha": "2026-12-02T15:04:05Z",
  "huellas": {
    "configuracion": "1b4f…(64 hex)",
    "oferta": "a3f9…(64 hex)",
    "padron": "e81a…(64 hex)"
  },
  "resolucion": "RD N.º 045-2026-DIGEP/MINSA",
  "descripcion": "Corrección del padrón ordenada por resolución",
  "hash_anterior": "55be…(64 hex)",
  "hash": "9c02…(64 hex)",
  "firma": "base64…"
}
```

| Campo | Regla |
|---|---|
| `proceso` | `AAAA-P` |
| `secuencia` | 1, 2, … por proceso, sin saltos |
| `tipo` | `CIERRE`, `CORRECCION`, `INCIDENTE` o `INCIDENTE_RESUELTO` |
| `fecha` | UTC, ISO 8601 |
| `huellas` | SHA-256 de cada elemento completo en forma canónica (`data-model.md`). En `INCIDENTE` son las huellas publicadas que dejaron de coincidir |
| `resolucion` | Número de la resolución en `CORRECCION` e `INCIDENTE_RESUELTO`; `null` en los demás |
| `descripcion` | Texto breve en español, sin datos personales |
| `hash_anterior` | `hash` de la fila anterior del mismo proceso; `null` en la secuencia 1 |
| `hash` | SHA-256 del JSON canónico de la fila sin `hash` ni `firma` |
| `firma` | Firma Ed25519, en base64, del mismo JSON canónico |

**JSON canónico**: claves ordenadas alfabéticamente en todos los niveles, sin espacios, UTF-8 y
sin barra invertida en caracteres no ASCII (RFC 8785).

## Cómo verifica un tercero

1. Tomar la fila, quitar `hash` y `firma`, y escribir el JSON canónico en `fila.json`.
2. Comprobar el encadenado: SHA-256 de `fila.json` = `hash`, y `hash_anterior` = `hash` de la fila
   previa.
3. Guardar la firma decodificada en `fila.sig` y verificarla:

```bash
openssl pkeyutl -verify -pubin -inkey clave-publica.pem -rawin -in fila.json -sigfile fila.sig
```

La salida esperada es `Signature Verified Successfully`. El repositorio incluye un script que hace
los tres pasos para todas las filas de un proceso.
