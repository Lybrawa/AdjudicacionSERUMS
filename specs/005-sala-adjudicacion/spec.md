# Feature Specification: Sala de adjudicación en tiempo real, actas y cierre SERUMS

**Feature Branch**: `005-sala-adjudicacion`
**Created**: 2026-12-17
**Status**: Aprobada por el responsable del proyecto el 2026-12-17
**Input**: Conducir la sala de adjudicación en tiempo real por estricto orden de mérito sobre el programa congelado de la 004, gestionar llamados, temporizador de turno con ampliación accesible, adjudicación o desistimiento atómico (más registro por contingencia), difusión en vivo a participantes y veedores, actas verificables, transición de fase Remunerada a Equivalente y control posterior/inhabilitaciones.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Conducir la sala y llamar por estricto orden de mérito (Priority: P1)

Como Conductor de sala quiero abrir, pausar, reanudar y cerrar mi sala programada, llamar al siguiente postulante según su turno congelado de la 004, controlar los llamados reglamentarios y ampliar el temporizador por accesibilidad cuando corresponda, para conducir el acto en orden y sin discrecionalidad.

**Why this priority**: El acto de adjudicación es conducido por personas (Constitución Principio III); sin el control estricto de apertura, llamado y vencimiento por turno no puede garantizarse 0 adjudicaciones fuera de turno.

**Independent Test**: Sobre una sala publicada de la 004 con tres postulantes en turnos 1, 2 y 3, abrir la sala como su Conductor asignado, intentar llamar primero al turno 2 (debe rechazarse), llamar al turno 1, ejecutar dos llamados sin respuesta y declarar Ausente irreversible para habilitar el turno 2.

**Acceptance Scenarios**:

1. **Given** una sala programada y publicada en la 004 cuya huella de entrega está íntegra, **When** su Conductor asignado abre la sala, **Then** la sala pasa a estado Abierta, queda registrada la hora oficial de apertura y se habilita el llamado únicamente del primer turno pendiente (`numero_turno = 1`).
2. **Given** una sala abierta con el turno 1 en curso, **When** el Conductor intenta llamar al turno 2 antes de que el turno 1 concluya (Adjudicado, Desistido o Ausente), **Then** el sistema rechaza la operación y conserva el turno 1 activo.
3. **Given** un turno en curso sin respuesta al vencer el temporizador configurado (por defecto 30 segundos), **When** el Conductor ejecuta el segundo llamado (hasta `numero_llamados` configurado) y vuelve a vencer sin respuesta, **Then** el Conductor declara al postulante **Ausente** (irreversible en esa fase) y el sistema habilita el siguiente turno consecutivo.
4. **Given** un turno activo cuyo postulante requiere más tiempo por accesibilidad o contingencia técnica, **When** el Conductor autoriza una ampliación de tiempo con motivo, **Then** el reloj oficial del servidor extiende el vencimiento, todos los participantes ven el nuevo tiempo restante y la ampliación queda registrada en la bitácora.
5. **Given** un incidente operativo durante la sala, **When** el Conductor pausa la sala indicando motivo, **Then** se detiene el temporizador y se bloquean nuevas elecciones hasta que la reanude.

---

### User Story 2 - Adjudicar una plaza o desistir en mi turno de forma atómica (Priority: P1)

Como postulante en turno quiero consultar en vivo las plazas disponibles para mi profesión, elegir una plaza con confirmación explícita (o declarar que desisto) dentro de mi tiempo e intentos permitidos, y recibir de inmediato una constancia inmutable de mi adjudicación.

**Why this priority**: Es la operación crítica del sistema: garantiza el Principio I (0 plazas adjudicadas dos veces, 0 adjudicaciones fuera de turno y 0 confirmaciones perdidas).

**Independent Test**: Con un postulante en turno, intentar adjudicar desde otro postulante fuera de turno (debe rechazarse); luego adjudicar una plaza válida con dos peticiones simultáneas idénticas (idempotencia) y verificar que la plaza se descuenta exactamente una vez y emite una única constancia.

**Acceptance Scenarios**:

