# Decisiones de diseño de la 003

Propuestas para revisión del plan del 16 de diciembre de 2026. Basadas en la [especificación aprobada](spec.md), la 002 en e9073aa y la [constitución 1.2.0](../../.specify/memory/constitution.md).

## R1. Apertura, correcciones y fechas · FR-001 a FR-003

**Decisión.** Registrar una apertura única vinculada a las versiones congeladas. El estado base de la 001 permanece bajo control de proceso e integridad. Prohibir solicitudes y confirmaciones de reapertura desde la apertura efectiva, incluidas las iniciadas antes. Verificar las huellas al abrir bajo la misma exclusión que la corrección. Una discrepancia debe confirmar el incidente aunque la apertura se deniegue.

**Motivo.** La [migración de proceso](../../backend/db/migrations/00004_proceso.sql) y el [repositorio de integridad](../../backend/internal/integridad/postgres/repositorio.go) dependen de los estados vigentes. El [catálogo real](../../backend/db/seed/hitos_cronograma.csv) ya exige revisión, publicación preliminar, subsanación y publicación final. Resuelve parte del supuesto S3. No hay un hito propio de dictamen final.

**Alternativas.** Ampliar los estados base obligaría a revisar la verificación periódica. Añadir fechas al proceso congelado invalidaría su huella. El responsable aprobó concluir la revisión inicial antes de la ventana común y efectuar la revisión final de los expedientes subsanados desde el cierre de la subsanación hasta el inicio de la publicación definitiva. La 003 toma ambos límites del cronograma congelado, sin añadir un hito. Validar el orden antes de abrir. Si falta un hito o no hay intervalo útil, informar el motivo y usar la corrección formal de la 001 antes de abrir. Si vence un hito con pendientes, conservarlos y bloquear la entrega parcial. El plazo previsto no produce dictámenes automáticos.

## R2. Identidad y confirmación · FR-003, FR-005, FR-008

**Decisión.** Vincular el sujeto autenticado a una identidad sintética verificada del proceso. Resolver la profesión contra la carga aprobada y reservar una inscripción por persona y proceso. Registrar con un solo commit la recepción, el sello de tiempo del servidor, el cargo firmado, la auditoría y el trabajo pendiente. Reutilizar el mecanismo de firma de la 001 con propósito y clave separados. La firma es académica.

**Motivo.** La [tabla del padrón](../../backend/db/migrations/00008_padron.sql) distingue profesiones y contiene nota, pero no PPP. El navegador no determina ni la identidad ni la hora. Una respuesta perdida no debe cambiar el desempate.

**Alternativas.** Una clave por cuenta o profesión permitiría duplicados. El [middleware de idempotencia](../../backend/internal/httpapi/idempotencia.go) por sí solo no resuelve confirmaciones simultáneas ni la pérdida de respuesta tras el commit. Para 003, autorizar primero y recuperar el resultado persistente del caso de uso, sin almacenar el PDF en la caché HTTP.

## R3. Custodia y capacidad · FR-006, FR-007, FR-010

**Decisión.** Por decisión del responsable, usar Cloudflare R2 Standard mediante un adaptador del backend para objetos privados de la prueba de concepto. Mantener credenciales fuera del cliente y del repositorio. Usar identificadores aleatorios inmutables, cifrado por versión mediante [plataforma](../../backend/internal/plataforma/cifrado.go) y una réplica cifrada y privada en Backblaze B2, en una cuenta independiente de Cloudflare. Confirmar la inscripción o la subsanación solo cuando todos los PDF de la recepción estén validados y ambos proveedores hayan confirmado la escritura de las mismas versiones. Si falta una copia, conservar el avance y reintentar la réplica. La confirmación se reintenta dentro del plazo aplicable. Una copia completada tras el cierre no autoriza un cargo ni cambia la hora original. Los documentos ya confirmados pueden leerse desde la copia disponible durante la caída de un proveedor. Validar tamaño, contenido y estructura con un lector PDF mantenido y acotado en recursos, rechazar contenido activo o cifrado no inspeccionable y exigir resultado limpio de [ClamAV](../../backend/internal/antivirus/antivirus.go). No basta la extensión. Mantener pendientes en cuarentena ante indisponibilidad. Orientación técnica de [OWASP sobre archivos](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html).

