<!--
Sync Impact Report (borrador para revisión; eliminar antes de confirmar la constitución)
- Cambio de versión: plantilla sin ratificar → 1.0.0 (adopción inicial)
- Principios modificados: ninguno (primera versión)
- Secciones añadidas: Core Principles (I–VI), Restricciones técnicas y de alcance,
  Flujo de desarrollo y puertas de calidad, Governance
- Secciones eliminadas: ninguna
- Pendientes: ninguno
-->

# Constitución del Sistema de Adjudicación de Plazas SERUMS

## Core Principles

### I. Integridad de la adjudicación (NO NEGOCIABLE)

- El sistema MUST garantizar 0 adjudicaciones duplicadas, 0 adjudicaciones fuera de turno y
  0 confirmaciones perdidas.
- El turno y la disponibilidad de la plaza MUST validarse en el servidor, dentro de la misma
  transacción que registra la adjudicación. El cliente nunca es fuente de verdad.
- Las restricciones de la base de datos MUST impedir duplicados aunque el código tenga un error.
- Toda operación que cambia estado MUST ser idempotente ante reintentos.
- Toda funcionalidad que toque la adjudicación MUST incluir una prueba de integridad verificable
  con una auditoría de datos al final de la prueba.

Razón: una sola plaza adjudicada dos veces invalida el proceso completo y la confianza en él.

### II. Alta disponibilidad demostrable

- La ruta crítica de la adjudicación MUST NOT tener puntos únicos de falla.
- Ante la caída de un servidor o de una cuenta de nube completa, el sistema MUST continuar sin
  pérdida de datos (RPO = 0) y recuperarse en 30 segundos o menos.
- Ningún sistema externo (identidad del Estado, RENIEC, SUNEDU, colegios, correo) MUST participar
  en la ruta crítica; la elegibilidad se valida antes y se congela.
- Cada componente nuevo MUST declarar qué pasa cuando falla y cómo se recupera.
- La disponibilidad MUST demostrarse con pruebas de caos durante una prueba de carga, no con el
  diagrama.

Razón: la alta disponibilidad es un requisito explícito del encargo y solo vale si se evidencia.

### III. Cumplimiento normativo trazable

- Toda regla de negocio (fórmula del puntaje, pesos, bonificaciones, desempate, llamados, intentos,
  tiempos, fases, causales) MUST ser configuración versionada por proceso y trazable a la norma que
  la sustenta. Ninguna regla normativa se fija en el código.
- Los roles del sistema MUST derivarse de la normativa SERUMS; el rol mínimo es el Administrador
  funcional, que carga la oferta de plazas y el padrón de postulantes.
- Toda especificación MUST contrastarse con `Cumplimiento-normativo-SERUMS.md` y declarar como
  supuesto lo que la normativa vigente no contempla (por ejemplo, la autoadjudicación).
- El acto de adjudicación lo conducen personas; el sistema es su soporte tecnológico.

Razón: la normativa cambia de un proceso a otro y el sistema imita un procedimiento público regulado.

### IV. Protección de datos y seguridad por diseño

- El sistema MUST usar solo datos sintéticos; ningún dato personal real entra al prototipo.
- El sistema MUST NOT recoger datos de salud ni de discapacidad.
- Lo publicado MUST mostrar el DNI enmascarado y MUST NOT incluir datos de contacto.
- Los registros de observabilidad MUST NOT contener DNI ni nombres.
- El acceso MUST aplicar mínimo privilegio con separación de funciones: quien carga no aprueba, y el
  administrador técnico no toma decisiones funcionales.
- El personal interno MUST autenticarse con doble factor.
- Toda acción sensible MUST quedar en una auditoría de solo inserción.
- El sistema MUST NOT usar la marca ni la apariencia de servicios del Estado.

Razón: el diseño debe poder pasar a producción sin rehacer su modelo de seguridad ni de privacidad.

### V. Costo USD 0 y simplicidad operativa

- La infraestructura MUST usar solo capas gratuitas permanentes. El dominio ya está adquirido y no
  cuenta como gasto nuevo.
- Antes de añadir un componente, MUST justificarse por qué no basta con lo que ya existe
  (PostgreSQL primero).
- El diseño MUST ser operable por un equipo de 3 personas; la complejidad no justificada se rechaza.
- El alcance demostrado es de 3 000 a 4 000 usuarios concurrentes; no se construye para cargas
  mayores hasta que se necesite.

Razón: el presupuesto es cero y el tiempo del equipo es el recurso más escaso.

### VI. Pruebas primero y evidencia medible

- Las reglas de negocio MUST tener su prueba escrita antes de implementarse.
- Todo requisito no funcional MUST tener un criterio medible y una forma de verificarlo.
- Ninguna tarea se declara terminada sin la evidencia de su verificación (salida de pruebas,
  mediciones de la prueba de carga o resultado de la auditoría de datos).
- Las interfaces de postulantes y personal MUST cumplir WCAG 2.2 nivel AA.

Razón: el proyecto debe demostrar con pruebas que la arquitectura cumple lo que afirma.

## Restricciones técnicas y de alcance

- **Naturaleza**: proyecto académico (UNSCH, Arquitectura de Software) que imita el sistema real.
- **Arquitectura de referencia**: `arquitectura.docx` y `Arquitectura-SERUMS-HA-4k.drawio`.
- **Plataforma**: Cloudflare Free en el borde; tres cuentas Oracle Cloud Always Free como origen.
- **Aplicación**: API en Go; eventos al cliente por Server-Sent Events y adjudicación por POST.
- **Datos**: PostgreSQL 16 con réplicas síncronas y failover automático (Patroni y etcd).
  PostgreSQL cubre también eventos, sesiones y cola.
- **Identidad**: OpenID Connect; Keycloak duplicado en el prototipo.
- **Infraestructura como código**: Terraform y Ansible.
- **Idioma**: interfaz y documentación en español.
- **Sistemas del Estado**: se simulan; no hay convenios.

## Flujo de desarrollo y puertas de calidad

- Cada funcionalidad sigue el flujo Spec Kit: especificar → aclarar → planificar → tareas →
  implementar, en su propia rama.
- La especificación describe qué y por qué; las decisiones técnicas van en el plan.
- El plan MUST incluir una verificación contra esta constitución antes de generar tareas.
- Todo cambio lo revisa al menos otro integrante del equipo antes de integrarse.
- Una funcionalidad se integra solo si sus pruebas pasan y su evidencia está registrada.

## Governance

- Esta constitución prevalece sobre cualquier otra práctica del proyecto.
- Una enmienda requiere el acuerdo de los tres integrantes, quedar documentada en este archivo y,
  si cambia un principio, revisar las especificaciones afectadas.
- Versionado semántico: MAJOR si se elimina o redefine un principio; MINOR si se añade un principio
  o sección; PATCH para aclaraciones.
- Cada plan y cada revisión MUST comprobar el cumplimiento de los principios; toda excepción se
  justifica por escrito en el plan.

**Version**: 1.0.0 | **Ratified**: 2026-11-15 | **Last Amended**: 2026-11-15
