# Feature Specification: Proceso, oferta de plazas y padrón de postulantes

**Feature Branch**: `001-proceso-oferta-padron`

**Created**: 2026-11-15

**Status**: Approved (2026-11-19); clarified and approved (2026-11-20); SC-017 quantified after the consistency analysis (2026-11-20) and adjusted by the project owner (2026-11-21)

**Input**: User description: "Sistema de adjudicación de plazas SERUMS. Como mínimo debe existir un administrador o rol específico que suba las plazas y los postulantes. Primera funcionalidad: configurar el proceso SERUMS, cargar y aprobar la oferta de plazas y cargar el padrón de postulantes."

## Clarifications

### Session 2026-11-19

- Q: ¿El padrón también debe ser aprobado por una segunda persona antes de quedar vigente? → A: Sí,
  con doble carga: dos Administradores funcionales distintos suben el padrón por separado, el
  sistema compara ambas cargas y el Aprobador DIGEP aprueba solo si coinciden; si no coinciden, el
  Aprobador las rechaza y se vuelve a empezar. Cada archivo subido queda registrado con su
  resultado (aceptado, con errores, rechazado, no aprobado o aprobado).
- Q: ¿La oferta de plazas también debe tener doble carga? → A: No. La oferta mantiene una sola
  carga y la aprobación del Aprobador DIGEP; la doble carga aplica solo al padrón.
- Q: ¿Cómo se corrige un error en la oferta o el padrón después de cerrar la preparación? → A: Solo
  con una resolución de la DIGEP que lo ordene (como en otros procesos públicos, por ejemplo los de
  la ONPE). Se registra la resolución, un Aprobador distinto confirma la reapertura, se desbloquean
  solo los elementos que nombra, se corrige con los flujos normales y se calculan huellas nuevas.
  Solo antes de que abra la inscripción. La normativa SERUMS revisada no define un protocolo de
  corrección, pero tampoco lo prohíbe: la DIGEP aprueba la oferta y el cronograma por resolución
  directoral, y la ley de procedimiento administrativo permite rectificar un acto con la misma
  forma del acto original. Para comprobar que solo se cambia lo que la resolución ordena, la
  resolución se registra con su alcance detallado (cada registro de la oferta o del padrón, o cada
  parámetro de la configuración, y si se agrega, modifica o retira). El Aprobador que confirma
  coteja ese alcance con el documento. Al cerrar otra vez, el sistema compara lo congelado con lo
  corregido y solo permite el cierre si los cambios coinciden exactamente con el alcance.
- Q: ¿Quién consulta la auditoría y el registro de archivos, y quién descarga los archivos
  originales? → A: El Administrador funcional, el Aprobador DIGEP y un rol nuevo de solo lectura,
  el Auditor (control interno), consultan la auditoría y el registro de archivos. Los archivos
  originales del padrón solo los descargan el Aprobador DIGEP y el Auditor; los de la oferta,
  también el Administrador funcional. Cada descarga queda en la auditoría.
- Q: ¿Las huellas se publican y qué pasa si se detecta una alteración sin resolución? → A: Se
  publican en una página pública protegida (solo huellas de conjuntos completos, sin datos
  personales, solo se agregan filas, cada fila firmada y con copia externa, separada del sistema).
  El sistema verifica las huellas de forma periódica y obligatoriamente antes de cada paso de no
  retorno (abrir la inscripción, publicar el orden de mérito, abrir cada sesión de adjudicación).
  Si no coinciden, el proceso pasa a "Integridad comprometida" y se bloquea. Antes de que haya
  adjudicaciones se restaura la última versión válida; con adjudicaciones ya hechas no se restaura
  automáticamente: se suspende lo pendiente, se genera un informe de impacto y la DIGEP resuelve
  por resolución.

### Session 2026-11-21

Revisión de calidad de requisitos con `checklists/integridad-cargas-flujos.md`.

- Q: ¿El grado de dificultad es del establecimiento o de la plaza? → A: De la plaza: lo declara
  cada fila de la oferta aprobada por resolución.
- Q: ¿La institución de una fila de la oferta debe ser la dueña del establecimiento? → A: Sí, según
  el catálogo de establecimientos.
- Q: ¿Qué pasa si la configuración cambia después de cargar la oferta o el padrón? → A: El cambio
  se permite; al cerrar se exige que la oferta y el padrón aprobados cumplan la configuración
  vigente.
- Q: ¿Cómo se sale de una corrección que ya no procede? → A: Un Aprobador DIGEP la cancela con
  motivo y documento; el proceso vuelve a "Listo para convocar" con sus huellas vigentes y la
  resolución queda usada.
- Q: ¿Cómo se comparan las dos cargas del padrón? → A: La nota por su valor numérico; los demás
  campos tal como vienen, sin normalizar, porque ambas copias salen del mismo archivo.
- Q: ¿Una persona en dos profesiones debe tener los mismos datos en ambas? → A: Sí, los mismos
  nombres y la misma condición de nacido en el extranjero.
- Q: ¿La oferta de prueba es la oficial del MINSA? → A: No: todos los datos de prueba son
  sintéticos; la oferta oficial solo sirvió de referencia de columnas y volúmenes.
- Q: ¿Cuánto se conservan los archivos y la auditoría? → A: No se borran desde el sistema; el plazo
  y la depuración se definen en la funcionalidad 005.

### Session 2026-12-05

Decisión tomada al implementar la historia 6.

- Q: ¿Una institución ofertante consulta el registro de archivos? → A: Sí, pero solo con sus
  propias cargas de oferta, para descargarlas; nunca ve las de otra institución ni las del padrón.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Crear y configurar un proceso SERUMS (Priority: P1)

El Administrador funcional crea un proceso (por ejemplo, "2026-II") y registra sus reglas: fórmula
y pesos del puntaje, bonificaciones aplicables, criterio de desempate, número de llamados y de
intentos, tiempo del turno, fases (remunerada y equivalente), profesiones admitidas y cronograma.
Cada regla indica la norma que la sustenta. Mientras el proceso está en preparación puede
corregirlas, y cada cambio queda como una versión nueva.

**Why this priority**: Sin un proceso configurado no hay dónde cargar plazas ni postulantes. Además,
las reglas cambian de un proceso a otro: las bonificaciones del puntaje se eliminaron en 2026-II.

**Independent Test**: Se crea un proceso con las reglas del instructivo 2026-II y se comprueba que
quedan registradas con su norma de sustento y que un cambio genera una versión nueva sin borrar la
anterior.

**Acceptance Scenarios**:

1. **Given** un Administrador funcional con sesión iniciada, **When** crea el proceso "2026-II" con
   todas sus reglas y la norma que sustenta cada una, **Then** el proceso queda en estado
   "En preparación" y sus reglas se pueden consultar.
2. **Given** un proceso en preparación, **When** el administrador cambia el tiempo del turno e
   indica el motivo, **Then** se registra una versión nueva de la configuración con autor, fecha y
   motivo, y la versión anterior sigue consultable.
3. **Given** un proceso al que le falta una regla obligatoria o su norma de sustento, **When** el
   administrador intenta darlo por configurado, **Then** el sistema lo impide e indica qué falta.
4. **Given** que ya existe el proceso "2026-II", **When** se intenta crear otro con el mismo año y
   periodo, **Then** el sistema lo rechaza.
5. **Given** un proceso listo para convocar, **When** alguien intenta modificar una regla, **Then**
   el sistema lo rechaza y registra el intento.

---

### User Story 2 - Cargar la oferta de plazas (Priority: P1)

El Administrador funcional sube el archivo de la oferta de plazas del proceso. El sistema revisa
cada fila (institución ofertante, establecimiento y su código, ubicación, profesión, modalidad,
grado de dificultad y cantidad), iguala las diferencias de escritura (tildes, mayúsculas, espacios)
y devuelve un resultado: cuántas plazas son válidas y, para cada fila con error, su número y el
motivo. La oferta queda como borrador hasta que se aprueba.

