# Research: Proceso, oferta de plazas y padrón de postulantes

Decisiones técnicas de la funcionalidad 001. Las que marcan **(base)** se heredan en las demás
funcionalidades. Punto de partida: la arquitectura candidata de `arquitectura.docx` y
`Arquitectura-SERUMS-HA-4k.drawio`, tomada como insumo y no como decisión.

No quedan puntos "NEEDS CLARIFICATION" en el contexto técnico.

**Actualización 2026-11-20**: se añaden R-17 a R-23 para las clarificaciones de la especificación
(doble carga del padrón, registro de archivos, corrección por resolución, rol Auditor, página
pública de huellas e incidentes de integridad) y se ajustan R-06, R-11 y R-12. Tras el análisis de
consistencia se añaden R-24 (cifrado de los datos guardados) y R-25 (protección contra abuso).

---

## R-01 Lenguaje de la API (base)

- **Decision**: Go 1.26, con la biblioteca estándar `net/http` para las rutas.
- **Rationale**: un binario por servidor y poco consumo de memoria, importante en servidores
  gratuitos de 1 a 6 GB. Su modelo de concurrencia sirve para los 4 000 usuarios en vivo de la
  sala (005) sin cambiar de lenguaje. El enrutador de la biblioteca estándar ya admite métodos y
  parámetros en la ruta, así que no hace falta un framework (principio V).
- **Alternatives considered**: Java con Spring Boot (más memoria por instancia y arranque más
  lento); Node.js con NestJS (un solo lenguaje en todo el proyecto, pero menos holgura para miles de
  conexiones abiertas); Python con FastAPI (más lento con muchas conexiones a la vez).

## R-02 Aplicación web y sesión (base)

- **Decision**: aplicación de una sola página en React 19 con TypeScript y Vite. La API en Go hace
  de intermediario de sesión (patrón BFF): realiza el inicio de sesión con Keycloak, guarda los
  tokens en el servidor y entrega al navegador solo una cookie `HttpOnly`, `Secure` y
  `SameSite=Strict`. Las sesiones se guardan en PostgreSQL para que cualquier instancia de la API
  las atienda.
- **Rationale**: ningún token queda al alcance de un script en el navegador, que es la
  recomendación actual para aplicaciones de una sola página. Guardar la sesión en la base mantiene
  la API sin estado (principio II).
- **Alternatives considered**: tokens en el navegador (expuestos a robo por un script malicioso);
  páginas generadas en el servidor (menos adecuadas para el tablero en vivo de la 005).
- **Alcance en la 001**: inicio y cierre de sesión mínimos con usuarios de prueba, y cierre de la
  sesión tras 15 minutos sin peticiones (RNF-22): la tabla `sesion` guarda `ultimo_uso`, el
  middleware lo renueva y, vencido, borra la sesión y responde 401. El doble factor y la sesión
  única se especifican y construyen en la 002; la excepción de la sala de adjudicación, en la 005.

## R-03 Base de datos y acceso a datos (base)

- **Decision**: PostgreSQL 17. Acceso con `pgx` v5 y consultas SQL escritas a mano dentro del
  paquete Go que las usa, sin generador de código. Migraciones con `goose`.
- **Cambio durante la implementación (2026-11-21)**: el plan original generaba el código de acceso
  con `sqlc` a partir de archivos en `backend/db/queries/`. Se descartó al implementar la fase base
  y se registra aquí con aprobación del responsable del proyecto. Motivos:
  1. Las consultas que más importan no encajan en `sqlc`: el bloqueo `pg_advisory_xact_lock` de la
     auditoría encadenada, el `SELECT ... FOR UPDATE` con control de versión del proceso y los
     listados con filtros y orden variables. Con `sqlc` el proyecto quedaría mixto.
  2. La ventaja principal de `sqlc` (detectar una consulta rota contra el esquema) ya la cubren
     las pruebas de integración, que corren cada consulta contra PostgreSQL 17 real con las
     migraciones aplicadas (testcontainers).
  3. Evita una herramienta y un paso de generación más en el entorno local y en CI (principio V).
- **Consecuencia**: cada paquete de `backend/internal/` contiene sus consultas como constantes
  junto a la función que las ejecuta. Toda consulta que la API ejecute debe estar cubierta por al
  menos una prueba de integración o de contrato contra PostgreSQL real.
- **Rationale**: la integridad de la oferta, el padrón y luego la adjudicación depende de
  transacciones y restricciones en la base. El SQL explícito facilita revisar qué hace cada
  consulta. PostgreSQL 17 tiene replicación madura con Patroni, que se usará para la alta
  disponibilidad.