1. **Given** un postulante cuyo turno está activo en la sala y cuenta con sesión única autenticada, **When** selecciona una plaza disponible de su profesión y confirma explícitamente **Adjudicar**, **Then** el servidor valida en la misma operación atómica que el turno está activo y vigente, que la plaza tiene cupo disponible y cumple restricciones normativas, descuenta exactamente una vacante, marca el turno como **Adjudicado** y devuelve la constancia inmutable en menos de 200 ms (p95).
2. **Given** un postulante nacido en el extranjero (`nacio_en_extranjero = SI` en el padrón congelado), **When** consulta las plazas disponibles o intenta adjudicar una plaza ofertada por las sanidades de las FF.AA. o la PNP, **Then** esas plazas no se le ofrecen como elegibles y cualquier intento directo en el servidor se rechaza conforme al Instructivo 10.1.8.
3. **Given** un postulante en turno que intenta elegir una plaza que acaba de agotarse, **When** el servidor rechaza la elección por falta de disponibilidad, **Then** consume uno de sus intentos configurados (`intentos_por_turno`, por defecto 3) y, si aún le quedan intentos y tiempo, puede elegir otra plaza sin perder su turno.
4. **Given** un postulante en turno que decide no tomar ninguna plaza, **When** pulsa **Desistir** y confirma explícitamente, **Then** su turno cierra en estado **Desistido** sin descontar vacantes y se habilita el siguiente turno.
5. **Given** un postulante que sufre una desconexión justo al confirmar su adjudicación y reintenta la misma operación, **When** llega el reintento con la misma clave de operación, **Then** recupera exactamente la misma constancia sin duplicar la adjudicación ni descontar otra vacante.

---

### User Story 3 - Registrar adjudicación por contingencia (Registrador) (Priority: P1)

Como Registrador quiero registrar la plaza elegida o el desistimiento que el postulante en turno dicta cuando este no puede operar su pantalla, dejando trazabilidad completa de mi intervención y permitiendo al postulante verificar lo registrado.

**Why this priority**: Alinea el prototipo con el Instructivo 2026-II num. 10.2.6 A y resuelve fallas de conectividad o accesibilidad del dispositivo del postulante sin detener la sala.

**Independent Test**: Con un postulante en turno activo, registrar la adjudicación desde el rol Registrador indicando motivo de contingencia y comprobar que aplica exactamente las mismas validaciones de turno, cupo y restricción de FF.AA./PNP, dejando registrada la autoría dual (postulante + registrador).

**Acceptance Scenarios**:

1. **Given** un turno activo en la sala, **When** un Registrador autorizado registra la plaza elegida o el desistimiento indicando el motivo de contingencia, **Then** el servidor aplica las mismas reglas atómicas (disponibilidad, turno activo, restricción FF.AA./PNP), emite la constancia y deja en la bitácora y en el acta tanto al titular como al Registrador.
2. **Given** un Registrador que intenta registrar una plaza para un postulante que NO está en turno o en una sala cerrada/pausada, **Then** el servidor rechaza la operación y registra el intento en auditoría.

---

### User Story 4 - Seguimiento en tiempo real para participantes, Veedores y tablero público (Priority: P1)

Como postulante en espera, Veedor o observador en el tablero público quiero ver en vivo qué turno se está llamando, el tiempo restante del reloj oficial y cuántas vacantes quedan por establecimiento, con datos personales enmascarados y degradación automática si se pierde la conexión en vivo.

**Why this priority**: Cumple RNF-02 (4 000 usuarios concurrentes), RNF-04 (actualización ≤ 1 s en vivo y ≤ 7 s en modo respaldo), transparencia del acto y rol Veedor (Instructivo 10.1.7).

**Independent Test**: Conectar múltiples clientes a una sala abierta (postulantes, Veedor y vista pública); al adjudicar una plaza en el turno 1, verificar que todos reciben la actualización del cupo y el avance al turno 2 en ≤ 1 s, que ningún evento expone DNI completo ni contactos, y que ante corte del canal en vivo el cliente conmuta a respaldo periódico (≤ 7 s).

**Acceptance Scenarios**:

