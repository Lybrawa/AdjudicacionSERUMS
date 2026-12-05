# Cumplimiento normativo — Sistema de Adjudicación de Plazas SERUMS

Corte de la investigación: 11 de noviembre de 2026. Diagrama asociado: `Arquitectura-SERUMS-HA-4k.drawio`.

## Cómo leer este documento

Cada fila sigue el formato pedido: **la norma menciona tal cosa → en nuestro sistema se cumplirá de esta manera**.

Nivel de verificación de cada norma:

- **[V]** leída en fuente oficial (El Peruano o PDF firmado del MINSA).
- **[S]** tomada de fuente secundaria (estudio de abogados, prensa); el contenido es fiable pero el número de artículo puede variar.
- **[NV]** citada de conocimiento previo, no releída en esta investigación. Confirmar en SPIJ antes de citarla formalmente.

Tres hallazgos cambiaron el diseño original:

1. **Desde el proceso 2026-II ya no hay bonificaciones en el puntaje.** La RM 617-2026/MINSA eliminó las de discapacidad (15 %) y licenciados de las FF.AA. (10 %).
2. **La norma de accesibilidad RM 126-2009-PCM está derogada.** Rige la RSGTD 001-2025-PCM/SGTD.
3. **El instructivo vigente no contempla la autoadjudicación.** El acto lo conducen personas y un registrador digita la plaza; ver la sección 4.

---

## 1. Normativa propia del SERUMS

