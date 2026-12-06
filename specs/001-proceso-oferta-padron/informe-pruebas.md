# Informe de pruebas y cobertura — 001-proceso-oferta-padron

**Fecha de medición**: 2026-12-05
**Alcance**: historias US1 a US8 (la US6, carga por institución, se añadió en la segunda medición del mismo día).
**Evidencia para**: principio VI de la constitución v1.1.0 («Pruebas primero y evidencia medible»): mínimo de 90 % de cobertura de sentencias en el total y en cada paquete del servidor y cada carpeta de la web.

## 1. Resumen

| Capa | Pruebas | Resultado | Cobertura de sentencias |
|------|---------|-----------|-------------------------|
| Backend — unitarias + integración + contrato + trazabilidad | 119 unitarias, 54 de integración, 12 de contrato (incluye rutas contra el contrato, T160), 1 de trazabilidad | Todas pasan; 2 omitidas a propósito | **92,1 %**; los 15 paquetes ≥ 90 % |
| Frontend — Vitest | 103 pruebas en 13 archivos | Todas pasan | **95,7 %** (ramas 85,9 %; funciones 97,2 %; líneas 98,6 %); las 10 carpetas ≥ 90 % |
| Extremo a extremo — Playwright + axe (T161) | 36 escenarios del quickstart (1–20, 24–37, 39 y 40) | Todos pasan en 1,4 min; 0 violaciones WCAG 2.2 AA | No aplica (prueban flujos) |
| Seguridad (T166) | govulncheck, gosec, gitleaks, npm audit y OWASP ZAP (en el CI) | 0 altos o críticos y 0 secretos; GO-2026-6859 corregida al exigir Go 1.26.11 | Ver `evidencia/README.md` |
| Carga de la página pública (T165, SC-017) | k6: 50 pet/s por 5 min contra Cloudflare Pages, con un padrón de 40 000 registros subido a la vez | p95 61,8 ms y 0 % de errores; el padrón tardó 1,1 s y 1,4 s (SC-003) | Ver `evidencia/sc-017.md` |
| Puerta de cobertura | `go run ./scripts total.cover.out` y `npm run test:cobertura` | Pasan | Mínimo 90 % (constitución VI) |
| Trazabilidad de reglas (T159) | RN-001 a RN-058 | 57 con prueba en la 001; RN-011 se prueba en la 003 | Pasa |

Las dos pruebas omitidas son `TestClamAVReal` (unitaria) y `TestAntivirusClamAVReal` (integración):
solo corren con un ClamAV real (`CLAMAV_DIRECCION`). Se ejecutaron manualmente con ClamAV 1.4 el
2026-12-04 y pasaron.

**Cómo se mide.** La cobertura cuenta todas las pruebas automáticas: unitarias, de integración y de
contrato, con `-coverpkg=./internal/...` para que una prueba de integración cuente sobre cada paquete
que ejercita. Todo lo que toca la base de datos se prueba contra PostgreSQL 17 real en un contenedor,
sin simular la base. Se excluyen solo los programas de arranque (`cmd/`, `main.tsx`) y el código
generado (`api/schema.d.ts`). El CI falla si el total o cualquier paquete o carpeta baja de 90 %.

**Medición anterior** (misma fecha, antes de la enmienda v1.1.0): backend 78,1 %, frontend 79,3 %.

## 2. Tipos de prueba

| Tipo | Dónde | Qué comprueba | Herramienta |
|------|-------|---------------|-------------|
| Unitaria (backend) | `backend/internal/**/_test.go` | Reglas de negocio puras, sin base de datos | `go test` |
| Integración | `backend/tests/integration/` | Historias completas por la API: escenarios de aceptación, auditoría, concurrencia, rendimiento | `go test` + testcontainers (PostgreSQL 17) |
| Contrato | `backend/tests/contract/` | Cada respuesta cumple `contracts/api.openapi.yaml` (código, cabeceras, esquema) | `go test` + kin-openapi |
| Trazabilidad | `backend/tests/trazabilidad_test.go` | Cada regla RN de `spec.md` es citada por al menos una prueba | `go test` |
| Unitaria (frontend) | `frontend/tests/unit/` | Pantallas y cliente HTTP: formularios, estados, errores, CSRF, sesión | Vitest + Testing Library |
| Extremo a extremo | `frontend/tests/e2e/` y el arnés `backend/tests/e2e/servidor_test.go` | Escenarios del quickstart en el navegador, contra la API real y PostgreSQL real, con axe en cada pantalla | Playwright + `@axe-core/playwright` |