1. **Given** una sala abierta con participantes, Veedores y espectadores conectados, **When** cambia el turno activo, se amplía el tiempo o se adjudica una plaza, **Then** el cambio llega en tiempo real (≤ 1 s p95) a todos los conectados; si el canal en vivo se interrumpe, el cliente conmuta automáticamente a consulta periódica de respaldo (≤ 7 s) y muestra aviso de reconexión.
2. **Given** un Veedor o un espectador del tablero público viendo la sala en curso, **Then** visualiza el turno actual, el historial de adjudicaciones y las plazas restantes con documento de identidad enmascarado, sin correo ni teléfono y sin poder ejecutar ninguna acción de modificación.

---

### User Story 5 - Cerrar la sala, emitir acta verificable y gestionar control posterior e inhabilitaciones (Priority: P2)

Como Conductor de sala quiero cerrar la sala al concluir todos los turnos y generar el acta inmutable encadenada con la bitácora; como Comité Central quiero declarar la nulidad por control posterior si se detecta falsedad; y como Coordinador regional quiero registrar renuncias injustificadas o abandonos que generen inhabilitación en futuros procesos.

**Why this priority**: Cierra el ciclo normativo completo del SERUMS (Instructivo 10.2.7, num. 12 y 13.4; DS 005-97-SA art. 9 y Undécima Disp. Final) y deja evidencia auditable y lista para la transición a la fase Equivalente.

**Independent Test**: Cerrar una sala con todos sus turnos resueltos y verificar que el acta incluye el resumen exacto, la cadena de eventos y su huella; luego declarar nulidad de una adjudicación como Comité Central y registrar un abandono como Coordinador regional verificando la inhabilitación por 3 procesos.

**Acceptance Scenarios**:

1. **Given** una sala donde todos los turnos tienen estado final (Adjudicado, Desistido o Ausente), **When** el Conductor cierra la sala, **Then** se genera el acta inmutable con la bitácora encadenada por hash, totales conciliados (adjudicados, desistidos, ausentes, plazas remanentes) y firma no cualificada rotulada para el proyecto académico; y queda listo el listado de aptos no adjudicados y plazas remanentes para la fase Equivalente.
2. **Given** una sala que todavía tiene turnos pendientes, **When** el Conductor intenta cerrarla, **Then** el sistema rechaza el cierre indicando cuántos turnos faltan por resolver.
3. **Given** una adjudicación cerrada donde el Comité Central comprueba falsedad documental en control posterior, **When** declara la adjudicación **NULA** con número de resolución y motivo, **Then** el estado cambia a Nula conservando intactos la bitácora original y los documentos como evidencia.
4. **Given** un adjudicatario que comete abandono o renuncia injustificada, **When** el Coordinador regional registra el hecho con sustento, **Then** el sistema registra la inhabilitación reglamentaria (3 procesos por abandono, 2 procesos por renuncia injustificada) para que los procesos futuros la apliquen automáticamente en la inscripción.

---

### Edge Cases

- ¿Qué ocurre si dos peticiones intentan adjudicar la última vacante de una plaza al mismo milisegundo (o por reintento concurrente)? El servidor serializa y valida en una única transacción atómica: exactamente una petición puede ganar la vacante (y si es un reintento idempotente del mismo turno, devuelve la misma constancia); la otra recibe rechazo sin descontar dos veces.
- ¿Qué ocurre si el reloj del dispositivo del postulante está adelantado o atrasado varios minutos? El dispositivo nunca es fuente de verdad (Principio I): el vencimiento del turno se valida exclusivamente contra el reloj del servidor y los clientes sincronizan su cuenta regresiva con el instante oficial recibido del servidor.
- ¿Qué ocurre si un postulante inicia sesión en un segundo dispositivo mientras está en la sala? Se aplica sesión única por postulante (RNF-09, Instructivo 10.1.6 C): la sesión anterior se invalida y se registra el evento con IP y agente en auditoría; además la sesión dentro de una sala abierta no caduca por inactividad de 15 minutos (RNF-22).
- ¿Qué ocurre si se detecta una discrepancia de integridad en el programa de la 004 o en la oferta antes o durante la sala? Se bloquea la apertura o se suspenden los turnos pendientes (sin anular adjudicaciones ya confirmadas), se genera un informe de impacto y solo se reanuda mediante resolución de la DIGEP (TUO Ley 27444 art. 213, RN-047).
- ¿Qué ocurre cuando falla un servidor de aplicación o el nodo primario de base de datos durante una sala activa? El clúster HA (OCI Patroni + HAProxy) promueve una réplica en ≤ 30 s sin pérdida de confirmaciones ya emitidas (RNF-05); los clientes reconectan y recuperan exactamente el estado vigente del turno.

