<!--
Informe de sincronía (Sync Impact Report)
- Versión: 1.1.0 → 1.2.0 (MINOR: nueva regla en una sección existente).
- Cambio: «Flujo de desarrollo y puertas de calidad» exige construir la interfaz con el sistema de
  diseño de la 002 y pasar sus verificaciones (estilo, regresión visual y accesibilidad en los tres
  temas). Origen: FR-009 y R-17 de specs/002-interfaz-ux, aprobados por el responsable.
- Principios cambiados: ninguno. Secciones añadidas o quitadas: ninguna.
- Plantillas: .specify/templates/plan-template.md ✅ (su verificación contra la constitución ya
  recorre esta sección); spec-template.md y tasks-template.md ✅ sin cambios.
- Especificaciones afectadas: 003 a 005 (aún no escritas) heredan la regla.
- Pendientes: ninguno.
-->
# Constitución del Sistema de Adjudicación de Plazas SERUMS

## Core Principles

### I. Integridad de la adjudicación (NO NEGOCIABLE)

- El sistema MUST garantizar 0 plazas adjudicadas dos veces, 0 adjudicaciones fuera de turno y
  0 confirmaciones perdidas.
- El turno y la disponibilidad de la plaza MUST validarse en el servidor en el mismo paso que
  registra la adjudicación. El dispositivo del postulante nunca es fuente de verdad.
- Toda operación que cambia estado MUST dar el mismo resultado si se repite por un reintento.
- Toda funcionalidad que toque la adjudicación MUST incluir una prueba de integridad verificable
  con una auditoría de los datos al final de la prueba.

Razón: una sola plaza adjudicada dos veces invalida el proceso completo y la confianza en él.

### II. Alta disponibilidad demostrable

- La ruta crítica de la adjudicación MUST NOT tener puntos únicos de falla.
- Ningún sistema externo MUST participar en la ruta crítica; la elegibilidad se valida antes y se
  congela.
- Cada componente nuevo MUST declarar qué pasa cuando falla y cómo se recupera.
- La disponibilidad MUST demostrarse con pruebas de falla durante una prueba de carga, no con un
  diagrama.

Razón: la alta disponibilidad es un requisito explícito del encargo y solo vale si se evidencia.

### III. Cumplimiento normativo trazable

- Toda regla de negocio que proviene de una norma MUST citar esa norma en la especificación.
- Las reglas que cambian de un proceso a otro (pesos del puntaje, bonificaciones, desempate,
  llamados, intentos, tiempos, fases, causales) MUST ser parámetros del proceso, no valores fijos.
- Los roles del sistema MUST derivarse de la normativa SERUMS. El rol mínimo es el Administrador
  funcional, que carga la oferta de plazas y el padrón de postulantes.
- Toda especificación MUST declarar como supuesto lo que la normativa vigente no contempla.
- El acto de adjudicación lo conducen personas; el sistema es su soporte tecnológico.

Razón: la normativa cambia en cada proceso y el sistema imita un procedimiento público regulado.

### IV. Protección de datos personales

- El sistema MUST usar solo datos sintéticos; ningún dato personal real entra al prototipo.
- El sistema MUST recoger solo los datos que la norma exige y MUST NOT recoger datos de salud ni de
  discapacidad.
- Lo publicado MUST mostrar el documento de identidad enmascarado y MUST NOT incluir datos de
  contacto.
- El sistema MUST NOT usar la marca ni la apariencia de servicios del Estado.

Razón: el diseño debe poder pasar a producción sin rehacer su modelo de privacidad.

### V. Costo USD 0 y simplicidad

- La infraestructura MUST usar solo servicios gratuitos permanentes. El dominio ya está adquirido y
  no cuenta como gasto nuevo.
- Antes de añadir un componente, MUST justificarse por qué no basta con lo que ya existe.
- El sistema MUST ser operable por un equipo de 3 personas; la complejidad no justificada se
  rechaza.
- No se construye para cargas mayores que las de los requisitos no funcionales hasta que se
  necesite.

Razón: el presupuesto es cero y el tiempo del equipo es el recurso más escaso.