| Norma | Qué menciona | En nuestro sistema se cumplirá así |
|---|---|---|
| Ley N.° 23330 [NV] | Crea el SERUMS como requisito para cargos públicos, segunda especialización y becas del Estado. | Es la base de competencia legal para tratar los datos de los postulantes. Se cita en la política de privacidad como fundamento del tratamiento. |
| DS 005-97-SA, art. 6 (mod. RM 428-2025) [V] | Lista cerrada de profesiones que hacen el SERUMS. | Catálogo de profesiones como dato maestro del proceso. "Profesión no incluida" es causal de NO APTO. |
| DS 005-97-SA, art. 9 (mod. RM 428-2025) [V] | Quien no adjudica plaza remunerada puede postular a la modalidad equivalente. | El proceso tiene dos fases secuenciales (remunerada y luego equivalente), cada una con su listado de aptos y sus salas. |
| DS 005-97-SA, arts. 11 y 22 (mod. RM 428-2025) [V] | Cada institución ofertante firma su oferta y la remite al Comité Central, que la consolida y publica. | Rol **Institución ofertante** que carga su oferta; el **Administrador funcional** la consolida. Cada plaza guarda qué institución la ofertó. |
| DS 005-97-SA, Novena Disp. Final (RM 428-2025) · Instructivo 2026-II num. 5 [V] | La DIGEP aprueba por Resolución Directoral el instructivo, la oferta y el cronograma. | Aprobación en dos pasos: quien carga la oferta no la aprueba. El rol **Aprobador DIGEP** aprueba y se registra el número de RD. |
| DS 005-97-SA, Novena Disp. Final · TUO Ley N.° 27444, art. 212 (rectificación de errores) [NV] | Lo aprobado por RD de la DIGEP solo cambia por otra resolución; la rectificación adopta la forma del acto original y no altera lo sustancial. La normativa SERUMS revisada no define un protocolo propio de corrección. | Un proceso congelado solo se reabre registrando la resolución de la DIGEP (número, fecha, tipo, motivo, elementos y documento); un Aprobador distinto confirma, solo se desbloquea lo que nombra, una resolución sirve una sola vez y no se reabre después de abierta la inscripción. |
| TUO Ley 27444, art. 213 (nulidad de oficio) [NV] | La entidad puede declarar de oficio la nulidad de un acto administrativo viciado. | Si se detecta que se adjudicó con datos alterados, el sistema no anula ni rehace adjudicaciones: suspende lo pendiente, genera un informe de impacto y el proceso solo se reanuda con una resolución de la DIGEP (spec 001, RN-047). |
| DS 005-97-SA, arts. 17 y 27 (mod. RM 428-2025) [V] | El Comité Central convoca y gestiona la publicación de oferta, instructivo, cronograma y lista de aptos. | La publicación es una acción exclusiva del rol **Comité Central**, registrada en la auditoría. |
| DS 005-97-SA, art. 23 [V] | Postula quien rindió la Evaluación; vale la última nota rendida. | La nota se importa por lote firmado; el postulante la ve pero no puede digitarla. |
| DS 005-97-SA, art. 25 (mod. RM 617-2026) · Instructivo 6.3 [V] | Requisitos: título registrado en SUNEDU, colegiatura, haber rendido la Evaluación y documento del promedio ponderado promocional (PPP). | La inscripción solo pide dos PDF (colegiatura y PPP). Título e identidad se consultan por interoperabilidad. |
| DS 005-97-SA, art. 26 (mod. RM 617-2026) · Instructivo 4.20 y 4.27 [V] | Puntaje final = PPP × 0,3 + nota × 0,7, con cuatro decimales y sin redondear el PPP. Estricto orden de mérito. | La fórmula, los pesos y la precisión son configuración versionada del proceso. El cálculo trunca a cuatro decimales. |
| RM 617-2026/MINSA [V] | Las bonificaciones por discapacidad y por licenciado de las FF.AA. no aplican al SERUMS. | Las bonificaciones existen como parámetro versionado, **desactivado** para 2026-II. No se pide ni se guarda certificado de discapacidad, lo que elimina el dato sensible de salud. |
| Instructivo 2026-II, 4.28 y 8.2 [V] | El desempate es por fecha y hora de finalización de la inscripción, y ese dato se publica. | Sello de tiempo del servidor al finalizar la inscripción, inmutable y parte del cargo de inscripción. |
| Instructivo 2026-II, 6.6.3 E [V] | Colegiatura y PPP en PDF; PPP de hasta 1 MB. | Validación de tipo, tamaño y estructura del PDF antes de aceptarlo; límite configurable. |
| Instructivo 2026-II, 6.6.3 F [V] | El postulante autoriza el correo como único medio de notificación. | Casilla de autorización obligatoria; se guarda evidencia con fecha y hora. |
| Instructivo 2026-II, 6.6.4 [V] | Finalizada la inscripción no se puede modificar ningún dato. | La inscripción queda bloqueada. Una corrección administrativa es un acto motivado en la auditoría y no altera el sello de tiempo original. |
| Instructivo 2026-II, 6.4 [V] | Impedimentos: haber hecho ya el SERUMS, abandono o renuncia injustificada en los dos últimos procesos, sanciones vigentes. | Validaciones automáticas contra el historial y contra el registro de sanciones (simulado). |
| Instructivo 2026-II, 7.2 a 7.10 [V] | El revisor marca Apto u Observado; hay una ventana única de subsanación con un solo reemplazo de documento; luego Apto o No Apto, con causal. | Rol **Revisor**. Máquina de estados Inscrito → Apto / Observado → Apto / No Apto. El sistema impide una segunda subsanación. Las causales son un catálogo. |
| Instructivo 2026-II, 7.11 y 7.12 [V] | Se publica el listado de aptos y no aptos por orden de mérito y profesión, con el motivo. | Listados publicados como archivos inmutables con hash; sin DNI completo (ver sección 2). |
| Instructivo 2026-II, 10.1.1 y 10.2.1 [V] | Adjudicación virtual, en estricto orden de mérito, primero remunerada y después equivalente. | El turno se controla en el servidor, dentro de la misma transacción que descuenta la plaza. |
| Instructivo 2026-II, 10.1.4 y 10.1.6 A [V] | La DIGEP programa fechas y salas e invita a los postulantes. | El **Administrador funcional** programa salas y turnos; el sistema notifica el turno. |
| Instructivo 2026-II, 10.1.6 C [V] | La adjudicación es personal; no se permite representación. | No existe apoderado ni carta poder. Una sola sesión activa por postulante; se registran dispositivo e IP. |
| Instructivo 2026-II, 10.1.7 [V] | Veedores: un representante de cada colegio profesional y de la Dirección Ejecutiva de Transparencia y Anticorrupción del MINSA. | Rol **Veedor** de solo lectura sobre sala, bitácora y actas. |
| Instructivo 2026-II, 10.1.8 [V] | El nacido en el extranjero no puede adjudicar plazas de las sanidades de las FF.AA. y la PNP. | Validación dura al elegir plaza; esas plazas no se le ofrecen. |
| Instructivo 2026-II, 10.2.6 [V] | Hasta dos llamados; quien no responde queda AUSENTE. | Dos llamados configurables; el estado Ausente es irreversible en esa fase. Lo declara el **Conductor de sala**. |
| Instructivo 2026-II, 10.2.6 A [V] | El postulante dice "DESISTO" o "ADJUDICO", elige en unos 30 segundos y tiene hasta tres oportunidades si la plaza ya fue tomada. Verifica lo que el registrador digitó. | Temporizador de 30 s y máximo de tres intentos, ambos configurables. Botones explícitos Adjudicar y Desistir, con pantalla de confirmación. |
| Instructivo 2026-II, 10.2.7 [V] | La adjudicación virtual es grabada. | Bitácora de eventos de solo inserción, encadenada por hash y con sello de tiempo, más el acta por sala. |
| Instructivo 2026-II, num. 12 · DS 005-97-SA, Undécima Disp. Final [V] | Control posterior del Comité Central; la falsedad anula inscripción y adjudicación. | Estado "adjudicación NULA" declarado por el **Comité Central**; se conservan documentos y bitácora como evidencia. |
| Instructivo 2026-II, 13.4 [V] | Abandono: inhabilitación por tres procesos. Renuncia injustificada: dos procesos. | El **Coordinador regional** registra renuncias y abandonos; el sistema aplica la inhabilitación en procesos siguientes. |

