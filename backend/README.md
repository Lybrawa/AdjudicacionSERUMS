# Servidor SERUMS (backend)

API en Go de la funcionalidad 001-proceso-oferta-padron: proceso y configuración, oferta de plazas,
padrón de postulantes habilitados, cierre con huellas, corrección por resolución, integridad y
publicación. El contrato está en
[`specs/001-proceso-oferta-padron/contracts/api.openapi.yaml`](../specs/001-proceso-oferta-padron/contracts/api.openapi.yaml)
y la guía completa de validación en
[`quickstart.md`](../specs/001-proceso-oferta-padron/quickstart.md).

Todos los datos de prueba son sintéticos.

## Requisitos

- Go 1.26.11 o superior (ver `go.mod`; las versiones anteriores de 1.26 tienen la vulnerabilidad GO-2026-6859 en `net/http`).
- Docker, para el entorno local (PostgreSQL 17, Keycloak, ClamAV, nginx) y para las pruebas
  (testcontainers levanta su propio PostgreSQL).

## Arranque local

Desde la raíz del repositorio:

1. Copie `deploy/.env.example` a `deploy/.env` y `backend/.env.example` a `backend/.env`. Defina
   sus propios valores; ninguno de los dos archivos se versiona.
2. Levante los servicios:

   ```bash
   docker compose -f deploy/docker-compose.dev.yml --env-file deploy/.env up -d
   ```

3. Cargue las variables de `backend/.env` en la terminal. La API las lee del entorno, no del
   archivo:

   ```bash
   set -a; . backend/.env; set +a
   ```

   En PowerShell:

   ```powershell
   Get-Content backend/.env | Where-Object { $_ -match '^[A-Z_]+=' } | ForEach-Object { $n, $v = $_ -split '=', 2; Set-Item "env:$n" $v }
   ```

4. Prepare la base, los catálogos, los datos sintéticos y las claves de publicación:

   ```bash
   go -C backend run ./cmd/migrate up
   go -C backend run ./cmd/seed
   go -C backend run ./cmd/gen-datos -salida testdata/generados
   go -C backend run ./cmd/claves-publicacion -salida ../deploy/publicacion-dev
   ```

5. Arranque la API (puerto 8080 por defecto):

   ```bash
   go -C backend run ./cmd/api
   ```

La web (`frontend/`) se sirve con `npm run dev` en el puerto 5173 y reenvía `/api` a la API.

## Comandos

| Comando | Qué hace |
|---|---|
| `cmd/api` | Servidor HTTP: API, intermediario de sesión (BFF con Keycloak), verificación periódica de integridad y envío de la página pública |
| `cmd/migrate up \| down \| status` | Migraciones con goose. Usa `DATABASE_URL_MIGRACION` (dueño del esquema) |
| `cmd/seed` | Catálogos sintéticos de `db/seed`: instituciones, establecimientos, profesiones, grados, ubigeo, claves de regla e hitos del cronograma |
| `cmd/gen-datos` | Oferta y padrón sintéticos, con errores y diferencias sembrados, y `esperado.json` |
| `cmd/claves-publicacion` | Par Ed25519 que firma las filas de la página pública. La clave privada nunca se versiona |

## Variables de entorno

La lista completa, con valores de ejemplo, está en [`.env.example`](.env.example). La API no
arranca si falta alguna obligatoria.

