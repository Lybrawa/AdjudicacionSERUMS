# Quickstart: validar el sistema de diseño e interfaz (002)

Guía para comprobar que la 002 cumple su spec. Datos sintéticos de 001. Los detalles están en
[contracts/](contracts/) y [data-model.md](data-model.md).

## Requisitos

- Node 24 y Go 1.26 (como en 001).
- Para el escenario del inicio de sesión: Docker con el `deploy/docker-compose.dev.yml` de 001.
  El resto corre sin Docker, con la API de pruebas e2e.
- NVDA (gratuito) para la revisión manual con lector de pantalla.

## Comandos

```powershell
cd frontend; npm ci
```

```powershell
npm run verificar:diseno     # stylelint + eslint + sin-amarillo (FR-007, SC-004)
```

```powershell
npm run test:cobertura       # Vitest, 90 % en total y por carpeta (constitución VI)
```

```powershell
npm run test:e2e             # 001 en tres temas y dos anchos, con axe (SC-001, SC-003)
```

```powershell
npm run visual               # regresión visual; en Windows usa la imagen de Playwright (R-12)
```

## Escenarios

| # | Escenario | Cómo | Resultado esperado | Verifica |
|---|---|---|---|---|
| 1 | Estilo ajeno | Añadir `color: #123456` en el CSS de una pantalla y correr `verificar:diseno` | Falla y nombra el archivo | FR-007, US1-3 |
| 2 | Amarillo | Cambiar un token a `#f5c400` | `sin-amarillo` falla | RI-012, SC-004 |
| 3 | Componente suelto | Usar `<button>` en `src/features` | ESLint falla | RI-009 |
| 4 | Cambio visual no aprobado | Cambiar `--r-m` y correr `visual` | Falla con la diferencia en imagen | FR-008, SC-005 |
| 5 | Accesibilidad | `test:e2e` | 0 fallas A/AA en claro, oscuro y alto, en 1 280 y 360 px | SC-001, FR-014 |
| 6 | Contraste | `sin-amarillo` revisa los pares de [tokens.md](contracts/tokens.md) | 4,5:1 (claro y oscuro), 7:1 (alto) | SC-002 |
| 7 | 001 sin cambios | `test:e2e` + 40 escenarios manuales de 001 | Todos pasan | SC-003, US5 |
| 8 | Tablero por rol | Entrar con cada rol de 001 | Ve lo de [tableros.md](contracts/tableros.md); el Auditor sin acciones | FR-012, US2 |
| 9 | Barra por rol | Revisar la barra con cada rol | Solo las secciones permitidas | FR-010, US2-6 |
| 10 | Barra contraída | Contraer y recargar | Sigue contraída; cada ícono tiene nombre al enfocar | US2-5 |
| 11 | Dos clics | Ir de cada sección a cada otra | 2 clics o menos | SC-008 |
| 12 | Celular | Abrir en 360 px | La barra es un menú; sin desplazamiento horizontal | FR-013, FR-018 |
| 13 | Tema del dispositivo | Sin elección, cambiar el modo del sistema operativo | Cambia sin recargar | FR-015 |
| 14 | Tema elegido | Elegir alto contraste y volver otro día | Sigue en alto contraste | US3-2 |
| 15 | Teclado | Recorrer con Tab | Foco visible, «Saltar al contenido», orden de lectura | FR-016 |
| 16 | Lector de pantalla | NVDA: provocar un error de carga | Se anuncia el error | US3-5 |
| 17 | Lista desplegable | Abrir un filtro con teclado, elegir con flechas y Enter | Funciona y NVDA lee la opción; el filtro activo queda celeste | R-08 |
| 18 | Tabla grande | Oferta de 15 000 plazas: compacta, 100 por página, ir a la página 3, filtrar, ordenar, recargar | Página en 200 ms o menos; filtrar vuelve a la página 1; al recargar sigue compacta y en la misma página | US6, FR-021a, FR-022 |
| 19 | Texto al 200 % | Ampliar el texto del navegador | No se pierde contenido | US4-4 |
| 20 | Movimiento reducido | Activar «reducir movimiento» | 0 animaciones y el video queda en su póster | SC-011, FR-017 |
| 21 | Duración | Medir transiciones en DevTools | Ninguna dura más de 300 ms | RI-008 |
| 22 | Pausar fondo | Pulsar «Pausar la animación del fondo» en la cabecera y recargar | Sigue pausado | WCAG 2.2.2 |
| 23 | Fondo que no carga | Bloquear `/medios/` en DevTools | Vidrio sobre color liso con contraste | Caso borde, FR-003a |
| 24 | Rendimiento | Lighthouse en el tablero (escritorio) | Contenido principal en menos de 2 s | SC-010 |
| 25 | Inicio de sesión | `docker compose up`, cerrar sesión e iniciar | Tema SIGAP, aviso de prototipo y axe sin fallas | US7, FR-025 |
| 26 | Credenciales malas | Usuario inexistente y luego contraseña mala | El mismo mensaje en ambos casos | US7-2 |
| 27 | Entrada | Iniciar sesión | Logo mientras carga y el armazón entra en 300 ms o menos, sin espera fija | R-10 |
| 28 | Marca | Revisar todas las pantallas | Aviso de prototipo; sin MINSA, gob.pe ni escudos | FR-006 |
| 29 | Usabilidad | 5 personas con el prototipo y con la web | SUS de 75 o más; 90 % halla lo pendiente en menos de 30 s | SC-006, SC-007 |