---

## 2. Normativa transversal

| Norma | Qué menciona | En nuestro sistema se cumplirá así |
|---|---|---|
| Ley N.° 29733, art. 14 [NV] | Una entidad pública no necesita consentimiento para tratar datos en ejercicio de sus competencias, pero mantiene el deber de informar. | Política de privacidad visible en la inscripción: finalidad, destinatarios, transferencias, plazo de conservación y canal de derechos ARCO. |
| Ley N.° 29733, art. 2 [NV] | Los datos de salud son datos sensibles. | No se recogen datos de salud ni de discapacidad (ya no los exige la norma SERUMS). |
| Ley N.° 29733, art. 15 · DS 016-2024-JUS [S] | El flujo transfronterizo exige país con protección adecuada o garantías contractuales, y debe declararse. | El prototipo usa **solo datos sintéticos**, así que no hay flujo de datos reales. En producción: declarar el flujo y firmar cláusulas contractuales con cada proveedor, o migrar a nube en el país. |
| DS 016-2024-JUS (vigente desde el 30-mar-2025) [S] | Medidas de seguridad documentadas, gestión de accesos y revisión de privilegios. | Control de acceso por roles con separación de funciones; documentos cifrados por la aplicación con clave en OCI Vault; backups cifrados. |
| DS 016-2024-JUS [S] | Notificar incidentes a la autoridad en 48 horas y a los titulares. | Procedimiento de incidentes documentado, a cargo del **Oficial de datos personales**. |
| DS 016-2024-JUS · RD 100-2025-JUS-DGTAIPD [S] | Las entidades públicas deben designar un Oficial de Datos Personales. | Rol transversal **Oficial de datos personales** con acceso a la auditoría. |
| Ley N.° 29733, principio de proporcionalidad · TUO Ley 27806, art. 17 [NV] | La publicidad no debe invadir la intimidad personal. | El tablero y los listados públicos muestran orden de mérito, nombre, profesión, puntaje y plaza. DNI enmascarado; sin correo ni teléfono; sin indexación por buscadores. |
| DL 1412 [NV] · DS 029-2021-PCM, arts. 11 a 14 y 87 (mod. DS 098-2025-PCM) [V] | La identidad digital del Estado se gestiona con ID GOB.PE, de uso obligatorio para las entidades. | Autenticación por OpenID Connect estándar. El prototipo usa Keycloak sin imitar la marca; pasar a ID GOB.PE es un cambio de configuración. |
| DS 029-2021-PCM, art. 46.5 (mod. DS 098-2025-PCM) [V] | El cargo de recepción lleva firma de agente automatizado y sello de tiempo. | Al finalizar la inscripción se emite un cargo firmado con sello de tiempo, que además sustenta el desempate. |
| DL 1246 [NV] · Directiva 001-2025-PCM/SGTD [V] | No se puede pedir al ciudadano lo que la entidad obtiene por interoperabilidad; el consumo de la PIDE exige acuerdo y trazabilidad. | No se pide copia de DNI ni de título. Cada consulta externa pasa por un adaptador que registra quién consultó, qué y para qué expediente. |
| Ley N.° 27269 · DS 052-2008-PCM [NV] | Solo la firma con certificado de la infraestructura oficial equivale a la manuscrita. | Firma PAdES con sello de tiempo en un adaptador reemplazable. En el prototipo es **firma no cualificada** con una CA de prueba; en producción, certificado oficial. |
| TUO Ley N.° 27444, art. 20.4 [NV] · Ley N.° 31736 [S] | La notificación por correo exige autorización expresa; la casilla electrónica es el canal de destino. | Canal de notificación desacoplado: correo autorizado hoy, casilla electrónica después. Cada envío guarda constancia de depósito con fecha y hora. |
| TUO Ley N.° 27444, presunción de veracidad y fiscalización posterior [NV] | Se aceptan declaraciones y copias simples, sujetas a control posterior. | Se aceptan los PDF del postulante; la evidencia se conserva para el control posterior del Comité Central. |
| DU 007-2020 [NV] · DS 126-2025-PCM [S] | Gestión de riesgos, controles de seguridad y aviso de incidentes al Centro Nacional de Seguridad Digital en 48 horas. | Doble factor, auditoría de solo inserción, cifrado en tránsito y en reposo, backups fuera del proveedor principal y procedimiento de incidentes. |
| NTP-ISO/IEC 27001 (RM 004-2016-PCM) [NV] | Sistema de gestión de seguridad de la información obligatorio en entidades públicas. | Segregación de funciones: el **Administrador técnico** opera la infraestructura sin acceso a decisiones funcionales. |
| RSGTD 001-2025-PCM/SGTD [V] | Las plataformas digitales públicas deben ser accesibles (referencia WCAG 2.2 [S]). | Objetivo WCAG 2.2 nivel AA. En la sala: temporizador anunciado a lectores de pantalla, operación por teclado y ampliación de tiempo autorizada por el Conductor. |
| Ley N.° 25323 y directivas del Archivo General de la Nación [S] | Los documentos archivísticos no se eliminan sin autorización. | Nada se borra por decisión del sistema. Retención configurable, bloqueo de acceso en lugar de borrado y exportación en PDF/A. |
| Ley N.° 30096 [NV] | Tipifica el acceso ilícito, el fraude informático y la suplantación de identidad. | Bitácora con valor probatorio: integridad encadenada por hash y sello de tiempo. |

