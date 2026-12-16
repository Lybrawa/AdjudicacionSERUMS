# Guía de validación de la 003

Guía para la implementación futura. La fase de planificación solo permite comprobar los documentos y contratos. Los escenarios requieren que existan las funciones y datos de ensayo de la 003. No registrar como superada una prueba que todavía no se ejecutó.

## Preparación aislada

Usar una máquina de pruebas o un entorno propio con puertos libres 5432, 8080, 8081, 8090 y 5173, espacio privado de objetos y secretos exclusivos. No compartir base, claves ni volúmenes con otro worktree. Usar Go 1.26.11, Node 24, Docker Compose, Bash para regresión visual, NVDA y datos sintéticos. Seguir la [preparación de la 001](../001-proceso-oferta-padron/quickstart.md) para los archivos de entorno y la publicación local. No sobrescribir secretos existentes.

Desde la raíz del checkout, en una instalación de prueba nueva con los archivos de entorno preparados, iniciar los servicios. El proyecto de Compose separa los volúmenes, pero no evita colisiones de puertos.

```powershell
docker compose -p serums003 -f deploy/docker-compose.dev.yml up -d
go -C backend run ./cmd/migrate up
go -C backend run ./cmd/seed
go -C backend run ./cmd/gen-datos -semilla 2026 -padron 40000 -errores-padron 0 -oferta 15000 -errores-oferta 0 -salida testdata/generados
go -C backend run ./cmd/claves-publicacion -salida ../deploy/publicacion-dev
npm --prefix frontend ci
```

Configurar el adaptador de Cloudflare R2 Standard con un bucket de prueba privado y permisos limitados. Antes de subir PDF sintéticos, comprobar el consumo mensual compartido y reservar margen para almacenamiento y operaciones. Si el margen es insuficiente, detener el ensayo externo. Para el ensayo de continuidad, usar un bucket privado de Backblaze B2 con credenciales propias, cotejar las cuotas de R2 y B2 y comprobar el inventario de versiones y sus huellas. Aislar R2 en el entorno de pruebas, medir el tiempo hasta recuperar la lectura desde la réplica y comprobar la reconciliación al restablecer el acceso. Repetir con B2 aislado. Verificar que los archivos ya confirmados se puedan leer desde el proveedor disponible y comprobar sus huellas. Al intentar una inscripción o subsanación nueva con una sola copia, comprobar que no se emite cargo ni constancia. Restablecer el acceso y reintentar dentro del plazo para obtener una sola recepción. Repetir con el plazo vencido y comprobar que no se confirma un envío nuevo. Para las pruebas masivas de lógica usar referencias sintéticas con almacenamiento de prueba aislado y reportar por separado el volumen real en R2. Preparar clave de cargo separada, ClamAV real y simuladores de la 003 según el entorno de pruebas de la implementación. Preparar un Administrador funcional, tres revisores, dos postulantes habilitados (uno con dos profesiones) y una identidad ausente. Preparar dos procesos de la 001 con oferta y padrón aprobados, cronograma completo y huellas publicadas. Reservar el segundo para incidentes. Usar el reloj del entorno de prueba para los límites, sin cambiar la hora del equipo.

Para recorridos manuales iniciar en dos terminales propias y abrir http://localhost:5173.

```powershell
go -C backend run ./cmd/api
```

```powershell
npm --prefix frontend run dev -- --strictPort
```

## Recorridos de aceptación

Antes de confirmar una inscripción de prueba, omitir la autorización del correo con la declaración de veracidad ya marcada. Comprobar que el envío se bloquea. Autorizar el correo, confirmar y comprobar que el registro conserva la fecha y la versión de la autorización. El envío del aviso se simula.

Usar [estados e invariantes](data-model.md) y [contratos](contracts/reglas.md). Registrar identificación de datos sintéticos, revisión Git, hora, resultado esperado, observado y evidencia sin secretos por escenario.

