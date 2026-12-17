# Feature Specification: Orden de mérito, sorteo verificable y programación de turnos SERUMS

**Feature Branch**: `004-merito-sorteo-turnos`
**Created**: 2026-12-17
**Status**: Aprobada por el responsable del proyecto el 2026-12-17
**Input**: Calcular y publicar el orden de mérito por profesión a partir de los aptos entregados por la 003, resolver empates persistentes mediante sorteo público verificable, programar salas y turnos de adjudicación y entregar la programación congelada a la 005.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Calcular el orden de mérito por profesión (Priority: P1)

Como Administrador funcional quiero calcular el puntaje final y ordenar a todos los postulantes aptos de cada profesión usando las reglas congeladas del proceso, para obtener un listado exacto y reproducible sin cálculos manuales.

**Why this priority**: Sin un orden de mérito determinista y verificado no puede publicarse la prelación oficial ni programarse ningún turno de adjudicación.

**Independent Test**: Con una entrega cerrada de la 003 que contenga al menos diez postulantes aptos en dos profesiones (incluyendo un empate en puntaje con distinta fecha de inscripción y un empate exacto en puntaje y fecha), ejecutar el cálculo y verificar el puntaje truncado, el orden y la detección del empate persistente.

**Acceptance Scenarios**:

1. **Given** un proceso con la revisión cerrada de la 003 y huellas íntegras de configuración, oferta, padrón y entrega a mérito, **When** el Administrador funcional solicita el cálculo del orden de mérito para la fase activa, **Then** el sistema calcula el puntaje final de cada apto con la fórmula, los pesos, las bonificaciones y la precisión configurados en el proceso, ordena de mayor a menor por profesión y aplica los criterios de desempate configurados en su orden exacto.
2. **Given** dos postulantes de la misma profesión con el mismo puntaje final y distinta fecha y hora de finalización de inscripción, **When** se ejecuta el cálculo con el criterio de desempate por instante de inscripción, **Then** quien finalizó primero obtiene el puesto superior y el sistema conserva ambos instantes visibles para la publicación.
3. **Given** dos o más postulantes de la misma profesión que mantienen igualdad exacta tras agotar todos los criterios de desempate configurados, **When** concluye el cálculo, **Then** el sistema marca ese grupo como pendiente de sorteo verificable e impide aprobar o publicar el orden de mérito de esa profesión mientras el empate no se resuelva.
4. **Given** un cálculo ya ejecutado sobre la misma entrega cerrada, **When** se repite la solicitud por reintento o reconexión, **Then** el sistema devuelve exactamente la misma versión y resultados sin duplicar registros ni alterar puestos.

---

### User Story 2 - Resolver empates persistentes mediante sorteo verificable (Priority: P1)

Como Administrador funcional y como Veedor quiero que cualquier empate que persista tras las reglas normativas se resuelva mediante un sorteo público reproducible, para garantizar imparcialidad demostrable ante auditoría y ante los postulantes.

**Why this priority**: Un empate sin desempate verificable bloquea la prelación estricta y abre el proceso a impugnaciones.

**Independent Test**: Sobre un cálculo que contiene un grupo de tres postulantes empatados en puntaje y sello de tiempo, ejecutar el sorteo con una semilla pública, emitir el acta y verificar de forma independiente que la misma semilla y lista de empatados producen exactamente el mismo orden.

**Acceptance Scenarios**:

1. **Given** un grupo de postulantes con empate persistente en una profesión, **When** el Administrador funcional registra la semilla pública y ejecuta el sorteo, **Then** el sistema asigna un orden estricto sin empates dentro del grupo, registra el acta inmutable con la semilla, los participantes, el orden resultante, la huella de verificación y el responsable, y levanta el bloqueo de empate para ese grupo.
2. **Given** un acta de sorteo emitida, **When** un Veedor o Auditor verifica el sorteo con la semilla pública y los participantes del grupo empatado, **Then** comprueba que el resultado coincide exactamente con el orden asignado en el listado de mérito.
3. **Given** un grupo cuyo sorteo ya fue ejecutado y registrado, **When** alguien intenta volver a sortear ese mismo grupo para obtener otro orden, **Then** el sistema rechaza la operación y conserva el acta original.

---

### User Story 3 - Aprobar y publicar los listados de orden de mérito y de no aptos (Priority: P1)

Como Aprobador DIGEP y como Comité Central quiero aprobar con resolución y publicar oficialmente el listado de aptos por orden de mérito y el listado de no aptos con causal, con separación de funciones y protección de datos personales.

