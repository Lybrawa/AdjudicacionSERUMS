# Evidencia de seguridad — T166 (RNF-18, RNF-20, RNF-21)

**Fecha**: 2026-12-05. **Meta**: 0 hallazgos altos o críticos y 0 secretos.

| Analizador | Reporte | Resultado |
|------------|---------|-----------|
| `govulncheck` (Go) | `govulncheck.txt` | 0 vulnerabilidades que afecten al código. Hay un aviso en un módulo requerido (GO-2026-5932, `golang.org/x/crypto/openpgp`), pero el código no lo llama |
| `gosec` (Go) | `gosec.txt` | **0 hallazgos** en 89 archivos y 12 580 líneas, con 14 supresiones justificadas (ver abajo). La primera ejecución dio 20 hallazgos: 3 altos y 17 medios o bajos |
| `gitleaks` (historial Git) | `gitleaks.txt`, `gitleaks.json` | 0 secretos en los 3 commits. Git no pudo extraer texto de los `.docx` (falta `docx2txt`), así que esos archivos no se revisaron por dentro |
| `gitleaks` (archivos de trabajo) | `gitleaks-directorio.txt` | 0 secretos en `backend`, `frontend/src`, `frontend/tests`, `specs`, `deploy` y `.github`, incluidos los archivos aún sin commit |
| `npm audit` (web) | `npm-audit.txt` | **0 vulnerabilidades** después de `npm audit fix`. Antes había 1 crítica (`cross-spawn`) y 1 baja (`minimatch`), ambas en herramientas de desarrollo; `npm audit --omit=dev` ya daba 0 |
| OWASP ZAP (modo básico) | — | **Pendiente**; ver la última sección |

## gosec: correcciones

| Hallazgo | Dónde | Corrección |
|----------|-------|------------|
| G301/G306: permisos 0755/0644 | `publicacion/destino.go` (copia local de la página pública) | 0750 y 0600 |
| G306: permisos 0644 de la clave pública | `cmd/claves-publicacion` | 0600 (el operador la publica a mano) |
| G104: `resp.Body.Close()` sin revisar el error | `publicacion/destino.go` (dos casos) | Se asigna el error a `_`, de forma explícita |
| G124: cookie de prueba sin `HttpOnly`/`Secure`/`SameSite` | `tests/testutil/sesion.go` | Se añaden los tres atributos, como en la cookie real |

## gosec: supresiones justificadas (`#nosec` con su motivo en la misma línea)

| Regla | Dónde | Por qué no es un riesgo |
|-------|-------|-------------------------|
| G115 (alto): conversión de `int` a `uint32` | `antivirus.go:74` | El bloque mide como máximo `tamanoBloque` (64 KiB) |
| G404 (alto): `math/rand` | `gendatos.go` | Genera datos sintéticos reproducibles por semilla; no es material criptográfico |
| G703 (alto): ruta tomada de un argumento | `scripts/cobertura.go` | Herramienta local: abre el perfil que le pasa quien la ejecuta |
| G705: XSS al escribir la respuesta | descargas en `cargas.go`, `correccion.go` y `plantillas.go`; repetición en `idempotencia.go` | Son descargas `attachment` con un nombre saneado. Todas las respuestas llevan `nosniff` y CSP `default-src 'none'` (`router.go`), y la repetición devuelve el mismo JSON ya emitido |
| G204: lanzar un subproceso | `destino.go`, `claves-publicacion` | El ejecutable es fijo (`git`) y las rutas se validan con `rutaSegura` o las elige el operador |
| G304: ruta variable | `destino.go:84`, `enviador.go`, `gendatos.go`, `testutil/datos.go` | Rutas validadas con `rutaSegura`, nombres fijos de plantilla o archivos de pruebas |

## OWASP ZAP: pendiente

Se descargó la imagen `ghcr.io/zaproxy/zaproxy:stable` (3,49 GB). En este equipo (Windows con Docker
Desktop) el contenedor no puede llegar al entorno local: ni por `host.docker.internal` ni con
`--network host` alcanza servicios que escuchan solo en `127.0.0.1`. Habría que exponer Vite en todas
las interfaces, lo que lo deja visible en la red local, y eso queda a decisión del usuario.

**Decisión (2026-12-05):** ZAP corre en el CI, en el job `zap` de `.github/workflows/ci.yml`. Lo hace en
un runner de Linux donde la API de pruebas, Vite y ZAP se comunican solo por `localhost`, sin exponer
nada. El job sube `reporte-zap` como artefacto y falla con cualquier hallazgo alto. T166 se marcará
cuando la primera ejecución en GitHub dé 0 altos y su reporte quede guardado en esta carpeta.