## 3. Pruebas por historia

| Historia | Unitarias backend | Integración | Contrato | Frontend |
|----------|-------------------|-------------|----------|----------|
| US1 Proceso y configuración | `proceso` (19) | `proceso_test.go` (4) | `procesos_test.go` | `procesos.test.tsx` (6) |
| US2 Carga de oferta | `oferta` (5), `carga` (12) | `oferta_carga`, `oferta_concurrencia`, `oferta_rendimiento` (7) | `oferta_test.go` (2) | `oferta.test.tsx` (4) |
| US3 Aprobación de oferta | — | `oferta_aprobacion_test.go` (1) | `oferta_aprobacion_test.go` | `revisar_oferta.test.tsx` (4) |
| US4 Padrón con doble carga | `padron` (7) | `padron_doble_carga`, `padron_comparacion`, `padron_rendimiento` (5) | `padron_test.go` (2) | `padron.test.tsx` (7) |
| US5 Cierre y huellas | `proceso` (forma canónica, diferencias) | `cierre_test.go` (3) | `cierre_test.go` | `cierre.test.tsx` (3) |
| US6 Carga por institución | `oferta` (2) | `oferta_institucion_test.go` (4, con fallas de la base en la consolidación) | `oferta_institucion_test.go` | `oferta_institucion.test.tsx` (7) |
| US7 Corrección por resolución | `correccion` (2) | `correccion_test.go` (4) | `correccion_test.go` | `correccion.test.tsx` (16) |
| US8 Integridad y publicación | `publicacion` (3), `integridad` (1) | `incidente`, `publicacion`, `verificador_periodico` (8) | `integridad_test.go` | `integridad.test.tsx` (6) |
| Transversal | `acceso` (11), `auditoria` (4), `antivirus` (5), `httpapi` (6), `plataforma` (4) | `sesion`, `auditoria`, `auditoria_contenido`, `antivirus`, `registro_archivos` (9) | — | `cliente.test.ts` (6), `componentes.test.tsx` (4) |

Pruebas añadidas para el mínimo de 90 %: fallas de la base (`fallas_test.go`,
`incidente_fallas_test.go`), restauración de la configuración y de la oferta
(`restaurar_configuracion_test.go`, `restaurar_oferta_test.go`), idempotencia y pool contra la base
(`idempotencia_test.go`, `plataforma_test.go`), reanálisis con error o infectado; unitarias de
configuración, multipart, límites, destinos de publicación, BFF (tokens inválidos, fallas de la base),
generador de datos y validación de resoluciones; en el frontend, `app.test.tsx`, `paginas.test.tsx` y
`registros.test.tsx`.

Evidencia de rendimiento medida en integración: 15 000 filas de oferta en ~1,1 s (SC-002) y 40 000
filas de padrón en 0,72 s, 0,84 s con la comparación (SC-003).

## 4. Cobertura del backend por paquete

| Paquete | Solo unitarias | Todas las pruebas | Antes de la enmienda |
|---------|----------------|-------------------|----------------------|
| acceso | 89,7 % | 95,4 % | 79,8 % |
| antivirus | 91,3 % | 91,3 % | 84,8 % |
| auditoria | 18,1 % | 94,0 % | 88,0 % |
| carga | 41,7 % | 91,7 % | 87,6 % |
| catalogo | 53,6 % | 96,4 % | 82,1 % |
| correccion | 21,0 % | 92,0 % | 78,3 % |
| gendatos | 82,2 % | 91,9 % | 88,1 % |
| httpapi | 18,2 % | 91,5 % | 76,6 % |
| httpapi/problema | 0,0 % | 100,0 % | 100,0 % |
| integridad | 33,4 % | 92,0 % | 79,3 % |
| oferta | 22,9 % | 93,0 % | 77,3 % |
| padron | 21,8 % | 92,7 % | 82,4 % |
| plataforma | 77,5 % | 96,6 % | 52,8 % |
| proceso | 39,1 % | 90,9 % | 81,5 % |
| publicacion | 58,9 % | 90,5 % | 48,2 % |
| **Total** | — | **92,1 %** | **78,1 %** |

La columna «solo unitarias» es informativa: los paquetes que trabajan con la base se prueban en
integración, contra PostgreSQL real. El mínimo se exige sobre la columna «todas las pruebas».

