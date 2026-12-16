# Decisiones de diseño de la 003

Propuestas para revisión del plan del 16 de diciembre de 2026. Basadas en la [especificación aprobada](spec.md), la 002 en e9073aa y la [constitución 1.2.0](../../.specify/memory/constitution.md).

## R1. Apertura, correcciones y fechas · FR-001 a FR-003

**Decisión.** Registrar una apertura única vinculada a las versiones congeladas. El estado base de la 001 permanece bajo control de proceso e integridad. Prohibir solicitudes y confirmaciones de reapertura desde la apertura efectiva, incluidas las iniciadas antes. Verificar las huellas al abrir bajo la misma exclusión que la corrección. Una discrepancia debe confirmar el incidente aunque la apertura se deniegue.

**Motivo.** La [migración de proceso](../../backend/db/migrations/00004_proceso.sql) y el [repositorio de integridad](../../backend/internal/integridad/postgres/repositorio.go) dependen de los estados vigentes. El [catálogo real](../../backend/db/seed/hitos_cronograma.csv) ya exige revisión, publicación preliminar, subsanación y publicación final. Resuelve parte del supuesto S3. No hay un hito propio de dictamen final.

**Alternativas.** Ampliar los estados base obligaría a revisar la verificación periódica. Añadir fechas al proceso congelado invalidaría su huella. Proponemos concluir la revisión inicial antes de la ventana común y reservar desde su fin hasta la publicación definitiva como periodo previsto de dictamen. Validar el orden antes de abrir. Si falta un hito o no hay intervalo útil, informar el motivo y usar la corrección formal de la 001 antes de abrir. Si vence un hito con pendientes, conservarlos y bloquear la entrega parcial. El plazo previsto no produce dictámenes automáticos.

## R2. Identidad y confirmación · FR-003, FR-005, FR-008

**Decisión.** Vincular el sujeto autenticado a una identidad sintética verificada del proceso. Resolver la profesión contra la carga aprobada y reservar una inscripción por persona y proceso. Registrar con un solo commit la recepción, el sello de tiempo del servidor, el cargo firmado, la auditoría y el trabajo pendiente. Reutilizar el mecanismo de firma de la 001 con propósito y clave separados. La firma es académica.

**Motivo.** La [tabla del padrón](../../backend/db/migrations/00008_padron.sql) distingue profesiones y contiene nota, pero no PPP. El navegador no determina ni la identidad ni la hora. Una respuesta perdida no debe cambiar el desempate.

**Alternativas.** Una clave por cuenta o profesión permitiría duplicados. El [middleware de idempotencia](../../backend/internal/httpapi/idempotencia.go) por sí solo no resuelve confirmaciones simultáneas ni la pérdida de respuesta tras el commit. Para 003, autorizar primero y recuperar el resultado persistente del caso de uso, sin almacenar el PDF en la caché HTTP.

## R3. Custodia y capacidad · FR-006, FR-007, FR-010

**Decisión.** Puerto de objetos privados con adaptador inicial en volumen local cifrado, fuera del directorio web. Usar identificadores aleatorios inmutables, cifrado por versión mediante [plataforma](../../backend/internal/plataforma/cifrado.go) y copia cifrada separada. Validar tamaño, contenido y estructura con un lector PDF mantenido y acotado en recursos, rechazar contenido activo o cifrado no inspeccionable y exigir resultado limpio de [ClamAV](../../backend/internal/antivirus/antivirus.go). No basta la extensión. Mantener pendientes en cuarentena ante indisponibilidad. Orientación técnica de [OWASP sobre archivos](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html).

**Motivo.** Un padrón de 40 000 personas con dos originales y dos sustituciones por persona implica hasta 160 000 versiones confirmadas. Con PPP de 1 000 000 bytes y límite de colegiatura C, reservar hasta 80 000 × (1 000 000 + C) bytes antes de réplicas, temporales y cifrado. Para C de 5 MB como ejemplo de ensayo son 480 GB decimales. Medir espacio real y rechazar cargas sin reserva suficiente antes de aceptar bytes. Separar la prueba de cardinalidad del ensayo de capacidad física.

**Alternativas.** [R-06 de la 001](../001-proceso-oferta-padron/research.md) considera R2. No asumir capacidad gratuita suficiente ni contratar almacenamiento. Guardar todos los PDF dentro de PostgreSQL aumentaría las copias y el trabajo de restauración. Un volumen local sirve al entorno académico, pero por sí solo no demuestra disponibilidad ni recuperación regional. Exigir evidencia de redundancia antes de integrar.

## R4. Consultas y avisos · FR-004, FR-012

**Decisión.** Cola persistente en PostgreSQL con reserva temporal de trabajo, caducidad y reintento automático con espera creciente acotada. Separar comprobaciones de identidad, título, colegiatura, historial y sanciones de los avisos simulados. El proceso de trabajo consume lotes pequeños sin mantener transacciones abiertas durante consultas. Aplicar [SKIP LOCKED de PostgreSQL 17](https://www.postgresql.org/docs/17/sql-select.html) solo para reclamar trabajo.

**Motivo.** Una caída no puede impedir el cargo si los demás requisitos se cumplen. La cola viaja en la misma transacción que el cambio que la origina. La reserva caducada permite recuperar trabajo tras una caída.

**Alternativas.** Descartamos un intermediario adicional por coste operativo y la cola en memoria por pérdida de trabajo. La opción manual de la [matriz](../../Cumplimiento-normativo-SERUMS.md) queda excluida por la quinta aclaración para consultas externas. Ante demora persistente se avisa al administrador y se conserva la espera. El revisor sigue contrastando el PPP documental.

## R5. Reparto, subsanación y entrega · FR-009 a FR-013

**Decisión.** Serializar el reparto por proceso en una sección breve. Contar expedientes asignados sin dictamen, incluidos observados y pendientes de consulta. Desempatar por asignación más antigua y luego por identificador. Registrar la reasignación con motivo y conservar evidencias anteriores. Una única subsanación confirmada agrupa todos los reemplazos. La entrega versionada a la 004 es una lectura interna de datos congelados.

**Motivo.** Evita doble decisión y conserva el historial necesario para reconstruir la atención. El cierre independiente del orden de mérito permite repetir la entrega.

**Alternativas.** La bandeja libre contradice el reparto acordado. Un envío por documento consumiría oportunidades distintas. Calcular mérito aquí excede el alcance.

## R6. Acceso y experiencia · FR-014 a FR-016

**Decisión.** Incorporar roles explícitos al BFF y Keycloak, comprobar permisos sobre cada recurso y reutilizar los componentes de la 002. Mantener mensajes sobre documentos y plazos derivados del proceso. Conservar aviso académico y tres temas.

**Motivo.** El [catálogo de permisos](../../backend/internal/acceso/permisos.go) actual reconoce cuatro roles. Incluir nuevos roles en las autorizaciones generales de la 001 podría abrir funciones administrativas. Auditar las reglas por defecto y probar denegaciones cruzadas.

**Alternativas.** Un portal separado duplicaría autenticación y controles. El prototipo muestra revisión desde Administración, JPG y tres días individuales. Prevalecen el rol Revisor, el perfil PDF aprobado y la ventana común. Los cambios de apariencia requieren aprobación previa según RI-010.

## Límites de las decisiones

Se planifica el perfil académico aprobado. Quedan para cotejo documental la autorización del correo indicada en la matriz, el tratamiento de observaciones tardías, la conservación de archivos y el límite de colegiatura de cada convocatoria. No se infieren nuevos requisitos normativos. Si el cotejo cambia los derechos de los postulantes, revisar la especificación antes de implementar la regla afectada.