## Requirements *(mandatory)*

### Functional Requirements

Las referencias normativas proceden de la [matriz normativa del proyecto](../../Cumplimiento-normativo-SERUMS.md).

**Ciclo de vida de la sala y llamados**

- **FR-001** Solo el Conductor de sala asignado en el programa publicado de la 004 podrá abrir, pausar, reanudar y cerrar su sala. Antes de abrir, verificar la huella de entrega del programa de la 004 y de la oferta vigente; ante discrepancia, impedir la apertura y registrar incidente de seguridad (RN-044, RN-047).
- **FR-002** Hacer cumplir el orden estricto de turnos (`numero_turno` consecutivo 1..N): el Conductor solo podrá llamar al siguiente turno cuando el anterior haya finalizado (`ADJUDICADO`, `DESISTIDO` o `AUSENTE`). Impedir saltos y llamados paralelos dentro de una misma sala. Referencias DS 005-97-SA art. 26 (mod. RM 617-2026) e Instructivo 10.1.1 y 10.2.1.
- **FR-003** Gestionar el temporizador oficial del turno en el servidor según `tiempo_turno_segundos` (por defecto 30 s) y los llamados según `numero_llamados` (por defecto 2), ambos leídos de las reglas versionadas del proceso (RNF-13). Permitir al Conductor autorizar ampliaciones de tiempo con motivo obligatorio (WCAG 2.2 AA, RNF-14) y declarar `AUSENTE` (irreversible en esa fase) solo tras agotar los llamados configurados sin respuesta. Referencias Instructivo 10.2.6 y RSGTD 001-2025-PCM/SGTD.

**Adjudicación atómica, desistimiento y contingencia**

- **FR-004** Validar en el servidor, dentro de una única operación atómica e idempotente, que la sala está abierta, el turno pertenece al postulante autenticado (o es operado por un Registrador autorizado en contingencia), el turno está activo y dentro de su plazo vigente, el postulante no ha superado `intentos_por_turno` (por defecto 3) y la plaza seleccionada pertenece a su profesión y tiene vacantes disponibles > 0. Descontar exactamente 1 vacante y emitir constancia inmutable de adjudicación. Garantizar 0 adjudicaciones duplicadas, 0 fuera de turno y 0 confirmaciones perdidas (Constitución Principio I, RNF-01).
- **FR-005** Bloquear tanto en la lista de plazas ofrecidas como en la validación del servidor la adjudicación de plazas ofertadas por las sanidades de las FF.AA. y la PNP cuando el postulante figure con `nacio_en_extranjero = SI` en el padrón congelado. Referencia Instructivo 10.1.8.
- **FR-006** Permitir al postulante en turno (o al Registrador en contingencia con motivo obligatorio) declarar **Desistir** con confirmación explícita, cerrando el turno sin descontar vacantes y habilitando el siguiente turno. Referencia Instructivo 10.2.6 A.
- **FR-007** Cuando una elección falle únicamente porque la plaza acaba de agotarse, incrementar el contador de intentos del turno sin cerrarlo mientras queden intentos disponibles (< `intentos_por_turno`) y tiempo vigente. Al agotar los intentos sin adjudicar, el turno cierra permitiendo al Conductor avanzar al siguiente.

**Tiempo real, transparencia y cierre**

