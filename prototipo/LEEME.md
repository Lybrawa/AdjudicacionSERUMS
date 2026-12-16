# Prototipo navegable — etapas 1 y 2 (spec 002)

HTML, CSS y JavaScript sin dependencias. Datos sintéticos. Cubre la etapa 1 de RI-010 (sistema de
diseño, armazón, tableros por rol, inicio de sesión y pantallas de 001) y la etapa 2 (flujos de
003 a 005).

## Abrirlo

```
cd prototipo
python -m http.server 8777
```

Luego abra `http://127.0.0.1:8777/`. El panel «Controles del prototipo» cambia de rol y lleva al
inicio de sesión, a la sesión cerrada y al sistema de diseño. No es parte del sistema.

## Pantallas (hash)

`#acceso`, `#sesion-cerrada`, `#tablero`, `#procesos`, `#proceso`, `#oferta`, `#carga-errores`,
`#padron`, `#correcciones`, `#avisos`, `#auditoria`, `#sistema`.

Etapa 2: `#inscripcion` y `#subsanacion` (rol Postulante, móvil primero), `#revision` (Administrador),
`#merito` (todos menos la institución) y `#sala` (sala de adjudicación en vivo, sin vidrio, video ni
animación). En la sala, el botón «Prototipo: saltar a su turno» adelanta la cola para probar la
elección. El botón «Ir a la inscripción» del inicio de sesión entra como postulante.

El tablero del postulante abre con su saludo sobre una foto, como en Figma «Postulante / Inicio». En
celular, el postulante tiene las secciones en una barra inferior fija en vez del menú desplegable. El
resto de sus pantallas usa el mismo armazón que el personal.

## Referencia de Figma

`referencia-figma/` guarda capturas del archivo de Figma (tablero en 3 temas, inicio de sesión, oferta,
detalle de proceso, carga con errores, padrón, tablero DIGEP, menú contraído y la vista general del
celular). El HTML sigue ese diseño, con tres diferencias que fija la spec: sin amarillo ni ámbar
(RI-012), logo «Adjudicación SERUMS» (RI-014) y tablas sólidas en vez de vidrio (RI-013).

## Verificación hecha el 2026-12-12

- axe-core (WCAG 2.0/2.1/2.2 A y AA): 0 fallas en las 12 pantallas × 3 temas × anchos 360 y
  1 280 px × 4 roles.
- Sin desplazamiento horizontal de la página a 360 px.
- Contraste de los tokens (texto sobre superficie): claro ≥ 5,7:1, oscuro ≥ 7,2:1, alto
  contraste ≥ 9,4:1.
- Vidrio sobre foto: opacidad mínima calculada contra el píxel más desfavorable de cada foto para
  llegar a 4,5:1 → 86 % en claro y 84 % en oscuro (se usan esos valores).
- Fotos sin amarillo ni ámbar: `imagenes/procesar.py`.

## Verificación de la etapa 2 (2026-12-15)

`node prototipo/revision/verificar.cjs --roles` (Playwright y axe-core de `frontend/node_modules`):
318 vistas en 3 temas × 360/1 280 px × 5 roles, más los flujos de inscripción, subsanación,
revisión, mérito y sala con sus diálogos. Resultado: 0 fallas en las pantallas de la etapa 2 y sin
desplazamiento horizontal. La sala no tiene vidrio, video ni animaciones en curso, y anuncia el turno
por `aria-live`. El 2026-12-16 se corrigió la sombra del titular del inicio de sesión y se agregaron el
saludo con foto y la barra inferior del postulante: el verificador vuelve a dar 0 fallas en las 318 vistas.

Pendiente de revisión manual: lector de pantalla y recorrido completo con teclado (FR-014).
