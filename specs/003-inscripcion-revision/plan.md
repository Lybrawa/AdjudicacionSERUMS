# Plan de implementación — Inscripción y revisión documental SERUMS

**Rama** `codex/003-inscripcion-revision` · **Fecha** 2026-12-16 · **Entrada** [Spec 003 aprobada](spec.md) en 6c6d5ea, sobre la 002 en e9073aa.

**Estado** Propuesta técnica para revisión. La aprobación de la especificación no implica aprobación del plan.

## Summary

**Alcance acordado.** Prueba de concepto académica con una muestra reducida de PDF sintéticos en Cloudflare R2 Standard. Los 40 000 registros sirven para validar la lógica del padrón y la conciliación. No se exige alojar 40 000 expedientes completos en la nube. Para la demostración, configurar 1 MB decimal por PDF, simular la notificación por correo y conservar el tablero como consulta de estado. Registrar la autorización del correo con una casilla independiente. Conservar la muestra de PDF en R2 y B2 hasta completar la sustentación. Después, retirar los archivos del ensayo y conservar sus evidencias. Informar por separado qué se midió y qué se simuló.

Incorporar la inscripción al sistema existente. El Administrador funcional abre una vez sobre datos congelados. El postulante elige una profesión y recibe un cargo firmado. El Revisor controla documentos, observa o dictamina. El sistema acepta una subsanación conjunta dentro del periodo común. La entrega a la 004 conserva PPP, nota y hora original solo de los aptos.

La revisión final de los expedientes subsanados se realiza desde el cierre de la ventana común de subsanación hasta el inicio de la publicación definitiva. Ambos límites proceden del cronograma de la 001. Si el intervalo está vacío o falta un hito, se bloquea la apertura y se deriva a la corrección formal de la 001. Si al iniciar la publicación quedan dictámenes pendientes, la entrega a la 004 sigue bloqueada. Cuando la causa sea una verificación externa sin respuesta, se avisa al Administrador funcional, se conserva el cargo y se mantienen los reintentos. Al recibir la respuesta, el Revisor puede completar los dictámenes afectados fuera del intervalo previsto y el Administrador cerrar la revisión cuando no haya pendientes.

La decisión central es separar recepción, comprobación externa y dictamen. Una consulta caída se reintenta tras entregar el cargo. Un PDF pendiente de validación impide confirmar. Una verificación externa pendiente impide declarar Apto. Ninguna indisponibilidad genera por sí misma un rechazo.

## Technical Context

| Aspecto | Elección y alcance |
|---|---|
| Lenguajes y plataforma | Go 1.26.11, TypeScript 5.9, React 19, Node 24 y Vite 8. Navegador móvil y escritorio, contenedores Linux y desarrollo Windows |
| Tipo de proyecto | Aplicación web con backend modular y sesión BFF. Seguir el [ADR 0001](../../docs/adr/0001-clean-architecture.md) |
| Dependencias | pgx v5, Goose, Keycloak 26, ClamAV, React Router, TanStack Query y diseño de la 002. Incorporar un lector PDF estructural tras evaluar licencia, límites y vulnerabilidades |
| Despliegue del prototipo | Tres cuentas Oracle Cloud Infrastructure (OCI) Always Free en la misma región. Cada cuenta aloja una VM de aplicación con una instancia del backend y una VM de base de datos con un nodo PostgreSQL. Red privada cifrada con WireGuard. La distribución sigue el [documento de arquitectura](../../arquitectura.docx) |
| Persistencia | PostgreSQL 17 real, objetos privados cifrados en Cloudflare R2 Standard y réplica privada cifrada en Backblaze B2, en una cuenta independiente. Emisión de cargo y constancia tras confirmar todos los objetos de la recepción en R2 y B2. Cola transaccional en la misma base |
| Pruebas | Go, Testcontainers, contratos OpenAPI, Vitest, Playwright, axe, NVDA, carga y recuperación. [Guía de validación](quickstart.md) |
| Escala y objetivos | Padrón de 40 000 registros. Hasta 160 000 versiones confirmadas de dos tipos de documento. 4 000 accesos en 30 minutos, menos de 0,1 % de errores. Cero cargos duplicados. Objetivos específicos SC-001 a SC-008 |
| Restricciones | USD 0 de infraestructura nueva, tres personas, datos sintéticos, servicios del Estado y firma simulados. Ninguna dependencia externa en la sala de adjudicación |

## Constitution Check

Revisión inicial y posterior al diseño contra la [versión 1.2.0](../../.specify/memory/constitution.md). La columna final describe cómo comprobar cada decisión durante implementación. Los resultados de ejecución están pendientes.