**Why this priority**: Es el requisito mínimo declarado del sistema y la base del catálogo que
verán los postulantes. Hoy la oferta se consolida a mano desde cuadros con datos inconsistentes.

**Independent Test**: Se sube una oferta sintética de 15 000 plazas y se verifica que el total de
plazas cargadas coincide con el del archivo, y que las filas con errores sembrados se reportan con
su motivo.

**Acceptance Scenarios**:

1. **Given** un proceso en preparación, **When** el administrador sube un archivo de oferta válido,
   **Then** el sistema muestra el total de plazas por profesión, modalidad e institución, y la
   oferta queda en estado "Borrador".
2. **Given** un archivo con filas inválidas (código de establecimiento inexistente, ubicación que no
   corresponde, profesión no admitida, cantidad no positiva), **When** se sube, **Then** el sistema
   no incorpora ninguna fila y entrega un reporte con cada fila errónea y su motivo.
3. **Given** un archivo donde el mismo departamento aparece escrito con y sin tilde, **When** se
   sube, **Then** el sistema lo reconoce como el mismo lugar y no genera duplicados.
4. **Given** un archivo con dos filas para el mismo establecimiento, profesión y modalidad, **When**
   se sube, **Then** el sistema lo reporta como duplicado y pide corregirlo.
5. **Given** una oferta en borrador, **When** el administrador sube una versión corregida, **Then**
   reemplaza al borrador y la versión previa queda en el historial.
6. **Given** dos administradores que cargan la oferta del mismo proceso a la vez sobre la misma
   versión, **When** ambas cargas terminan, **Then** prevalece una sola y la otra persona recibe el
   aviso de revisar la versión vigente. (RN-057)

---

### User Story 3 - Cargar el padrón de postulantes habilitados (Priority: P1)

Dos Administradores funcionales distintos suben, cada uno por su cuenta, el padrón del proceso: la
lista de profesionales que rindieron la Evaluación SERUMS y que, por tanto, pueden inscribirse.
Cada registro trae el documento de identidad, nombres, profesión, nota de la evaluación y si nació
en el extranjero. El sistema valida cada archivo, compara las dos cargas registro por registro y
deja el padrón pendiente de aprobación. El Aprobador DIGEP revisa la comparación: si ambas cargas
coinciden, aprueba el padrón; si no, lo rechaza con un motivo y se debe volver a cargar dos veces.
Solo quien figura en el padrón aprobado podrá inscribirse después, y verá su nota sin poder
modificarla.

**Why this priority**: Es la otra mitad del requisito mínimo declarado. La normativa establece que
postula quien rindió la Evaluación y que vale la nota de la última rendida. Como el padrón trae las
notas, la doble carga y la aprobación impiden que una sola persona altere el puntaje de los
postulantes.

**Independent Test**: Dos administradores suben un padrón sintético de 40 000 registros y el
Aprobador lo aprueba; se verifica que el total por profesión coincide con el archivo, que los
registros con errores sembrados se reportan y que dos cargas con una sola nota distinta no se
pueden aprobar.

**Acceptance Scenarios**:

1. **Given** un proceso en preparación, **When** un administrador sube un padrón válido, **Then** el
   sistema muestra el total de habilitados por profesión y el padrón queda "Esperando segunda
   carga".
2. **Given** un padrón con registros inválidos (documento repetido en la misma profesión, profesión
   no admitida, nota fuera de rango, campos vacíos), **When** se sube, **Then** el sistema no
   incorpora ningún registro y entrega un reporte con cada registro erróneo y su motivo.
3. **Given** un padrón esperando segunda carga, **When** el mismo administrador que hizo la primera
   intenta hacer la segunda, **Then** el sistema lo impide.
4. **Given** un padrón esperando segunda carga, **When** otro administrador sube un archivo con el
   mismo contenido, **Then** el padrón pasa a "Pendiente de aprobación" y la comparación indica que
   ambas cargas coinciden.
5. **Given** dos cargas válidas que difieren en al menos un registro, **When** el Aprobador revisa
   la comparación, **Then** ve cada registro distinto con el valor de cada carga y no puede aprobar
   el padrón.
6. **Given** un padrón pendiente de aprobación, **When** el Aprobador lo rechaza con un motivo,
   **Then** ambas cargas quedan "No aprobadas" y el proceso vuelve a necesitar dos cargas nuevas.
7. **Given** un padrón pendiente de aprobación con cargas coincidentes, **When** lo aprueba un
   Aprobador que no hizo ninguna de las dos cargas, **Then** el padrón pasa a "Aprobado" y
   reemplaza al aprobado anterior, que queda en el historial.
8. **Given** un padrón que viene con un control de integridad, **When** el contenido no coincide con
   ese control, **Then** el sistema rechaza la carga.
9. **Given** un padrón cargado, **When** cualquier usuario intenta modificar una nota, **Then** el
   sistema no lo permite.
10. **Given** varias cargas de padrón en el proceso (aceptadas, con errores, rechazadas, no
    aprobadas y aprobadas), **When** se consulta el registro de archivos, **Then** cada archivo
    aparece con quién lo subió, cuándo, su huella y su estado.
11. **Given** un archivo de padrón en el registro, **When** un Administrador funcional intenta
    descargarlo, **Then** el sistema lo impide; **When** lo descarga el Aprobador DIGEP o el
    Auditor, **Then** la descarga queda registrada en la auditoría con quién y cuándo.
12. **Given** un usuario con rol Auditor, **When** intenta cargar, aprobar, cerrar o reabrir,
    **Then** el sistema lo impide, porque su rol es solo de lectura.
13. **Given** un padrón pendiente de aprobación, **When** un administrador sube otra carga,
    **Then** el sistema la rechaza hasta que el Aprobador decida. (RN-053)
14. **Given** un padrón donde el mismo documento figura en dos profesiones con nombres distintos,
    **When** se sube, **Then** el sistema no incorpora ningún registro y reporta ambos. (RN-049)
15. **Given** cargas, rechazos y descargas sobre el padrón, **When** el Auditor consulta la
    auditoría, **Then** ve cada cambio, intento rechazado y descarga con usuario, rol, fecha y hora,
    origen, acción, elemento y resultado, no ve las consultas, y ninguna entrada puede modificarse
    ni borrarse. (RN-054)

---

### User Story 4 - Aprobar la oferta de plazas (Priority: P2)

Un Aprobador de la DIGEP revisa la oferta en borrador (totales y detalle) y la aprueba o la
devuelve con observaciones. Quien cargó la oferta no puede aprobarla. Al aprobarla se registra el
número de la resolución que la sustenta y la oferta deja de ser editable.

**Why this priority**: La normativa exige que la oferta la apruebe la DIGEP por resolución. Separar
a quien carga de quien aprueba evita errores y manipulaciones.

**Independent Test**: Con dos usuarios distintos, uno carga la oferta y el otro la aprueba; se
verifica que el primero no puede aprobarla y que, aprobada, ya no admite cambios.

**Acceptance Scenarios**:

1. **Given** una oferta en borrador cargada por otra persona, **When** el Aprobador la aprueba e
   indica el número de resolución, **Then** la oferta pasa a "Aprobada" y deja de ser editable.
2. **Given** una oferta en borrador, **When** quien la cargó intenta aprobarla, **Then** el sistema
   lo impide.
3. **Given** una oferta en borrador, **When** el Aprobador la devuelve con observaciones, **Then**
   vuelve a quien la cargó con las observaciones visibles.
