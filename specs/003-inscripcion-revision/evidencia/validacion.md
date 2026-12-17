# Validación de la 003 · 16 de diciembre de 2026

Base `ebb0255`, con los cambios de este worktree. Hora de referencia de Bogotá. Datos sintéticos.

## Infraestructura y documentos

- **T002.** Tres VM en una cuenta, en sa-bogota-1. Desde la VM 1 se verificaron PostgreSQL en 15432, Keycloak en 18081 y ClamAV en 3310. Los túneles internos escuchan en loopback. Los tres nodos contestaron por SSH. Se conservan los servicios existentes.
- **T003.** Bucket R2 sin acceso público por r2.dev ni dominios propios. La consulta sin firma a B2 rechazó el acceso con 401. Ambas claves rechazaron el listado general de buckets. El titular confirmó el alcance de la clave R2 y la API de B2 confirmó el bucket específico. B2 también concede permisos administrativos sobre ese bucket. Para una aplicación definitiva conviene limitarla a las operaciones de objetos.
- El máximo de datos consultado en las métricas diarias de R2 antes del ensayo fue 62.990.437 bytes. Se limitó el ensayo a un expediente. En el prefijo de prueba se midieron 4.000.120 bytes de objetos actuales en cada proveedor. Quedan para la sustentación. El inventario excluye versiones anteriores y otros prefijos. El límite de 1 MB por archivo controla la muestra, sin constituir un tope de facturación. No se verificó el consumo mensual agregado de B2.
- **T010.** `TestPDFDosCopiasYCargoUnico` pasó en 21,70 s con PostgreSQL 17 aislado, ClamAV 1.4, R2 y B2. Incluye perfil, contacto, borrador, rechazo de PDF malformado y de 1.000.001 bytes, aceptación de 1.000.000 bytes, cifrado, rechazo de confirmación sin réplica, reintento concurrente, subsanación y cierre. Los objetos iniciales fueron `deb2542a-63d1-541a-b4ec-e8677f478aba` y `4123a55f-f1f6-5d02-a6ac-1aad032ebb6e`. El adaptador de prueba simula el fallo de un proveedor por vez. Se comparó el PDF descifrado byte a byte. Sin R2 la lectura desde B2 tardó 249 ms y sin B2 desde R2 tardó 264 ms.

## Regresión y despliegue