- **Alternatives considered**: `sqlc` (ver el cambio anterior); un ORM (oculta las consultas y los
  bloqueos, que aquí importan);
  MySQL (menos opciones para restricciones y tipos); PostgreSQL 18 (más reciente; se prefiere la
  versión con más tiempo en producción).

## R-04 Reglas del proceso como parámetros versionados

- **Decision**: la configuración de un proceso es una versión inmutable con una lista de reglas
  `{clave, valor, norma}`. Las claves y el tipo de cada valor están en un catálogo del sistema
  (por ejemplo `peso_evaluacion`, `intentos_por_turno`). Cada cambio crea una versión nueva con
  autor, fecha y motivo; la vigente es la de número mayor.
- **Rationale**: cumple RN-002, RN-003 y RN-015 y permite un proceso nuevo sin cambiar código
  (RNF-13). Validar el tipo de cada clave evita valores sin sentido (por ejemplo, pesos que no
  suman 1).
- **Cronograma (2026-11-21)**: los hitos salen de un catálogo del sistema, `hito_catalogo`,
  sembrado desde `db/seed/hitos_cronograma.csv` con las 26 actividades del cronograma externo del
  Proceso SERUMS 2026-II del Equipo Técnico Nacional SERUMS (RN-048). Son obligatorias las 17 de
  convocatoria, inscripción y adjudicación; las de una fase de adjudicación, solo si esa fase está
  en `fases`. Las 9 de inicio e inducción son opcionales, porque ocurren fuera del sistema. Cada
  proceso registra sus propias fechas; un hito fuera del catálogo se rechaza. Si un cronograma
  futuro añade una actividad, se agrega una fila al catálogo sin cambiar código (RNF-13).
- **Alternatives considered**: una columna por regla (cada regla nueva exige cambiar la base);
  JSON libre sin catálogo (sin validación); hitos con texto libre (no se sabe si el cronograma
  está completo y la 003 y la 004 no encuentran sus fechas); una lista fija en el código (no
  queda trazada a la fuente y exige cambiar código si el cronograma cambia).

## R-05 Procesamiento de las cargas

- **Decision**: la carga es síncrona. La API lee el archivo completo en memoria, valida todas las
  filas, y solo si no hay errores inserta todo en una transacción con `COPY`. Si hay errores, no
  inserta ninguna fila de datos; solo registra la carga rechazada y su reporte.
- **Rationale**: 40 000 filas se validan en segundos, muy por debajo de los 2 minutos de SC-003, y
  del límite de 100 s de una petición a través de Cloudflare. Una transacción garantiza "todo o
  nada" (RN-014) y que una carga interrumpida no deje rastros parciales.
- **Alternatives considered**: procesamiento en segundo plano con cola (más componentes sin
  necesidad, contra el principio V); insertar fila por fila (más lento y con riesgo de cargas
  parciales).

## R-06 Dónde se guardan los archivos cargados

- **Decision**: el archivo original se guarda en PostgreSQL (`bytea`) junto con su SHA-256, ligado a
  la carga, sea cual sea su estado (RN-029). Lo mismo para el documento de cada resolución de
  corrección (R-19). Un archivo que supera el tamaño máximo no se guarda: solo sus metadatos.
- **Rationale**: son pocos archivos de hasta 20 MB por proceso. En la base se respaldan y se
  replican con todo lo demás, sin añadir otro servicio.
- **Alternatives considered**: almacenamiento de objetos (Cloudflare R2): se usará para los
  documentos de los postulantes en la 003, donde sí hay miles de archivos.

## R-07 Lectura segura de archivos (SR-01)

- **Decision**: se aceptan `.xlsx` y `.csv` (UTF-8). Antes de procesar se verifica:
  1. Tamaño ≤ 20 MB, cortando la lectura al llegar al límite. Las rutas de carga no usan el límite
     general de cuerpo de la API: leen el multipart con su propio corte, de modo que un archivo
     mayor se registra como carga `RECHAZADA` con `ARCHIVO_DEMASIADO_GRANDE`, solo con sus
     metadatos (nombre y tamaño declarado o leído hasta el corte), y la API responde `413`
     (RN-029).
  2. El tipo real por su contenido (firma del archivo), no por la extensión.
  3. En `.xlsx`, límites de descompresión con las opciones `UnzipSizeLimit` y
     `UnzipXMLSizeLimit` de `excelize`, para frenar archivos comprimidos maliciosos.
  4. Hasta 100 000 filas y las columnas exactas de la plantilla.
  5. Las macros, fórmulas e imágenes se ignoran: solo se leen valores de texto.