4. **Given** una oferta aprobada y el proceso aún en preparación, **When** hay que corregirla,
   **Then** solo puede hacerse con una carga nueva y una aprobación nueva, y ambas versiones quedan
   en el historial.
5. **Given** una oferta devuelta, **When** el Aprobador intenta aprobarla o el administrador intenta
   marcar el proceso como listo, **Then** el sistema lo impide y pide una carga nueva. (RN-058)
6. **Given** un usuario con los roles de Administrador y de Aprobador que cargó la oferta, **When**
   intenta aprobarla, **Then** el sistema lo impide; **When** aprueba una oferta cargada por otra
   persona, **Then** lo permite. (RN-056)

---

### User Story 5 - Cerrar la preparación del proceso (Priority: P2)

Cuando la configuración está completa, la oferta aprobada y el padrón aprobado, el Administrador
funcional marca el proceso como "Listo para convocar". Desde ese momento la configuración, la
oferta y el padrón quedan congelados, cada uno con una huella de integridad que permite demostrar
después que no cambiaron.

**Why this priority**: Da un punto de corte verificable antes de abrir la inscripción y sustenta la
transparencia del proceso.

**Independent Test**: Se cierra la preparación de un proceso completo y se verifica que los tres
elementos quedan bloqueados y que su huella de integridad, al recalcularse, coincide.

**Acceptance Scenarios**:

1. **Given** un proceso con configuración completa, oferta aprobada y padrón aprobado, **When** el
   administrador lo marca como listo, **Then** el proceso cambia de estado y los tres elementos
   quedan congelados con su huella de integridad.
2. **Given** un proceso al que le falta alguno de los tres elementos, **When** el administrador
   intenta marcarlo como listo, **Then** el sistema lo impide e indica qué falta.
3. **Given** un proceso listo para convocar y sin reapertura por resolución, **When** se intenta
   cargar otra oferta u otro padrón, **Then** el sistema lo rechaza y registra el intento.

---

### User Story 6 - Carga de la oferta por cada institución ofertante (Priority: P3)

Cada institución ofertante (MINSA, direcciones regionales de salud, EsSalud, sanidades) carga solo
sus propias plazas. El Administrador funcional ve el avance por institución y consolida la oferta
nacional a partir de esas cargas.

**Why this priority**: Refleja el flujo de la norma (cada institución firma su oferta), pero el
sistema puede operar y demostrarse con la carga consolidada del administrador.

**Independent Test**: Dos instituciones cargan sus plazas por separado; se verifica que ninguna ve
ni modifica las de la otra y que la oferta consolidada suma ambas.

**Acceptance Scenarios**:

1. **Given** un usuario de una institución ofertante, **When** carga un archivo con plazas de otra
   institución, **Then** el sistema rechaza la carga e indica las filas ajenas.
2. **Given** cargas de varias instituciones, **When** el administrador consolida, **Then** la oferta
   nacional en borrador contiene la suma de todas y señala qué instituciones aún no cargaron.

---

### User Story 7 - Corregir un proceso congelado mediante resolución (Priority: P2)

Si después de cerrar la preparación se descubre un error en la configuración, la oferta o el
padrón, solo puede corregirse si la DIGEP emite una resolución que lo ordena. El Administrador
funcional registra la resolución (número, fecha, tipo, motivo, documento escaneado y su alcance
detallado: qué registros de la oferta o del padrón, o qué parámetros de la configuración, se
agregan, modifican o retiran) y solicita la reapertura; un Aprobador DIGEP distinto coteja el
alcance con el documento y la confirma. El proceso pasa a "En corrección" y solo se desbloquean los
elementos que nombra la resolución. Se corrigen con los mismos flujos de siempre (carga y aprobación
de la oferta, doble carga y aprobación del padrón). Al cerrar otra vez, el sistema compara lo
congelado con lo corregido: si hay un cambio que el alcance no declara, o falta uno que sí declara,
no permite el cierre. Si coinciden, calcula huellas nuevas ligadas a la resolución y guarda el
informe de cambios. Las huellas anteriores se conservan. La reapertura solo es posible antes de que
abra la inscripción.

**Why this priority**: En un proceso real los errores aparecen tarde. La normativa reserva a la
DIGEP la aprobación de la oferta y del cronograma por resolución directoral, así que solo otra
resolución puede cambiarlos. Exigirla impide que alguien reabra el proceso a voluntad.

**Independent Test**: Sobre un proceso listo para convocar se registra una resolución que corrige
solo el padrón, se reabre, se corrige y se vuelve a cerrar; se verifica que la oferta nunca se
desbloqueó, que las huellas nuevas y las anteriores son consultables y que todo quedó ligado a la
resolución.

**Acceptance Scenarios**:

1. **Given** un proceso listo para convocar, **When** alguien intenta reabrirlo sin registrar una
   resolución, **Then** el sistema lo impide.
2. **Given** una resolución registrada que corrige el padrón, **When** el Aprobador DIGEP confirma
   la reapertura, **Then** el proceso pasa a "En corrección" y solo el padrón admite cargas nuevas.
3. **Given** una solicitud de reapertura, **When** intenta confirmarla la misma persona que la
   registró, **Then** el sistema lo impide.
4. **Given** un proceso en corrección, **When** se intenta modificar un elemento que la resolución
   no nombra, **Then** el sistema lo rechaza y registra el intento.
5. **Given** un proceso en corrección con los elementos corregidos y aprobados, **When** el
   administrador lo vuelve a marcar como listo, **Then** se calculan huellas nuevas ligadas a la
   resolución y las anteriores siguen consultables.
6. **Given** un proceso cuya inscripción ya abrió, **When** se intenta registrar una reapertura,
   **Then** el sistema lo impide.
7. **Given** una resolución ya usada para una reapertura, **When** se intenta usarla para otra,
   **Then** el sistema lo impide.
8. **Given** una resolución cuyo alcance declara modificar la nota de un solo postulante, **When**
   el padrón corregido cambia además a otro postulante, **Then** el sistema no permite cerrar,
   muestra el cambio fuera del alcance y registra el intento.
9. **Given** una resolución cuyo alcance declara retirar dos plazas, **When** el administrador
   intenta cerrar habiendo retirado solo una, **Then** el sistema no permite cerrar y muestra el
   cambio declarado que falta.
10. **Given** una corrección cerrada, **When** cualquier usuario autorizado consulta la reapertura,
    **Then** ve el alcance declarado, el informe de cambios aplicados y que ambos coinciden.
11. **Given** una resolución registrada, **When** alguien intenta reemplazar su documento o
    cambiar su alcance después de confirmada la reapertura, **Then** el sistema lo impide.
12. **Given** una reapertura solicitada, **When** el Aprobador la rechaza con un motivo, **Then**
    el proceso sigue "Listo para convocar" y la resolución puede corregirse y presentarse de nuevo.
    (RN-034)
13. **Given** un proceso en corrección cuya resolución fue anulada, **When** un Aprobador DIGEP
    cancela la corrección con motivo y documento, **Then** se descartan las versiones corregidas,
    el proceso vuelve a "Listo para convocar" con sus huellas vigentes y la resolución queda usada.
    (RN-051)
14. **Given** una reapertura solicitada y aún sin decidir, **When** se solicita otra para el mismo
    proceso, **Then** el sistema la rechaza y el proceso sigue "Listo para convocar". (RN-050)

---

### User Story 8 - Publicar las huellas y responder a una alteración (Priority: P2)

Cada vez que el proceso se cierra (la primera vez o tras una corrección), el sistema publica en
una página pública las huellas de la configuración, la oferta y el padrón, con la fecha y, si es
una corrección, el número de la resolución. La página no tiene datos personales, solo agrega filas
y cada fila va firmada. El sistema recalcula las huellas cada cierto tiempo y obligatoriamente
antes de cada paso de no retorno. Si una no coincide con la publicada, el proceso pasa a
"Integridad comprometida", se bloquea y se avisa al Auditor y al Aprobador DIGEP. Lo que sigue
depende de la fase: antes de que haya adjudicaciones se restaura la última versión válida; con
adjudicaciones ya hechas se suspende lo pendiente y se genera un informe de impacto para que la
DIGEP resuelva.

