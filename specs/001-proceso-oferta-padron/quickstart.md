# Quickstart: validar la funcionalidad 001

Guía para comprobar de punta a punta que la funcionalidad cumple su especificación. Los detalles
están en [data-model.md](data-model.md) y en [contracts/](contracts/); aquí solo se indica qué
ejecutar y qué resultado esperar.

## Requisitos previos

- Docker Desktop (o Docker Engine con Compose).
- Go 1.26.11 o superior y Node.js 24 LTS.
- OpenSSL 3 (para verificar firmas de la página pública).
- Puertos libres: 5432 (PostgreSQL), 8081 (Keycloak), 8080 (API), 5173 (web), 8090 (página
  pública local).

## Preparación

```bash
cp deploy/.env.example deploy/.env   # luego definir KC_DEV_PASSWORD y KC_BFF_CLIENT_SECRET
```

```bash
cp backend/.env.example backend/.env   # luego definir OIDC_CLIENT_SECRET (el mismo valor) y CIFRADO_CLAVE_DATOS
```

```bash
docker compose -f deploy/docker-compose.dev.yml up -d
```

```bash
go -C backend run ./cmd/migrate up
```

```bash
go -C backend run ./cmd/seed
```

```bash
go -C backend run ./cmd/gen-datos -semilla 2026 -padron 40000 -errores-padron 25 -oferta 15000 -errores-oferta 25 -salida testdata/generados
```

```bash
go -C backend run ./cmd/claves-publicacion -salida ../deploy/publicacion-dev
```

`go -C backend` ejecuta dentro de `backend/`, por eso las rutas de `-salida` son relativas a esa
carpeta: los datos quedan en `backend/testdata/generados/` y las claves en `deploy/publicacion-dev/`.

```bash
go -C backend run ./cmd/api
```

```bash
npm --prefix frontend install && npm --prefix frontend run dev
```

En desarrollo la publicación no va a GitHub: la API escribe la página pública en
`deploy/publicacion-dev/sitio/` (un repositorio Git local) y `docker-compose.dev.yml` la sirve en
`http://localhost:8090`. La clave privada de desarrollo queda fuera del repositorio
(`.gitignore`).

Usuarios de prueba del reino de desarrollo (`deploy/keycloak/realm-dev.json`):

| Usuario | Rol |
|---|---|
| `admin1`, `admin2` | administrador_funcional |
| `aprobador1`, `aprobador2` | aprobador_digep |
| `inst-diresa-aya`, `inst-essalud` | institucion_ofertante |
| `auditor1` | auditor |

El archivo del reino no contiene contraseñas ni secretos (RNF-20): usa los marcadores
`${KC_DEV_PASSWORD}` y `${KC_BFF_CLIENT_SECRET}`, que Keycloak reemplaza al importarlo. Antes del
primer arranque, copia `deploy/.env.example` a `deploy/.env` y `backend/.env.example` a
`backend/.env` (ambos ignorados por Git) y define ahí tus valores locales; `backend/.env` lleva
además `CIFRADO_CLAVE_DATOS` (32 bytes en base64, R-24). Las cuentas de prueba
se bloquean temporalmente tras 5 intentos fallidos (R-25).

`gen-datos` deja en `backend/testdata/generados/`:
- para la oferta y el padrón, un archivo válido y otro con errores sembrados;
- para el padrón, además, una copia idéntica con las filas en otro orden y una copia con
  3 diferencias sembradas;
- `esperado.json` con los totales, la lista exacta de errores y las diferencias sembradas.

## Escenarios de validación

Abrir `http://localhost:5173`. Cada escenario indica la historia de la especificación que
demuestra.