**Motivo.** La cuenta R2 ya está disponible. Para la demostración basta una muestra de expedientes sintéticos. Dimensionar el uso con el saldo mensual disponible según las [cuotas de R2 Standard](https://developers.cloudflare.com/r2/pricing/), incluidos temporales y reintentos. La prueba de cardinalidad del padrón se realiza sin generar un PDF por registro en R2. Los PDF sintéticos confirmados, incluidos los originales sustituidos, se conservan en R2 y B2 hasta completar la sustentación, dentro de las cuotas disponibles. Después, eliminar el conjunto del ensayo en ambos proveedores y conservar los resultados de validación y las huellas.

**Estimación teórica fuera de la demostración.** Un padrón de 40 000 personas con dos originales y dos sustituciones por persona implica hasta 160 000 versiones confirmadas. Con PPP de 1 000 000 bytes y límite de colegiatura C, el máximo teórico sería de 80 000 × (1 000 000 + C) bytes antes de réplicas, temporales y cifrado. Para C de 5 MB como ejemplo hipotético son 480 GB decimales. Medir espacio real y rechazar cargas sin reserva suficiente antes de aceptar bytes. Separar la prueba de cardinalidad del ensayo de capacidad física.

**Alternativas.** [R-06 de la 001](../001-proceso-oferta-padron/research.md) considera R2. No asumir capacidad gratuita suficiente ni contratar almacenamiento. Guardar todos los PDF dentro de PostgreSQL aumentaría las copias y el trabajo de restauración. Un volumen local sirve al entorno académico, pero por sí solo no demuestra disponibilidad ni recuperación regional. Exigir evidencia de redundancia antes de integrar.

**Réplica seleccionada.** Backblaze B2 ofrece objetos privados y una API compatible con S3, lo que permite reutilizar el adaptador con configuración y credenciales independientes. El backend coordina las copias y comprueba el digest de cada versión. Antes del ensayo, verificar los límites gratuitos de almacenamiento y descargas de la cuenta. Supabase Storage se evaluó como alternativa y su pausa por inactividad reduce su utilidad para esta demostración. [API de B2](https://www.backblaze.com/docs/cloud-storage-s3-compatible-api) · [Precios de B2](https://www.backblaze.com/cloud-storage/pricing) · [Plan gratuito de Supabase](https://supabase.com/pricing)

## R4. Consultas y avisos · FR-004, FR-012

**Decisión.** Cola persistente en PostgreSQL con reserva temporal de trabajo, caducidad y reintento automático con espera creciente acotada. Separar comprobaciones de identidad, título, colegiatura, historial y sanciones de los avisos simulados. El proceso de trabajo consume lotes pequeños sin mantener transacciones abiertas durante consultas. Aplicar [SKIP LOCKED de PostgreSQL 17](https://www.postgresql.org/docs/17/sql-select.html) solo para reclamar trabajo.

**Motivo.** Una caída no puede impedir el cargo si los demás requisitos se cumplen. La cola viaja en la misma transacción que el cambio que la origina. La reserva caducada permite recuperar trabajo tras una caída.

**Alternativas.** Descartamos un intermediario adicional por coste operativo y la cola en memoria por pérdida de trabajo. La opción manual de la [matriz](../../Cumplimiento-normativo-SERUMS.md) queda excluida por la quinta aclaración para consultas externas. Si vence la revisión final con verificaciones externas pendientes, avisar al Administrador funcional con el servicio afectado y la cantidad de expedientes pendientes. Conservar los cargos y seguir reintentando. Tras recibir la respuesta, permitir completar los dictámenes afectados aunque haya vencido el intervalo previsto. Registrar la demora, el aviso, la respuesta y el dictamen. El cierre conserva el cronograma original y espera a que no queden pendientes. El revisor sigue contrastando el PPP documental.

## R5. Reparto, subsanación y entrega · FR-009 a FR-013

**Decisión.** Serializar el reparto por proceso en una sección breve. Contar expedientes asignados sin dictamen, incluidos observados y pendientes de consulta. Desempatar por asignación más antigua y luego por identificador. Registrar la reasignación con motivo y conservar evidencias anteriores. Una única subsanación confirmada agrupa todos los reemplazos. La entrega versionada a la 004 es una lectura interna de datos congelados.

**Motivo.** Evita doble decisión y conserva el historial necesario para reconstruir la atención. El cierre independiente del orden de mérito permite repetir la entrega.

**Alternativas.** La bandeja libre contradice el reparto acordado. Un envío por documento consumiría oportunidades distintas. Calcular mérito aquí excede el alcance.

## R6. Acceso y experiencia · FR-014 a FR-016

**Decisión.** Incorporar roles explícitos al BFF y Keycloak, comprobar permisos sobre cada recurso y reutilizar los componentes de la 002. Mantener mensajes sobre documentos y plazos derivados del proceso. Conservar aviso académico y tres temas.

**Motivo.** El [catálogo de permisos](../../backend/internal/acceso/permisos.go) actual reconoce cuatro roles. Incluir nuevos roles en las autorizaciones generales de la 001 podría abrir funciones administrativas. Auditar las reglas por defecto y probar denegaciones cruzadas.

**Alternativas.** Un portal separado duplicaría autenticación y controles. El prototipo muestra revisión desde Administración, JPG y tres días individuales. Prevalecen el rol Revisor, el perfil PDF aprobado y la ventana común. Los cambios de apariencia requieren aprobación previa según RI-010.

## R7. Recuperación de PostgreSQL · RNF-05

**Despliegue actualizado.** El prototipo usa tres VM en una misma cuenta OCI. La separación por cuenta queda como referencia de diseño. Ver [validación](evidencia/validacion.md).

**Diseño original.** Adoptar la topología de tres nodos de la [arquitectura HA](../../Arquitectura-SERUMS-HA-4k.drawio) y el [documento de arquitectura](../../arquitectura.docx). El diseño prevé un primario y dos réplicas físicas en tres cuentas OCI Always Free de la misma región. Cada cuenta aloja una VM de aplicación con una instancia del backend y una VM de base de datos con su nodo PostgreSQL. Las cuentas se conectan por WireGuard. El diseño emplea Patroni para promoción automática, tres miembros de etcd con mayoría de dos y HAProxy para dirigir escrituras al primario vigente. Los diagramas indican PostgreSQL 16. Para la 003 se mantiene PostgreSQL 17, la versión base del repositorio. Ante un fallo, detectar automáticamente la pérdida del primario, comprobar su aislamiento, promover la réplica y redirigir el backend al nuevo nodo de escritura. Un fallo de comunicación entre nodos no demuestra por sí solo que el primario haya dejado de escribir. Si el mecanismo no puede garantizar un único nodo de escritura, suspender la promoción y las nuevas confirmaciones. Reincorporar el primario anterior solo después de reconciliarlo como réplica. Probar el quórum y el aislamiento efectivo del primario anterior antes de aceptar escrituras en el promovido.

**Replicación.** El diseño usa confirmación síncrona de al menos una réplica elegible, equivalente a ANY 1. Exigir la persistencia del WAL en esa réplica antes de confirmar las escrituras protegidas. Esto permite evaluar cero pérdida de cargos y constancias confirmados, a cambio de que una réplica inaccesible pueda bloquear esas escrituras. Medir la recuperación desde el fallo inducido hasta la primera escritura válida a través del backend y conciliar los expedientes, cargos, dictámenes y referencias a los PDF. Comparar los resultados con el objetivo de 30 s.

**Alcance.** Ensayar tanto la pérdida de una VM como el aislamiento de una cuenta OCI completa, incluido su backend y su nodo de base de datos. Medir la recuperación por el punto de entrada de la aplicación. La recuperación ante pérdida regional del RNF-06 requiere evidencia propia.

## Límites de las decisiones

Se planifica el perfil académico aprobado. Quedan para cotejo documental el tratamiento de observaciones tardías en un proceso real, la eventual conservación de expedientes reales y el límite de colegiatura de cada convocatoria. En el prototipo, una observación comunicada fuera de tiempo se marca como incidencia y no origina un rechazo automático. Para la demostración se configura un máximo de 1 MB decimal por PDF. La autorización de notificación por correo es expresa y se registra por separado de la declaración de veracidad. No se infieren nuevos requisitos normativos. Si el cotejo cambia los derechos de los postulantes, revisar la especificación antes de implementar la regla afectada.