### VI. Pruebas primero y evidencia medible

- Las reglas de negocio MUST tener su prueba escrita antes de implementarse.
- Todo requisito MUST tener un criterio medible y una forma de verificarlo.
- Ninguna tarea se declara terminada sin la evidencia de su verificación.
- La cobertura de sentencias MUST ser de al menos 90 % en cada funcionalidad, medida con todas sus
  pruebas automáticas (unitarias, de integración y de contrato en el servidor; unitarias en la web).
  El mínimo se exige al total y a cada paquete del servidor y cada carpeta de la web por separado.
  Solo se excluyen los programas de arranque (por ejemplo `cmd/` y `main.tsx`) y el código generado.
- Las pruebas que tocan la base de datos MUST usar PostgreSQL real, no simulaciones.

Razón: el proyecto debe demostrar con pruebas que el sistema cumple lo que afirma.

### VII. Seguridad informática por diseño

- El sistema MUST proteger la confidencialidad, la integridad y la disponibilidad de la información
  en cada funcionalidad, no como un añadido posterior.
- El acceso MUST aplicar mínimo privilegio con separación de funciones: quien carga no aprueba, y
  quien administra la infraestructura no toma decisiones del proceso.
- Toda petición MUST autenticarse y autorizarse en el servidor; ningún control de seguridad depende
  solo del dispositivo del usuario.
- Todo dato que entra al sistema (formularios, archivos, parámetros) MUST validarse en el servidor
  antes de usarse.
- Toda comunicación MUST viajar cifrada, y los datos sensibles y las copias de respaldo MUST
  guardarse cifrados.
- Las contraseñas, llaves y demás secretos MUST NOT estar en el código ni en el repositorio.
- El sistema MUST defenderse del abuso automatizado: intentos masivos de inicio de sesión, robots
  y exceso de peticiones.
- Toda acción sensible MUST quedar en un registro de auditoría que no admite cambios ni borrados.
- Cada especificación MUST identificar sus riesgos de seguridad, y cada plan MUST indicar cómo los
  mitiga.
- Ninguna entrega MUST salir con vulnerabilidades conocidas de severidad alta o crítica, ni en el
  código propio ni en sus dependencias.

Razón: el sistema decide plazas de un proceso público; una intrusión o una manipulación lo invalida
igual que una falla técnica.

## Requisitos no funcionales

Aplican a todo el sistema. Cada especificación los hereda y cada plan MUST explicar cómo los
cumple. Los valores son los umbrales de aceptación.