---

## 3. Roles del sistema y su sustento

El requisito mínimo del proyecto es el **Administrador funcional**: carga la oferta de plazas y el padrón de postulantes. Los demás roles salen de la normativa.

| Rol | Qué hace | Sustento |
|---|---|---|
| Postulante | Se inscribe, sube colegiatura y PPP, subsana una vez y elige su plaza personalmente. | Instructivo 2026-II num. 6, 7.5–7.7 y 10.1.6 C |
| **Administrador funcional** (Equipo Técnico Nacional SERUMS, DIGEP) | Configura el proceso; carga y consolida la oferta de plazas y el padrón; importa notas; programa salas y turnos. | Requisito del proyecto · RM 605-2024 art. 22 · Instructivo 10.1.4 |
| Institución ofertante | Carga su propia oferta de plazas. | DS 005-97-SA arts. 11 y 22 |
| Aprobador DIGEP | Aprueba oferta, instructivo y cronograma. | Novena Disp. Final · Instructivo num. 5 |
| Comité Central | Publica oferta y listados; control posterior; declara nulidad. | DS 005-97-SA arts. 17 y 27 · Instructivo 7.11 y 12 |
| Revisor | Marca Apto, Observado o No Apto con causal. | Instructivo 4.14–4.16 y 7.1–7.10 |
| Conductor de sala | Abre, pausa y cierra la sala; llama por orden de mérito; declara ausente. | RM 617-2026 art. 26 · Instructivo 10.2.6 |
| Registrador (contingencia) | Registra la plaza que el postulante dicta cuando este no puede hacerlo. | Instructivo 10.2.6 A |
| Coordinador regional | Recibe a los adjudicados; registra renuncias y abandonos. | DS 005-97-SA art. 19 · Instructivo 11.1 y 13.4 |
| Veedor | Solo lectura de sala, bitácora y actas. | Instructivo 10.1.7 |
| Oficial de datos personales / de seguridad | Derechos ARCO e incidentes. | DS 016-2024-JUS · DS 126-2025-PCM |
| Administrador técnico | Opera la infraestructura, sin decisiones funcionales. | NTP-ISO/IEC 27001 |

