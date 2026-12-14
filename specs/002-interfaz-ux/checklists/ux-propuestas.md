# Propuestas para resolver la checklist de UX y accesibilidad (002)

Cada propuesta dice qué cambiar en el spec. Nada se aplica hasta que el responsable lo apruebe.
Al aplicarlas, el responsable marca los ítems de [ux.md](ux.md).

## Conflictos (resolver primero)

| Ítem | Propuesta |
|---|---|
| CHK020 | FR-001 pasa a los colores finales del prototipo aprobado: acento `#2B62D6`, acción primaria `#0F2A66`, tinta `#0D1A2E`. La fuente de verdad de todos los valores es `contracts/tokens.md`. |
| CHK017, CHK012 | RI-008 aclara: «Los indicadores de carga (el logo que se dibuja mientras el sistema responde) no son animaciones decorativas y duran lo que dura la carga; no se añaden esperas fijas. Las transiciones entre estados duran 300 ms o menos. El video de fondo es contenido en movimiento y se rige por FR-003a.» |
| CHK018 | FR-019: 44 × 44 px para botones y controles principales en todas las pantallas, como en el prototipo; 24 × 24 px como mínimo solo para controles secundarios dentro de tablas (ordenar, abrir fila), con 24 px de separación (WCAG 2.5.8). |
| CHK016 | SC-002 añade: «sobre vidrio, el contraste se mide con el vidrio sobre el color de respaldo y sobre el fotograma más claro y el más oscuro del fondo». Las tablas mantienen opacidad mínima de 0,62 (claro) y 0,70 (oscuro). |
| CHK019 | FR-018: «sin desplazamiento horizontal de la página en 320 px de ancho, que equivale a 1 280 px con zoom al 400 % (WCAG 1.4.10)»; las tablas anchas se desplazan dentro de su contenedor. US4-4 se mantiene. |
| CHK021 | SC-008: «2 clics o menos en escritorio; en celular, 2 toques contando el que abre el menú». |

## Completitud

| Ítem | Propuesta |
|---|---|
| CHK001 | FR-004 añade: cada componente define reposo, puntero encima, foco, activo, deshabilitado y cargando; el catálogo (`/diseno`) los muestra todos. |
| CHK002 | FR-016 añade: foco con anillo de 2 px del color `--foco` más 2 px de separación del color de la superficie; contraste de 3:1 contra lo que lo rodea, sobre vidrio y sobre sólido (WCAG 2.4.13 como meta). |
| CHK003 | FR-011 añade: migas en una línea dentro de una píldora celeste, avatar con iniciales en azul y contadores del menú en píldora azul, como en el prototipo aprobado. |
| CHK004 | FR-012 añade: cada bloque del tablero tiene su estado de carga, vacío y error; si falla una fuente, solo ese bloque muestra «No disponible» y cómo reintentar. |
| CHK005 | FR-012 añade: con varios roles se muestra el tablero en este orden: Aprobador DIGEP, Administrador funcional, Institución ofertante, Auditor. |
| CHK006 | FR-003a añade: el botón «Pausar fondo» está en la cabecera, junto al tema, y la elección se guarda por dispositivo (RI-007). |
| CHK007 | US7 añade escenarios: cuenta bloqueada («espere unos minutos»), página vencida («vuelva a iniciar sesión») y servicio no disponible («intente más tarde»), todos en «usted». |
| CHK008 | FR-008 lista las 12 pantallas de referencia: acceso, sesión cerrada, los 4 tableros, procesos, detalle de proceso, oferta, resultado de carga, comparación de padrón y auditoría. |

## Claridad

| Ítem | Propuesta |
|---|---|
| CHK009 | FR-003a remite a `contracts/tokens.md` para opacidad y desenfoque por tema; el spec fija solo el mínimo de contraste. |
| CHK010 | Resuelto con CHK016. |
| CHK011 | FR-002 y FR-003 remiten a las escalas cerradas de `contracts/tokens.md` (6 tamaños de letra, 7 espacios, 4 radios). |
| CHK013 | FR-022: «sin trabarse» = 50 cuadros por segundo o más al desplazar, medido con el panel de rendimiento del navegador en un equipo de escritorio típico. |
| CHK014 | FR-026: ilustraciones SVG propias, de línea, con los colores del tema; en estados vacíos, en el tablero y en el error de acceso. |
| CHK015 | FR-007: «componente ajeno» = cualquier control interactivo (botón, campo, lista, tabla, diálogo) que no venga del sistema de diseño; la maquetación (pilas y rejillas) sí se permite. |

## Criterios de aceptación

| Ítem | Propuesta |
|---|---|
| CHK022 | SC-006 y SC-007: 5 personas voluntarias sin formación técnica, 3 tareas guiadas por rol (encontrar lo pendiente, revisar una carga con errores, aprobar una oferta), con el prototipo antes de construir y con la web al cerrar la 002. |
| CHK023 | SC-010: escritorio con 10 Mbps y 40 ms de latencia; celular 4G según el perfil «Slow 4G» de Lighthouse; medido con Lighthouse. |
| CHK024 | SC-005: una diferencia de más de 0,1 % de los píxeles cuenta como cambio. |
| CHK025 | US1-3 remite a las tres verificaciones de FR-007: estilos, componentes y colores prohibidos. |

## Escenarios y casos borde

| Ítem | Propuesta |
|---|---|
| CHK026 | Casos borde: si la sesión vence mientras escribe, el aviso de 001 se muestra en un diálogo y el texto escrito no se pierde (como en 001). |
| CHK027 | US4 añade: tableta (768–1 279 px) usa la barra contraída por defecto; el celular en horizontal usa el diseño de celular. |
| CHK028 | FR-016 añade: ordenar una tabla actualiza `aria-sort` y anuncia «Ordenado por {columna}, {sentido}»; filtrar anuncia «{N} resultados». |
| CHK029 | Casos borde: cambiar de tema no cierra diálogos ni interrumpe cargas. |
| CHK030 | Ya cubierto en FR-003a; se añade «o si el navegador no admite el desenfoque». |
| CHK031 | RI-007 añade: sin almacenamiento local, las preferencias duran solo la visita, sin mensajes de error. |
| CHK032 | Casos borde: en la barra contraída el nombre va en el texto emergente; en migas y en insignias, el texto se corta con «…» y el completo queda disponible al enfocar. |

## WCAG 2.2

| Ítem | Propuesta |
|---|---|
| CHK033 | FR-016 añade: el elemento con foco nunca queda tapado por la cabecera fija ni por la barra (2.4.11). |
| CHK034 | FR-004 añade: la carga de archivos siempre tiene el botón «Elegir archivo» además de arrastrar (2.5.7). |
| CHK035 | FR-025 añade: se puede pegar en los campos y usar gestores de contraseñas; no hay pruebas cognitivas (3.3.8). |
| CHK036 | FR-014 añade: con espaciado de texto aumentado (1.4.12) no se pierde contenido. |
| CHK037 | RI-012 añade: insignias y filtros activos llevan texto o ícono además del color (1.4.1). |
| CHK038 | SC-002 añade: en alto contraste, bordes, íconos y foco tienen al menos 4,5:1. |

## Dependencias y supuestos

| Ítem | Propuesta |
|---|---|
| CHK039 | Supuestos: el tema propio de Keycloak solo cambia la apariencia; el bloqueo por intentos (RNF-19) y la seguridad de Keycloak se mantienen. |
| CHK040 | Supuestos: fotos y videos generados con Gemini; créditos y prompts en `prototipo/imagenes/CREDITOS.md` y `prompts.md`. |