| Variable | Obligatoria | Uso |
|---|---|---|
| `DATABASE_URL` | Sí | Conexión de la API (usuario `serums_api`, sin permisos sobre el esquema) |
| `DATABASE_URL_MIGRACION` | Para `migrate` y `seed` | Conexión del dueño del esquema |
| `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `OIDC_REDIRECT_URL` | Sí (salvo el ID) | Keycloak; el secreto es el mismo `KC_BFF_CLIENT_SECRET` de `deploy/.env` |
| `WEB_URL` | No | A dónde vuelve el usuario tras iniciar sesión |
| `SESION_CLAVE_CIFRADO` | Sí con BFF | 32 bytes en base64; cifra los tokens guardados en la sesión |
| `CIFRADO_CLAVE_DATOS`, `CIFRADO_CLAVE_ID` | Sí | Cifrado de archivos, snapshots, evidencia y documentos (R-24) |
| `PUBLICACION_DESTINO` | No | `local` (carpeta Git en `deploy/publicacion-dev/sitio`) o `github` |
| `PUBLICACION_DIR_LOCAL`, `PUBLICACION_PLANTILLA`, `PUBLICACION_CLAVE_PRIVADA` | Para publicar | Carpeta local, plantilla del sitio y clave de firma |
| `GITHUB_TOKEN`, `GITHUB_REPO` | Con destino `github` | Token de grano fino limitado al repositorio de la página pública |
| `CLAMAV_DIRECCION` | No | `host:puerto` de clamd; vacío deja los archivos pendientes de análisis |
| `VERIFICACION_INTERVALO` | No | Cada cuánto se verifican las huellas de los procesos cerrados (15m) |
| `LIMITE_USUARIO_RPS`, `LIMITE_CARGAS_POR_MINUTO`, `LIMITE_IP_RPS` | No | Límites de peticiones (R-25) |
| `PUERTO` | No | Puerto de la API (8080) |

## Estructura

| Paquete | Responsabilidad |
|---|---|
| `internal/acceso` | Sesión, BFF con OIDC, roles y permisos por acción |
| `internal/auditoria` | Registro de auditoría inalterable |
| `internal/carga` | Lectura de .xlsx y .csv, validación por fila y registro de archivos |
| `internal/oferta` | Oferta de plazas, aprobación, carga por institución y consolidación |
| `internal/padron` | Padrón con doble carga, comparación y aprobación |
| `internal/proceso` | Proceso, configuración, cierre y huellas |
| `internal/correccion` | Resoluciones, reaperturas y recierre |
| `internal/integridad` | Verificación de huellas, incidentes y el contrato con las funcionalidades 003 a 005 |
| `internal/publicacion` | Página pública firmada (destino local o GitHub) |
| `internal/httpapi` | Enrutador, manejadores y respuestas de error (RFC 9457) |
| `internal/plataforma` | Configuración, pool, transacciones, cifrado y registro |

## Pruebas

```bash
go test ./... -p 1
```

`-p 1` evita levantar muchos PostgreSQL a la vez. Las pruebas de integración y de contrato usan
PostgreSQL real con testcontainers (sin simular la base); `TestRutasCoincidenConElContrato`
comprueba que cada ruta del contrato tiene su manejador y viceversa.

Puerta de cobertura (mínimo 90 % en el total y en cada paquete, constitución VI):

```bash
go test ./... -count=1 -p 1 "-coverpkg=./internal/..." -coverprofile=total.cover.out
go run ./scripts total.cover.out
```

El último resultado está en
[`informe-pruebas.md`](../specs/001-proceso-oferta-padron/informe-pruebas.md).

## Contrato de integridad para las funcionalidades 003 a 005

Antes de cada paso de no retorno, las funcionalidades siguientes deben llamar a
`integridad.Servicio.VerificarAntesDe(ctx, procesoID, paso)` (RN-044, FR-072):

| Paso | Constante | Funcionalidad |
|---|---|---|
| Abrir la inscripción | `integridad.PasoAbrirInscripcion` | 003 |
| Publicar el orden de mérito | `integridad.PasoPublicarOrdenMerito` | 004 |
| Abrir cada sesión de adjudicación | `integridad.PasoAbrirAdjudicacion` | 005 |

La función recalcula las huellas del último cierre y las compara con las guardadas y con las
publicadas:

- **`nil`**: las huellas coinciden y el paso puede abrirse. Es el único resultado que autoriza
  continuar.
- **409 `INTEGRIDAD_COMPROMETIDA`**: alguna huella no coincide. Se abre un incidente, el proceso
  queda bloqueado y el error trae `incidente_id`. También se devuelve si el proceso ya estaba
  bloqueado. El paso **no** debe abrirse.
- **Otro error** (por ejemplo, 404 si el proceso no existe o una falla de la base): el paso tampoco
  debe abrirse; se reintenta más tarde.

Ejemplo de uso en un manejador:

```go
if err := s.Integridad.VerificarAntesDe(r.Context(), procesoID, integridad.PasoAbrirInscripcion); err != nil {
	httpapi.ResponderError(w, r, s.Pool(), err, e)
	return
}
```

La propia historia 7 usa este contrato al confirmar una reapertura (`PasoConfirmarReapertura`) y
al recerrar (`PasoRecerrar`).
