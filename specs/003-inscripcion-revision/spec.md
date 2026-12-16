# Feature Specification: Inscripción y revisión documental de postulantes SERUMS

**Feature Branch**: `codex/003-inscripcion-revision`
**Created**: 2026-12-16
**Status**: Aprobada por el responsable del proyecto el 2026-12-16
**Input**: Abrir y cerrar la inscripción, recibir expedientes de postulantes del padrón, revisarlos, permitir la subsanación y entregar los resultados a la 004.

## Clarifications

### Session 2026-12-16

- Q: ¿Puede una persona habilitada en dos profesiones inscribirse en ambas en el mismo proceso? → A: Debe elegir una sola profesión por proceso.
- Q: ¿Cómo se subsanan varios documentos observados? → A: El postulante debe confirmar un único envío conjunto con todos los documentos observados corregidos.
- Q: ¿Cómo se asignarán los expedientes a los revisores? → A: Distribución automática equitativa con posibilidad de reasignación manual, justificada y auditada.
- Q: ¿Qué plazo tienen los postulantes para subsanar? → A: Todos comparten una única ventana de subsanación definida en el cronograma oficial del proceso.
- Q: ¿Qué ocurre si un servicio externo no responde al finalizar la inscripción? → A: Se admite la inscripción, se emite el cargo y se reintenta automáticamente la consulta. El Revisor no puede declarar Apto mientras haya verificaciones pendientes.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Abrir y cerrar la inscripción (Priority: P1)

Como Administrador funcional quiero habilitar la inscripción sobre la versión verificada del proceso y saber cuándo dejó de recibir solicitudes.

**Why this priority**: La apertura impide que se vuelva a modificar el padrón por la vía de reapertura de la 001.
**Independent Test**: Preparar dos procesos listos para convocar y alterar una copia de prueba de la oferta de uno de ellos.

**Acceptance Scenarios**:

1. Dado un proceso íntegro en plazo, cuando registro la apertura, queda constancia del responsable y la hora. Desde ese instante se rechaza la reapertura de la 001, incluso tras cerrar la inscripción.
2. Si solo llegó la fecha, todavía no se admiten envíos. Si falla la comprobación de integridad, se aplica FR-002.
3. Al llegar el fin del plazo se rechazan nuevas inscripciones, aunque el formulario estuviera abierto. Los inscritos conservan el cargo y el acceso a la revisión.

### User Story 2 - Inscribirme y conservar mi cargo (Priority: P1)

Como postulante quiero revisar mis datos, adjuntar mis documentos y demostrar cuándo finalicé la inscripción.

**Why this priority**: El cargo acredita la recepción y conserva el instante que usará la 004 para el desempate.
**Independent Test**: Con un proceso abierto, probar una identidad del padrón y otra ausente. Repetir el envío después de perder la conexión.

**Acceptance Scenarios**:

1. Si figuro en el padrón, veo mis datos de solo lectura y los pasos «Sus datos», «Documentos» y «Revisar y enviar». Si no figuro, recibo una explicación y un canal de consulta sin ver registros ajenos.
2. Si falta un requisito, se identifica el campo o documento y se conserva lo válido. Puedo salir y retomar el borrador dentro del plazo.
3. Con los requisitos completos, al confirmar la declaración de veracidad recibo un cargo descargable y veo «Inscrito · En revisión». Repetir el envío recupera el mismo cargo.
4. Si la recepción ocurrió antes del cierre y perdí la respuesta, puedo consultar el cargo después del cierre. Un borrador sin recepción confirmada no cuenta como inscripción.
5. Si figuro en dos profesiones, elijo una y la veo en el resumen. Una vez confirmada la inscripción, cualquier intento de inscribirme en la otra profesión en el mismo proceso se rechaza y conserva el cargo original.
6. Si cumplo los demás requisitos y una consulta externa no responde, recibo el cargo y veo qué verificación queda pendiente. Cuando el servicio vuelve a responder, el sistema actualiza el resultado sin que deba reenviar mi expediente. El cargo y su fecha se conservan.

### User Story 3 - Revisar el expediente (Priority: P1)

Como Revisor quiero contrastar los documentos con los requisitos y explicar al postulante qué debe corregir.