| ID | Preparación y acción | Resultado esperado |
|---|---|---|
| Q01 · FR-001, FR-002 · SC-001 | Intentar inscribir antes de abrir. Abrir el proceso íntegro y después intentar reabrirlo desde corrección. Usar la copia alterada en el segundo proceso | Sin envío prematuro. Una apertura efectiva veta la reapertura. La discrepancia genera incidente y avisos, sin abrir |
| Q02 · FR-003, FR-005 · SC-001 | Consultar perfil ausente y perfil con dos profesiones. Guardar un paso y recuperar la sesión | Ausente sin registros ajenos. El titular recupera su selección y los datos de padrón son de solo lectura |
| Q03 · FR-006, FR-007 · SC-003 | Presentar PPP al límite y un byte por encima, PDF dañado, tipo incorrecto y archivo con antivirus indisponible. Restaurar el servicio | Solo los validados son visibles. El pendiente continúa en cuarentena hasta validación y no permite confirmar |
| Q04 · FR-008, FR-015 · SC-002 | Ejecutar 100 envíos con reintentos, pérdida de respuesta y confirmaciones concurrentes de dos profesiones. Recuperar tras cerrar | Un cargo por persona y proceso, mismo instante y firma verificable. La otra profesión no obtiene otra recepción |
| Q05 · FR-004, FR-011 · SC-008 | Interrumpir cada simulador por separado durante el envío. Reiniciar el consumidor y recuperar el servicio. Comparar respuestas favorable y con impedimento. Mantener una consulta pendiente hasta vencer la revisión final y recuperar el servicio después | El cargo se mantiene. El reintento ocurre sin reenvío humano. Ningún Apto mientras falte respuesta. Al vencer, se avisa al Administrador funcional y se bloquea la entrega. Tras recibir la respuesta, el Revisor puede dictaminar y el Administrador cerrar cuando no queden pendientes. El impedimento requiere dictamen motivado |
| Q06 · FR-009, FR-014 · SC-003 | Repartir diez expedientes con tres revisores igualmente disponibles, reasignar uno y reutilizar la versión previa | Reparto 4, 3, 3. Sin motivo se deniega. Con motivo se audita, cesa el acceso anterior y se rechaza el cambio obsoleto |
| Q07 · FR-010, FR-011 · SC-001 y SC-002 | Observar ambos PDF en días distintos. Probar antes del inicio, al inicio y al fin de la ventana. Presentar un archivo y luego ambos, repetir confirmación | Una sola ventana, inicio inclusivo y fin exclusivo. Envío incompleto sin consumo. Un conjunto confirmado, constancia separada y cargo inicial intacto |
| Q08 · FR-011, FR-013 · SC-004 | Preparar conformidad, corrección insuficiente y vencimiento sin corrección. Intentar dictaminar un expediente subsanado antes del cierre de subsanación y volver a intentarlo dentro del intervalo de revisión final. Intentar cerrar con pendientes, incluso al inicio de la publicación definitiva. Probar además un proceso sin intervalo entre ambos hitos. Repetir la conciliación con padrón de 40 000 registros | El dictamen de la subsanación procede dentro del intervalo válido. Un cronograma sin intervalo bloquea la apertura. Los pendientes bloquean la entrega. Inscritos igual a aptos más no aptos. Comparar cada apto con nota, PPP e instante originales. Misma versión tras reintento |
| Q09 · FR-012, FR-016 · SC-005 y SC-006 | Interrumpir avisos, recorrer los tres roles en ambos anchos y tres temas con teclado y NVDA. Medir inscripción y subsanación con diez participantes sin capacitación | Todos los cambios visibles en tablero, avisos recuperables y cero bloqueos o incumplimientos A o AA. Al menos nueve completan ambas etapas en diez y cinco minutos respectivamente |
| Q10 · FR-014, FR-015 · SC-007 | Intentar acceso cruzado y revisión propia. Verificar sesión única, doble factor interno e inactividad. Reconstruir 30 expedientes y contrastar con el total de acciones sensibles | Denegaciones auditadas, cierre a los 15 minutos, historial íntegro y ausencia de datos personales en registros técnicos |
| Q11 · RNF-05 a 09 y 17 | Bajo carga, ensayar 4 000 accesos en 30 minutos, pérdida de nodo y recuperación regional en entornos aislados. Comparar objetos y cargos con inventario anterior | Menos de 0,1 % de errores. Por nodo o cuenta, cero pérdidas y recuperación en 30 s. Por región, pérdida máxima de un minuto, recuperación en horas y publicaciones disponibles. Registrar espacio, tiempo y coste reales |

