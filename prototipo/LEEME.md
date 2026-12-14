# Prototipo navegable — etapa 1 (spec 002)

HTML, CSS y JavaScript sin dependencias. Datos sintéticos. Cubre la etapa 1 de RI-010: sistema de
diseño, armazón, tableros por rol, inicio de sesión y pantallas de 001.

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

Pendiente de revisión manual: lector de pantalla y recorrido completo con teclado (FR-014).