**Why this priority**: La norma exige aprobación formal y publicación oficial inmutable antes de convocar a los turnos de adjudicación, protegiendo la privacidad de los postulantes.

**Independent Test**: Intentar aprobar como el mismo usuario que calculó (debe rechazarse); luego aprobar como Aprobador DIGEP con número de resolución y publicar como Comité Central, comprobando el enmascaramiento del documento y la huella verificable.

**Acceptance Scenarios**:

1. **Given** un orden de mérito calculado sin empates pendientes y conciliado con el 100 % de aptos entregados por la 003, **When** el mismo usuario que ejecutó el cálculo intenta aprobarlo, **Then** el sistema rechaza la acción por separación de funciones.
2. **Given** el orden de mérito listo para aprobación, **When** el Aprobador DIGEP registra la aprobación indicando el número de resolución, **Then** el orden de mérito queda congelado y habilitado para publicación.
3. **Given** un orden de mérito aprobado, **When** el Comité Central ejecuta la publicación oficial, **Then** quedan disponibles el listado de aptos ordenado por profesión y mérito (con puntaje, puesto e instante de finalización de inscripción) y el listado de no aptos con su causal, ambos con documento de identidad enmascarado, sin datos de contacto, con huella de integridad verificable y sin indexación por buscadores.

---

### User Story 4 - Programar salas y turnos de adjudicación (Priority: P1)

Como Administrador funcional quiero organizar salas de adjudicación por fase y profesión, asignar bloques consecutivos del orden de mérito con horario y Conductor de sala, y someter el programa a aprobación y publicación para entregarlo congelado a la 005.

**Why this priority**: La sala de adjudicación en vivo (Spec 005) necesita salas, horarios, conductores y números de turno únicos y congelados que garanticen cero adjudicaciones fuera de turno.

**Independent Test**: Con un orden de mérito publicado de 15 postulantes aptos en una profesión, dividirlos en dos salas (puestos 1–8 y 9–15) con fechas, horarios en hora de Lima y conductores distintos; aprobar, publicar y verificar que cada apto tiene exactamente una sala y un turno consecutivo.

**Acceptance Scenarios**:

1. **Given** un orden de mérito publicado para una fase (por ejemplo, Remunerada), **When** el Administrador funcional crea salas por profesión definiendo rango de puestos, fecha, hora de inicio y fin en hora de Lima y Conductor de sala habilitado, **Then** el sistema valida que los rangos sean consecutivos, no se solapen, cubran al 100 % de los aptos de cada profesión y que el mismo Conductor no tenga dos salas en horarios superpuestos.
2. **Given** un intento de programación que omite puestos, duplica un puesto en dos salas o asigna una fecha fuera del periodo de adjudicación del cronograma oficial, **When** el Administrador funcional intenta guardar o enviar a aprobación, **Then** el sistema rechaza el programa indicando exactamente los puestos faltantes, solapados o las fechas fuera de plazo.
3. **Given** un programa de salas completo y validado, **When** el Aprobador DIGEP lo aprueba con resolución y el Comité Central lo publica, **Then** el programa queda congelado con su huella de integridad, asigna a cada postulante apto su número de turno inmutable y queda listo como entrega formal a la 005.

---

### User Story 5 - Consultar mi posición de mérito y mi turno programado (Priority: P2)

Como postulante quiero consultar en un solo lugar mi puntaje desglosado, mi puesto en el orden de mérito, la sala y el horario de mi turno; y como Veedor o ciudadano quiero consultar los listados y programas publicados de forma transparente y verificable.

**Why this priority**: Reduce reclamos y ausencias en la adjudicación al dar claridad oportuna al postulante y transparencia al público y a los veedores.

**Independent Test**: Iniciar sesión como un postulante apto y uno no apto después de la publicación; comprobar que el apto ve su desglose, puesto y turno asignado, el no apto ve su causal sin turno, y en la vista pública ningún registro expone el documento completo ni datos de contacto.

**Acceptance Scenarios**:

1. **Given** el orden de mérito y el programa de salas publicados, **When** un postulante apto autenticado accede a su sección de Orden de mérito o a su Inicio, **Then** visualiza su puntaje final, el desglose de nota de evaluación y PPP verificado, la fórmula aplicada, su puesto en su profesión, si participó en un sorteo verificable, y su sala, fecha, hora en hora de Lima y número de turno; además recibe la notificación simulada en su correo autorizado.
2. **Given** el listado de no aptos publicado, **When** un postulante no apto autenticado consulta su estado, **Then** visualiza su condición de No Apto, la causal registrada y la confirmación de que no tiene turno asignado, sin acceder a expedientes ni datos de otros postulantes.
3. **Given** los listados y programas publicados, **When** un Veedor o un usuario en el portal público filtra por profesión o consulta una sala, **Then** ve los listados ordenados por puesto con documento de identidad enmascarado, sin correo ni teléfono, junto con la huella de integridad y, de existir, el acta del sorteo verificable.