| ID | Atributo | Requisito y criterio medible |
|---|---|---|
| RNF-01 | Integridad | 0 adjudicaciones duplicadas, 0 fuera de turno y 0 confirmaciones perdidas, comprobado con una auditoría de datos al terminar cada prueba |
| RNF-02 | Concurrencia | 4 000 usuarios conectados a la vez viendo la adjudicación en vivo; al menos el 99,9 % mantiene su conexión durante la prueba |
| RNF-03 | Rendimiento | El postulante recibe la confirmación de su adjudicación en menos de 200 ms en el 95 % de los casos y en menos de 500 ms en el 99 %, medido desde Perú |
| RNF-04 | Tiempo real | Un cambio de plaza o de turno llega a todos los participantes de la sala en 1 segundo o menos en el 95 % de los casos; en modo de respaldo, en 7 segundos o menos |
| RNF-05 | Alta disponibilidad | Ante la caída de un servidor o de una cuenta de nube completa: sin pérdida de datos y con recuperación en 30 segundos o menos |
| RNF-06 | Recuperación ante desastres | Ante la caída de toda la región: pérdida máxima de 1 minuto de datos y restauración en horas; lo ya publicado sigue visible |
| RNF-07 | Confiabilidad | Menos del 0,1 % de respuestas con error durante la prueba de carga |
| RNF-08 | Aislamiento | La caída de un sistema externo no afecta una adjudicación en curso; las consultas pendientes se reintentan solas |
| RNF-09 | Seguridad de acceso | Doble factor para el personal interno y para entrar a la sala; una sola sesión activa por postulante; 4 000 inicios de sesión en 30 minutos con menos del 0,1 % de errores |
| RNF-10 | Seguridad de archivos | El 100 % de los documentos se valida (tipo, tamaño, contenido y antivirus) antes de que alguien pueda verlos |
| RNF-11 | Protección de datos | Sin datos de salud; documento de identidad enmascarado en todo lo público; registros técnicos sin datos personales |
| RNF-12 | Auditabilidad | El 100 % de las acciones sensibles queda registrado con quién, qué y cuándo; el registro permite demostrar que no fue alterado |
| RNF-13 | Configurabilidad | Un proceso nuevo, con reglas distintas, se pone en marcha sin modificar el sistema |
| RNF-14 | Accesibilidad | Conformidad WCAG 2.2 nivel AA; el tiempo del turno se anuncia a lectores de pantalla y puede ampliarse |
| RNF-15 | Usabilidad | Interfaz en español; un postulante completa su adjudicación sin capacitación previa |
| RNF-16 | Costo | USD 0 de infraestructura |
| RNF-17 | Cifrado | El 100 % de las comunicaciones viaja cifrado; los datos sensibles y las copias de respaldo se guardan cifrados |
| RNF-18 | Seguridad de la aplicación | 0 vulnerabilidades de severidad alta o crítica frente al OWASP Top 10, comprobado con un análisis de seguridad antes de cada entrega |
| RNF-19 | Protección contra abuso | La cuenta se bloquea temporalmente tras 5 intentos fallidos de inicio de sesión; las peticiones por usuario y por origen tienen un límite, y superarlo no afecta a los demás usuarios |
| RNF-20 | Gestión de secretos | 0 contraseñas, llaves o secretos en el código o en el repositorio, comprobado con un análisis automático en cada cambio |
| RNF-21 | Dependencias seguras | 0 dependencias con vulnerabilidades conocidas de severidad alta o crítica al momento de cada entrega |
| RNF-22 | Control de sesión | La sesión se cierra sola tras 15 minutos de inactividad, salvo dentro de la sala de adjudicación mientras está abierta |

Restricciones del proyecto:

- Proyecto académico (UNSCH, Arquitectura de Software) que imita el sistema real.
- Los sistemas del Estado se simulan; no hay convenios.
- La tecnología y la arquitectura se deciden en la etapa de plan, no en las especificaciones.

## Flujo de desarrollo y puertas de calidad

- Línea de artefactos, en este orden:
  1. Constitución (este documento), una sola vez para todo el proyecto.
  2. Por cada funcionalidad: especificación (`spec.md`) → plan (`plan.md`, con `research.md`,
     `data-model.md`, `contracts/` y `quickstart.md`) → tareas (`tasks.md`) → implementación.
- Cada artefacto MUST ser revisado y aprobado por el responsable del proyecto antes de generar el
  siguiente.
- La especificación describe qué y por qué, sin tecnología; las decisiones técnicas van en el plan.
- El plan MUST incluir una verificación contra esta constitución antes de generar tareas.
- Una funcionalidad se integra solo si sus pruebas pasan, cumple el mínimo de cobertura del
  principio VI y su evidencia está registrada. La integración continua MUST fallar si no lo cumple.
- Toda funcionalidad MUST construir su interfaz con el sistema de diseño de la 002 y pasar sus
  verificaciones (estilo, regresión visual y accesibilidad en los tres temas). La integración
  continua MUST fallar si alguna no pasa.

## Governance

- Esta constitución prevalece sobre cualquier otra práctica del proyecto.
- Una enmienda requiere la aprobación del responsable del proyecto, queda documentada en este
  archivo y, si cambia un principio o un requisito no funcional, obliga a revisar las
  especificaciones afectadas.
- Versionado semántico: MAJOR si se elimina o redefine un principio; MINOR si se añade un principio,
  una sección o un requisito no funcional; PATCH para aclaraciones.
- Cada plan y cada revisión MUST comprobar el cumplimiento de los principios; toda excepción se
  justifica por escrito en el plan.

**Version**: 1.2.0 | **Ratified**: 2026-11-19 | **Last Amended**: 2026-12-16