| # | Historia | Pasos | Resultado esperado |
|---|---|---|---|
| 1 | H1 | `admin1` crea el proceso 2026-II con las reglas del instructivo y su cronograma | Estado "En preparación"; configuración versión 1 completa |
| 2 | H1 | `admin1` cambia `tiempo_turno_segundos` con un motivo | Versión 2 con autor y motivo; la versión 1 sigue en el historial |
| 3 | H1 | `admin1` intenta crear otra vez el proceso 2026-II | Rechazo `PROCESO_DUPLICADO` |
| 4 | H2 | `admin1` sube la oferta con errores | Nada se incorpora; el reporte CSV trae exactamente los errores de `esperado.json` |
| 5 | H2 | `admin1` sube la oferta válida | Oferta en "Borrador"; totales iguales a `esperado.json` |
| 6 | H4 | `admin1` intenta aprobar la oferta que cargó | Rechazo 403 (`PERMISO_DENEGADO`, porque no tiene el rol de Aprobador; un usuario con ambos roles recibe `AUTOR_NO_PUEDE_APROBAR`, RN-056), registrado en auditoría |
| 7 | H4 | `aprobador1` devuelve la oferta con observaciones; `admin1` las ve y vuelve a cargar | La versión devuelta pasa a "Reemplazada"; la nueva queda en "Borrador" |
| 8 | H4 | `aprobador1` aprueba la oferta vigente con su número de resolución | Oferta "Aprobada" |
| 9 | H3 | `admin1` sube el padrón con errores | Nada se incorpora; carga "Con errores" con su reporte; no cuenta como primera carga |
| 10 | H3 | `admin1` sube el padrón válido con un SHA-256 declarado incorrecto | Carga "Rechazada" con `HASH_NO_COINCIDE` |
| 11 | H3 | `admin1` sube el padrón válido | Versión en "Esperando segunda carga" |
| 12 | H3 | `admin1` intenta subir la segunda copia | Rechazo `MISMA_PERSONA_DOBLE_CARGA` |
| 13 | H3 | `admin2` sube la copia con 3 diferencias | Versión "Pendiente de aprobación", `coinciden` falso; la comparación muestra exactamente las 3 diferencias de `esperado.json` |
| 14 | H3 | `aprobador1` intenta aprobar; luego rechaza con un motivo | Aprobar: `CARGAS_NO_COINCIDEN`. Rechazar: versión y ambas cargas "No aprobadas" |
| 15 | H3 | `admin1` sube el padrón válido y `admin2` la copia en otro orden | `coinciden` verdadero |
| 16 | H3 | `aprobador1` aprueba el padrón | Padrón "Aprobado"; totales por profesión iguales a `esperado.json` |
| 17 | H3 | `admin1`, `aprobador1` y `auditor1` consultan el registro de archivos | Aparecen todas las cargas de los escenarios 4 a 16 con autor, fecha, huella y estado |
| 18 | H3 | `admin1` intenta descargar un archivo de padrón; `auditor1` lo descarga | `admin1`: 403. `auditor1`: descarga, y la auditoría registra ambas acciones |
| 19 | H3 | `auditor1` intenta aprobar, cargar o reabrir | 403 `SOLO_LECTURA` |
| 20 | H5 | `admin1` consulta qué falta y marca el proceso como listo | Estado "Listo para convocar"; tres huellas calculadas |
| 21 | H8 | Abrir `http://localhost:8090` | Fila 1 `CIERRE` con las tres huellas; ningún dato personal |
| 22 | H8 | Verificar la fila 1 con OpenSSL (ver `contracts/pagina-publica-huellas.md`) | `Signature Verified Successfully` |
| 23 | H5 | `admin1` intenta subir otro padrón | Rechazo `PROCESO_CONGELADO`, registrado en auditoría |
| 24 | H7 | `admin1` intenta solicitar una reapertura sin resolución | Rechazo |
| 25 | H7 | `admin1` registra una resolución cuyo alcance es `MODIFICAR` la nota de un postulante y solicita la reapertura | Reapertura "Solicitada" |
| 26 | H7 | `admin1` intenta confirmarla; `aprobador1` la confirma viendo el documento y el alcance | `admin1`: `SOLICITANTE_NO_PUEDE_CONFIRMAR`. `aprobador1`: proceso "En corrección", solo el padrón desbloqueado |
| 27 | H7 | `admin1` intenta subir una oferta | Rechazo `ELEMENTO_NO_AUTORIZADO`, auditado |
| 28 | H7 | `admin1` y `admin2` suben un padrón que cambia la nota de ese postulante **y** la de otro; `aprobador2` lo aprueba; `admin1` marca listo | Rechazo `CAMBIO_FUERA_DE_ALCANCE`; el informe señala el cambio que sobra |
| 29 | H7 | Se repite con un padrón que solo cambia la nota autorizada; `admin1` marca listo | "Listo para convocar"; huellas nuevas ligadas a la resolución; las anteriores siguen consultables; informe de cambios guardado; fila 2 `CORRECCION` en la página pública |
| 30 | H7 | `admin1` intenta reabrir otra vez con la misma resolución | Rechazo `RESOLUCION_YA_USADA` |
| 31 | H7 | Se intenta modificar el alcance de la resolución ya usada | Rechazo `RESOLUCION_INMUTABLE` |
| 32 | H8 | Alterar a mano una nota en la base (`docker compose exec db psql …`) y ejecutar "Verificar huellas" con `auditor1` | Proceso "Integridad comprometida"; incidente abierto; avisos para `aprobador1` y `auditor1`; fila `INCIDENTE` en la página pública |
| 33 | H8 | `admin1` intenta cualquier cambio en el proceso | Rechazo `INTEGRIDAD_COMPROMETIDA` |
| 34 | H8 | `aprobador1` ordena restaurar | Incidente "Restaurado" desde el snapshot; el proceso vuelve a "Listo para convocar"; la evidencia de la alteración se conserva; la verificación vuelve a coincidir |
| 35 | H8 | `aprobador1` registra la resolución que cierra el incidente | Incidente "Resuelto"; fila `INCIDENTE_RESUELTO` en la página pública |
| 36 | H6 | En otro proceso, `inst-diresa-aya` sube un archivo con una fila de EsSalud | Rechazo con `INSTITUCION_AJENA` en esa fila |
| 37 | H6 | `inst-diresa-aya` e `inst-essalud` cargan sus plazas; `admin1` consolida | La oferta nacional suma ambas y señala las instituciones que faltan |
| 38 | — | `auditor1` consulta la auditoría del proceso | Están todas las acciones anteriores, incluidas las rechazadas y las descargas; "cadena íntegra" verdadero |
| 39 | — | `admin1` sube como oferta un `.csv` con la cadena de prueba EICAR, creado en el momento (el antivirus del equipo puede bloquearlo: hágalo en una carpeta excluida o desde la terminal con `curl`) | Carga "Rechazada" con `ARCHIVO_INFECTADO`; nadie puede descargarla |
| 40 | — | `admin1` deja la aplicación sin usarla 15 minutos y luego intenta cualquier acción | La sesión se cerró: debe iniciar sesión de nuevo (RNF-22) |