**Why this priority**: Una huella guardada solo dentro del sistema puede alterarse junto con los
datos. Publicarla fija una referencia externa que nadie mueve en silencio, y verificarla antes de
cada paso de no retorno evita que se adjudique con datos alterados.

**Independent Test**: Se cierra un proceso, se altera a mano una nota del padrón en la base de
datos y se intenta abrir la inscripción; se verifica que el paso se bloquea, que el proceso queda
en "Integridad comprometida", que se restaura la versión válida y que la página pública conserva
la huella original y muestra el incidente.

**Acceptance Scenarios**:

1. **Given** un proceso que se marca como listo para convocar, **When** termina el cierre,
   **Then** la página pública muestra una fila nueva con las tres huellas, la fecha y su firma.
2. **Given** una corrección cerrada, **When** se consulta la página pública, **Then** aparece una
   fila nueva con el número de la resolución y las filas anteriores siguen sin cambios.
3. **Given** cualquier visitante sin sesión, **When** consulta la página pública, **Then** no ve
   ningún dato personal ni ninguna huella de un registro individual.
4. **Given** una fila publicada, **When** alguien altera su huella, **Then** la verificación de la
   firma falla y cualquiera puede comprobarlo con la clave pública.
5. **Given** un padrón congelado alterado fuera de los flujos del sistema, **When** se intenta abrir
   la inscripción, **Then** el sistema no lo permite, pasa el proceso a "Integridad comprometida"
   y avisa al Auditor y al Aprobador DIGEP.
6. **Given** un proceso en "Integridad comprometida" sin adjudicaciones, **When** el Aprobador DIGEP
   ordena restaurar, **Then** se recupera la última versión cuya huella coincide con la publicada y
   la versión alterada se conserva como evidencia.
7. **Given** un proceso en "Integridad comprometida" con adjudicaciones ya hechas, **When** se
   detecta la alteración, **Then** el sistema no restaura, genera el informe de impacto con los
   registros alterados y las adjudicaciones que dependen de ellos, y espera una resolución.
8. **Given** un proceso en "Integridad comprometida", **When** se consulta la página pública,
   **Then** se muestra el aviso del incidente y, cuando se resuelve, cómo se resolvió.
9. **Given** un proceso en corrección que solo desbloqueó el padrón, **When** se altera a mano la
   oferta congelada, **Then** la verificación lo detecta y el proceso pasa a "Integridad
   comprometida"; **When** solo cambia el padrón mediante la corrección, **Then** no se considera
   una alteración. (RN-052)
10. **Given** la página pública sin responder, **When** el administrador cierra el proceso,
    **Then** el cierre se completa y la fila aparece publicada cuando la página vuelve a responder.
    (RN-055)

---

### Edge Cases

- El archivo no tiene el formato esperado (faltan columnas, es otro tipo de archivo o está vacío):
  se rechaza completo con un mensaje que explica el problema.
- La carga se interrumpe a la mitad: no queda una carga parcial y el estado anterior se conserva.
- Dos administradores cargan la oferta del mismo proceso al mismo tiempo: prevalece una sola carga
  y la otra persona recibe un aviso.
- Un establecimiento cambió de nombre pero conserva su código: se identifica por el código.
- El padrón trae a la misma persona en dos profesiones: se admite; lo que no se admite es el mismo
  documento repetido dentro de la misma profesión.
- Un registro del padrón indica que la persona nació en el extranjero: el dato se conserva, porque
  más adelante limita qué plazas puede adjudicar.
- Se sube por error el archivo de otro proceso: si el archivo declara un proceso distinto, el
  sistema lo advierte y no lo carga.
- La oferta trae una profesión que el proceso no admite: la fila es inválida.
- Se intenta aprobar una oferta que acaba de ser reemplazada por otra carga: la aprobación se
  rechaza y se pide revisar la versión vigente.
- Dos personas cambian a la vez el mismo elemento (configuración, carga, aprobación o cierre):
  prevalece el primer cambio y el otro se rechaza pidiendo revisar la versión vigente (RN-057).
- Una persona tiene los roles de Administrador y de Aprobador: puede aprobar, pero nunca lo que ella
  misma cargó o solicitó (RN-056).
- La página pública no responde al cerrar: el cierre se completa y la fila se publica cuando
  vuelva a estar disponible (RN-055).
- Un archivo subido contiene un virus: la carga se rechaza y el archivo nunca se puede descargar
  (FR-083).
- El antivirus no está disponible al subir un archivo: la carga se procesa igual, pero su archivo
  no se puede descargar hasta que pase el análisis (FR-083).
- Una carga del padrón llega con errores: no cuenta como una de las dos cargas (RN-053).

## Requirements *(mandatory)*

### Business Rules

Reglas del negocio que esta funcionalidad debe hacer cumplir. **Norma** indica la disposición que
la exige; **Equipo** indica una regla de robustez propuesta, que no proviene de una norma.

