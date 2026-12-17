# Guía de validación de la 003

Los recorridos locales usan datos sintéticos. La tabla de aceptación incluye escenarios para los que aún faltan funciones o infraestructura. Registrar el resultado observado de cada ensayo.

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

## Probar el borrador local

Aplicar las migraciones de la rama en la base aislada. Crear una cuenta sintética de Keycloak con el rol de reino `postulante` y asociar su nombre de usuario a un documento sintético del padrón aprobado. Con el usuario dueño del esquema, insertar esa asociación en `identidad_postulante` con `usuario`, `tipo_documento` y `numero_documento`. La API solo lee las asociaciones y el navegador nunca elige a qué documento pertenece la sesión.

En un proceso con la inscripción abierta, iniciar sesión como ese postulante y abrir `/inscripcion/<UUID-del-proceso>`. Comprobar que solo aparecen las profesiones del titular y que el documento se muestra enmascarado. Elegir profesión, ingresar correo o celular sintéticos y guardar. Recargar la página y verificar que el borrador conserva los datos. Probar la misma ruta con otra cuenta y comprobar que no puede leer el perfil ni el borrador del titular.
## Probar los PDF y el cargo en local

Configurar tres variables en el entorno del backend. Usar dos directorios privados absolutos distintos para `INSCRIPCION_PDF_COPIA_1` e `INSCRIPCION_PDF_COPIA_2`. Generar una semilla aleatoria de 32 bytes en base64 para `INSCRIPCION_CARGO_SEMILLA` y guardarla en el archivo de entorno local ignorado por Git. Mantenerla entre reinicios. Usar una clave distinta de la empleada para la página pública. Arrancar ClamAV y comprobar su disponibilidad antes de cargar archivos.

Como postulante sintético, guardar el borrador con un correo de prueba, cargar colegiatura y PPP como PDF de hasta 1 MB decimal y esperar la validación de ambos. Marcar por separado la declaración de veracidad y la autorización del correo. Confirmar la inscripción, descargar el cargo y recargar la pantalla para comprobar que conserva el identificador y la hora. El cargo incorpora una firma Ed25519 académica sobre sus datos y las huellas de los PDF.

Los dos directorios simulan los proveedores durante la prueba. Las integraciones con R2 y B2 se prueban cuando estén configuradas. Si el antivirus no responde, la carga local devuelve un error recuperable y se vuelve a intentar desde la pantalla.
## Probar la revisión documental en local

Usar el reino de desarrollo con las cuentas sintéticas `revisor1`, `revisor2` y `revisor3`. Si Keycloak ya tenía el reino, configurar estas cuentas y el rol de revisor en ese entorno aislado. Como dueño del esquema ejecutar `INSERT INTO revisor_inscripcion (usuario) VALUES ('revisor1'), ('revisor2'), ('revisor3') ON CONFLICT DO NOTHING`. La habilitación en la base de datos complementa el rol que entrega Keycloak.

Con expedientes confirmados y el hito de revisión inicial en curso, entrar como Revisor y abrir el proceso desde el tablero. Descargar los dos PDF, marcar cada uno como conforme u observado y usar una causal y una explicación cuando corresponda. Repetir el intento de devolución con una sola revisión para comprobar que se bloquea. Tras devolver con ambos documentos revisados, entrar como postulante y consultar la observación y la ventana común. La devolución se registra en el expediente. La API registra un aviso en la misma transacción y simula su entrega al correo autorizado en un buzón cifrado local.

Desde el último paso del proceso, el Administrador puede gestionar asignaciones. Reasignar con un motivo y comprobar que el revisor anterior pierde el acceso. Con los dos directorios documentales locales, hacer la prueba de descarga ante la indisponibilidad de una sola copia. Las huellas se cotejan antes de entregar el archivo.
## Probar verificaciones simuladas y dictamen

En el entorno de desarrollo, asignar `INSCRIPCION_VERIFICACIONES_SIMULADAS=true` al backend y reiniciarlo. Como dueño del esquema, cargar respuestas para un usuario sintético ya registrado en `identidad_postulante`, sustituyendo el usuario del ejemplo.

```sql
INSERT INTO respuesta_simulada_inscripcion (usuario, fuente, resultado)
SELECT 'postulante-de-prueba', fuente, 'FAVORABLE'
FROM unnest(ARRAY['identidad', 'título', 'colegiatura', 'antecedentes', 'impedimentos']) AS fuente
ON CONFLICT (usuario, fuente) DO UPDATE SET resultado = EXCLUDED.resultado;
```

Para simular una caída, dejar una fuente sin fila o configurarla como `INDISPONIBLE` antes de confirmar un expediente nuevo. Confirmar que se emite el cargo, que la consulta sigue pendiente y que no se puede declarar Apto. Cambiar esa respuesta a `FAVORABLE` y esperar el reintento, que se espacia hasta cinco minutos. Actualizar la bandeja, marcar ambos PDF conformes y registrar el PPP acreditado para emitir Apto. El titular puede consultar el dictamen y conservar su cargo inicial.

Ensayar el impedimento con dos expedientes de prueba nuevos. Una respuesta `IMPEDIMENTO` disponible antes de la confirmación bloquea la emisión del cargo. Si se carga después de emitir el cargo y antes de resolver la consulta pendiente, el revisor puede emitir No apto con fundamento cuando el cronograma admita el dictamen. Las respuestas ya resueltas permanecen registradas.

## Completar la subsanación y el cierre en local

Aplicar las migraciones hasta `00020_subsanacion_cierre.sql`. Durante la ventana de subsanación, volver a abrir el expediente como titular. Guardar los reemplazos de los PDF observados y confirmar el conjunto. Se puede consultar el cargo inicial y descargar la constancia de subsanación por separado. Los mensajes de prueba quedan cifrados en `aviso_inscripcion`. Para verificar los intentos, consultar únicamente `evento`, `intentos` y `enviado_en`.

Al terminar la ventana, abrir el expediente subsanado como revisor y evaluar los PDF vigentes antes de la publicación definitiva. Registrar el PPP para Apto o fundamentar la corrección insuficiente. Si el postulante dejó vencer la ventana, registrar la causal de vencimiento en la bandeja de observados.

Como administrador, abrir el último paso del proceso y pulsar **Actualizar totales**. Al terminar la inscripción y resolverse todas las verificaciones y dictámenes, confirmar **Cerrar revisión**. La operación genera una entrega interna para la 004 que se consulta con `EntregaParaMerito` por proceso y versión. La entrega incluye solo aptos.

Para reproducir el recorrido automatizado desde `backend` con Docker activo, ejecutar `go test ./internal/inscripcion/postgres -run TestPDFDosCopiasYCargoUnico -count=1`.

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

El prototipo usa tres VM de una única cuenta OCI. Para reproducir el ensayo aislado sin detener el servicio, seguir la [validación](evidencia/validacion.md). El escenario multicuenta siguiente queda como referencia de la arquitectura original.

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
