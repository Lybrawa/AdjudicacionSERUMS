# Contrato: tableros por rol

Ruta `/tablero`, inicio de todo usuario del personal (FR-012). Todo sale de endpoints de 001
(R-13); los permisos los sigue aplicando el servidor.

## Administrador funcional

| Elemento | Contenido | Fuente | Lleva a |
|---|---|---|---|
| Saludo | «{Saludo}, {nombre}.» + «Tiene N tareas pendientes en M procesos.» | `/me`, suma de las cifras | — |
| Cifra 1 | Procesos en preparación | `GET /procesos` (estado `EN_PREPARACION`) | `/procesos` |
| Cifra 2 (tono error) | Cargas con errores | `GET /procesos/{id}/cargas` (resultado rechazado) | `/cargas` |
| Cifra 3 (tono acento) | Esperan aprobación DIGEP | versiones de oferta y padrón pendientes | `/procesos/{id}/oferta` |
| Bloque | Proceso destacado con foto, paso «N de 6» y «Continuar» | `GET /procesos/{id}/preparacion` | `/procesos/{id}` |
| Bloque | Mis procesos (nombre, insignia de estado, abrir) | `GET /procesos` | `/procesos/{id}` |

## Aprobador DIGEP

| Elemento | Contenido | Fuente |
|---|---|---|
| Saludo | con la fecha | `/me` |
| Bloque «Por aprobar» primero | ofertas, padrones y reaperturas pendientes | versiones pendientes, `GET /procesos/{id}/reaperturas` |
| Bloque | Avisos recientes de integridad | `GET /avisos` |

## Institución ofertante

| Elemento | Contenido | Fuente |
|---|---|---|
| Bloque | «Su oferta en cada proceso»: estado y plazas cargadas de su institución | `GET /procesos/{id}/oferta/instituciones` (filtrado por el servidor) |

## Auditor

| Elemento | Contenido | Fuente |
|---|---|---|
| Bloque | Avisos de integridad | `GET /avisos` |
| Acceso | Auditoría | enlace a `/auditoria` |

Sin botones que cambien datos (US2-4). Solo puede marcar avisos como leídos, como ya permite 001.

## Reglas comunes

- Las peticiones van en paralelo con TanStack Query. Cada bloque muestra su propio `Estado`
  (cargando, vacío o error) sin bloquear a los demás.
- El saludo depende de la hora local: hasta las 12:00, «Buenos días»; hasta las 19:00, «Buenas
  tardes»; después, «Buenas noches».
- Con varios roles se usa el orden de [data-model.md](../data-model.md#tablero-por-rol).