| Código | Regla | Origen |
|---|---|---|
| RN-001 | Un proceso se identifica por año y periodo; no existen dos procesos con el mismo año y periodo. | Equipo |
| RN-002 | Las reglas del proceso (pesos del puntaje, bonificaciones, desempate, llamados, intentos, tiempo del turno, fases) son parámetros de cada proceso, no valores fijos del sistema. | Norma — cambian por resolución en cada proceso (RM 617-2026/MINSA; Instructivo 2026-II) |
| RN-003 | Cada regla del proceso indica la norma que la sustenta. | Equipo |
| RN-004 | El puntaje final pondera 70 % la evaluación y 30 % el promedio ponderado, con cuatro decimales. | Norma — DS 005-97-SA, art. 26 (mod. RM 617-2026); Instructivo 2026-II, 4.27 |
| RN-005 | Desde 2026-II no hay bonificaciones en el puntaje. | Norma — RM 617-2026/MINSA |
| RN-006 | Las profesiones admitidas son una lista cerrada por proceso. | Norma — DS 005-97-SA, art. 6 (mod. RM 428-2025) |
| RN-007 | Hay dos modalidades de plaza: remunerada y equivalente. | Norma — DS 005-97-SA, art. 9 |
| RN-008 | Cada plaza pertenece a una institución ofertante. | Norma — DS 005-97-SA, arts. 11 y 22 |
| RN-009 | La oferta la aprueba la DIGEP y la aprobación registra el número de la resolución. | Norma — DS 005-97-SA, Novena Disp. Final; Instructivo 2026-II, num. 5 |
| RN-010 | Quien carga la oferta no la aprueba. | Equipo — separación de funciones |
| RN-011 | Solo puede inscribirse quien figura en el padrón: los que rindieron la Evaluación SERUMS. | Norma — DS 005-97-SA, art. 23 |
| RN-012 | La nota de la evaluación llega en el padrón y nadie la modifica en el sistema. | Norma — DS 005-97-SA, art. 23; Instructivo 2026-II, 6.6.3 E |
| RN-013 | El padrón conserva si la persona nació en el extranjero, porque esa condición restringe las plazas de sanidades de las FF.AA. y la PNP. | Norma — Instructivo 2026-II, 10.1.8 |
| RN-014 | Una carga es completa o nula: si una fila es inválida no se incorpora ninguna. | Equipo |
| RN-015 | Nada se borra: toda corrección es una versión nueva y la anterior queda consultable. | Equipo |
| RN-016 | El proceso solo queda listo para convocar con configuración completa, oferta aprobada y padrón aprobado, y con la oferta y el padrón coherentes con la configuración vigente (profesiones admitidas, fases y rango de notas). | Equipo |
| RN-017 | Listo para convocar, la configuración, la oferta y el padrón quedan congelados con una huella de integridad; solo se desbloquean por una reapertura (RN-030). | Equipo |
| RN-018 | El padrón no contiene datos de salud ni de discapacidad. | Norma — RM 617-2026/MINSA (ya no se piden); Ley 29733 |
| RN-019 | Una fila de la oferta es válida si tiene institución ofertante reconocida y dueña del establecimiento según el catálogo, establecimiento y código existentes, ubicación coherente (departamento, provincia, distrito), profesión admitida, modalidad válida, grado de dificultad válido (GD-1 a GD-5) y cantidad positiva. El grado de dificultad es un dato de la plaza. | Equipo |
| RN-020 | Los nombres se comparan sin distinguir tildes, mayúsculas ni espacios sobrantes. | Equipo |
| RN-021 | No hay dos filas de oferta con el mismo establecimiento, profesión y modalidad. | Equipo |
| RN-022 | Un registro del padrón es válido si tiene documento de identidad DNI (8 dígitos) o carné de extranjería (9 a 12 caracteres alfanuméricos), al menos un apellido, nombres, profesión admitida, nota entre la nota mínima y la máxima de la configuración vigente (hasta 4 decimales) y la condición de nacido en el extranjero (sí o no). | Equipo |
| RN-023 | Un documento de identidad no se repite dentro de la misma profesión del padrón. | Equipo |
| RN-024 | Un archivo de carga solo se acepta si es `.xlsx` o `.csv`, tiene exactamente las columnas de la plantilla (ninguna adicional), no supera 20 MB ni 100 000 filas de datos y no está vacío. | Equipo — seguridad |
| RN-025 | El padrón se carga dos veces, por dos Administradores funcionales distintos, de forma independiente. | Equipo — seguridad (doble carga) |
| RN-026 | Dos cargas del padrón coinciden si tienen exactamente los mismos registros con los mismos valores, sin importar el orden de las filas. La nota se compara por su valor numérico; los demás campos, tal como vienen, sin normalizar. | Equipo |
| RN-027 | El padrón solo se aprueba si sus dos cargas coinciden, y no lo aprueba quien hizo alguna de ellas. | Equipo — separación de funciones |
| RN-028 | Si el Aprobador rechaza el padrón, ambas cargas quedan no aprobadas y se requieren dos cargas nuevas. | Equipo |
| RN-029 | Todo archivo subido se conserva con su autor, fecha, huella y estado (aceptado, con errores, rechazado, no aprobado o aprobado), aunque nunca llegue a usarse. Nada se borra desde el sistema; el plazo de conservación y la depuración se definen en la funcionalidad 005. | Equipo — auditoría |
| RN-030 | Un proceso congelado solo se reabre si lo ordena una resolución de la DIGEP registrada en el sistema con su número, fecha, tipo (rectificación o modificación), motivo, alcance (RN-036) y documento. | Norma — DS 005-97-SA, Novena Disp. Final (la DIGEP aprueba oferta y cronograma por RD); TUO Ley 27444, art. 212 (la rectificación adopta la forma del acto original) [NV] |
| RN-031 | La reapertura la registra un Administrador funcional y la confirma un Aprobador DIGEP distinto. | Equipo — separación de funciones |
| RN-032 | Durante la corrección solo se modifican los elementos que nombra la resolución. | Equipo |
| RN-033 | No se reabre un proceso cuya inscripción ya abrió. La inscripción está abierta desde que la funcionalidad 003 registra su apertura, no por la fecha del cronograma. | Equipo |
| RN-034 | Una resolución sirve para una sola reapertura. Una solicitud rechazada por el Aprobador no la consume: la resolución puede corregirse y presentarse de nuevo. | Equipo |
| RN-035 | Las huellas de cada cierre se conservan y cada huella nueva queda ligada a la resolución que motivó la corrección. | Equipo |
| RN-036 | El alcance de una resolución enumera cada cambio que ordena: el registro afectado (plaza por establecimiento, profesión y modalidad; postulante por documento y profesión; o parámetro de la configuración) y la acción (agregar, modificar o retirar). | Equipo — control de alcance |
| RN-037 | Un proceso en corrección solo vuelve a cerrarse si los cambios entre lo congelado y lo corregido coinciden exactamente con el alcance de la resolución: ninguno de más y ninguno de menos. | Equipo — control de alcance |
| RN-038 | Confirmada la reapertura, el documento y el alcance de la resolución ya no se modifican; la huella del documento se guarda al registrarlo. | Equipo — integridad |
| RN-039 | La auditoría y el registro de archivos los consultan el Administrador funcional, el Aprobador DIGEP y el Auditor. Cada institución ofertante consulta en el registro solo sus propias cargas de oferta. Los archivos del padrón solo los descargan el Aprobador DIGEP y el Auditor; los de la oferta, además, el Administrador funcional, y cada institución ofertante, los de sus propias cargas. | Equipo — mínimo privilegio; Ley 29733 |
| RN-040 | El Auditor solo consulta: no carga, no aprueba, no cierra ni reabre. Puede pedir una verificación de huellas, porque no cambia datos; si detecta una alteración, el incidente lo registra el sistema. | Equipo — separación de funciones |
| RN-041 | Cada descarga de un archivo subido queda registrada en la auditoría. | Equipo — auditoría |
| RN-042 | Cada cierre publica en una página pública las huellas de la configuración, la oferta y el padrón completos, con la fecha y la resolución si la hay; nunca huellas de registros individuales ni datos personales. | Equipo — transparencia; Ley 29733 |
| RN-043 | Lo publicado solo crece: ninguna fila se edita ni se borra, y cada fila va firmada y con copia fuera del sistema. | Equipo — integridad |
| RN-044 | Las huellas se verifican contra las publicadas cada hora como máximo y obligatoriamente antes de abrir la inscripción, publicar el orden de mérito y abrir cada sesión de adjudicación; si no coinciden, ese paso no se abre. | Equipo — integridad |
| RN-045 | Si una huella no coincide, el proceso pasa a "Integridad comprometida", se bloquea toda acción que lo cambie salvo las del incidente (las consultas y la verificación siguen disponibles) y se avisa al Auditor y al Aprobador DIGEP. | Equipo — respuesta a incidentes |
| RN-046 | Sin adjudicaciones hechas, el Aprobador DIGEP ordena restaurar la última versión cuya huella coincide con la de la última fila publicada del proceso; la versión alterada se conserva como evidencia. | Equipo |
| RN-047 | Con adjudicaciones hechas, el sistema no restaura: suspende lo pendiente, genera un informe de impacto y el proceso solo se reanuda con una resolución de la DIGEP; ninguna adjudicación se anula ni se rehace sin ella. | Norma — TUO Ley 27444, art. 213 (nulidad de oficio) [NV]; Equipo |
| RN-048 | El cronograma del proceso registra el inicio y el fin de cada actividad del cronograma oficial; las actividades de convocatoria, inscripción y adjudicación son obligatorias y las de inicio e inducción, opcionales. | Norma — DS 005-97-SA, Novena Disp. Final (la DIGEP aprueba el cronograma por RD); Cronograma externo del Proceso SERUMS 2026-II (ETN SERUMS, 14-08-2026) |
| RN-049 | Si la misma persona figura en dos profesiones del padrón, sus nombres y su condición de nacido en el extranjero son iguales en ambos registros. | Equipo — integridad |
| RN-050 | Un proceso tiene como máximo una solicitud de reapertura pendiente; mientras se decide, sigue "Listo para convocar". | Equipo |
| RN-051 | Un Aprobador DIGEP puede cancelar una corrección con motivo y documento: se descartan las versiones corregidas, el proceso vuelve a "Listo para convocar" con sus huellas vigentes y la resolución queda usada. | Equipo |
| RN-052 | Durante una corrección se verifican contra lo publicado los elementos no desbloqueados; los desbloqueados se verifican al volver a cerrar. | Equipo — integridad |
| RN-053 | Una carga del padrón con errores o rechazada no cuenta como una de las dos cargas; mientras el padrón espera la decisión del Aprobador no se aceptan cargas nuevas. | Equipo |
| RN-054 | Cada entrada de la auditoría registra usuario, rol, fecha y hora, origen, acción, elemento y resultado. Se registran los cambios, los intentos rechazados y las descargas; las consultas no. La auditoría no se modifica ni se borra. | Equipo — auditoría (RNF-12) |
| RN-055 | El cierre no depende de la página pública: si la publicación falla, el cierre se completa y la fila se reintenta hasta publicarse. | Equipo — disponibilidad |
| RN-056 | La separación de funciones se aplica por persona: quien tiene varios roles nunca aprueba ni confirma lo que él mismo cargó o solicitó. | Equipo — separación de funciones |
| RN-057 | Todo cambio se hace sobre la versión que el usuario vio; si otra persona la cambió antes, se rechaza y se pide revisar la versión vigente. | Equipo — concurrencia |
| RN-058 | Una oferta devuelta no se aprueba: se corrige con una carga nueva, y mientras tanto el proceso no puede cerrarse. | Equipo |

