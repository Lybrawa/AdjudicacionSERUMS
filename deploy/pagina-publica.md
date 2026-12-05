# Entorno de pruebas de la página pública de huellas

Esta guía prepara la página pública del entorno de pruebas: un repositorio público de GitHub que la
API actualiza en cada cierre y un proyecto de Cloudflare Pages que lo sirve (R-21, FR-067 a FR-070).
Todo usa planes gratuitos (USD 0). La necesitan la prueba de carga SC-017 (T165) y cualquier
demostración fuera del entorno local.

**Quién lo hace.** Las cuentas, el repositorio y el token los crea el responsable del proyecto. El
token es un secreto: no se escribe en ningún archivo versionado, ni en esta guía, ni en el chat.

En desarrollo local nada de esto hace falta: con `PUBLICACION_DESTINO=local` la API escribe la página
en `deploy/publicacion-dev/sitio/` y `docker-compose.dev.yml` la sirve en `http://localhost:8090`.

## Cómo funciona

1. Al cerrar un proceso, la API guarda la fila pública en la tabla `publicacion`, en la misma
   transacción del cierre.
2. Un proceso en segundo plano de la API la sube al repositorio con la API de contenidos de GitHub
   (`PUT /repos/{repositorio}/contents/{ruta}`, rama `main`). Cada archivo es un commit. Si GitHub no
   responde, reintenta sin bloquear el cierre.
3. En el primer envío copia también el sitio (`index.html`, `app.js`, `estilos.css`, `_headers`,
   `verificar.sh` de `pagina-publica/`) y la clave pública (`clave-publica.pem`).
4. Cloudflare Pages detecta cada commit y vuelve a desplegar la página.

Archivos que quedan en el repositorio:

| Ruta | Contenido |
|---|---|
| `index.html`, `app.js`, `estilos.css` | Página estática que lista las huellas por proceso |
| `_headers` | Cabeceras de seguridad que aplica Cloudflare Pages (HSTS, CSP, nosniff, DENY) |
| `verificar.sh` | Verificación independiente del encadenado y las firmas |
| `clave-publica.pem` | Clave pública Ed25519 para verificar las firmas |
| `procesos/<anio>-<periodo>.json` | Filas firmadas y encadenadas de cada proceso |

## 1. Crear el repositorio público

1. En GitHub, cree un repositorio **público** dedicado solo a la página, por ejemplo
   `serums-huellas-pruebas`. No use el repositorio del código.
2. Inícielo con un README para que exista la rama `main`; la API publica en esa rama.
3. No active GitHub Pages: la página la sirve Cloudflare.
4. Se recomienda proteger la rama `main` contra *force push* y contra borrado. El historial de Git es
   la copia externa de las huellas (RN-043), y esa protección impide reescribirlo desde la interfaz.

## 2. Crear el token de grano fino

1. En GitHub: **Settings → Developer settings → Personal access tokens → Fine-grained tokens →
   Generate new token**.
2. Configure:
   - **Repository access**: *Only select repositories* y elija solo el repositorio del paso 1.
   - **Permissions → Repository permissions → Contents**: *Read and write*. Ningún otro permiso.
   - **Expiration**: la menor que cubra el periodo de pruebas.
3. Copie el token al crearlo; GitHub no vuelve a mostrarlo. Guárdelo en su gestor de contraseñas.

Si el token se filtra, revóquelo en la misma pantalla y cree otro. Por su alcance, solo permite
escribir en ese repositorio.

## 3. Conectar el repositorio a Cloudflare Pages

1. En Cloudflare (plan gratuito): **Workers & Pages → Create → Pages → Connect to Git** y autorice
   el acceso solo al repositorio del paso 1.
2. Configuración de compilación:
   - **Framework preset**: *None*.
   - **Build command**: vacío (la página es estática).
   - **Build output directory**: `/` (la raíz del repositorio).
   - **Production branch**: `main`.
3. Al terminar, Cloudflare asigna una dirección `https://<proyecto>.pages.dev`. Anótela: es la
   `URL_PAGINA` de la prueba de carga.
4. Compruebe que las cabeceras de `_headers` se aplican:

   ```bash
   curl -sI https://<proyecto>.pages.dev/ | grep -iE "content-security-policy|strict-transport|x-frame"
   ```

## 4. Configurar la API

En el entorno de la API (`backend/.env`, nunca versionado) defina:

```bash
PUBLICACION_DESTINO=github
GITHUB_REPO=<propietario>/<repositorio>
GITHUB_TOKEN=<token del paso 2>
PUBLICACION_CLAVE_PRIVADA=<ruta al archivo PEM de la clave privada>
PUBLICACION_PLANTILLA=../pagina-publica
```

La clave privada se genera con `go -C backend run ./cmd/claves-publicacion -salida <carpeta>`. Use
una carpeta fuera del repositorio o `deploy/publicacion-dev/`, que Git ignora. Sin
`PUBLICACION_CLAVE_PRIVADA` la API arranca, pero no publica y lo advierte en el registro.

## 5. Comprobar

1. Cierre un proceso de prueba siguiendo `specs/001-proceso-oferta-padron/quickstart.md`.
2. En unos segundos debe aparecer un commit en el repositorio con `procesos/<anio>-<periodo>.json`
   y, la primera vez, los archivos del sitio.
3. Tras el despliegue de Cloudflare, la página muestra la fila del cierre.
4. Verifique las firmas desde una copia del repositorio:

   ```bash
   ./verificar.sh procesos/2026-II.json clave-publica.pem
   ```

Si no aparece el commit, revise el registro de la API: un 401 o 403 de GitHub indica un token
vencido o sin permiso de *Contents*; un 404, un `GITHUB_REPO` mal escrito.

## 6. Prueba de carga (SC-017)

Con la página desplegada, ejecute `deploy/k6/pagina-publica.js` como indica la sección «Prueba de
carga de la página pública» del quickstart, y guarde el resultado en
`specs/001-proceso-oferta-padron/evidencia/sc-017.md` (T165).

## Al terminar las pruebas

- Revoque el token o déjelo vencer.
- El repositorio y el proyecto de Pages pueden quedarse: no tienen costo y solo contienen datos
  sintéticos.