- **Antivirus (2026-12-05, RNF-10, FR-083)**: los archivos originales sí se vuelven a entregar
  (descargas de RN-039 y documento de la resolución), así que cada archivo subido se analiza con
  `clamd` (ClamAV, protocolo INSTREAM) al recibirlo:
  1. Infectado: la carga queda `RECHAZADA` con `ARCHIVO_INFECTADO` y no se procesa.
  2. Limpio: `analisis_antivirus = LIMPIO`.
  3. `clamd` no responde: la carga sigue su curso (el antivirus no entra en la ruta crítica,
     principio II) y queda `PENDIENTE`; una tarea periódica vuelve a analizarla.
  La descarga solo se permite con `LIMPIO`; si no, `409 ARCHIVO_SIN_ANALIZAR`. Es gratuito, ya
  figura en la arquitectura y en local corre como un contenedor más.
- **Rationale**: cubre FR-035, FR-036, FR-083 y RN-024. Leer solo valores de texto protege al
  sistema; el antivirus protege a quien descarga el archivo original.
- **Alternatives considered**: aceptar también `.xls` antiguo (formato binario con más superficie de
  ataque y menos bibliotecas seguras).

## R-08 Reporte de errores (FR-012, FR-037, SR-02)

- **Decision**: el reporte es un `.csv` UTF-8 con marca de orden de bytes (para que Excel muestre
  bien las tildes), con columnas `fila`, `columna`, `valor`, `motivo`. Toda celda que empiece con
  `=`, `+`, `-`, `@`, tabulación o retorno de carro se antepone con un apóstrofo.
- **Rationale**: es la recomendación de OWASP contra la inyección de fórmulas en archivos CSV. Los
  motivos están en español simple para que una persona sin conocimientos técnicos corrija el
  archivo (SC-009).
- **Alternatives considered**: reporte `.xlsx` (más pesado de generar y con el mismo riesgo si se
  escriben fórmulas por error).

## R-09 Concurrencia e idempotencia

- **Decision**: cada carga, aprobación o cierre bloquea la fila del proceso (`SELECT … FOR UPDATE`)
  y compara el número de versión que el usuario estaba viendo. Si cambió, responde `409` y la
  persona debe revisar la versión vigente. Las operaciones que cambian estado aceptan la cabecera
  `Idempotency-Key`: si llega dos veces, se devuelve el mismo resultado sin repetir la operación.
- **Rationale**: resuelve el caso de dos administradores cargando a la vez y el de aprobar una
  oferta ya reemplazada (Edge Cases), y cumple el principio I sobre reintentos.
- **Alternatives considered**: bloqueo por aplicación con un servicio externo (otro componente);
  "el último gana" (pierde trabajo sin avisar).

## R-10 Registro de auditoría (FR-030, SR-09, RNF-12)

- **Decision**: tabla de solo inserción. Cada entrada guarda quién, qué, cuándo, sobre qué elemento,
  desde qué dirección IP y el resultado (permitido o rechazado), más el SHA-256 de la entrada
  anterior: forman una cadena. El usuario de base que usa la API no tiene permiso de `UPDATE` ni
  `DELETE` sobre la tabla, y un disparador rechaza ambos por si acaso. La auditoría se escribe en la
  misma transacción que la acción.
- **Rationale**: si alguien modifica o borra una entrada, la cadena deja de cuadrar y se detecta. Los
  intentos rechazados también se registran (escenarios de las historias 1 y 5).
- **Alternatives considered**: solo registros técnicos en archivos (se pueden editar y no están
  ligados a la transacción).

## R-11 Autorización (FR-016, FR-031, FR-033, SR-06, SR-07)