### Estados del proceso

| Estado | Se llega cuando | Quién lo provoca | Qué se puede cambiar |
|---|---|---|---|
| En preparación | Se crea el proceso | Administrador funcional | Configuración, oferta y padrón |
| Listo para convocar | Se cierra con todo completo y coherente (RN-016), se cierra una corrección (RN-037), se cancela una corrección (RN-051) o se restaura tras un incidente (RN-046) | Administrador funcional; Aprobador DIGEP al cancelar o restaurar | Nada; solo se solicita una reapertura (RN-030) |
| En corrección | Se confirma una reapertura | Aprobador DIGEP distinto de quien la solicitó (RN-031) | Solo lo que nombra la resolución (RN-032) |
| Integridad comprometida | Una huella no coincide con la publicada (RN-045) | El sistema | Solo las acciones del incidente |

### Functional Requirements

Cada requisito describe una sola capacidad. Las condiciones están en las reglas de negocio (RN) y
la forma de comprobarlo, en los escenarios de aceptación de cada historia.

**Proceso y configuración**

- **FR-001**: El sistema MUST permitir al Administrador funcional crear un proceso SERUMS. (RN-001)
- **FR-002**: El sistema MUST permitir registrar las reglas del proceso. (RN-002, RN-004, RN-005,
  RN-007)
- **FR-003**: El sistema MUST permitir registrar la norma que sustenta cada regla. (RN-003)
- **FR-004**: El sistema MUST permitir definir las profesiones admitidas en el proceso. (RN-006)
- **FR-005**: El sistema MUST permitir registrar el inicio y el fin de cada hito del cronograma del
  proceso. (RN-048)
- **FR-006**: El sistema MUST guardar una versión nueva de la configuración en cada cambio. (RN-015)
- **FR-007**: El sistema MUST permitir consultar el historial de versiones de la configuración.

**Oferta de plazas**

- **FR-008**: El sistema MUST permitir descargar la plantilla del archivo de oferta.
- **FR-009**: El sistema MUST permitir al Administrador funcional cargar la oferta de plazas desde
  un archivo.
- **FR-010**: El sistema MUST validar cada fila de la oferta cargada. (RN-019, RN-020, RN-021)
- **FR-011**: El sistema MUST rechazar la carga completa si alguna fila es inválida. (RN-014)
- **FR-012**: El sistema MUST generar un reporte descargable con los errores de la carga.
- **FR-013**: El sistema MUST mostrar los totales de la oferta por profesión, modalidad e
  institución.
- **FR-014**: El sistema MUST permitir al Aprobador aprobar la oferta. (RN-009)
- **FR-015**: El sistema MUST permitir al Aprobador devolver la oferta con observaciones.
- **FR-016**: El sistema MUST impedir que quien cargó la oferta la apruebe. (RN-010)
- **FR-017**: El sistema MUST permitir consultar el historial de versiones de la oferta. (RN-015)

**Padrón de postulantes**

- **FR-018**: El sistema MUST permitir descargar la plantilla del archivo de padrón.
- **FR-019**: El sistema MUST permitir al Administrador funcional cargar el padrón de postulantes
  habilitados desde un archivo. (RN-011)
- **FR-020**: El sistema MUST validar cada registro del padrón cargado. (RN-022, RN-023, RN-018)
- **FR-021**: El sistema MUST rechazar la carga completa si algún registro es inválido. (RN-014)
- **FR-022**: El sistema MUST verificar el SHA-256 del archivo de padrón cuando quien lo carga
  declara el que entregó la entidad evaluadora (declararlo es opcional).
- **FR-023**: El sistema MUST mostrar el total del padrón y su desglose por profesión.
- **FR-024**: El sistema MUST impedir que se modifique la nota de la evaluación. (RN-012)
- **FR-025**: El sistema MUST permitir consultar el historial de versiones del padrón. (RN-015)

**Cierre de la preparación**

- **FR-026**: El sistema MUST permitir al Administrador funcional marcar el proceso como listo para
  convocar. (RN-016)
- **FR-027**: El sistema MUST bloquear la configuración, la oferta y el padrón al cerrar la
  preparación. (RN-017)
- **FR-028**: El sistema MUST generar una huella de integridad de la configuración, la oferta y el
  padrón congelados. (RN-017)
- **FR-029**: El sistema MUST permitir verificar la huella de integridad.

**Trazabilidad y acceso**

- **FR-030**: El sistema MUST registrar en la auditoría cada cambio e intento rechazado sobre el
  proceso, la oferta y el padrón. (RN-054)
- **FR-031**: El sistema MUST restringir cada acción al rol que le corresponde.

**Carga por institución ofertante**

- **FR-032**: El sistema MUST permitir a una institución ofertante cargar sus propias plazas.
  (RN-008)
- **FR-033**: El sistema MUST impedir que una institución vea o modifique plazas de otra.
- **FR-034**: El sistema MUST permitir al Administrador funcional consolidar las cargas de las
  instituciones en una sola oferta.

**Seguridad de las cargas**

- **FR-035**: El sistema MUST aceptar solo archivos con el formato de la plantilla. (RN-024)
- **FR-036**: El sistema MUST rechazar los archivos que superen el tamaño máximo. (RN-024)
- **FR-037**: El sistema MUST neutralizar el contenido ejecutable de los reportes descargables.

**Doble carga y aprobación del padrón**

- **FR-038**: El sistema MUST exigir dos cargas del padrón hechas por personas distintas. (RN-025)
- **FR-039**: El sistema MUST comparar las dos cargas del padrón. (RN-026)
- **FR-040**: El sistema MUST mostrar al Aprobador los registros que difieren entre las dos cargas.
- **FR-041**: El sistema MUST permitir al Aprobador aprobar el padrón. (RN-027)
- **FR-042**: El sistema MUST impedir que se apruebe un padrón cuyas cargas no coinciden. (RN-027)
- **FR-043**: El sistema MUST impedir que quien hizo una de las cargas apruebe el padrón. (RN-027)
- **FR-044**: El sistema MUST permitir al Aprobador rechazar el padrón con un motivo. (RN-028)

**Registro de archivos cargados**

- **FR-045**: El sistema MUST conservar cada archivo subido con su estado. (RN-029)
- **FR-046**: El sistema MUST permitir consultar el registro de archivos subidos del proceso.
  (RN-039)