## Pruebas automáticas

```bash
go -C backend test ./...
```

```bash
npm --prefix frontend test
```

```bash
npx --prefix frontend playwright test
```

Lo que cubren y la evidencia que deben dejar:

| Comprobación | Dónde | Criterio |
|---|---|---|
| Una prueba por cada regla RN-001 a RN-047 | `backend/internal/**` y `backend/tests/integration` | Todas pasan |
| Carga de 15 000 filas de oferta | `tests/integration` | < 1 min (SC-002) |
| Carga de 40 000 registros de padrón y comparación con la segunda copia | `tests/integration` | < 2 min cada carga (SC-003) |
| Errores sembrados detectados | `tests/integration` contra `esperado.json` | 100 % (SC-004) |
| Diferencias sembradas entre copias del padrón | `tests/integration` | 100 % detectadas y no aprobables (SC-010) |
| Registro de archivos | `tests/integration` | 100 % de las cargas con su estado (SC-011) |
| Reapertura sin resolución, con resolución usada o desde otro estado | `tests/integration` | 100 % rechazadas y auditadas (SC-012) |
| Corrección con un cambio de más y con uno de menos | `tests/integration` | Ninguna logra cerrarse (SC-013) |
| Descargas de padrón | `tests/integration` (matriz de roles) | Solo roles autorizados; 100 % auditadas (SC-014) |
| Alteración de lo congelado | `tests/integration` (alteración directa en la base) | Detectada por `VerificarAntesDe` y por el verificador periódico (SC-015, SC-016) |
| Restauración con y sin adjudicaciones | `internal/integridad` con un doble de la interfaz `Adjudicaciones` | Sin: restaura. Con: `HAY_ADJUDICACIONES` e informe de impacto |
| Página pública | `tests/integration` | Encadenado y firmas verificables; sin datos personales ni huellas por registro |
| Publicación con GitHub caído | `tests/integration` (servidor falso que falla) | El cierre se completa; el envío se reintenta hasta lograrlo |
| Respuestas conformes al contrato | `tests/contract` | Todas las respuestas validan contra `api.openapi.yaml` |
| Dos cargas simultáneas | `tests/integration` | Una prospera y la otra recibe `409` |
| Carga interrumpida | `tests/integration` (cancelación a mitad) | Ningún dato parcial; estado anterior intacto |
| Inyección de fórmulas en el reporte | `internal/carga` | Celdas peligrosas salen con apóstrofo (FR-037) |
| Alteración de la auditoría | `tests/integration` | `UPDATE`/`DELETE` rechazados; una entrada alterada a mano rompe la cadena |
| Rol auditor | `internal/acceso` | Todo método distinto de `GET` rechazado, salvo la verificación de huellas |
| Accesibilidad | Playwright + axe | 0 violaciones WCAG 2.2 AA |

## Prueba de carga de la página pública (SC-017)

Con la página servida por Cloudflare Pages en el entorno de pruebas (preparado según
`deploy/pagina-publica.md`), se lanza `deploy/k6/pagina-publica.js`: 50 peticiones por segundo
durante 5 minutos, mientras se sube un padrón de 40 000 registros a la API.

```bash
k6 run -e URL_PAGINA=https://<proyecto>.pages.dev -e PROCESO=2026-II deploy/k6/pagina-publica.js
```

Criterio (SC-017): p95 de la página < 2 s, errores < 0,1 % y la carga del padrón dentro de SC-003.
El resumen de k6 y el tiempo de la carga se guardan en `specs/001-proceso-oferta-padron/evidencia/`.
En local solo se comprueba que la página y la API son procesos separados.

## Análisis de seguridad

Se ejecutan en el flujo de integración continua en cada cambio (R-15). Para correrlos en local:

```bash
go -C backend run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

```bash
npm --prefix frontend audit --audit-level=high
```

Criterio: 0 hallazgos altos o críticos (RNF-18, RNF-21) y 0 secretos detectados (RNF-20),
incluida la clave privada de publicación.

## Limpieza

```bash
docker compose -f deploy/docker-compose.dev.yml down -v
```
