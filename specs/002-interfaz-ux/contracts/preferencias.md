# Contrato: preferencias de visualización

Se guardan en `localStorage` del dispositivo, con las mismas claves del prototipo aprobado.

| Clave | Valores | Si falta | Quién la lee |
|---|---|---|---|
| `serums.tema` | `claro` \| `oscuro` \| `alto` | Sigue al dispositivo: `prefers-contrast: more` → `alto`; si no, `prefers-color-scheme` | `public/tema-previo.js` (antes de pintar) y `usePreferencias` |
| `serums.densidad` | `comoda` \| `compacta` | `comoda` | `Tabla` vía `data-densidad` en `<html>` |
| `serums.barra` | `desplegada` \| `contraida` | `desplegada` | `BarraLateral` (solo de 768 px para arriba) |
| `serums.fondo-pausa` | `1` \| ausente | Se reproduce, salvo con `prefers-reduced-motion` | `FondoVideo` |
| `serums.por-pagina` | `25` \| `50` \| `100` | `25` | `Tabla` y `Paginacion` (FR-021a); al cambiarlo la tabla vuelve a la página 1 |

## Atributos en `<html>`

- `data-tema`: siempre presente después de `tema-previo.js`.
- `data-densidad`: `comoda` o `compacta`.
- `data-tema-elegido`: presente solo si el usuario eligió. Si está ausente, `usePreferencias`
  escucha `matchMedia` y cambia el tema sin recargar.

## Reglas

- Un valor que no está en la tabla se ignora.
- Si `localStorage` lanza un error, se trabaja en memoria y no se muestra ningún error.
- Cerrar sesión no borra las preferencias: son del dispositivo, no de la cuenta.