| Principio | Revisión inicial | Diseño y criterio de salida |
|---|---|---|
| I. Integridad | La 003 alimenta la adjudicación sin asignar plazas | Referencia al padrón sellado, apertura única, cargo estable, una entrega conciliada. SC-001, SC-002 y SC-004. RNF-01 a 04 se miden en la sala, sin trasladar su latencia a la carga de PDF |
| II. Disponibilidad | No incorporar consultas a la ruta de adjudicación | Reservas recuperables, reintentos, copia documental en B2 y clúster PostgreSQL 17 de tres nodos según la [arquitectura HA](../../Arquitectura-SERUMS-HA-4k.drawio). Un primario y dos réplicas con confirmación de al menos una réplica. Ensayar el aislamiento del primario, la promoción automática con Patroni y quórum etcd de 2 de 3, y la reconexión por HAProxy bajo carga, con objetivo de cero pérdida de operaciones confirmadas y recuperación en hasta 30 s. Ante pérdida regional admitir como máximo un minuto de pérdida y restaurar en horas, manteniendo disponible lo publicado. RNF-05 a 08 y SC-008 |
| III. Normativa | Trazar reglas, roles y parámetros a la spec | Cronograma y límites versionados, catálogo de causales y decisiones humanas. RNF-13. Ver [supuestos y diferencias documentales](research.md). Sin certificación legal |
| IV. Privacidad | Evitar información ajena al expediente | Sintéticos, mínimo acceso, sin salud ni discapacidad, sin contactos en vistas públicas ni datos personales en registros técnicos. RNF-11 y SC-003 |
| V. Simplicidad | Usar infraestructura disponible | Sin servicios comerciales nuevos. Acotar bytes y operaciones al saldo gratuito de la cuenta antes de cada demostración. RNF-16 |
| VI. Evidencia | Pruebas de reglas antes de implementación | PostgreSQL real, cobertura de sentencias ≥90 % total y por paquete Go y carpeta web, salvo arranques y generado. Conservar reportes y evidencias de los ocho criterios |
| VII. Seguridad | Autorizar cada solicitud por recurso y versión | Doble factor interno, sesión única de postulante, cierre por 15 min inactivos, bloqueo temporal a los cinco intentos, límites por usuario y origen, CSRF, cifrado en tránsito, reposo y copias, claves externas, antivirus y auditoría inmutable. RNF-09, 10, 12 y 17 a 22. Cero secretos y cero vulnerabilidades altas o críticas |
| Diseño obligatorio | Heredar componentes de la 002 | RNF-14 y 15, SC-005 y SC-006. CI debe impedir integración si falla estilo, regresión visual o accesibilidad en alguno de los tres temas |

**Resultado posterior.** Diseño sin excepciones solicitadas. La disponibilidad del almacenamiento, el coste y las garantías de recuperación necesitan evidencia bajo carga antes de integrar. La réplica documental cubre los objetos. También debe demostrarse la recuperación de metadatos, claves y acceso al backend.

## Project Structure

### Documentation (this feature)

- Fase 0 — [Investigación y alternativas](research.md).
- Fase 1 — [Modelo de datos](data-model.md), [OpenAPI](contracts/api.openapi.yaml), [reglas de interfaz e integración](contracts/reglas.md) y [quickstart](quickstart.md).
- Revisión — [Checklist especializado](checklists/inscripcion-documental.md) y [calidad general](checklists/requirements.md). No se generan tareas en esta fase.

### Source Code (repository root)

| Área propuesta | Responsabilidad |
|---|---|
| backend/internal/inscripcion | Entidades y reglas de periodo, expediente, recepción, documentos y dictamen. Casos de uso con puertos y adaptador postgres. Ninguna dependencia HTTP en el dominio |
| backend/internal/proceso, correccion, integridad y padron | Exponer mediante puertos la configuración, veto a reapertura, comprobación de huellas y consulta del registro aprobado. Mantener el contrato de la 001 |
| backend/internal/acceso, httpapi y composicion | Roles, sesión, validación y conexión de casos de uso. Sin SQL en controladores. Adaptadores para custodia, antivirus, firma, verificaciones simuladas y avisos |
| backend/db/migrations y backend/tests | Migraciones aditivas y pruebas de aislamiento, contrato, concurrencia, carga y recuperación |
| frontend/src/api, app, features y diseno | Generar tipos de la 003 separados de los de la 001, extender el cliente, navegación y tableros con módulos de inscripción y revisión. Compartir controles de la 002 |
| deploy/keycloak, frontend/tests y .github/workflows/ci.yml | Añadir roles, casos sintéticos, referencias visuales y verificaciones de los recorridos nuevos |

**Secuencia de diseño.** Primero establecer el veto de reapertura y las autorizaciones. Después cubrir expediente y recepción con pruebas de concurrencia. Incorporar revisión y recuperación sobre esos invariantes, seguida del cierre y la entrega. Aplicar pruebas transversales de diseño y seguridad desde el primer flujo.

## Complexity Tracking

No se propone una excepción constitucional. La cola persistente reutiliza PostgreSQL. El almacenamiento externo a la base evita incorporar hasta cuatro PDF por expediente a las copias de tablas. Un lector estructural es necesario porque el antivirus y la extensión no acreditan por sí solos que un PDF se pueda procesar de forma segura. Los límites de cada componente y las alternativas se documentan en [R3 y R4](research.md).