- **Decision**: la autorización se hace en la API para cada petición, con cuatro roles de Keycloak:
  `administrador_funcional`, `aprobador_digep`, `institucion_ofertante` y `auditor`. La institución
  lleva el atributo `institucion_id`, y toda consulta de esa persona se filtra por él en la propia
  consulta SQL. Las reglas de separación ("quien cargó no aprueba", "las dos cargas del padrón son
  de personas distintas", "quien solicita la reapertura no la confirma") se comprueban contra los
  autores guardados en la base, no contra la sesión. Todo lo no permitido explícitamente se niega.
  La matriz de permisos completa está en `data-model.md`.
- **Auditor (RN-039, RN-040)**: el middleware rechaza con `403 SOLO_LECTURA` cualquier método
  distinto de `GET` para una sesión cuyo único rol es `auditor`, antes de llegar a la lógica de
  negocio, con una sola excepción en una lista explícita: `POST /procesos/{id}/huellas/verificar`,
  que solo recalcula y compara. El Auditor no cambia datos: si la verificación detecta una
  alteración, el incidente y el cambio de estado los registra el usuario `sistema` (R-22), igual
  que si los detectara el verificador periódico. Así un error en un manejador no puede darle
  escritura.
- **Rationale**: el filtro dentro del SQL impide olvidar la restricción en una pantalla nueva.
- **Alternatives considered**: seguridad a nivel de fila de PostgreSQL (más difícil de probar y
  depurar para un equipo pequeño; queda como refuerzo posible).

## R-12 Huella de integridad (FR-028, FR-029, SR-05)

- **Decision**: al cerrar la preparación se calcula un SHA-256 por elemento (configuración, oferta y
  padrón) sobre una forma canónica: filas ordenadas por su clave, campos en orden fijo, texto
  normalizado en NFC y un separador fijo. Se guarda y se muestra. Verificar es recalcular y
  comparar.
- **Rationale**: la misma huella se obtiene siempre con los mismos datos, y cualquiera puede
  recalcularla con la forma canónica publicada en `data-model.md`.
- **Alternatives considered**: guardar la huella solo en la base (quien altera los datos puede
  alterar también la huella; por eso R-21 la publica fuera del sistema y firmada).
- **Snapshot para restaurar**: junto con cada huella se guarda la forma canónica comprimida del
  elemento congelado. Si alguien la altera, deja de dar la huella publicada y no se usa (R-22).

## R-13 Normalización de nombres y catálogos (RN-020, RN-019)

- **Decision**: para comparar, los nombres se pasan a mayúsculas, se quitan las tildes (dejando la
  Ñ), se recortan los espacios y se reducen los repetidos. Los establecimientos se identifican por
  su código RENIPRESS, no por su nombre. Los catálogos (instituciones, establecimientos, ubigeo,
  profesiones y grados de dificultad) se cargan con `cmd/seed` desde archivos públicos guardados
  en el repositorio.
- **Rationale**: evita duplicados por escritura y el caso del establecimiento que cambió de nombre.
  Tener los catálogos en la base cumple el principio II: no hay consultas externas.
- **Alternatives considered**: consultar el registro de establecimientos en línea (sistema externo
  en la ruta).

## R-14 Control de integridad del padrón (FR-022, SR-03)

- **Decision**: al subir el padrón, el administrador puede indicar el SHA-256 que entregó la entidad
  evaluadora. Si lo indica y no coincide con el del archivo, la carga se rechaza.
- **Rationale**: detecta un archivo alterado o equivocado con una herramienta que cualquiera puede
  repetir.
- **Alternatives considered**: firma digital del archivo (no hay convenio ni infraestructura de
  firma con la entidad evaluadora).

## R-15 Pruebas y análisis de seguridad en cada cambio (base)

- **Decision**: un flujo de GitHub Actions ejecuta en cada cambio: pruebas de Go y de la web,
  `govulncheck` y `npm audit` (RNF-21), `gosec` (RNF-18), `gitleaks` (RNF-20) y Playwright con
  `axe-core` (RNF-14). Antes de cada entrega se ejecuta además OWASP ZAP en modo básico contra el
  entorno local (RNF-18).
- **Rationale**: son herramientas gratuitas que dejan evidencia guardada de cada ejecución
  (principio VI).
- **Alternatives considered**: análisis manual antes de entregar (se olvida y no deja evidencia).

## R-16 Datos sintéticos (principio IV)

- **Decision**: `cmd/gen-datos` genera ofertas y padrones con documentos de identidad inventados, en
  la cantidad pedida y con errores sembrados de cada tipo, a partir de una semilla para que el
  resultado se pueda repetir. La oferta puede usar el archivo público oficial del MINSA.
- **Rationale**: permite medir SC-002 a SC-004 sin datos personales reales.
- **Alternatives considered**: datos reales anonimizados (siguen siendo datos personales y no hay
  autorización para usarlos).
- **Ampliación**: `gen-datos` también genera, para el mismo padrón, una segunda copia idéntica en
  otro orden de filas y una copia con diferencias sembradas, para probar la doble carga (R-17).

## R-17 Doble carga y comparación del padrón (FR-038 a FR-044, SR-04)

- **Decision**: el padrón en preparación es una `padron_version` que reúne dos cargas aceptadas.
  1. La primera carga válida crea la versión en `ESPERANDO_SEGUNDA_CARGA`.
  2. La segunda carga válida debe venir de otra persona (si no, `409 MISMA_PERSONA_DOBLE_CARGA`).
     Al aceptarla, el sistema compara ambas y la versión pasa a `PENDIENTE_APROBACION` con el
     resultado `coinciden` verdadero o falso.
  3. Mientras haya una versión en `PENDIENTE_APROBACION`, no se aceptan cargas nuevas
     (`409 PADRON_EN_REVISION`).
  4. Una carga con errores de validación no cuenta como una de las dos.
- **Comparación**: los registros de cada carga se guardan por separado (`postulante_habilitado`
  con su `carga_id`). Primero se compara la huella canónica de cada carga (R-12): si es igual, los
  conjuntos son idénticos sin importar el orden de las filas (RN-026). Si difiere, una consulta
  `FULL OUTER JOIN` por (`numero_documento`, `profesion_codigo`) lista cada diferencia: solo en la
  carga A, solo en la B, o mismo registro con valores distintos (indicando qué campos). Las
  diferencias se guardan en `comparacion_diferencia` para mostrarlas al Aprobador (FR-040).
- **Decisión del Aprobador**: aprobar exige `coinciden = true` y que el Aprobador no sea autor de
  ninguna de las dos cargas (RN-027). Rechazar exige un motivo y deja la versión y sus dos cargas en
  `NO_APROBADO` (RN-028). Al aprobar, los registros oficiales son los de la carga A, idénticos a
  los de la B.
- **Qué cuenta como igual (2026-11-21)**: la nota se compara por su valor numérico; los nombres,
  los apellidos, el tipo de documento y `nacio_en_extranjero`, tal como vienen, sin normalizar
  (RN-026). Ambas copias salen del mismo archivo de la entidad evaluadora, así que una diferencia
  de escritura es una diferencia real.
- **Rationale**: 80 000 filas en total se comparan en segundos dentro de PostgreSQL. Guardar ambas
  cargas permite mostrar exactamente qué difiere y deja evidencia de lo que subió cada persona.
- **Alternatives considered**: comparar solo las huellas de los archivos (dos archivos con las
  mismas filas en otro orden darían "no coinciden"); comparar en memoria en Go (más código y no
  aprovecha los índices).

## R-18 Registro de archivos y descargas (FR-045 a FR-047, FR-064 a FR-066, SR-08)

- **Decision**: cada intento de carga crea una fila en `carga` con su `estado`:
  - `RECHAZADA`: no pasó los controles del archivo completo (formato, tamaño, columnas, huella
    declarada, proceso congelado, misma persona);
  - `CON_ERRORES`: el archivo es legible pero tiene filas inválidas;
  - `ACEPTADA`: válida, a la espera de decisión;
  - `APROBADA` o `NO_APROBADA`: tras la decisión del Aprobador, o `NO_APROBADA` con el motivo
    "reemplazada" si otra carga la sustituyó antes de decidirse.
- **Orden de los controles**: los controles del proceso y del autor (proceso congelado, elemento
  no autorizado, misma persona, padrón en revisión) se hacen antes de insertar la carga, en una
  transacción corta que bloquea el proceso. Si rechazan, la carga `RECHAZADA` y su auditoría se
  registran en una transacción propia que se confirma. Si el archivo es válido, la transacción
  principal repite el bloqueo y los controles, porque el estado pudo cambiar mientras se validaba;
  así nunca queda una carga `ACEPTADA` huérfana y ningún rechazo se pierde al revertir.
- **Descarga**: `GET /cargas/{id}/archivo` aplica la matriz de RN-039 (padrón: Aprobador y Auditor;
  oferta: además el Administrador). Cada descarga, permitida o rechazada, se audita en la misma
  transacción que la lectura (RN-041). La respuesta va con `Content-Disposition: attachment`,
  `Content-Type: application/octet-stream` y `X-Content-Type-Options: nosniff`, para que el
  navegador nunca la abra dentro de la aplicación.
- **Rationale**: el registro completo cubre SC-011; auditar cada descarga cubre SC-014.
- **Alternatives considered**: guardar solo las cargas aceptadas (se pierde la evidencia de los
  intentos con errores, que es lo que pidió el usuario).

## R-19 Corrección por resolución y control del alcance (FR-048 a FR-063, SR-10)

- **Decision**:
  1. **Resolución**: se registra con número (único en el sistema), fecha, tipo, motivo, documento
     PDF (máximo 10 MB, verificado por su firma `%PDF-`) y su SHA-256, y el **alcance**: una lista
     de cambios `{elemento, clave, accion}`. La clave identifica el registro: plaza
     `codigo_renipress|profesion|modalidad`, postulante `numero_documento|profesion`, regla `clave`
     e hito `hito`. La acción es `AGREGAR`, `MODIFICAR` o `RETIRAR`.
  2. **Reapertura**: el Administrador la solicita (`SOLICITADA`). El Aprobador ve el alcance junto
     al documento y la confirma (`CONFIRMADA`) o la rechaza con un motivo (`RECHAZADA`; la
     resolución puede corregirse y presentarse de nuevo). Quien la solicitó no puede confirmarla.
     Un proceso tiene como máximo una reapertura `SOLICITADA` (`409 REAPERTURA_PENDIENTE`, RN-050).
     **Cancelación (RN-051)**: con la reapertura `CONFIRMADA`, un Aprobador puede cancelarla con
     motivo y documento PDF; las versiones creadas en la corrección pasan a `REEMPLAZADA`, se
     restituyen como vigentes las versiones congeladas del último cierre (versiones nuevas con
     `origen = RESTAURACION` que copian las congeladas), el proceso vuelve a
     `LISTO_PARA_CONVOCAR` con las huellas de ese cierre y la reapertura queda `CANCELADA`, sin
     publicar una fila nueva.
     Una resolución solo tiene una reapertura no rechazada (índice único parcial, RN-034). Solo se
     reabre desde `LISTO_PARA_CONVOCAR`; los estados que añada la 003 al abrir la inscripción lo
     impiden por sí solos (RN-033, R-23).
  3. **Inmutabilidad**: al confirmarse, un disparador impide cambiar el documento, su huella y el
     alcance (RN-038).
  4. **Desbloqueo**: el proceso pasa a `EN_CORRECCION`. Solo se aceptan cargas o cambios de los
     elementos que aparecen en el alcance; los demás se rechazan con `ELEMENTO_NO_AUTORIZADO`. Se
     corrige con los flujos normales: oferta con aprobación, padrón con doble carga y aprobación.
  5. **Comparación al cerrar**: al volver a marcar el proceso como listo, el sistema calcula las
     diferencias entre la versión congelada y la corregida de cada elemento, con las mismas claves
     del alcance. El conjunto `{elemento, clave, accion}` resultante debe ser **igual** al alcance.
     Si sobra un cambio responde `422 CAMBIO_FUERA_DE_ALCANCE`; si falta uno,
     `422 CAMBIO_DECLARADO_FALTANTE`. En ambos casos devuelve el informe y audita el intento. Si
     coinciden, guarda el informe de cambios, calcula las huellas nuevas ligadas a la reapertura y
     encola una fila pública `CORRECCION` (R-21).
  6. **Vista previa**: la misma comparación se puede consultar antes de cerrar, para que el
     administrador vea qué falta o qué sobra.
- **Rationale**: el sistema no puede leer el PDF, así que el alcance estructurado es el puente: una
  persona distinta comprueba que coincide con el documento y, desde ahí, la comparación automática
  hace cumplir exactamente lo autorizado.
- **Alternatives considered**: alcance solo por elemento ("corrige el padrón", que permitiría
  cambiar cualquier registro del padrón); edición registro por registro durante la corrección (otro
  flujo distinto de la carga, más código y sin la doble carga).

## R-20 Rol Auditor (FR-064, FR-065)

- **Decision**: rol `auditor` en Keycloak, de solo lectura (R-11). Ve la auditoría, el registro de
  archivos, las resoluciones, las reaperturas, los informes de cambios y los incidentes; descarga
  archivos de oferta y de padrón; recibe los avisos de incidentes (R-22).
- **Rationale**: aplica el mínimo privilegio y da al control interno una vista completa sin poder
  alterar nada.
- **Alternatives considered**: reutilizar el rol de Aprobador con permisos de lectura (mezcla
  funciones de decisión y de control).

## R-21 Página pública de huellas (FR-067 a FR-070, FR-078, SR-11, SR-12, SR-13)

- **Decision**:
  1. **Qué se publica**: una fila por evento, de tipo `CIERRE`, `CORRECCION`, `INCIDENTE` o
     `INCIDENTE_RESUELTO`, con proceso, número de secuencia, fecha, las huellas de los tres
     elementos completos y, si corresponde, el número de resolución. Nunca huellas de registros
     individuales ni datos personales (RN-042).
  2. **Encadenada y firmada**: cada fila lleva el SHA-256 de la fila anterior del mismo proceso y
     una firma Ed25519 (biblioteca estándar de Go, `crypto/ed25519`) sobre su JSON canónico. La
     clave privada llega a la API como secreto del entorno, nunca en el repositorio (RNF-20); la
     clave pública se publica en la página.
  3. **Dónde**: un repositorio público de GitHub con un archivo JSON por proceso y una página HTML
     estática, desplegada en Cloudflare Pages (plan gratuito). El historial de Git es la copia
     externa (RN-043): reescribirlo deja rastro en cualquier copia del repositorio.
  4. **Cómo se envía**: patrón *outbox*. La fila se inserta en `publicacion` en la misma
     transacción que el cierre; un proceso en segundo plano de la API la sube al repositorio con
     un token de GitHub limitado a ese repositorio, y reintenta hasta lograrlo. El cierre no
     depende de que GitHub responda (principio II).
  5. **Protección**: la página es estática, sin formularios ni base de datos; Cloudflare la sirve
     desde caché y limita las peticiones (RNF-19). Cabeceras en el archivo `_headers`: HSTS, CSP
     `default-src 'self'`, `frame-ancestors 'none'` y `X-Content-Type-Options: nosniff`. Al estar
     separada de la API, una saturación de la página no afecta al sistema (SR-12, SC-017).
  6. **Verificación por terceros**: cualquiera verifica una fila con la clave pública usando
     OpenSSL; el procedimiento está en `contracts/pagina-publica-huellas.md`.
- **Rationale**: cumple la decisión del usuario con USD 0, sin servicios propios que mantener, y
  deja una referencia que nadie puede cambiar en silencio.
- **Alternatives considered**: una ruta pública en la misma API (comparte recursos con el sistema y
  lo expone a saturación); registrar las huellas en una cadena de bloques (dependencia externa y
  posible costo); sellado de tiempo RFC 3161 con un servicio gratuito (mejora posible, no
  imprescindible teniendo el historial público de Git).

## R-22 Verificación periódica e incidentes de integridad (FR-071 a FR-077, SR-11, SR-14)

- **Decision**:
  1. **Verificación periódica**: cada 15 minutos (SC-016 pide menos de 1 hora) un proceso en
     segundo plano recalcula las huellas de todo proceso congelado y las compara con las de la
     base y con las de la copia pública. Lo ejecuta una sola instancia de la API, la que obtiene
     un bloqueo consultivo de PostgreSQL (`pg_try_advisory_lock`). Si la copia pública no
     responde, se registra una advertencia técnica, no un incidente.
  2. **Verificación obligatoria**: el paquete `integridad` ofrece `VerificarAntesDe(paso)`. En la
     001 se usa antes de confirmar una reapertura y antes de volver a cerrar. Las funcionalidades
     003 a 005 deben llamarla antes de abrir la inscripción, publicar el orden de mérito y abrir
     cada sesión de adjudicación (RN-044); su prueba de contrato queda aquí.
  3. **Incidente**: si una huella no coincide, en una sola transacción el proceso pasa a
     `INTEGRIDAD_COMPROMETIDA` (guardando el estado previo), se crea el `incidente` con la forma
     canónica actual como evidencia, se audita, se crean los avisos para el Auditor y el Aprobador
     y se encola la fila pública `INCIDENTE`. En ese estado la API rechaza toda operación que
     cambie el proceso (`409 INTEGRIDAD_COMPROMETIDA`).
  4. **Avisos**: dentro de la aplicación (tabla `aviso`, mostrada al iniciar sesión y en una
     bandeja). El correo electrónico queda fuera de esta funcionalidad.
  5. **Restauración sin adjudicaciones (RN-046)**: la ordena el Aprobador. El sistema busca una
     fuente cuya forma canónica dé exactamente la huella publicada, en este orden: el snapshot
     guardado con la huella (R-12) y el archivo original de la carga aprobada, procesado de nuevo.
     Restaura creando versiones nuevas con `origen = RESTAURACION`; nada se borra y la evidencia
     queda en el incidente. El padrón restaurado se apoya en una carga técnica (autor `sistema`,
     `origen = RESTAURACION`) y se registra un cierre nuevo de `huella`, con los mismos valores
     publicados, que apunta a las versiones restauradas; así la siguiente verificación compara
     contra ellas y no contra la versión alterada. Si ninguna fuente da la huella publicada, el incidente queda a la
     espera de una restauración desde el respaldo cifrado, un procedimiento manual que se
     documenta en la 005.
  6. **Con adjudicaciones (RN-047)**: el paquete expone una interfaz `Adjudicaciones` que la 005
     implementará; en la 001 siempre responde "no hay". Si las hay, la API rechaza la restauración
     (`409 HAY_ADJUDICACIONES`) y el informe de impacto lista los registros alterados y las
     adjudicaciones que dependen de ellos. El proceso solo se reanuda registrando en el incidente
     una resolución de la DIGEP.
- **Rationale**: detectar antes de cada paso de no retorno evita adjudicar con datos alterados, el
  caso que más perjudica a los postulantes.
- **Alternatives considered**: verificar solo bajo demanda (una alteración podría pasar inadvertida
  durante días); un servicio externo de tareas programadas (otro componente; el bloqueo consultivo
  basta).

## R-23 Estados del proceso en la 001

- **Decision**: `EN_PREPARACION`, `LISTO_PARA_CONVOCAR`, `EN_CORRECCION` e
  `INTEGRIDAD_COMPROMETIDA`; las transiciones están en `data-model.md`. Las funcionalidades
  siguientes añaden los estados posteriores, y desde ellos no existe transición a `EN_CORRECCION`.
- **Rationale**: la regla "no se reabre después de abierta la inscripción" queda garantizada por la
  máquina de estados, sin depender de fechas.
- **Alternatives considered**: comparar con la fecha de inicio de la inscripción en el cronograma
  (una fecha mal cargada abriría o cerraría la puerta por error).

## R-24 Cifrado de los datos guardados (RNF-17, principio VII)

- **Decision**: cifrado mixto.
  1. **En la aplicación**: `carga.contenido`, `huella.snapshot`, `incidente.evidencia` y
     `resolucion.documento` se guardan cifrados con AES-256-GCM (biblioteca estándar de Go). Cada
     valor lleva 1 byte de versión, el identificador de la clave (`clave_id`), un nonce aleatorio de
     12 bytes y el texto cifrado. La clave llega como secreto del entorno (`CIFRADO_CLAVE_DATOS`,
     32 bytes en base64), nunca en el repositorio (RNF-20). Guardar el `clave_id` permite rotar la
     clave sin perder lo anterior.
  2. **Huellas**: el SHA-256 de cada archivo y las huellas de integridad se calculan sobre el texto
     en claro, así la huella publicada no depende de la clave.
  3. **Filas del padrón** (`postulante_habilitado`): no llevan cifrado propio. Las protege el
     cifrado de disco del proveedor de base de datos y las copias de respaldo cifradas, que se
     definen y demuestran en la 005. La excepción está justificada en *Complexity Tracking* del plan.
- **Rationale**: los archivos se leen siempre completos, así que cifrarlos cuesta poco y cubre lo
  que más datos personales concentra (padrones originales, snapshots y evidencia). Las filas del
  padrón, en cambio, necesitan sus valores en claro para el cruce por documento y profesión
  (R-17), la restricción de duplicados (RN-023) y la detección de notas distintas.
- **Alternatives considered**: cifrar también cada campo personal del padrón (exige columnas
  adicionales con un hash o cifrado determinista para comparar y validar, y rehacer la comparación;
  complejidad contra el principio V); diferir todo el cifrado a la 005 (incumple RNF-17, que el plan
  declara aplicable a la 001).

## R-25 Protección contra abuso (RNF-19, principio VII)

- **Decision**:
  1. **Inicio de sesión**: protección de fuerza bruta de Keycloak (`bruteForceProtected`, bloqueo
     temporal tras 5 intentos fallidos, espera creciente de hasta 15 minutos). No requiere código.
  2. **Límite de peticiones en la API**: un middleware con `golang.org/x/time/rate` limita por
     usuario de sesión (20 peticiones por segundo en general y 5 cargas de archivo por minuto) y
     por dirección IP antes de autenticar (30 peticiones por segundo). Al superarlo responde
     `429 LIMITE_EXCEDIDO` con `Retry-After`. Los límites son configurables por entorno.
- **Rationale**: el exceso de un usuario o de un origen no afecta a los demás (RNF-19) y no añade
  ningún componente.
- **Restricción reconocida**: el límite vive en la memoria de cada instancia de la API, así que con
  varias instancias es aproximado. El límite global lo pone Cloudflare delante de la API, y eso se
  planifica en la 005.
- **Alternatives considered**: contadores en PostgreSQL (cada petición escribe en la base, carga
  innecesaria); un servicio de caché compartido (otro componente, contra el principio V).