**Why this priority**: Una decisión sin motivo o sobre una versión anterior puede excluir a un postulante por error.
**Independent Test**: Usar expedientes sintéticos conformes, observables y con comprobaciones pendientes.

**Acceptance Scenarios**:

1. Al marcar todos los documentos conformes y superar las verificaciones, puedo declarar Apto. Si queda una consulta pendiente, veo cuál es y la decisión queda pendiente.
2. Si observo un documento, debo elegir causal y explicar qué corregir. Al devolver el expediente, el postulante ve todas las observaciones y las fechas y horas de inicio y fin de la ventana común en su tablero.
3. Si el expediente cambia mientras lo reviso, se rechaza mi decisión sobre la versión anterior. Solo puedo consultar la versión vigente si continúo asignado.
4. Con tres revisores habilitados sin carga previa y diez expedientes nuevos, el reparto automático asigna cuatro a uno y tres a cada uno de los demás.
5. Si se intenta reasignar sin motivo, se conserva la asignación. Al confirmar una reasignación justificada, el revisor anterior pierde acceso y cualquier decisión suya pendiente de guardar se rechaza.

### User Story 4 - Subsanar y conocer el resultado (Priority: P1)

Como postulante quiero corregir lo observado una sola vez y consultar el resultado con su fundamento.

**Why this priority**: Un error de carga debe poder corregirse sin perder la oportunidad de subsanar.
**Independent Test**: Preparar tres expedientes observados y probar una corrección válida, una insuficiente y un vencimiento sin envío.

**Acceptance Scenarios**:

1. Dentro del plazo puedo preparar reemplazos solo para los documentos observados. Un archivo rechazado antes de confirmar no consume la oportunidad.
2. Si se observaron la colegiatura y el PPP, cargar solo la colegiatura no permite confirmar ni consume la oportunidad. Cuando ambos reemplazos pasan las validaciones, puedo confirmar el envío conjunto. Al hacerlo, recibo constancia y el expediente vuelve a revisión. Se mantienen los originales, el cargo inicial y su fecha. No se admite otra subsanación.
3. Si la corrección resuelve todas las observaciones, el Revisor declara Apto. Si persisten o vence el plazo sin corrección, el Revisor registra No Apto con causal, visible en mi tablero.
4. Si dos postulantes reciben observaciones en días distintos, ambos ven la misma ventana. Para ambos se rechaza un primer envío antes del inicio, se admite desde el instante de apertura y se rechaza desde el instante de cierre, incluso con el formulario abierto.

### User Story 5 - Cerrar la revisión y entregar los resultados (Priority: P2)

Como Administrador funcional quiero conciliar el total de inscritos con los dictámenes para entregar a la 004 solo resultados definitivos.

**Why this priority**: La siguiente etapa necesita un conjunto estable y trazable.
**Independent Test**: Con dos aptos, un no apto y un observado, intentar el cierre antes y después de resolver el último caso.

**Acceptance Scenarios**:

1. Mientras haya pendientes, el cierre indica cuántos son y permite localizarlos. No se entrega una lista parcial.
2. Al concluir, cada inscrito tiene un dictamen. Solo los aptos se incluyen en la entrega. Repetir el cierre devuelve la misma versión.

### Edge Cases

- Si una persona confirma dos profesiones simultáneamente en el mismo proceso, solo se acepta un envío. Se rechaza el otro sin mezclar notas ni documentos.
- Una consulta externa sin respuesta permanece pendiente. La indisponibilidad por sí sola no produce No Apto. Mientras un expediente siga pendiente de dictamen, no se podrá cerrar la revisión ni entregar resultados a la 004.
- Una carga empieza antes del cierre pero se confirma después. Rige el instante de recepción de la confirmación, con independencia del reloj del dispositivo.
- Si se descubre una alteración durante la revisión, se conservan los borradores y decisiones anteriores y se aplica el bloqueo de la 001. El incidente no extiende plazos automáticamente.

## Requirements *(mandatory)*

### Functional Requirements

Las referencias al Instructivo 2026-II y otras normas proceden de la [matriz normativa del proyecto](../../Cumplimiento-normativo-SERUMS.md). Se usan como base académica de trabajo y requieren cotejo con el texto aplicable al proceso. Las demás decisiones son propuestas del equipo.