### Pruebas de fallas de la base de datos

Para cubrir los caminos de error sin simular la base, `tests/testutil/fallas.go` abre un pool contra
el mismo PostgreSQL con un *tracer* de pgx que hace fallar la consulta número *n* (le entrega un
contexto ya cancelado, como si la conexión se cayera). `RecorrerFallas` repite la operación fallando
la consulta 1, luego la 2, y así hasta que termina sin llegar a la consulta armada, y comprueba en cada
paso que:

- la falla se propaga como error (500 en la API), nunca como éxito;
- el estado de la base, medido con una huella md5 por tabla, sigue igual: nada queda a medias.

Se aplica al ciclo completo de la API (`fallas_test.go`: preparación, oferta, padrón, cierre,
publicación, corrección, integridad), a la apertura de incidentes (25 consultas), al inicio y cierre
de sesión, a la idempotencia y a las tareas en lote (reanálisis, verificación periódica), donde la
pasada siguiente debe terminar el trabajo sin duplicarlo.

## 5. Cobertura del frontend

| Carpeta | Sentencias | Ramas | Funciones | Líneas |
|---------|-----------|-------|-----------|--------|
| api (cliente HTTP y consultas) | 100,0 % | 91,5 % | 100,0 % | 100,0 % |
| app (App, Layout, rutas) | 100,0 % | 100,0 % | 100,0 % | 100,0 % |
| components | 95,6 % | 92,3 % | 100,0 % | 100,0 % |
| features/auditoria | 100,0 % | 100,0 % | 100,0 % | 100,0 % |
| features/cargas | 100,0 % | 100,0 % | 100,0 % | 100,0 % |
| features/correccion | 94,4 % | 81,0 % | 96,3 % | 98,1 % |
| features/integridad | 94,5 % | 69,5 % | 95,2 % | 97,8 % |
| features/oferta | 94,6 % | 80,7 % | 96,0 % | 96,8 % |
| features/padron | 94,1 % | 83,3 % | 100,0 % | 100,0 % |
| features/procesos | 94,2 % | 88,6 % | 95,7 % | 98,0 % |
| **Total** | **95,4 %** | **85,1 %** | **97,2 %** | **98,6 %** |

Los umbrales de `vite.config.ts` exigen 90 % de sentencias y de líneas en el total y en cada carpeta.
Las ramas no tienen umbral; las más bajas (`features/integridad`, `features/oferta`) son textos
opcionales de estados poco frecuentes.

## 6. Trazabilidad de reglas de negocio (T159)

`backend/tests/trazabilidad_test.go` lee las reglas de la tabla de `spec.md` y recorre las pruebas del
backend y del frontend: falla si una regla no aparece citada en ninguna. Admite rangos («RN-030 a
RN-038») y una lista de reglas que se prueban en otra funcionalidad, con su motivo; si una de ellas
aparece después en una prueba de la 001, también falla, para que la lista no quede vieja.

En su primera ejecución falló con 5 reglas sin cita: RN-008, RN-024, RN-054, RN-055 y RN-057.

| Regla | Situación | Acción |
|-------|-----------|--------|
| RN-008, RN-024, RN-055, RN-057 | Ya estaban verificadas por pruebas existentes, sin citarlas | Se revisó cada prueba y se añadió la cita |
| RN-054 (contenido de la auditoría) | Solo se probaba que la auditoría no se modifica | Prueba nueva `auditoria_contenido_test.go`: cambios, rechazos y descargas quedan auditados con todos sus campos; las consultas no |

La prueba nueva de RN-054 encontró un defecto: `proceso.GuardarConfiguracion` dejaba el elemento
auditado vacío si quien lo llamaba no lo rellenaba. Ahora el servicio lo fija.

## 7. Código sin cubrir y riesgo

| Zona | Motivo | Riesgo |
|------|--------|--------|
| Envío real a GitHub (`publicacion.GitHub`) | Se prueba contra un servidor falso con la API de contenidos; la cuenta real llega con T163 | Bajo: el protocolo está probado; falta la credencial real |
| `panic` por falta de fuente aleatoria (`plataforma`, `acceso`) | El sistema operativo no falla en pruebas | Ninguno: es una salida de emergencia |
| Errores de escritura a mitad de un envío a ClamAV | Dependen de cuándo el sistema operativo corta la conexión | Bajo: todos devuelven `ErrNoDisponible` y la carga queda pendiente |
| Algunas ramas de errores de lectura de filas (`rows.Err`) | pgx solo las produce con la conexión rota a mitad de un resultado | Bajo: se propagan igual que las demás |