- **FR-008** Difundir en tiempo real a todos los participantes de la sala, Veedores y tablero público cada cambio de estado de sala, llamado, ampliación de tiempo, adjudicación, desistimiento o ausencia, con latencia ≤ 1 s (p95) en modo en vivo y degradación automática a consulta periódica de respaldo ≤ 7 s si se pierde el canal en vivo (RNF-02, RNF-04). Exponer siempre documento de identidad enmascarado y cero datos de contacto, con cabecera de no indexación en la vista pública (Principio IV, RNF-11).
- **FR-009** Registrar cada evento de la sala en una bitácora de solo inserción encadenada por hash y con sello de tiempo del servidor (equivalente a la grabación del acto, Instructivo 10.2.7). Al cerrar la sala (cuando 0 turnos queden pendientes), generar un acta inmutable con totales conciliados, huella de la bitácora y rótulo explícito de firma no cualificada del proyecto académico.
- **FR-010** Al cerrarse todas las salas de la fase `REMUNERADA`, calcular y congelar el saldo de plazas remanentes y la relación de postulantes aptos que no adjudicaron, habilitando la ejecución de la fase `EQUIVALENTE` mediante el mismo flujo de la 004 y 005. Referencia DS 005-97-SA art. 9.

**Control posterior, inhabilitaciones, seguridad y accesibilidad**

- **FR-011** Permitir únicamente al Comité Central declarar una adjudicación como `NULA` en ejercicio del control posterior (Instructivo num. 12, DS 005-97-SA Undécima Disp. Final), exigiendo número de resolución y fundamento, sin borrar ni sobrescribir la bitácora ni la constancia original.
- **FR-012** Permitir únicamente al Coordinador regional registrar `ABANDONO` (inhabilitación por 3 procesos) o `RENUNCIA_INJUSTIFICADA` (inhabilitación por 2 procesos) sobre una adjudicación vigente, persistiendo la inhabilitación auditable para su verificación en futuros procesos. Referencia Instructivo 13.4.
- **FR-013** Exigir doble factor al personal interno y al ingreso a la sala, una sola sesión activa por postulante (sin representación ni apoderados, Instructivo 10.1.6 C) y mantener la sesión activa mientras la sala esté abierta sin corte por inactividad de 15 minutos (RNF-09, RNF-22). Auditar el 100 % de acciones y rechazos en la cadena de auditoría inalterable (RNF-12).
- **FR-014** Construir todas las pantallas de la sala (Conductor, Postulante, Registrador, Veedor y Tablero público) con el sistema de diseño `002-interfaz-ux`, en español, compatibles con los tres temas (`claro`, `oscuro`, `alto-contraste`), operables 100 % con teclado a 360 px y 1280 px, y anunciando cambios de turno y del temporizador a lectores de pantalla conforme a WCAG 2.2 nivel AA (RNF-14, RNF-15).

### Key Entities