**Proceso y elegibilidad**

- **FR-001** Solo el Administrador funcional podrá registrar la apertura de un proceso listo para convocar, dentro de su periodo de inscripción, con plazos de revisión y subsanación definidos. Se admitirá el instante inicial y se excluirá el final, en hora de Lima. El cierre de recepción será automático al finalizar el periodo. Aplican RN-017, RN-033 y RN-048 de la [001](../001-proceso-oferta-padron/spec.md).
- **FR-002** Antes de abrir, verificar las huellas de configuración, oferta y padrón contra las publicadas. Sin verificación satisfactoria, impedir la apertura. Ante discrepancia, bloquear cambios salvo la gestión del incidente, conservar consultas y avisar al Auditor y al Aprobador DIGEP según RN-044 y RN-045.
- **FR-003** Verificar la identidad autenticada y la profesión contra el padrón congelado del proceso. Rechazar ausentes y profesiones no habilitadas. Referencias RN-011 y RN-049 de la 001 y DS 005-97-SA, arts. 6 y 23. Por decisión del proyecto, exigir que cada persona elija una sola profesión habilitada y admitir una única inscripción por persona y proceso, incluso ante envíos simultáneos.
- **FR-004** Comprobar identidad, título registrado, colegiatura, evaluación rendida e impedimentos por SERUMS previo, abandono o renuncia injustificada en los dos últimos procesos y sanción vigente. Usar datos simulados. Un impedimento confirmado antes de finalizar bloquea el envío e informa motivo y canal de consulta. Si una consulta externa no responde, aceptar la inscripción y emitir el cargo siempre que se cumplan los demás requisitos, incluidos el cotejo con el padrón y la validación de archivos. Reintentar automáticamente cada consulta pendiente hasta obtener respuesta, incluso tras cerrar la inscripción. No sustituir la respuesta del servicio por una validación manual. Impedir el dictamen Apto mientras haya consultas pendientes o impedimentos confirmados. Referencias DS 005-97-SA, art. 25, e Instructivo 6.3 y 6.4.

**Expediente y cargo**

- **FR-005** Mostrar los datos del padrón sin edición, canal de rectificación y aviso de privacidad antes de recoger datos de contacto. Informar finalidad, destinatarios, transferencias, conservación y canal de derechos. Guardar el avance por paso y restaurarlo solo al titular autenticado. Referencia de la matriz pendiente de verificación, Ley 29733, art. 14.
- **FR-006** Para el perfil 2026-II solicitar únicamente colegiatura y constancia del promedio ponderado promocional (PPP) en PDF. Admitir PPP hasta 1 MB inclusive. Mostrar límites del proceso antes de cargar y rechazar archivos que excedan el límite respectivo. No solicitar copias de identidad o título. Referencias Instructivo 6.3 y 6.6.3 E y DL 1246 según la matriz.
- **FR-007** Validar tipo real, tamaño, estructura, contenido y ausencia de software malicioso antes de permitir visualizar o aceptar cualquier archivo, incluidos reemplazos. Si falla una comprobación, identificar el documento y cómo reintentar. Mientras esté pendiente, bloquear su consulta y envío (RNF-10).
- **FR-008** Exigir resumen, documentos válidos, correo con usuario y dominio separados por @ y, si se declara, celular de nueve dígitos y declaración de veracidad. Exigir además una autorización expresa e independiente para usar el correo como canal formal de notificación, mediante una casilla inicialmente desmarcada. Conservar el correo autorizado, la versión del texto y el instante de aceptación. Al finalizar, registrar una única recepción con identificador, proceso, profesión, titular e instante oficial inmutable. Emitir cargo firmado verificable con sello de tiempo, recuperable incluso tras un fallo de respuesta. Mantener bloqueado el original. Referencias Instructivo 4.28, 6.6.4 y 8.2 y DS 029-2021-PCM, art. 46.5.

**Decisiones y entrega**

