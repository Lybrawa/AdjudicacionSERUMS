# Lista de revisión de requisitos de la 003 — Inscripción y revisión documental

**Propósito** — Revisar con el responsable del proyecto las reglas, excepciones y dependencias del expediente antes de preparar el plan.
**Creación** — 2026-12-16
**Funcionalidad** — [003 · Inscripción y revisión documental](../spec.md)

**Uso** — Lista generada con `/speckit-checklist` a partir del borrador y sus cinco aclaraciones. Cada referencia «Spec» corresponde a la 003.
**Responsable** — El revisor marca `[x]` solo cuando considera que la redacción satisface el criterio. La marca expresa conformidad con el requisito y no acredita implementación ni cumplimiento legal.
**Lectura** — Las etiquetas Gap, Conflict y Assumption señalan posibles omisiones, discrepancias y supuestos que requieren análisis.

## Trazabilidad normativa y alcance

- [ ] CHK001 ¿Cada regla de elegibilidad distingue la fuente, la versión aplicable al proceso y los supuestos del proyecto, incluida la elección de una sola profesión? [Trazabilidad, Spec §FR-003 y §FR-004, Constitución III]
- [ ] CHK002 ¿La especificación identifica qué dato y qué fuente sustentan cada impedimento y cómo se delimitan los dos últimos procesos para abandono o renuncia? [Completitud, Spec §FR-004, matriz §1]
- [ ] CHK003 ¿Queda explícito qué documentos exige el perfil 2026-II, qué límite corresponde a cada uno, qué significa 1 MB y dónde se determina el máximo de colegiatura? [Claridad, Spec §FR-006 y §S4, matriz 6.6.3 E]
- [ ] CHK004 ¿Se distingue la declaración de veracidad de la autorización para notificar por correo y se precisa la evidencia fechada de esta última que menciona la matriz? [Gap, Spec §FR-008 y §FR-012, matriz 6.6.3 F]
- [ ] CHK005 ¿Se diferencia el canal formal de notificación de los avisos del tablero y del uso opcional del celular, incluso si el correo falla? [Consistencia, Spec §FR-012 y §S4, matriz 6.6.3 F]
- [ ] CHK006 ¿La interpretación de un único envío con varios reemplazos queda vinculada al apartado aplicable del instructivo y diferenciada de una restricción de un solo documento por expediente? [Trazabilidad, Spec §FR-010, matriz 7.2 a 7.10]
- [ ] CHK007 ¿Se identifican los datos del cargo que acreditan la recepción y el instante válido para desempate, así como el alcance de la firma simulada? [Claridad, Spec §FR-008 y §S5, matriz §2]
- [ ] CHK008 ¿Están delimitadas las atribuciones de quien abre el proceso, reasigna, dictamina y cierra la revisión, con su fundamento o identificación como decisión del proyecto? [Assumption, Spec §FR-001, §FR-009, §FR-011, §FR-013 y §S3]

## Integridad y cobertura de las transiciones del expediente

- [ ] CHK009 ¿La descripción distingue el estado del expediente de la asignación, la verificación externa y el resultado de cada documento, e identifica qué combinaciones permiten dictaminar? [Claridad, Spec §FR-004 y §FR-009 a §FR-011]
- [ ] CHK010 ¿Se define cuándo la selección de profesión se vuelve irreversible y qué ocurre con un borrador de otra profesión después de confirmar la primera? [Cobertura, Spec §FR-003 y §SC-002]
- [ ] CHK011 ¿Se distingue una recepción confirmada con respuesta perdida de un envío sin confirmar al cierre, incluida la recuperación del cargo original? [Recuperación, Spec §FR-008 y §SC-002]
- [ ] CHK012 ¿La definición de carga pendiente precisa si incluye expedientes observados y consultas externas pendientes, y delimita cuándo se mide la equidad del reparto? [Medición, Spec §FR-009, §S3 e historia 3]
- [ ] CHK013 ¿Se especifica quién conserva la responsabilidad por un expediente sin revisor disponible y qué ocurre con una revisión parcial al reasignarlo? [Excepción, Spec §FR-009, Gap]
- [ ] CHK014 ¿La regla de envío conjunto distingue una carga incompleta, un archivo rechazado, una recepción válida y un reintento de esa misma recepción? [Consistencia, Spec §FR-007, §FR-010 y §FR-015]
- [ ] CHK015 ¿La ventana común precisa los límites en hora de Lima y el tratamiento de observaciones comunicadas después del cierre o sin tiempo para subsanar? [Caso límite, Spec §FR-010 a §FR-012, Gap]
- [ ] CHK016 ¿Se especifica qué decisión procede si una consulta sigue pendiente pero ya existe una causal independiente de No Apto, como el vencimiento sin subsanación? [Conflict, Spec §FR-004, §FR-011 e historia 3]
- [ ] CHK017 ¿Se delimita qué ocurre con la revisión y la entrega a la 004 si un servicio nunca se recupera, sin convertir la indisponibilidad en rechazo ni sustituir la respuesta por una decisión manual? [Recuperación, Spec §FR-004, §FR-013 y §SC-008, matriz §4]
- [ ] CHK018 ¿La conciliación define qué expedientes se cuentan y cómo se conserva la misma versión de aptos, PPP e instante original al repetir el cierre? [Medición, Spec §FR-013 y §SC-004]