---

### Edge Cases

- ¿Qué ocurre si una profesión habilitada en el proceso cerró la revisión de la 003 con cero postulantes aptos? El cálculo registra la profesión con 0 aptos, permite continuar con las demás profesiones y no exige crear salas vacías para esa profesión.
- ¿Qué ocurre si falla la verificación de integridad de la configuración, oferta, padrón o entrega de la 003 antes de calcular, aprobar o publicar? Se bloquea la operación, se conserva lo ya publicado y se registra un incidente de seguridad con aviso al Auditor y al Aprobador DIGEP, igual que en la 001 y la 003.
- ¿Qué ocurre si dos postulantes en la fase Remunerada no adjudican plaza y luego pasan a la fase Equivalente? El modelo soporta calcular orden de mérito y programar salas de manera independiente por fase (`REMUNERADA` y luego `EQUIVALENTE`), respetando las reglas congeladas del proceso y los aptos habilitados para cada fase.
- ¿Qué ocurre si el envío de notificaciones simuladas de turno falla temporalmente? El programa publicado y los turnos se conservan íntegros, el postulante puede consultarlos en todo momento en su tablero y el sistema reintenta el aviso pendiente.
- ¿Qué ocurre si un Conductor de sala también figura como postulante del mismo proceso? El sistema impide asignarlo como Conductor en una sala de su propia profesión (conflicto de interés) y registra el rechazo en auditoría.

## Requirements *(mandatory)*

### Functional Requirements

Las referencias normativas proceden de la [matriz normativa del proyecto](../../Cumplimiento-normativo-SERUMS.md). Las decisiones no fijadas por la norma se declaran en la sección de supuestos.

**Cálculo del orden de mérito**

- **FR-001** Solo el Administrador funcional podrá iniciar el cálculo del orden de mérito de una fase, únicamente cuando exista una entrega cerrada y verificada de aptos para esa fase (para la fase Remunerada, la entrega cerrada de la 003) y las huellas de configuración, oferta, padrón y entrega coincidan con las publicadas. Ante discrepancia, impedir el cálculo y activar la gestión de incidente conforme a RN-044 y RN-045 de la [001](../001-proceso-oferta-padron/spec.md).
- **FR-002** Calcular el puntaje final de cada postulante apto exclusivamente a partir de los parámetros versionados del proceso (`peso_evaluacion`, `peso_promedio_ponderado`, `decimales_puntaje` y `bonificaciones`), utilizando la nota congelada del padrón y el PPP verificado entregado por la 003, sin redondear el PPP y truncando el resultado a la cantidad de decimales configurada (para 2026-II: `PPP × 0,3 + nota × 0,7` truncado a 4 decimales y sin bonificaciones). Referencias DS 005-97-SA, art. 26 (mod. RM 617-2026), RM 617-2026/MINSA e Instructivo 2026-II, nums. 4.20 y 4.27.
- **FR-003** Ordenar a los postulantes aptos por profesión en orden estrictamente descendente de puntaje final. Ante igualdad de puntaje, aplicar secuencialmente los criterios definidos en `criterio_desempate` del proceso (para 2026-II: instante oficial inmutable de finalización de inscripción, favoreciendo a quien finalizó primero). Referencias Instructivo 2026-II, nums. 4.28 y 8.2.
- **FR-004** Garantizar determinismo e idempotencia: ejecutar el cálculo repetidas veces sobre la misma entrega cerrada y versión de reglas deberá producir exactamente el mismo orden, puntajes y huella sin duplicar registros.

**Sorteo público verificable**

- **FR-005** Detectar automáticamente cualquier grupo de dos o más postulantes de la misma profesión que permanezca empatado tras agotar todos los criterios de desempate configurados. Mientras exista al menos un grupo pendiente de sorteo en una profesión, impedir la aprobación y publicación del orden de mérito.
- **FR-006** Permitir solo al Administrador funcional ejecutar el sorteo verificable de cada grupo empatado ingresando una semilla pública verificable. El orden resultante deberá derivarse de forma determinista y reproducible únicamente a partir de la semilla pública y los identificadores ordenados del grupo empatado, generando un acta inmutable con huella de verificación, fecha y hora en hora de Lima y responsable. Impedir re-sortear un grupo ya resuelto.

**Aprobación y publicación de listados**