La evidencia de cada escenario se guarda en `specs/002-interfaz-ux/evidencia/`, como en 001.

## Resultados de la corrida de cierre (T107, 2026-12-16)

Corrida en el equipo de desarrollo con la API de pruebas e2e (datos sintéticos) y, para el acceso, con
Keycloak de `deploy/docker-compose.dev.yml`. Suite e2e completa (funcional + 3 temas × 2 anchos):
316 pasan y 4 fallan, todas de `contraste-vidrio` (procesos en claro); tras los arreglos de T098 esa
prueba pasa entera (24 del personal y 12 del acceso) y no se repitió la suite completa. Los 102
omitidos son pruebas que no aplican a ese proyecto o el acceso sin `ACCESO_WEB`, corrido aparte. Vitest: 304/304 y cobertura en
regla. Regresión visual: 72/72 en la imagen de Playwright.

| # | Resultado | Evidencia |
|---|---|---|
| 1 | Pasa: stylelint falla y nombra `Oferta.module.css` | `evidencia/q01-estilo-ajeno.txt` |
| 2 | Pasa: `sin-amarillo` falla con `#f5c400` (tono 48°) | `evidencia/q02-amarillo.txt` |
| 3 | Pasa: ESLint da error con `<button>` en `src/features`. Las reglas del sistema de diseño pasaron de «warn» a «error» al terminar US5, como decía `eslint.config.js` | `evidencia/q03-componente-suelto.txt` |
| 4 | Pasa con nota: `--r-m` no aparece en las pantallas de referencia de procesos (las tarjetas de vidrio usan `--r-l`). Con `--r-l` de 28 a 4 px, `visual` falla (claro 360, 1 % de píxeles). Bajo el umbral de 0,1 % (SC-005) pasan cambios chicos, como el color de los enlaces | `evidencia/q04-cambio-visual.txt` |
| 5 | Pasa: axe 0 fallas A/AA en los 6 proyectos (`accesibilidad`, `tablero`, `acceso`) | suite e2e |
| 6 | Pasa: contrastes de `tokens.css` en regla | `sin-amarillo` |
| 7 | Pasa: recorridos de 001 en la suite e2e y 40 escenarios manuales (T079) | `checklists/linea-base-001.md` |
| 8 | Pasa | `tablero.spec.ts` |
| 9 | Pasa | `tablero.spec.ts`, `tests/unit/app/secciones.test.ts` |
| 10 | Pasa | `tablero.spec.ts` |
| 11 | Pasa | `tablero.spec.ts` (SC-008) |
| 12 | Pasa | `adaptable.spec.ts` |
| 13 | Pasa | `temas.spec.ts`, `selector-tema.test.tsx` |
| 14 | Pasa | `temas.spec.ts` |
| 15 | Pasa | `accesibilidad.spec.ts` |
| 16 | Parcial: las regiones `aria-live` existen y anuncian (automático); la escucha con NVDA es T105 (manual) | `accesibilidad.spec.ts` |
| 17 | Parcial: teclado y filtro activo en pruebas unitarias; la lectura con NVDA es T105 | `tests/unit` (Lista) |
| 18 | Pasa: 40 000 filas, página, orden y filtro en 200 ms o menos | `tabla-grande.spec.ts` |
| 19 | Pasa | `zoom.spec.ts` |
| 20 | Pasa | `movimiento.spec.ts` |
| 21 | Pasa | `movimiento.spec.ts` |
| 22 | Pasa: sigue pausado al recargar (web y acceso) | `movimiento.spec.ts`, `acceso.spec.ts` |
| 23 | Pasa tras arreglos: ver T098 abajo | `contraste-vidrio.spec.ts` |
| 24 | Pasa: tablero 1,24 s, oferta 1,07 s | `checklists/medidas.md` |
| 25 | Pasa | `acceso.spec.ts` |
| 26 | Pasa | `acceso.spec.ts` |
| 27 | Pasa: logo mientras responde `/me`; entrada en 300 ms o menos | `app.test.tsx`, `movimiento.spec.ts` |
| 28 | Pasa: aviso de prototipo en la web y en el acceso; sin MINSA, gob.pe ni escudos en `src`, `public` ni el tema (solo un ejemplo de número de resolución en `schema.d.ts`, que no se muestra) | búsqueda en el código |
| 29 | Pendiente: prueba con personas (T106, manual) | — |

### Lo que encontró T098 y se arregló

- **Enlaces en claro sobre el vidrio más gris** (lista de procesos, sobre la montaña oscura): 2,8–4,4:1.
  `--acento` en claro pasa de `#2b62d6` a `#183c94` (unos 4,9:1 en el peor punto). El foco y los
  contadores siguen en `#2b62d6`. El prototipo aprobado conserva el tono anterior.
- **Anillo de foco de los botones de la cabecera del acceso**: se salía de la curva de la píldora de
  vidrio y quedaba sobre la foto (1,5:1). Ahora va por dentro del círculo.
- La prueba misma tenía el percentil al revés (medía el fondo más favorable) y contaba texto solo para
  lectores de pantalla: corregido antes de medir.
