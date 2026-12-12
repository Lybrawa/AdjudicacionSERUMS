# ADR 0001: Clean Architecture por módulo en el servidor

- **Estado**: propuesta (piloto aplicado en `carga`)
- **Fecha**: 2026-12-06
- **Ámbito**: `backend/` (arquitectura de bajo nivel). La arquitectura de alto nivel (API sin estado,
  PostgreSQL, Keycloak, página pública) no cambia.

## Contexto

El criterio 3 del trabajo final pide declarar una arquitectura de bajo nivel concreta. El servidor de
la 001 se organizó por áreas de la especificación (`proceso`, `oferta`, `padron`, `carga`,
`correccion`, `integridad`…), pero dentro de cada área la regla de negocio y el SQL conviven: los
servicios reciben `pgx.Tx` o `*pgxpool.Pool` y la capa HTTP, en algunos casos, consulta la base de
datos directamente. Lo externo e intercambiable (antivirus, publicación, sesiones) ya entra por
interfaces.

Se evaluaron tres opciones: capas clásicas globales, hexagonal y Clean Architecture.

## Decisión

Se adopta **Clean Architecture** (Robert C. Martin), aplicada **dentro de cada módulo** del dominio:
los módulos siguen siendo las áreas de la especificación y cada uno tiene sus propios anillos.

| Anillo | Ubicación | Contiene | Puede importar |
|---|---|---|---|
| Entidades | `internal/<modulo>` | Tipos del negocio, estados, reglas puras (validar, normalizar, leer archivos, huellas) | Biblioteca estándar y entidades de otros módulos |
| Casos de uso | `internal/<modulo>/casosdeuso` | Un método por acción del usuario o del sistema, y las interfaces (puertos) que necesita | Entidades |
| Adaptadores | `internal/<modulo>/postgres`, `internal/<modulo>/web`, `internal/httpapi` | Repositorios SQL, controladores y middleware HTTP, traducción de errores a HTTP | Casos de uso y entidades |
| Marcos y controladores | `internal/plataforma`, `cmd/api` | pgx, configuración, cifrado, servidor; `cmd/api` es la raíz de composición | Todo |

**Regla de dependencias**: el código solo importa hacia adentro. Las entidades y los casos de uso no
importan `pgx`, `net/http`, `internal/plataforma` ni ningún adaptador. Una prueba automática
(`backend/tests/arquitectura_test.go`) la comprueba en cada ejecución del CI.

### Decisiones concretas

1. **Las entidades conservan la ruta del módulo** (`internal/carga`, no `internal/carga/dominio`):
   son lo más importado (por ejemplo, `carga.Normalizar`) y así el nombre del paquete «grita» el
   dominio.
2. **Transacciones con unidad de trabajo.** Cada caso de uso que necesita «todo o nada» recibe un
   puerto `UnidadDeTrabajo` con `Ejecutar(ctx, func(Repositorios) error)`. El adaptador PostgreSQL
   abre la transacción, entrega repositorios ligados a ella y confirma o revierte. El caso de uso
   decide qué entra en la transacción; nunca ve `pgx.Tx`.
3. **Errores de negocio sin HTTP.** Los casos de uso devuelven rechazos por tipo (no encontrado,
   prohibido, conflicto, inválido); `httpapi` los traduce al código HTTP. Mientras `proceso` no se
   migre, los rechazos se crean con constructores de `proceso` (`NoEncontrado`, `Prohibido`,
   `Conflicto`) para que los casos de uso no importen `net/http`.
4. **DTO de salida.** Los resultados que ya coinciden con el contrato (`Resultado`, `CargaJSON`)
   viven en el caso de uso como datos de salida; no se duplica un modelo de presentación.
5. **Paquetes compartidos.** `auditoria` y `acceso` se dividen igual que los demás: entidades
   (`Entrada`, hash encadenado, roles, permisos, `Sesion`) en la raíz y adaptadores aparte
   (`auditoria/postgres`, `acceso/postgres` para las sesiones y `acceso/web` para el BFF y el
   middleware). Un módulo sin casos de uso propios, como `acceso`, no tiene `casosdeuso/`.

## Orden de migración

Un módulo a la vez, con todas las pruebas en verde y la cobertura ≥ 90 % por paquete al terminar cada
uno:

1. `carga` (piloto)
2. `auditoria` y `acceso` (divididos, porque los usan todos)
3. `padron` y `oferta`
4. `proceso` (incluye mover `Rechazo` a tipos sin HTTP) y `correccion`
5. `integridad`, `publicacion` y `catalogo`
6. `httpapi` sin SQL: solo llama casos de uso

La prueba de arquitectura lleva la lista de módulos ya migrados; un módulo entra en la lista al
terminar su paso y desde entonces el CI impide que se vuelva a mezclar.

## Consecuencias

**A favor**

- La regla de negocio se prueba con dobles en memoria, sin base de datos.
- La regla de dependencias es verificable por una prueba, no solo por convención.
- Cada funcionalidad futura (003 en adelante) añade un módulo con la misma forma.

**En contra**

- Más paquetes e interfaces; cada paquete nuevo debe cumplir el 90 % de cobertura.
- Durante la migración conviven módulos migrados y no migrados; los no migrados llaman a los
  adaptadores de los migrados directamente (por ejemplo, `oferta` usa el repositorio de `carga`
  dentro de su transacción) hasta su propio paso.
- La ventaja de «cambiar de base de datos» no se espera usar; el beneficio buscado es aislar y probar
  la regla de negocio, y poder defender la arquitectura.

## Alternativas descartadas

- **Capas globales** (`presentacion/`, `negocio/`, `datos/`): mezcla todas las áreas en cada capa y
  cada cambio toca tres carpetas.
- **Hexagonal sin anillos nombrados**: es compatible con esta decisión (los puertos y adaptadores son
  los mismos), pero Clean Architecture nombra explícitamente entidades y casos de uso, lo que facilita
  la revisión y la exposición.