- **FR-047**: El sistema MUST permitir descargar un archivo subido según el rol. (RN-039)

**Corrección por resolución**

- **FR-048**: El sistema MUST permitir al Administrador funcional registrar una resolución de
  corrección. (RN-030)
- **FR-049**: El sistema MUST permitir adjuntar el documento de la resolución.
- **FR-050**: El sistema MUST permitir al Administrador funcional solicitar la reapertura de un
  proceso congelado. (RN-030)
- **FR-051**: El sistema MUST permitir al Aprobador DIGEP confirmar la reapertura. (RN-031)
- **FR-052**: El sistema MUST impedir que quien solicitó la reapertura la confirme. (RN-031)
- **FR-053**: El sistema MUST desbloquear solo los elementos que nombra la resolución. (RN-032)
- **FR-054**: El sistema MUST impedir la reapertura cuando la inscripción ya abrió. (RN-033)
- **FR-055**: El sistema MUST impedir que una resolución se use en más de una reapertura. (RN-034)
- **FR-056**: El sistema MUST ligar las huellas nuevas a la resolución que motivó la corrección.
  (RN-035)
- **FR-057**: El sistema MUST permitir consultar el historial de reaperturas con sus resoluciones.
- **FR-058**: El sistema MUST permitir registrar el alcance detallado de la resolución. (RN-036)
- **FR-059**: El sistema MUST mostrar al Aprobador el alcance junto al documento de la resolución
  antes de confirmar. (RN-031)
- **FR-060**: El sistema MUST comparar lo congelado con lo corregido al volver a cerrar. (RN-037)
- **FR-061**: El sistema MUST impedir el cierre si los cambios no coinciden con el alcance.
  (RN-037)
- **FR-062**: El sistema MUST conservar el informe de cambios ligado a la resolución. (RN-035)
- **FR-063**: El sistema MUST impedir modificar el documento o el alcance de una resolución con
  reapertura confirmada. (RN-038)

**Consulta y control interno**

- **FR-064**: El sistema MUST permitir consultar la auditoría del proceso. (RN-039)
- **FR-065**: El sistema MUST permitir al Auditor consultar el proceso sin modificarlo. (RN-040)
- **FR-066**: El sistema MUST registrar en la auditoría cada descarga de un archivo subido.
  (RN-041)

**Publicación de huellas e incidentes de integridad**

- **FR-067**: El sistema MUST publicar las huellas de cada cierre en una página pública. (RN-042)
- **FR-068**: El sistema MUST firmar cada fila publicada. (RN-043)
- **FR-069**: El sistema MUST registrar una copia de cada fila publicada fuera del sistema.
  (RN-043)
- **FR-070**: El sistema MUST permitir verificar la firma de una fila con la clave pública.
  (RN-043)
- **FR-071**: El sistema MUST verificar las huellas contra las publicadas al menos una vez por
  hora. (RN-044)
- **FR-072**: El sistema MUST verificar las huellas antes de cada paso de no retorno. (RN-044)
- **FR-073**: El sistema MUST bloquear el proceso cuando una huella no coincide. (RN-045)
- **FR-074**: El sistema MUST avisar dentro de la aplicación al Auditor y al Aprobador DIGEP de
  un incidente de integridad en cuanto se detecta, y permitir marcar cada aviso como leído.
  (RN-045)
- **FR-075**: El sistema MUST permitir al Aprobador DIGEP restaurar la última versión válida
  cuando no hay adjudicaciones. (RN-046)
- **FR-076**: El sistema MUST generar el informe de impacto de un incidente. (RN-047)
- **FR-077**: El sistema MUST impedir la restauración automática cuando ya hay adjudicaciones.
  (RN-047)
- **FR-078**: El sistema MUST mostrar en la página pública el aviso de cada incidente y su
  resolución.

**Revisión de requisitos 2026-11-21**

- **FR-079**: El sistema MUST permitir al Aprobador DIGEP cancelar una corrección. (RN-051)
- **FR-080**: El sistema MUST registrar cada restauración con la versión restaurada y quién la
  ordenó. (RN-046)
- **FR-081**: El sistema MUST rechazar los registros de una misma persona con datos distintos
  entre profesiones. (RN-049)
- **FR-082**: El sistema MUST reintentar la publicación de una fila hasta lograrla. (RN-055)

**Revisión del análisis 2026-12-05**

- **FR-083**: El sistema MUST analizar con antivirus cada archivo subido antes de permitir su
  descarga. (RNF-10)

### Security Risks

Riesgos de seguridad de esta funcionalidad (principio VII de la constitución) y qué los cubre. Cómo
se mitigan técnicamente se decide en el plan.

| Código | Riesgo | Qué podría pasar | Lo cubre |
|---|---|---|---|
| SR-01 | Archivo malicioso o malformado | Un archivo cargado daña el sistema o lo deja sin servicio, o infecta a quien lo descarga | FR-035, FR-036, FR-083, RN-024, RNF-10 |
| SR-02 | Contenido ejecutable en las celdas | Una fórmula escondida en el archivo se ejecuta al abrir el reporte de errores | FR-037 |
| SR-03 | Archivo alterado antes de llegar | Se carga un padrón distinto al emitido por la entidad evaluadora | FR-022 |
| SR-04 | Manipulación por una sola persona | Alguien crea plazas o cambia una nota sin control de otra persona | FR-016, FR-024, FR-038 a FR-043, RN-010, RN-012, RN-025 a RN-027 |
| SR-05 | Alteración de lo congelado | La oferta o el padrón cambian después del cierre de la preparación | FR-027, FR-028, FR-029, RN-017 |
| SR-06 | Acceso indebido entre instituciones | Una institución ve o cambia plazas de otra | FR-031, FR-033 |
| SR-07 | Uso de funciones sin el rol | Un usuario aprueba, carga o cierra sin estar autorizado | FR-031, RNF-09 |
| SR-08 | Fuga del padrón | Se exponen los datos personales de los habilitados | FR-031, FR-047, FR-066, RN-039, RN-041, RNF-11, RNF-17 |
| SR-09 | Borrado de rastros | Alguien oculta lo que hizo sobre la oferta o el padrón | FR-030, FR-045, FR-046, FR-064, RN-015, RN-029, RNF-12 |
| SR-10 | Reapertura a voluntad | Alguien reabre el proceso varias veces o corrige más de lo autorizado | FR-048 a FR-063, RN-030 a RN-038 |
| SR-11 | Encubrimiento de una alteración | Alguien cambia los datos congelados y también la huella para que no se note | FR-067 a FR-074, RN-042 a RN-045 |
| SR-12 | Saturación de la página pública | Un ataque de peticiones a la página pública afecta al sistema | RN-042, RNF-19 (la página se sirve separada del sistema; se decide en el plan) |
| SR-13 | Deducción de datos desde las huellas | Alguien prueba todos los DNI posibles hasta dar con la huella de un registro | RN-042 |
| SR-14 | Adjudicar con datos alterados | Se adjudica con un padrón o una oferta alterados y se perjudica a postulantes | FR-072, FR-076, FR-077, RN-044, RN-047 |

### Key Entities *(include if feature involves data)*

- **Proceso**: una convocatoria SERUMS (año y periodo) con su estado.
- **Configuración del proceso**: conjunto versionado de reglas y cronograma; cada regla tiene valor y
  norma de sustento, y cada hito del cronograma, inicio y fin.
- **Institución ofertante**: entidad que ofrece plazas (MINSA, direcciones regionales, EsSalud,
  sanidades, otras con convenio).
- **Establecimiento**: lugar donde se presta el servicio, con código, ubicación e institución
  dueña.
- **Plaza**: puesto ofrecido en un establecimiento para una profesión y una modalidad, con su
  grado de dificultad y su cantidad; pertenece a una oferta y a una institución.