- **Sala de adjudicación en vivo**: Instancia operativa asociada a una `sala_programada` congelada de la 004, con estado (`PROGRAMADA`, `ABIERTA`, `PAUSADA`, `CERRADA`), turno activo actual, hora oficial de apertura/cierre, motivo de pausa y referencia al acta final.
- **Estado de turno**: Progreso de cada `turno_adjudicacion` dentro de la sala: estado (`PENDIENTE`, `EN_CURSO`, `ADJUDICADO`, `DESISTIDO`, `AUSENTE`), número de llamado actual, intentos consumidos, instante de vencimiento oficial del servidor y ampliaciones otorgadas.
- **Adjudicación**: Registro único e inmutable de la plaza adjudicada a un postulante en una fase, con identificador de plaza, institución ofertante, clave de idempotencia, modo (`AUTONOMO` o `CONTINGENCIA`), registrador y motivo (si fue contingencia), estado (`VIGENTE`, `NULA`, `RENUNCIA_INJUSTIFICADA`, `ABANDONO`) y huella de constancia.
- **Evento de bitácora de sala**: Registro de solo inserción encadenado por hash (`hash_anterior`, `hash`) de cada suceso de la sala (apertura, llamado, ampliación, intento fallido, adjudicación, desistimiento, ausencia, pausa, reanudación, cierre).
- **Acta de sala**: Documento resumen inmutable generado al cerrar la sala, con totales conciliados, huella final de la bitácora y firmantes propuestos (Conductor, Registrador si intervino, representante DIGEP) con rótulo de firma no cualificada.
- **Inhabilitación SERUMS**: Registro auditable de impedimento futuro por abandono (3 procesos) o renuncia injustificada (2 procesos), con sustento y Coordinador regional responsable.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001 (Integridad — RNF-01)**: En pruebas de concurrencia con reintentos simultáneos, carreras por la última vacante e intentos fuera de turno, se comprueba mediante auditoría final de datos **0 plazas adjudicadas dos veces**, **0 adjudicaciones fuera de turno** y **0 confirmaciones perdidas** (FR-002, FR-004).
- **SC-002 (Rendimiento y tiempo real — RNF-03, RNF-04)**: El postulante recibe la confirmación de adjudicación en **< 200 ms p95** y **< 500 ms p99**; los cambios de plaza y turno llegan a los participantes conectados en **≤ 1 s (p95)** en modo en vivo y en **≤ 7 s** en modo de respaldo (FR-004, FR-008).
- **SC-003 (Concurrencia y HA — RNF-02, RNF-05, RNF-07)**: La sala sostiene **4 000 observadores concurrentes** con ≥ 99,9 % de conexiones estables y < 0,1 % de errores; ante la caída de un nodo de aplicación o base de datos durante la carga, la recuperación ocurre en **≤ 30 s** con **0 confirmaciones perdidas** (FR-004, FR-008).
- **SC-004 (Cumplimiento normativo y privacidad — RNF-11, RNF-12)**: El 100 % de intentos de adjudicar plazas FF.AA./PNP por postulantes nacidos en el extranjero es bloqueado; el 100 % de eventos en vivo, vistas de Veedor y tablero público enmascara el documento y expone 0 datos de contacto; el 100 % de eventos queda verificable en la bitácora encadenada y el acta (FR-005, FR-008, FR-009, FR-011, FR-012).
- **SC-005 (Accesibilidad y usabilidad — RNF-14, RNF-15)**: Un postulante sin capacitación completa la elección y confirmación de su plaza (o desistimiento) en su turno sin ayuda; todas las vistas de sala superan WCAG 2.2 AA en los tres temas y en 360 px / 1280 px, con anuncio accesible del turno y del temporizador (FR-003, FR-014).

## Assumptions

- **S1. Coexistencia de autoadjudicación y Registrador**: Como documenta la matriz normativa (sección 4), el Instructivo vigente describe a un Registrador que digita lo dictado por el postulante, mientras el Reglamento (art. 26) admite soportes tecnológicos. El sistema habilita ambos modos (elección directa en pantalla por el postulante en turno y modo contingencia por el Registrador) con exactamente las mismas garantías atómicas y trazabilidad.
- **S2. Identidad en el acto**: El segundo factor al ingresar a la sala, la sesión única y el registro de IP/dispositivo sustituyen el control presencial de cámara en el prototipo académico; el Conductor puede solicitar verificación visual adicional por un canal externo de videollamada si lo estima necesario.
- **S3. Firma de constancias y actas**: Las actas de sala y constancias de adjudicación se emiten con huella SHA-256 encadenada y rótulo explícito de **firma no cualificada** del prototipo académico (reemplazable por certificado oficial en producción).
- **S4. Elegibilidad para fase Equivalente**: Se asume que pasan a la fase Equivalente los postulantes aptos de la fase Remunerada que no adjudicaron plaza (incluyendo quienes no alcanzaron vacante; si la DIGEP excluye ausentes o desistidos en un proceso futuro, podrá parametrizarse como regla del proceso).
- **S5. Alcance de prueba de carga 4 000 usuarios**: En el entorno académico de costo USD 0 (OCI Free Tier), la prueba de carga de 4 000 espectadores en vivo y la inyección de falla durante carga se ejecutarán mediante generadores de carga sintéticos (SSE/WebSocket + HTTP) contra el clúster desplegado, registrando la evidencia medible en `evidencia/validacion.md`.