- **FR-009** Asignar automáticamente cada expediente nuevo a un único Revisor habilitado con la menor cantidad de expedientes pendientes del proceso, excluyendo al propio postulante. Si no hay ninguno, mantener el expediente pendiente de asignación y reintentar al haber disponibilidad. Permitir al Administrador funcional reasignar expedientes pendientes a otro Revisor habilitado con motivo obligatorio. El Revisor verá solo expedientes asignados, filtrables por estado. Registrará por documento Conforme u Observado con causal del catálogo y explicación para cada observación. Exigir revisión completa antes de devolver o aprobar. Impedir decidir sobre una versión desactualizada (RN-057).
- **FR-010** Aplicar a todos los postulantes del proceso una única ventana de subsanación del cronograma oficial, independiente de cuándo se registre o notifique cada observación. Aceptar nuevos envíos desde el inicio inclusive hasta el fin exclusivo, en hora de Lima. Durante esa ventana, permitir al titular preparar y cambiar los reemplazos solo de los documentos observados. Exigir un reemplazo validado por cada documento observado para confirmar el envío conjunto. Solo la recepción confirmada del conjunto completo consume la única oportunidad del expediente. Conservar originales y reemplazos, registrar el instante de subsanación por separado y devolver la misma constancia ante un reintento. Regla del proyecto pendiente de cotejo con el Instructivo 7.2 a 7.10.
- **FR-011** Solo el Revisor podrá dictaminar Apto tras verificar todos los requisitos o No Apto con causal por impedimento confirmado después del envío, corrección insuficiente o falta de subsanación al vencer. Impedir una segunda ronda y la edición de dictámenes definitivos. Referencias Instructivo 4.14 a 4.16 y 7.2 a 7.10.
- **FR-012** Reflejar cada cambio en el tablero del titular con estado, acción pendiente, motivo y fecha límite cuando corresponda. Simular la notificación formal solo al correo autorizado y sin adjuntos ni datos del expediente. El tablero permite consultar el estado. Si falla, conservar el estado y reintentar el aviso.
- **FR-013** Tras el cierre de inscripciones, permitir cerrar la revisión solo al Administrador funcional cuando inscritos = aptos + no aptos y no haya pendientes. Conservar la relación completa para auditoría. Entregar a la 004 solo aptos con referencia al registro congelado, profesión, nota de evaluación, PPP verificado e instante original de inscripción. No calcular puntajes ni ordenar postulantes.

**Riesgos de seguridad y accesibilidad**

- **FR-014** Frente a suplantación o acceso indebido, exigir doble factor al personal, una sesión activa por postulante y cierre tras 15 minutos de inactividad. Impedir revisar el expediente propio y acceder a archivos ajenos sin asignación, incluso mediante enlace directo. Usar solo datos sintéticos, sin salud ni discapacidad. Excluir datos personales de registros técnicos y contactos de cualquier vista pública. Aplican los principios IV y VII de la [constitución](../../.specify/memory/constitution.md).
- **FR-015** Frente a duplicados o alteraciones, registrar en auditoría inalterable cada apertura, cierre, asignación automática, reasignación manual (con motivo y revisores de origen y destino), consulta externa, acceso documental, envío, decisión, rechazo de acceso y cambio de versión con responsable, acción, expediente o proceso, finalidad, resultado e instante. Los reintentos de una misma operación devolverán su resultado sin repetir efectos.
- **FR-016** Usar los flujos de la [002](../002-interfaz-ux/spec.md) en español, en claro, oscuro y alto contraste. Permitir completar cada paso con teclado y lector de pantalla a 360 y 1280 px. Anunciar errores, cambios de estado y confirmaciones conforme a WCAG 2.2 AA.

### Key Entities