- **T019.** Pruebas locales siguiendo los controles de CI. Backend con contratos e integración, 94,4 % total, 42 paquetes sobre el umbral de 90 %. Frontend con 316 pruebas en 46 archivos, 91,98 % de sentencias en inscripción. Compilación, diseño, ESLint, Stylelint y auditoría npm sin fallos. Regresión visual Linux con 72 de 72. Playwright en tres temas y dos anchos con 320 aprobadas y 102 omitidas. De las omitidas, las 10 de acceso pasaron por separado contra Keycloak local con redirección de prueba. Las 92 restantes corresponden a condiciones de tema o tamaño de la suite. No se midió uso con NVDA ni con participantes.
- **T020.** [Entrada HTTPS](https://adjudicacionserums.site/) y formulario de Keycloak visibles en navegador. En la VM 2, las versiones de Goose 1 a 20 figuran una vez cada una. En la VM 1 se desplegaron API y web con el selector de procesos del postulante. Playwright comprobó por el canal SSH al origen de OCI el inicio de sesión, la ruta de tablero y una respuesta 200 para administrador, revisor y postulante (3/3 en 10,4 s). Adicionalmente, el titular verificó manualmente desde navegador público en `https://adjudicacionserums.site/` el acceso autenticado con los roles **Administrador**, **Aprobador** y **Postulante** (la prueba automatizada pública quedó retenida por el reto anti-bot de Cloudflare).

## Recuperación en laboratorio y en OCI · T021

**Laboratorio Docker (aislado):** Se desconectaron el primario y su miembro de etcd en la red desechable de Docker. Patroni promovió n3, HAProxy encaminó una escritura al nuevo primario con réplica síncrona y la huella de las 4.000 filas iniciales coincidió. Desde el fallo hasta la primera escritura pasaron **23,82 s**. Se restauró un respaldo pgBackRest cifrado de 4.515.840 bytes, descargado de R2, en otro contenedor vacío en **9,89 s**.

**Despliegue real en las 3 VMs de OCI (`sa-bogota-1`):** Se desplegó el clúster `serums003-oci` con **Patroni + PostgreSQL 17 (síncrono estricto) + etcd (quórum 2 de 3) + HAProxy (`127.0.0.1:15433`)** repartido en `serums-arm-01` (`n1`/`e1`), `serums-arm-02` (`n2`/`e2`) y `serums-arm-03` (`n3`/`e3`), comunicados sobre malla SSH privada (`serums-ha-to-n*`, `from="10.21.1.0/24",restrict,port-forwarding,permitopen=...`) y respaldo previo de `serums-db` en `/var/backups/serums-pre-ha.sql`.
- **Failover real en OCI:** Tras insertar 4.000 filas sintéticas vía HAProxy (huella `d46c0e5812383143997e24d37a7fd58f`), se detuvo el líder `n2` + `e2` en VM 2. Patroni promovió automáticamente a `n3` (VM 3) y HAProxy confirmó la escritura `4001` en **24,35 s** (objetivo ≤ 30 s) con cero pérdida de datos, huella idéntica y réplica síncrona activa en `n1` (`sync_state='sync'`). Al reiniciar `n2` + `e2`, se reincorporó automáticamente como `Replica` con `Lag 0`.
- **Respaldo cifrado y restauración vía Cloudflare R2 entre VMs:** Desde el líder `n3` (VM 3) se generó un respaldo `pgBackRest` full cifrado AES-256-CBC (`4.536.320` bytes) y se subió a R2 en **7,47 s**. Desde VM 1 se descargó el objeto de R2, se verificó su SHA-256 y se restauró en un contenedor PostgreSQL 17 limpio en **5,74 s**, recuperando las **4.001/4.001 filas** con la huella idéntica `d46c0e5812383143997e24d37a7fd58f`. El objeto temporal fue eliminado de R2 al finalizar.
- **Límites documentados:** Las tres VMs pertenecen a la misma cuenta y región `sa-bogota-1` (demostración académica); la base `serums-db` de la web pública sigue intacta en paralelo en VM 2.

## Repetición

Desde la raíz, con Docker y una sesión propia de PowerShell. Los números de puerto deben estar libres.

```powershell
$env:E2E_PUERTO='28080'
$env:E2E_WEB_PUERTO='25173'
Push-Location frontend
npx playwright test --project=funcional --project='claro-*' --project='oscuro-*' --project='alto-*'
Pop-Location
docker build -f deploy/Dockerfile.ha -t serums003:qa-ha deploy
python deploy/ensayo_ha003.py
```

Para el respaldo temporal externo, definir `QA_R2=1` y cargar las variables `INSCRIPCION_R2_*` de forma privada. El ensayo genera una clave efímera. Para el flujo documental real cargar también `INSCRIPCION_B2_*`, definir `CLAMAV_PRUEBA` como host y puerto de un antivirus aislado y `INSCRIPCION_PROBAR_FLUJO_REAL=1`. Ejecutar `go -C backend test ./internal/inscripcion/postgres -run '^TestPDFDosCopiasYCargoUnico$' -v -count=1`. Cada ejecución escribe una muestra nueva.

Para probar el dominio desde frontend, definir `WEB_URL=https://adjudicacionserums.site` y proporcionar `SERUMS_DEMO_PASSWORD` en el entorno privado. Ejecutar `npx playwright test oci003.spec.ts --project=funcional`. Solo para el ensayo de origen, enlazar el puerto local 25175 al 15175 de la VM 1 por SSH y definir `OCI_ORIGEN_SSH=1`. No guardar claves ni trazas en Git.