## 8. Hallazgos

### Al subir la cobertura a 90 % (2026-12-05)

Las pruebas de fallas de la base encontraron defectos reales, ya corregidos:

| Defecto | Dónde | Efecto | Corrección |
|---------|-------|--------|------------|
| La respuesta se leía **después** de confirmar la transacción | `oferta` (aprobar, devolver), `correccion` (reaperturas y resoluciones), `integridad` (resolver, restaurar) | Si esa lectura fallaba, la API respondía 500 aunque el cambio ya estaba hecho; el reintento chocaba con el estado nuevo | La lectura se hace dentro de la transacción |
| El cierre se saltaba la verificación de huellas | `httpapi/cierre.go` | Si no se podía leer el proceso, se cerraba una corrección sin verificar la integridad (FR-072) | Ahora responde el error y no cierra |
| Un error de la base se tomaba como «sin copia pública» | `integridad.publicadas` | La verificación seguía sin comparar con lo publicado | El error de la base se propaga; los problemas de la copia pública siguen siendo avisos |
| La verificación periódica ocultaba errores | `integridad/periodico.go` | Un proceso que fallaba no se informaba | Los errores de cada proceso se juntan y se informan; los demás procesos se siguen verificando |
| El candado de la verificación periódica podía quedar tomado | `integridad/periodico.go` | Si fallaba `pg_advisory_unlock`, ninguna otra instancia volvía a verificar | Se cierra la conexión, lo que libera el candado |
| Un error de la base se tomaba como «no hay fuente válida» | `integridad.fuenteValida`, `oferta`/`padron` (restaurar) | Un incidente restaurable quedaba esperando resolución por una falla pasajera | Solo `ErrFuenteNoValida` significa «fuente inválida»; los demás errores se propagan |
| Botones con el mismo nombre accesible | `RegistroArchivos`, `BandejaAvisos` | Un lector de pantalla no distinguía qué archivo descargar ni qué aviso marcar | Cada botón nombra su archivo o aviso |
| Código sin uso | `publicacion.UltimasHuellasPublicadas` | — | Eliminado |

### Medición anterior

- Vitest reportaba un **error no capturado** («`d.close is not a function`»): jsdom no implementa
  `dialog.close()`. Se corrigió `src/components/Dialogo.tsx`.
- La prueba de contrato de US7 encontró un **error real** en el disparador `resolucion_inmutable`
  (migración 00013): editar una resolución respondía 500. Se corrigió.
- La prueba de RN-054 encontró que una entrada de auditoría podía quedar sin elemento (sección 6).
- `npm audit` reportaba 2 vulnerabilidades en **herramientas de desarrollo** (`cross-spawn`, `minimatch`)
  que no llegan al código desplegado. Se corrigieron con `npm audit fix` en T166.
- El flujo de integración continua (`.github/workflows/ci.yml`) ejecuta estas mismas pruebas y la
  puerta de cobertura, pero aún no ha corrido porque el repositorio no se ha subido.

### Pruebas de extremo a extremo (T161)

El arnés `TestServidorE2E` levanta la API real con PostgreSQL 17 (testcontainers) y los datos de
`gendatos`. Solo reemplaza el inicio de sesión con Keycloak por una ruta de apoyo que entrega la cookie
de sesión, y añade rutas `/api/v1/e2e/*` para preparar procesos, alterar una nota o simular 16 minutos
sin actividad. Corre solo con `E2E_SERVIDOR=1`, así que `go test ./...` lo omite. Playwright lo
arranca junto con Vite. Las pruebas encontraron tres defectos reales de la web, ya corregidos con su
prueba unitaria:

| Defecto | Dónde | Efecto | Corrección |
|---------|-------|--------|------------|
| Una lista vacía se enviaba como `null` | `ConfiguracionForm.tsx` (`aValor`) | Guardar una configuración sin bonificaciones respondía 422 | Una lista vacía se envía como `[]` |
| Verificar las huellas no refrescaba la pantalla | `Huellas.tsx` | Tras detectar una alteración, el encabezado seguía diciendo «Listo para convocar» | La verificación actualiza el proceso y los avisos |
| Un archivo infectado se informaba como «no se pudo leer» | `ResultadoCarga.tsx` | Quien subía el archivo no sabía que lo había rechazado el antivirus | El mensaje dice que el antivirus encontró software malicioso |

