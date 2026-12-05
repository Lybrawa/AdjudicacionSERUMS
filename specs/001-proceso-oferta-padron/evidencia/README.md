# Evidencia de seguridad — T166 (RNF-18, RNF-20, RNF-21)

**Fecha**: 2026-12-05. **Meta**: 0 hallazgos altos o críticos y 0 secretos.

| Analizador | Reporte | Resultado |
|------------|---------|-----------|
| `govulncheck` (Go) | `govulncheck.txt` | 0 vulnerabilidades que afecten al código. Hay un aviso en un módulo requerido (GO-2026-5932, `golang.org/x/crypto/openpgp`), pero el código no lo llama |
| `gosec` (Go) | `gosec.txt` | **0 hallazgos** en 89 archivos y 12 580 líneas, con 14 supresiones justificadas (ver abajo). La primera ejecución dio 20 hallazgos: 3 altos y 17 medios o bajos |
| `gitleaks` (historial Git) | `gitleaks.txt`, `gitleaks.json` | 0 secretos en los 3 commits. Git no pudo extraer texto de los `.docx` (falta `docx2txt`), así que esos archivos no se revisaron por dentro |
| `gitleaks` (archivos de trabajo) | `gitleaks-directorio.txt` | 0 secretos en `backend`, `frontend/src`, `frontend/tests`, `specs`, `deploy` y `.github`, incluidos los archivos aún sin commit |
| `npm audit` (web) | `npm-audit.txt` | **0 vulnerabilidades** después de `npm audit fix`. Antes había 1 crítica (`cross-spawn`) y 1 baja (`minimatch`), ambas en herramientas de desarrollo; `npm audit --omit=dev` ya daba 0 |
| OWASP ZAP (modo básico, en el CI) | `zap/` | **0 hallazgos altos**; 2 medios y 6 bajos, todos de cabeceras del servidor que entrega el HTML del SPA (ver abajo) |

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

## OWASP ZAP (modo básico, en el CI)

Ejecución [47573107760](https://github.com/Lybrawa/AdjudicacionSERUMS/actions/runs/47573107760), job
`zap`, 2026-12-05. Reportes en `zap/` (HTML, JSON y Markdown). Objetivo: `http://localhost:5173` del
runner (Vite más la API de pruebas), sin sesión iniciada.

En este equipo no se pudo correr: con Docker Desktop en Windows, el contenedor no alcanza servicios
que escuchan solo en `127.0.0.1`, y exponer Vite a la red local quedó descartado. Por eso ZAP corre en
un runner de Linux, donde todo se comunica por `localhost`.

| Riesgo | Hallazgo | Dónde | Evaluación |
|--------|----------|-------|------------|
| **Alto** | — | — | **0 hallazgos** |
| Medio | CSP no definida | HTML del SPA que sirve Vite | Las respuestas de la API sí la llevan (`default-src 'none'`). El servidor que publique el SPA en producción aún no está definido y deberá enviarla |
| Medio | Falta protección contra *clickjacking* | HTML del SPA | Igual: la API envía `X-Frame-Options: DENY` y `frame-ancestors 'none'`; falta en el servidor de producción del SPA |
| Bajo | Faltan COEP, COOP, CORP, Permissions-Policy y `nosniff` | Archivos que sirve Vite | Cabeceras del servidor de desarrollo; las mismas que el servidor de producción del SPA |
| Bajo | Marca de tiempo Unix | `react-dom` empaquetado por Vite | Falso positivo: es un número del código de React |
| Informativo | `token` en la URL | `/?token=…` | Es el token del recarga en caliente de Vite, solo en desarrollo; no es una credencial de la aplicación |
| Informativo | Comentarios sospechosos y contenido almacenable | Archivos de Vite y dependencias | Propios del servidor de desarrollo |

Los hallazgos medios no son de la API, que ya envía todas esas cabeceras (`router.go`). Son del
servidor que entrega el HTML del SPA, y quedan como requisito para cuando se defina su publicación en
producción.

## govulncheck en el CI: GO-2026-6859 (corregido)

La primera ejecución del CI usó Go 1.26.0, la versión mínima que fijaba `go.mod`. Las mediciones
locales se habían hecho con Go 1.27.4. govulncheck encontró **GO-2026-6859** (*HTTP/1 server crash due
to MaxBytesReader header race in net/http*, corregida en Go 1.26.11), y el código la llama: la API usa
`http.MaxBytesReader` para limitar cada cuerpo. El paso no falló porque `govulncheck | tee` sin
`pipefail` ocultaba el código de salida.

Corrección: `go.mod` exige ahora `go 1.26.11`, y el paso de govulncheck del CI usa `pipefail` para
fallar si encuentra una vulnerabilidad que el código llama. Confirmado en la ejecución
[47574508571](https://github.com/Lybrawa/AdjudicacionSERUMS/actions/runs/47574508571) (commit
`da84474`): los cuatro jobs pasan, govulncheck termina limpio con Go 1.26.11 y no quedan anotaciones de
error.