- **FR-007** Exigir separación de funciones en la aprobación y publicación del orden de mérito: el Aprobador DIGEP (distinto del usuario que calculó y del que ejecutó sorteos) aprobará el orden de mérito registrando un número de resolución, verificando que el 100 % de los aptos de la entrega esté incluido sin empates pendientes; posteriormente, el Comité Central ejecutará la publicación oficial. Referencias DS 005-97-SA, arts. 17, 27 y Novena Disp. Final; Instructivo 2026-II, nums. 5, 7.11 y 7.12.
- **FR-008** Al publicar, congelar de forma inmutable y con huella verificable tanto el listado oficial de aptos por orden de mérito y profesión (incluyendo puesto, nombre completo, documento enmascarado, profesión, puntaje final, instante de finalización de inscripción y referencia al acta de sorteo si aplicó) como el listado oficial de no aptos con su causal. Ningún listado ni vista pública deberá mostrar documento completo, correo electrónico ni teléfono, y las vistas públicas deberán indicar no indexación a buscadores. Referencias Constitución Principio IV, Ley 29733 y TUO Ley 27806, art. 17.

**Programación de salas y turnos**

- **FR-009** Permitir al Administrador funcional programar salas de adjudicación por fase y profesión sobre un orden de mérito publicado, especificando nombre de sala, rango consecutivo de puestos de mérito, fecha y horario (inicio y fin en hora de Lima dentro del periodo de adjudicación del cronograma oficial) y Conductor de sala habilitado. Referencias DS 005-97-SA, art. 9; Instructivo 2026-II, nums. 10.1.1, 10.1.4 y 10.1.6 A.
- **FR-010** Validar automáticamente la integridad completa del programa antes de enviarlo a aprobación: el 100 % de los postulantes aptos de cada profesión con aptos deberá estar cubierto exactamente una vez sin vacíos ni solapamientos; cada postulante recibirá un número de turno único consecutivo alineado a su puesto; ningún Conductor de sala podrá tener dos salas con horarios superpuestos ni conducir una sala de una profesión en la que figure como postulante del mismo proceso.
- **FR-011** Someter el programa de salas y turnos a aprobación por el Aprobador DIGEP (con número de resolución y distinto de quien lo programó) y a publicación por el Comité Central. Una vez publicado, congelar el programa con su huella de integridad como entrega formal e inmutable a la 005.

**Consulta, notificación, seguridad y accesibilidad**

- **FR-012** Mostrar al postulante autenticado, en su tablero y en su sección de Orden de mérito, su resultado oficial: para el apto, puntaje final desglosado (nota, PPP, fórmula), puesto en su profesión, detalle de desempate o acta de sorteo si aplicó, y los datos de su sala y turno (sala, fecha, horario en hora de Lima y número de turno); para el no apto, su condición y causal sin asignación de turno. Simular la notificación formal al correo autorizado al publicarse el orden de mérito y al publicarse su turno, conservando constancia y reintentando en caso de fallo.
- **FR-013** Permitir al Veedor y al portal público consultar por profesión el orden de mérito publicado, las actas de sorteo verificables (con herramienta o datos para comprobar reproducibilidad) y el programa de salas publicado, siempre con documento de identidad enmascarado y sin datos de contacto.
- **FR-014** Registrar en la auditoría inalterable (con responsable, acción, proceso/fase, versión, resultado e instante) cada cálculo de mérito, ejecución de sorteo, aprobación, publicación, creación o ajuste de sala, rechazo por separación de funciones o conflicto de interés y verificación de integridad. Exigir doble factor al personal interno, mínimo privilegio y control de sesión vigente conforme a los principios IV y VII de la [constitución](../../.specify/memory/constitution.md).
- **FR-015** Construir todas las pantallas con el sistema de diseño de la [002](../002-interfaz-ux/spec.md), en español, compatibles con los temas claro, oscuro y alto contraste, completamente operables con teclado y lector de pantalla a 360 px y 1280 px, cumpliendo WCAG 2.2 nivel AA.

### Key Entities