- **Oferta de plazas**: versión del conjunto de plazas de un proceso, con estado, autor, aprobador
  y resolución.
- **Postulante habilitado**: persona del padrón, con documento, nombres, profesión, nota y si nació
  en el extranjero.
- **Padrón**: versión del conjunto de habilitados de un proceso, formada por dos cargas
  independientes y con estado (esperando segunda carga, pendiente de aprobación, aprobado, no
  aprobado, reemplazado), aprobador y motivo de rechazo. Cada carga tiene a su vez su propio
  estado (rechazada, con errores, aceptada, aprobada o no aprobada; RN-029).
- **Comparación de cargas**: resultado de cotejar las dos cargas de un padrón, con los registros
  que difieren.
- **Carga**: cada archivo subido, con autor, fecha, huella, estado y reporte de errores.
- **Resolución de corrección**: acto de la DIGEP que ordena corregir un proceso congelado, con
  número, fecha, tipo, motivo, alcance, documento y huella del documento.
- **Alcance de la resolución**: lista de cambios ordenados, cada uno con el registro afectado y la
  acción (agregar, modificar o retirar).
- **Reapertura**: uso de una resolución sobre un proceso, con quién la solicitó, quién la confirmó,
  cuándo, las huellas anteriores y nuevas, y el informe de cambios. Estados: solicitada,
  confirmada, rechazada, cancelada y cerrada.
- **Informe de cambios**: diferencias entre lo congelado y lo corregido, cotejadas con el alcance.
- **Auditor**: rol de solo lectura del control interno, que consulta la auditoría, el registro de
  archivos y los archivos originales.
- **Publicación de huellas**: fila pública de cada cierre, con las tres huellas, fecha, resolución
  si la hay y firma.
- **Incidente de integridad**: detección de una huella que no coincide, con la fase del proceso,
  la evidencia, el informe de impacto y cómo se resolvió.
- **Informe de impacto**: registros alterados y adjudicaciones que dependen de ellos.
- **Registro de auditoría**: quién hizo qué, cuándo y sobre qué elemento.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Dos Administradores funcionales y un Aprobador DIGEP preparan un proceso completo
  (configuración, oferta aprobada y padrón aprobado con doble carga) en menos de 30 minutos de
  trabajo en el sistema, partiendo de los archivos listos y sin contar las esperas entre personas.
- **SC-002**: Una oferta de 15 000 plazas se valida y se informa su resultado en menos de 1 minuto.
- **SC-003**: Un padrón de 40 000 registros se valida y se informa su resultado en menos de
  2 minutos.
- **SC-004**: El 100 % de las filas inválidas sembradas en archivos de prueba se detecta y se
  reporta con su número de fila y su motivo.
- **SC-005**: Los totales de plazas y de habilitados que muestra el sistema coinciden exactamente
  con los de los archivos cargados.
- **SC-006**: En el 100 % de los intentos, quien cargó la oferta no logra aprobarla.
- **SC-007**: Después del cierre, el 100 % de los intentos de modificar la configuración, la oferta
  o el padrón se rechaza y queda registrado.
- **SC-008**: La huella de integridad recalculada sobre los datos congelados coincide con la
  guardada en el 100 % de las verificaciones.
- **SC-009**: En una prueba con al menos 3 personas sin formación técnica, cada una corrige un
  archivo con 10 errores sembrados usando solo el reporte de errores y logra que su siguiente carga
  se acepte en menos de 15 minutos.
- **SC-010**: En el 100 % de los casos, dos cargas de padrón que difieren en un solo valor se
  detectan, se muestran al Aprobador y no pueden aprobarse.
- **SC-011**: El 100 % de los archivos subidos aparece en el registro de archivos con su estado,
  incluidos los rechazados y los no aprobados.
- **SC-012**: El 100 % de los intentos de reabrir un proceso sin resolución, con una resolución ya
  usada o después de abierta la inscripción se rechaza y queda registrado.
- **SC-013**: En el 100 % de las pruebas, una corrección con un cambio de más o de menos respecto
  del alcance de la resolución no logra cerrarse.
- **SC-014**: El 100 % de las descargas de archivos del padrón las hacen roles autorizados y
  quedan en la auditoría.
- **SC-015**: En el 100 % de las pruebas, una alteración de lo congelado hecha fuera del sistema
  se detecta antes del siguiente paso de no retorno, y ese paso no se abre.
- **SC-016**: Una alteración se detecta en menos de 1 hora aunque no haya un paso de no retorno
  pendiente.
- **SC-017**: Durante una prueba de carga de 50 peticiones por segundo sobre la página pública
  durante 5 minutos, la página responde en menos de 2 segundos en el 95 % de las peticiones, con
  menos del 0,1 % de errores, y una carga de padrón hecha al mismo tiempo cumple SC-003.

## Assumptions

- **Qué es el padrón**: la lista de profesionales habilitados a inscribirse (quienes rindieron la
  Evaluación SERUMS), con su nota. Confirmado con el usuario el 15-nov-2026.
- **Carga de notas**: la nota llega dentro del padrón; no hay una carga de notas separada.
- **Refrendo regional**: no se incluye un paso de refrendo del comité regional sobre la oferta,
  porque no se confirmó que siga vigente.
- **Datos**: todos los datos de prueba y de demostración son sintéticos, incluida la oferta, y
  siguen la plantilla del sistema. La oferta pública oficial del MINSA solo se usó como referencia
  de columnas y volúmenes.
- **Catálogos de referencia**: los establecimientos, las ubicaciones y las instituciones válidas se
  toman de catálogos que el sistema ya tiene cargados.
- **Sesión y roles**: el inicio de sesión y la asignación de roles pertenecen a otra funcionalidad;
  aquí se asume que el usuario ya tiene sesión con su rol.
- **Fuera de esta funcionalidad**: publicar la oferta a los postulantes, la convocatoria, la
  inscripción, la revisión documental, el orden de mérito y la adjudicación.
- **Volúmenes**: hasta 15 000 plazas y 40 000 habilitados por proceso.
- **Protocolo de corrección**: la normativa SERUMS revisada no define cómo corregir un proceso ya
  aprobado. Se asume que corresponde a la DIGEP mediante una resolución, porque es quien aprueba la
  oferta y el cronograma por resolución directoral. El artículo 212 del TUO de la Ley 27444 está
  marcado [NV] hasta confirmar su numeración en el texto vigente.
- **Inscripción**: el momento en que abre la inscripción lo marca la funcionalidad 003; hasta
  entonces la reapertura está permitida.
- **Personal**: cada proceso cuenta con al menos dos Administradores funcionales y un Aprobador
  DIGEP distintos, para la doble carga y la aprobación del padrón.
- **Auditor**: lo ejerce el control interno (por ejemplo, el Órgano de Control Institucional); su
  asignación pertenece a la funcionalidad de sesión y roles.
- **Alcance verificable**: el sistema no lee el contenido del documento escaneado; la coincidencia
  entre el documento y el alcance registrado la coteja el Aprobador que confirma, y desde ahí el
  sistema hace cumplir el alcance.
- **Pasos de no retorno**: abrir la inscripción, publicar el orden de mérito y abrir cada sesión
  de adjudicación pertenecen a las funcionalidades 003 a 005; esta funcionalidad define la
  verificación que esos pasos deben exigir.
- **Adjudicaciones afectadas**: qué hacer con una adjudicación hecha con datos alterados lo decide
  la DIGEP por resolución, no el sistema. El artículo 213 del TUO de la Ley 27444 (nulidad de
  oficio) está marcado [NV] hasta confirmar su numeración en el texto vigente.
- **Fuente normativa**: las normas citadas están detalladas en `Cumplimiento-normativo-SERUMS.md`.