## Seguridad y privacidad documental

- [ ] CHK019 ¿Están identificados los datos estrictamente necesarios, la finalidad de cada contacto y las exclusiones de datos de salud y discapacidad, incluso en adjuntos y observaciones? [Completitud, Spec §FR-005 y §FR-014, Constitución IV]
- [ ] CHK020 ¿Se precisan los plazos o criterios de conservación y el destino de borradores abandonados, documentos rechazados, originales y reemplazos? [Gap, Spec §FR-005 y §FR-010]
- [ ] CHK021 ¿Se delimitan por rol los permisos de consulta y descarga de originales, reemplazos y cargos, incluido el acceso del administrador que solo reasigna? [Cobertura, Spec §FR-009 y §FR-014]
- [ ] CHK022 ¿Se especifica cuándo cesa el acceso del anterior revisor tras una reasignación, incluso ante una consulta abierta o una decisión pendiente de guardar? [Consistencia, Spec §FR-009 y §FR-014, 001 RN-057]
- [ ] CHK023 ¿Se distingue la validación obligatoria del archivo antes de aceptarlo de las consultas externas que pueden quedar pendientes al emitir el cargo? [Conflict, Spec §FR-004, §FR-007 y §SC-008, RNF-10]
- [ ] CHK024 ¿El alcance de la protección de documentos sensibles abarca comunicaciones, almacenamiento, versiones previas y copias de respaldo? [Cobertura, Spec §FR-014, RNF-17]
- [ ] CHK025 ¿Se diferencia la evidencia necesaria para atribuir cada acción de los datos excluidos de registros técnicos y avisos? [Consistencia, Spec §FR-012, §FR-014 y §FR-015, RNF-11]
- [ ] CHK026 ¿Se distingue el alcance de la muestra de 30 expedientes de la obligación de registrar todas las acciones sensibles y poder detectar alteraciones? [Medición, Spec §SC-007 y §FR-015, RNF-12]

## Dependencias y compatibilidad con la 001 y la 002

- [ ] CHK027 ¿Se distingue la fecha del cronograma del acto de apertura que impide reabrir el proceso, incluso si la verificación previa de huellas falla? [Consistencia, Spec §FR-001 y §FR-002, 001 RN-033 y RN-044]
- [ ] CHK028 ¿Está definida la procedencia de los periodos de revisión, subsanación y dictamen cuando la 001 ya congeló un proceso sin esos hitos? [Dependencia, Spec §S3 y §FR-001, 001 RN-017 y RN-048]
- [ ] CHK029 ¿Se precisa cómo afectan el bloqueo por integridad y su levantamiento a envíos, respuestas externas pendientes y plazos vencidos durante el incidente? [Recuperación, Spec §FR-002 y §FR-004, 001 RN-045]
- [ ] CHK030 ¿La relación entre los registros de dos profesiones en el padrón y el expediente único garantiza que la nota y el PPP entregados correspondan a la profesión elegida? [Consistencia, Spec §FR-003, §FR-013 y §S5, 001 RN-011 y RN-049]
- [ ] CHK031 ¿Se identifica qué datos proporciona el padrón de la 001 y qué fuente sustenta el PPP acreditado si difiere del valor mostrado en el prototipo? [Dependencia, Spec §FR-005 y §S5, 002 RI-010]
- [ ] CHK032 ¿Se explica cómo se distribuyen las funciones de Administración y Revisor entre los tableros de la 002 sin conceder facultades de dictamen por el mero acceso a la interfaz? [Conflict, Spec §FR-009 y §S3, 002 FR-012]
- [ ] CHK033 ¿Quedan documentadas las diferencias del prototipo sobre JPG, 5 MB y tres días individuales, y qué cambios de apariencia requieren aprobación previa? [Consistencia, Spec §FR-006, §FR-010 y §S4, 002 RI-010]
- [ ] CHK034 ¿Los criterios de accesibilidad incluyen el ancho de 320 px y el aumento al 400 % de la 002 además de los recorridos a 360 y 1280 px en los tres temas? [Medición, Spec §FR-016 y §SC-006, 002 FR-014 y FR-018]
- [ ] CHK035 ¿Se definen las indicaciones accesibles de error, espera, recuperación de sesión y confirmación para el postulante y el personal sin depender solo del color? [Cobertura, Spec §FR-005, §FR-014 y §FR-016, 002 RI-004 y RI-005]

## Notas

- Registrar junto a cada CHK la sección que sustenta la decisión o la redacción pendiente. Mantener sin marcar lo que requiera aclaración o cotejo.
- Para el cotejo normativo, distinguir la [matriz del proyecto](../../../Cumplimiento-normativo-SERUMS.md) del instructivo aplicable. Las referencias a la matriz orientan la revisión y no certifican vigencia.
- Base documental de la revisión en `8d0e60c` más el borrador local de la 003. Consultar la [constitución](../../../.specify/memory/constitution.md), la [001](../../001-proceso-oferta-padron/spec.md), la [002](../../002-interfaz-ux/spec.md) y el [prototipo](../../../prototipo/app.js).
- `/speckit-implement` consulta las marcas para determinar el estado de la revisión y no las modifica. [La lista general](requirements.md) se mantiene por separado mediante `/speckit-specify` y `/speckit-clarify`.