## Ensayo de promoción de PostgreSQL

Preparar las tres cuentas OCI de la misma región, conectadas por WireGuard. En cada cuenta, usar una VM de aplicación para el backend y una VM de base de datos para PostgreSQL 17. Preparar un primario y dos réplicas físicas con datos sintéticos, Patroni, tres miembros de etcd y el punto de escritura de HAProxy. Comprobar que hay mayoría de etcd y confirmación síncrona de al menos una réplica. Registrar identificadores de expedientes, cargos, constancias y dictámenes ya confirmados. Bajo carga, provocar el fallo del primario e iniciar el cronómetro. Observar la detección, el aislamiento, la promoción y la reconexión del backend sin intervención del operador. Detener el cronómetro tras la primera escritura válida por la aplicación con confirmación síncrona de la réplica superviviente. Repetir aislando una cuenta completa y comprobar desde el punto de entrada que el tráfico pasa a los backends restantes y la base mantiene quórum. Repetir con una partición de red que deje vivo al primario anterior. Si el mecanismo no puede garantizar que solo un nodo acepte escrituras, comprobar que detiene la promoción y las nuevas confirmaciones. El objetivo es recuperar en hasta 30 s y encontrar todas las operaciones previamente confirmadas, con los mismos identificadores y referencias a los PDF. Verificar que el antiguo primario no acepte escrituras y reconciliarlo antes de reincorporarlo. Registrar las solicitudes que estaban aún en curso para comprobar que el reintento no duplica recepciones.

## Ensayo de restauración regional

Según el [documento de arquitectura](../../arquitectura.docx), restaurar en una VM limpia la base desde los respaldos cifrados de pgBackRest en Cloudflare R2. Medir tiempo de restauración y pérdida de datos comparando el último registro confirmado antes del fallo simulado con el último recuperado. El objetivo es perder como máximo un minuto de datos, restaurar en horas y mantener visibles las publicaciones. Registrar este resultado por separado del ensayo de pérdida de una cuenta OCI.

## Cierre del ensayo documental

Mantener el conjunto de PDF sintéticos disponible hasta terminar la sustentación. Al cerrar el ensayo, guardar los resultados de validación, las huellas y los identificadores de prueba. Detener la replicación para ese conjunto y cotejar su inventario en R2 y B2. Eliminar en ambos proveedores los originales, los reemplazos y las versiones del conjunto de prueba, incluidas las que sigan almacenadas si se activó el versionado. Comprobar con un inventario posterior que no queden objetos del ensayo. Usar los buckets o prefijos propios de la prueba para preservar los demás datos.

## Comprobaciones automatizadas

Con Docker activo, después de liberar los puertos de las terminales manuales, usar la configuración del repositorio. La prueba funcional inicia sus propios procesos. La regresión visual utiliza el contenedor de la 002.

```powershell
go -C backend test ./... -count=1 -p 1 -coverpkg=./internal/... -coverprofile=total.cover.out
go -C backend run ./scripts total.cover.out
npm --prefix frontend run verificar:diseno
npm --prefix frontend run test:cobertura
npm --prefix frontend run build
Push-Location frontend
npx playwright install chromium
npx playwright test --project=funcional
bash scripts/visual-linux.sh
Pop-Location
```

Comprobar además los recorridos por tema y ancho del [CI](../../.github/workflows/ci.yml), seguridad y contrato de la 003 con las pruebas añadidas durante la implementación. Exigir al menos 90 % de cobertura global y por paquete o carpeta, cero alertas altas o críticas y ausencia de secretos. Conservar evidencia por escenario en `specs/003-inscripcion-revision/evidencia/`. Los resultados de la 002 no sustituyen las mediciones propias.