---

## 4. Conflictos encontrados y cómo se corrigió el diseño

| Conflicto | Corrección aplicada |
|---|---|
| **Autoadjudicación sin registrador.** El instructivo vigente describe a un registrador que digita lo que el postulante dicta. | Se añadieron los roles Conductor de sala y Registrador. El postulante elige en pantalla y el Registrador actúa como contingencia. El art. 26 del Reglamento admite "soportes tecnológicos", pero **operar así en el proceso real requeriría que la DIGEP lo recoja en el instructivo**. |
| **Identidad en el acto.** Hoy se muestra el documento a la cámara; sin cámara se pierde el turno. | Segundo factor al entrar a la sala, sesión única y registro de dispositivo. El Conductor puede pedir verificación visual por un canal de video externo. No equivale literalmente a la regla vigente; se declara como supuesto. |
| **Grabación del acto.** El diseño original no tenía equivalente. | La bitácora firmada de eventos y el acta por sala son la evidencia equivalente. |
| **Bonificaciones fijas en el requisito RF-05.** Cambiaron en 2024 y en julio de 2026. | Fórmula, pesos, bonificaciones y desempate pasan a ser configuración versionada y trazable a su RM o RD. |
| **Datos alojados fuera del Perú** (Oracle en Chile, Cloudflare, Grafana). | Solo datos sintéticos en el prototipo. Además: documentos cifrados por la aplicación antes de guardarse, y registros de observabilidad sin DNI ni nombres. |
| **Cloudflare ve el tráfico en claro.** | Se declara como encargado de tratamiento. Los PDF pasan por una cuarentena de 24 horas y se guardan cifrados por la aplicación. |
| **Tablero público con datos personales.** | DNI enmascarado, sin datos de contacto y sin indexación. |
| **Actas con certificado propio.** Ninguna norma SERUMS vigente define el acta ni quién la firma. | Se rotula como firma no cualificada. Firmantes propuestos (supuesto de diseño): Conductor de sala, Registrador y un representante de la DIGEP. |
| **Proveedor de identidad que imita a ID GOB.PE.** | El realm de Keycloak se renombró y no usa la marca del Estado. |
| **Norma de accesibilidad citada en el diseño.** | El RNF-11 debe citar la RSGTD 001-2025-PCM/SGTD, no la RM 126-2009-PCM. |
| **Temporizador de 30 segundos frente a accesibilidad.** | El Conductor puede autorizar una ampliación de tiempo, que queda en la auditoría. |
| **Subsanación.** El diseño hablaba de "una ventana de subsanación" sin límite. | Un único reemplazo de documento dentro de la ventana del cronograma. |
| **Validación con colegios profesionales.** No hay garantía de que publiquen servicios en la PIDE. | Se modela como validación asíncrona, con opción manual por el Revisor. |