### Recorrido manual (T168)

Al preparar el recorrido manual, el escenario 1 no se pudo completar: llenar la configuración (12
reglas y 52 fechas) tomó más de 15 minutos, y al guardar la sesión ya se había cerrado por
inactividad (RNF-22). Escribir no hace peticiones, así que el servidor veía 15 minutos sin uso.

| Defecto | Dónde | Efecto | Corrección |
|---------|-------|--------|------------|
| Escribir en la web no contaba como actividad | `src/app/actividad.ts`, usado en `Layout.tsx` | Quien llenaba un formulario largo perdía la sesión y lo escrito, contra SC-001 (preparar un proceso en menos de 30 minutos) | Con cada tecla, clic o escritura, si pasaron 5 minutos desde el último aviso, la web vuelve a consultar `/me`, que renueva la sesión. Sin interacción no envía nada, así que una sesión de verdad inactiva se sigue cerrando a los 15 minutos (escenario 40). Tres pruebas nuevas en `app.test.tsx` |
| Cerrar sesión no cerraba la sesión de Keycloak | `internal/acceso/bff.go` y `sesion.go` | Tras «Cerrar sesión», «Iniciar sesión» entraba sin pedir la contraseña, porque Keycloak aún recordaba al usuario; lo mismo tras el cierre por inactividad (RNF-22) | Al borrar la sesión (por el usuario o por inactividad), la API cierra también la de Keycloak desde el servidor, con el `refresh_token` guardado y las credenciales del cliente, en el `end_session_endpoint` del proveedor. Si Keycloak no responde, la sesión de la API se cierra igual. Tres pruebas nuevas en `bff_test.go` y el cierre comprobado en `TestFlujoCompletoYCierre`; verificado a mano en el entorno real |

### Análisis de seguridad (T166)

Los reportes y el detalle de cada decisión están en `evidencia/README.md`. gosec encontró 20
hallazgos; se corrigieron los reales (permisos de archivos, `Close` sin revisar, cookie de prueba) y
los falsos positivos quedaron marcados con `#nosec` y su motivo. OWASP ZAP corre en el CI (job `zap`)
y dio 0 hallazgos altos; los medios son cabeceras del servidor que entrega el HTML del SPA. El
govulncheck del CI, que usaba Go 1.26.0, encontró GO-2026-6859 en `net/http`; `go.mod` exige ahora
Go 1.26.11.

## 9. Cómo reproducir

Backend (Docker Desktop abierto; `-p 1` evita una carrera de testcontainers en Windows):

```powershell
cd backend
go test ./... -count=1 -p 1 "-coverpkg=./internal/..." "-coverprofile=total.cover.out"
go run ./scripts total.cover.out
go tool cover -html=total.cover.out
```

`go run ./scripts` imprime la cobertura de cada paquete y termina con error si alguno, o el total,
baja de 90 %.

Frontend:

```powershell
cd frontend
npm run test:cobertura
```

Vitest falla si el total o una carpeta de `src/` baja de 90 % de sentencias o de líneas. El reporte
HTML queda en `frontend/coverage/index.html`. Los reportes de cobertura no se versionan
(`.gitignore`).

Extremo a extremo (Docker Desktop abierto y Go instalado; Playwright arranca la API de prueba y Vite):

```powershell
cd frontend
npx playwright test
```

## Historia 6 — decisiones tomadas

- **Registro de archivos para instituciones (RN-039).** Antes, una institución recibía 403 en
  `GET /procesos/{id}/cargas`. Ahora recibe 200 con solo sus propias cargas, para poder descargar sus
  archivos. Se ajustaron `padron_test.go` (contrato) y `registro_archivos_test.go`, que esperaban 403.
  Aprobado por el usuario el 2026-12-05 y registrado en `spec.md` (RN-039 y aclaración de esa fecha).
- **Contrato.** `POST /oferta/consolidar` devuelve la versión con `instituciones_sin_carga`. Se
  añadieron respuestas 403 en `GET /oferta`, `GET /oferta/versiones` y `GET /oferta/instituciones`.
- **Usuario solo de prueba.** `inst-sin-asignar` (rol de institución sin institución) existe solo en
  `tests/testutil/sesion.go`, para probar el rechazo; no está en el realm de Keycloak.
