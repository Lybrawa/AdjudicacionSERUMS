# Medidas de carga (SC-010) — T103 y T104

**Fecha**: 2026-12-16 · **Herramienta**: Lighthouse 13.8.0 con el Chromium de Playwright 1.65.1, sin
interfaz, en el equipo de desarrollo (Windows 11) · **Script**: `frontend/scripts/medir-carga.mjs`
(3 corridas por pantalla; se anota la mediana).

La red se limita de verdad con DevTools (`--throttling-method=devtools`), no se simula: así el
`load`, que espera las imágenes, también queda limitado. Solo datos sintéticos.

## Personal: 10 Mbps y 40 ms de latencia, escritorio (T103)

Web de producción (`npm run build` y `vite preview` en :4173) con la API de pruebas en :8080
(`go test ./tests/e2e -run TestServidorE2E`, E2E_SERVIDOR=1), sesión de admin1 y el proceso 2026-II
con la oferta válida cargada. CPU sin ralentizar.

| Pantalla | Contenido principal (LCP), mediana | Corridas | Elemento LCP | Límite | Resultado |
|----------|-----------------------------------|----------|--------------|--------|-----------|
| Tablero (`/tablero`) | **1,24 s** | 1,24 · 1,32 · 1,19 | Tarjeta con foto «Paso 5 de 6 · SERUMS 2026-II» | 2 s | Cumple |
| Oferta (`/oferta`) | **1,07 s** | 1,07 · 1,08 · 1,01 | Título «Oferta 2026-II» | 2 s | Cumple |

El LCP del tablero ya es la tarjeta con foto, así que la medida incluye su imagen.

## Postulante: acceso de Keycloak, perfil Slow 4G (T104)

Página de acceso del tema «sigap» (Keycloak 26.0 en :8081). Valores del perfil Slow 4G de
Lighthouse: 562,5 ms de latencia por pedido, 1 474,56 kbps de bajada, 675 kbps de subida y CPU × 4.
Celular emulado (412 px).

| Tema | LCP, mediana | `load` con el póster, mediana | Corridas (`load`) | Límite | Resultado |
|------|--------------|-------------------------------|-------------------|--------|-----------|
| Día | 1,84 s | **2,92 s** | 2,92 · 2,90 · 2,92 | 3 s | Cumple |
| Noche | 1,79 s | **2,79 s** | 2,77 · 2,79 · 2,80 | 3 s | Cumple |

El LCP es el aviso «Prototipo académico…». Para contar las imágenes, como pide SC-010, se toma el
`load`, que llega cuando ya bajó el póster.

### Cambios hechos para cumplir

En la primera medida el `load` llegaba a **5,6 s**: el celular bajaba el póster de 1 920 px
(286 KB), y el video (905 KB) le quitaba ancho de banda. Se cambió el tema de Keycloak:

1. En pantallas de hasta 960 px usa el póster de 960 px (105–130 KB). Con eso, 4,0 s.
2. Pide el video después del `load`, no antes. Con eso, 3,1 s.
3. `tema.js` precarga el póster desde el `<head>`, sin esperar a que se arme la página. Con eso,
   2,8 s (noche) y 2,9 s (día).

Archivos: `deploy/keycloak/temas/sigap/login/template.ftl`, `.../resources/js/tema.js` y
`frontend/scripts/copiar-tokens.mjs`, que ahora también copia los pósteres de 960 px.

## Cómo repetir

```bash
cd frontend
npm run build && npx vite preview --port 4173   # en otra terminal, con la API de pruebas en :8080
node scripts/medir-carga.mjs personal 3
node scripts/medir-carga.mjs acceso 3            # con Keycloak de deploy/docker-compose.dev.yml
```

`MEDIR_DETALLE=1` muestra la salida de Lighthouse.