- **Cálculo de orden de mérito**: Versión de cálculo asociada a un proceso y fase, vinculada a la entrega cerrada de aptos, versión de reglas, estado (borrador, aprobado, publicado), totales conciliados y huella de integridad.
- **Posición de mérito**: Registro de un postulante apto dentro de un cálculo de orden de mérito, con profesión, nota de evaluación, PPP verificado, bonificación aplicada (si hubiera), puntaje final truncado, instante oficial de inscripción, puesto asignado y referencia a sorteo si aplicó.
- **Acta de sorteo verificable**: Registro inmutable de desempate por sorteo para un grupo empatado de una profesión, con semilla pública, lista de participantes empatados, orden resultante determinista, huella de verificación, responsable e instante.
- **Listado publicado**: Instantánea inmutable y verificable publicada por el Comité Central (listado de aptos por orden de mérito y listado de no aptos con causal), con datos personales enmascarados y huella.
- **Programa de adjudicación**: Conjunto versionado de salas y turnos de una fase, con estado (borrador, aprobado, publicado), resolución de aprobación y huella de entrega a la 005.
- **Sala programada**: Unidad de adjudicación por profesión dentro de un programa, con nombre, rango de puestos cubiertos, fecha, hora de inicio y fin en hora de Lima y Conductor de sala asignado.
- **Turno de adjudicación**: Asignación única e inmutable de un postulante apto a una sala programada con su número de orden de llamado dentro de la sala.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001** Con una entrega sintética de hasta 40 000 postulantes aptos distribuidos en las profesiones del proceso, el cálculo completo del orden de mérito finaliza en menos de 10 segundos y concilia el 100 % de los aptos con 0 omisiones, 0 duplicados y 0 desviaciones frente a la fórmula truncada a 4 decimales (FR-001 a FR-004).
- **SC-002** El 100 % de los grupos con empate persistente es detectado antes de aprobar; cualquier acta de sorteo ejecutada reproduce exactamente el mismo orden al volver a verificarse con la misma semilla pública y participantes, con 0 posibilidades de re-sorteo sobre un grupo ya resuelto (FR-005, FR-006).
- **SC-003** En pruebas de control de acceso y privacidad, el 100 % de los intentos de autoaprobación o publicación sin aprobación previa es rechazado; el 100 % de los listados y vistas públicas enmascara el documento de identidad y expone 0 correos o teléfonos (FR-007, FR-008, FR-013, FR-014).
- **SC-004** El 100 % de los postulantes aptos de cada profesión con aptos queda asignado exactamente a una sala y un turno consecutivo antes de aprobar el programa, con 0 solapamientos de puestos, 0 vacíos y 0 conflictos de horario o interés de Conductores de sala (FR-009 a FR-011).
- **SC-005** En pruebas con postulantes sin capacitación, al menos el 95 % localiza su puesto de mérito, el desglose de su puntaje y los datos de su sala y horario en menos de 2 minutos; todas las vistas nuevas pasan las comprobaciones de estilo, contraste y accesibilidad WCAG 2.2 AA en los tres temas y en anchos de 360 px y 1280 px (FR-012, FR-015).
- **SC-006** El 100 % de las operaciones sensibles (cálculo, sorteo, aprobación, publicación, programación y entrega a la 005) puede reconstruirse en la auditoría con autoría, instante y huella verificable, sin exponer datos personales en registros técnicos (FR-014).

## Assumptions

- **S1. Sorteo verificable como mecanismo de cierre ante empates idénticos**: El Instructivo 2026-II fija el instante de finalización de inscripción como criterio de desempate, pero no detalla qué hacer si dos inscripciones comparten exactamente el mismo instante hasta la máxima precisión registrada. Se asume un sorteo público verificable determinista por semilla como mecanismo de último recurso para garantizar orden estricto sin discrecionalidad.
- **S2. Fases secuenciales (Remunerada y Equivalente)**: La Spec 004 diseña el cálculo de mérito y la programación de salas parametrizados por fase (`REMUNERADA` y `EQUIVALENTE`). Para la fase Remunerada la fuente directa es la entrega cerrada de la 003; la fase Equivalente reutiliza exactamente las mismas reglas y flujos sobre la relación de aptos que no adjudicaron en la fase Remunerada (proveniente del cierre de la fase Remunerada en la 005).
- **S3. Enmascaramiento del documento de identidad**: Se mantiene el mismo criterio de enmascaramiento definido en el proyecto (mostrar solo los dígitos extremos o últimos caracteres y ocultar el resto, sin exponer el número completo) en todo listado público y vista de Veedor.
- **S4. Notificaciones y resoluciones**: Las notificaciones por correo al postulante se simulan mediante el mismo mecanismo desacoplado de la 003 (conservando constancia y reintentos) y los números de Resolución Directoral se registran como metadato auditable con trazabilidad al Aprobador DIGEP.
- **S5. Límites de alcance**: Quedan fuera de la Spec 004 la conducción en vivo de la sala de adjudicación, el llamado en tiempo real, el temporizador de 30 segundos, la elección/desistimiento de plaza y las actas de adjudicación (todo ello corresponde a la **Spec 005**).