- **Periodo del proceso**. Actividad, inicio, fin, apertura efectiva, responsable y versión de las reglas.
- **Expediente**. Único por persona y proceso al confirmar la inscripción. Contiene la referencia al registro de la profesión elegida en el padrón, contacto, estado, revisor asignado cuando corresponda, verificaciones, PPP y cargo original.
- **Documento**. Tipo, versión, resultado de validación, observación y relación con su reemplazo.
- **Dictamen**. Expediente y versión revisada, responsable, resultado, causales, explicación y momento.
- **Entrega a mérito**. Versión cerrada, totales conciliados y referencias a aptos y cargos.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001** En pruebas de apertura, cierre y límites de plazo, cero aperturas sin verificación y cero inscripciones fuera de periodo o ausentes del padrón. Cero subsanaciones recibidas fuera de la ventana común (FR-001 a FR-004 y FR-010).
- **SC-002** En 100 envíos con reintentos simultáneos o pérdida de respuesta, cada recepción válida produce exactamente un cargo recuperable con el mismo instante, incluso tras subsanar. En cada prueba de doble envío simultáneo para profesiones distintas de una misma persona y proceso se genera una sola inscripción y un solo cargo (FR-003, FR-008, FR-015).
- **SC-003** En pruebas con archivos válidos, dañados, de tipo incorrecto, pendientes y por encima del tamaño permitido, el 100 % de los documentos visibles supera todas las comprobaciones. Cero accesos sin permiso (FR-006, FR-007, FR-014).
- **SC-004** Para un padrón sintético de 40 000 registros, conciliar el 100 % de inscritos al cerrar, sin pendientes ni duplicados. Ningún no apto pasa a mérito y ningún apto pierde su PPP o sello original (FR-009 a FR-013).
- **SC-005** En una prueba con diez postulantes sin capacitación y documentos preparados, al menos nueve completan la inscripción en diez minutos y localizan y subsanan una observación en cinco minutos adicionales sin ayuda (FR-005 a FR-012).
- **SC-006** En los tres temas y ambos anchos, completar inscripción, subsanación y revisión con teclado y lector de pantalla sin bloqueos ni incumplimientos de nivel A o AA. El 100 % de cambios de estado se consulta en el tablero aunque falle el aviso (FR-012, FR-016).
- **SC-007** Reconstruir el 100 % de decisiones de una muestra de 30 expedientes desde la apertura hasta el cierre, incluidos rechazos, asignaciones, reasignaciones, versiones y autoría, sin exponer datos personales en registros técnicos (FR-014, FR-015).
- **SC-008** En una prueba de caída y recuperación de cada servicio externo, el 100 % de los envíos que cumplen los demás requisitos recibe un cargo único. Ningún expediente obtiene Apto con consultas pendientes. Tras la recuperación, todas las consultas pendientes se resuelven automáticamente y se conserva el instante original de inscripción (FR-004, FR-008, FR-011, FR-012 y FR-013).

## Assumptions

Los supuestos originales S1 (profesión única) y S2 (subsanación conjunta) se resolvieron en las dos primeras aclaraciones y se incorporaron a FR-003 y FR-010.

### Decisiones propuestas para aclarar antes del plan

- **S3. Responsabilidades y plazos**. Se propone medir la carga por expedientes pendientes del proceso y reservar la reasignación manual al Administrador funcional. Se propone que el Administrador funcional registre la apertura y cierre la revisión. El Revisor decide los expedientes aunque el prototipo muestre la acción bajo Administración. Se asume que los periodos de revisión inicial, subsanación y dictamen final se definen antes de congelar el proceso. La 001 solo obliga a registrar convocatoria, inscripción y adjudicación. Resolver cómo completar los periodos faltantes sin alterar procesos congelados.
- **S4. Diferencias con el [prototipo aprobado](../../prototipo/app.js)**. Conservar los tres pasos y los estados visuales. Para 2026-II se propone seguir la matriz documental en vez de admitir JPG o aplicar 5 MB a todo archivo. El tope de colegiatura será el configurado en el proceso. Usar 1 MB decimal para ambos PDF en el conjunto sintético de la demostración. Se propone correo obligatorio y celular opcional de nueve dígitos para avisos simulados. Cualquier cambio de apariencia se aprueba primero en el prototipo según RI-010.
- **S5. Verificación externa**. El Revisor contrasta el PPP con la constancia y registra el valor acreditado sin modificar el padrón. Las consultas y la firma del cargo se simulan para el proyecto académico.

### Dependencias y límites

Base actualizada a la 002 en `e9073aa`, con la etapa 2 del prototipo aprobada y la constitución 1.2.0. Los objetivos de tiempo de SC-005 son propuestas de usabilidad. Los requisitos no funcionales de la constitución se heredan.

Quedan fuera la modificación de la oferta o del padrón, la rectificación administrativa de dictámenes definitivos, el cálculo y publicación del orden de mérito (004), la elección de plazas (005) y las conexiones reales con entidades públicas.