---

## 5. Pendientes de confirmar

- Texto consolidado vigente del DS 005-97-SA, y si subsiste el refrendo regional de la oferta tras la RM 428-2025.
- Instructivos 2025-I y 2025-II y los "Programas de adjudicación" (el portal gob.pe bloqueó la descarga automática).
- Números de artículo del DS 016-2024-JUS, y si la autoridad ha declarado "adecuados" a Chile o EE. UU.
- Texto del DS 126-2025-PCM, y número y fecha del decreto de casilla electrónica del MINSA.
- Nivel WCAG (A o AA) que exige el lineamiento de accesibilidad de 2025.
- Si el ausente o desistido en la fase remunerada puede participar en la equivalente.
- Los artículos marcados [NV] de las leyes 29733, 27444, 27269, 27806 y 30096.

---

## 6. Fuentes

- RM 617-2026/MINSA: https://busquedas.elperuano.pe/dispositivo/NL/2534447-1
- RM 428-2025/MINSA: https://busquedas.elperuano.pe/dispositivo/NL/2413993-1
- RM 605-2024/MINSA: https://busquedas.elperuano.pe/dispositivo/NL/2322806-5
- DS 005-97-SA (texto original): https://img.lpderecho.pe/wp-content/uploads/2020/06/DS-005-97-SA_lp.pdf
- Instructivo SERUMS 2026-II: https://geresaloreto.gob.pe/PanelAdministrativo/uploads/serums/serums_uid4_20260921140959_0b012c0d2b.pdf
- Cronograma SERUMS 2026-II: https://geresaloreto.gob.pe/PanelAdministrativo/uploads/serums/serums_uid4_20260819172858_b6a08ad76a.pdf
- Instructivo SERUMS 2026-I: https://geresaloreto.gob.pe/PanelAdministrativo/uploads/serums/1776776912_8040033-instructivo-proceso-serums-2026-i.pdf
- DS 098-2025-PCM (modifica el DS 029-2021-PCM): https://busquedas.elperuano.pe/dispositivo/NL/2423580-2
- Directiva 001-2025-PCM/SGTD (PIDE): https://busquedas.elperuano.pe/dispositivo/NL/2449093-1/
- RSGTD 001-2025-PCM/SGTD (accesibilidad): https://busquedas.elperuano.pe/dispositivo/NL/2412980-1
- RSGD 001-2018-PCM/SEGDI (nube): https://busquedas.elperuano.pe/dispositivo/NL/1605580-1
- DS 016-2024-JUS: https://busquedas.elperuano.pe/dispositivo/SE/2349653-1
- DS 016-2024-JUS, resumen: https://www.garrigues.com/es_ES/noticia/peru-publica-nuevo-reglamento-ley-proteccion-datos-personales
- Oficial de Datos Personales: https://elperuano.pe/noticia/286341-tu-entidad-debe-designar-un-oficial-de-datos-personales-informate-y-cumple-la-ley
- DS 126-2025-PCM, resumen: https://www.ey.com/es_pe/technical/tax-alert/reglamento-ley-marco-confianza-digital-medidas-fortalecimiento
- Casilla electrónica del MINSA: https://elperuano.pe/noticia/307519-minsa-digitaliza-sus-notificaciones
- Firma digital, Directiva 002-2024-PCM/SGTD: https://www.elperuano.pe/noticia/260400-entidades-publicas-presidencia-del-consejo-de-ministros-regula-el-uso-de-la-firma-digital
- Directiva de gestión archivística digital: https://busquedas.elperuano.pe/dispositivo/NL/2203734-1
