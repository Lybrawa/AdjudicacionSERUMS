# Feature Specification: Sistema de diseño e interfaz del sistema SERUMS

**Feature Branch**: `002-interfaz-ux`

**Created**: 2026-12-06

**Status**: Prototipo aprobado: etapa 1 el 2026-12-13 (versión 9) y etapa 2 el 2026-12-16 (versión 12). Publicado como artefacto privado.

**Input**: User description: "Sistema de diseño e interfaz (UI/UX) del sistema SERUMS. La experiencia de usuario y las interfaces importan mucho: estilo moderno, formal y profesional, con una paleta inspirada en la del MINSA. Definir cómo se verá el sistema completo y desarrollar un prototipo en Figma para ver cómo queda visualmente, antes de las funcionalidades 003 a 005, para que las especificaciones futuras no lo rompan."

## Clarifications

### Session 2026-12-06

- Q: ¿Qué identidad visual debe tener el sistema? → A: Moderna, formal y profesional, con una
  paleta inspirada en la del MINSA.
- Q: La constitución (principio IV) prohíbe usar la marca o la apariencia de servicios del Estado.
  ¿Cómo se concilia con la paleta del MINSA? → A: Paleta inspirada en sus tonos, sin logos, escudos
  ni los nombres MINSA o gob.pe, y con un aviso visible de que es un prototipo académico y no un
  servicio oficial.
- Q: ¿En qué dispositivos se piensa primero? → A: Mixto: las pantallas del postulante y la sala
  de adjudicación, primero para celular; las del personal interno, para escritorio.
- Q: ¿Qué temas de color se ofrecen? → A: Claro, oscuro y alto contraste.
- Q: ¿Qué cubre el prototipo? → A: El sistema completo: las pantallas de 001 rediseñadas y los
  flujos clave de 003 a 005 (inscripción, revisión, orden de mérito y sala de adjudicación).
- Q: ¿Cómo navega el personal en escritorio? → A: Con una barra lateral que se despliega y se
  contrae; contraída muestra solo los íconos, en blanco o transparentes sobre el fondo de la barra.
- Q: ¿Qué ve primero cada usuario al entrar? → A: Un tablero propio de su rol.
- Q: ¿Cómo se ve la sala para el postulante? → A: Arriba, su turno y la cuenta regresiva grande;
  abajo, el buscador y la lista de plazas disponibles con filtros; la confirmación en un diálogo.
- Q: ¿Qué tono tienen los textos? → A: Formal y claro: trato de «usted», frases cortas, sin
  tecnicismos; los errores dicen qué pasó y cómo resolverlo.
- Q: ¿Qué otras pantallas abarca el rediseño? → A: La de inicio de sesión. La página pública de
  huellas y los correos quedan fuera.
- Q: ¿Qué densidad tienen las tablas? → A: Elegible: cómoda por defecto, con opción compacta.
- Q: ¿Qué tipografía? → A: Inter.
- Q: ¿Qué recursos gráficos? → A: Íconos, fotos, ilustraciones, transiciones y animaciones.

### Session 2026-12-12

- Q: ¿Qué color manda en la paleta: el rojo del MINSA o el azul marino del estilo «Módulo Boreal»?
  → A: Base marino y azul de «Módulo Boreal» (tinta `#0B1628`, acento `#1D52DA`, botón primario
  `#0C2A63`); el rojo solo para errores y peligro; la inspiración MINSA queda en los acentos.
- Q: ¿Se prohíbe el amarillo en los tres temas, incluido el de alto contraste? → A: Sí. Sin
  amarillo ni ámbar en ningún tema; foco y avisos en azul o cian, blanco y rojo; las advertencias
  se distinguen por ícono y texto.
- Q: ¿El estilo «Módulo Boreal» de vidrio translúcido sobre foto de fondo entra al sistema
  construido o queda solo en el prototipo? → A: Entra solo en el inicio de sesión, los tableros y
  las pantallas del postulante; tablas, formularios y sala usan superficies sólidas; en alto
  contraste o con «reducir transparencia» todo pasa a sólido. Es revisable: el responsable puede
  ampliar o reducir dónde se usa, aprobándolo primero en el prototipo.
- Q: ¿El sistema lleva un logo propio y con qué nombre? → A: Sí: el símbolo propio de cordillera
  y punto, con el nombre descriptivo «Adjudicación SERUMS» y la bajada «Prototipo académico»;
  «SERUMS» solo nombra el proceso, nunca como marca oficial. (Actualizado el 2026-12-13: la
  sigla pasa a ser **SIGAP**, sin bajada; ver RI-014.)
- Q: ¿Qué parte del prototipo debe estar aprobada antes de empezar a construir? → A: Por etapas:
  la etapa 1 (sistema de diseño, armazón, tableros, inicio de sesión y pantallas de 001) se aprueba
  antes de construir la 002; la etapa 2 (flujos de 003 a 005) se aprueba después, antes de
  especificar cada una de esas funcionalidades.

### Session 2026-12-13

Revisión con la checklist de UX y accesibilidad (`checklists/ux.md`), aprobada por el responsable.

- Q: ¿Qué colores fija FR-001? → A: Los finales del prototipo aprobado (acento `#2B62D6`, acción
  primaria `#0F2A66`, tinta `#0D1A2E`); todos los valores por tema están en `contracts/tokens.md`.
- Q: ¿El logo que se dibuja al entrar cuenta como animación para RI-008? → A: No: es un indicador
  de carga, dura lo que dura la carga y no añade esperas fijas; las transiciones duran 300 ms o menos.
- Q: ¿Qué tamaño táctil tiene el personal? → A: 44 × 44 px en botones y controles principales en
  todas las pantallas; 24 × 24 px solo para controles secundarios dentro de tablas.
- Q: ¿Qué tablero ve quien tiene varios roles? → A: El primero en este orden: Aprobador DIGEP,
  Administrador funcional, Institución ofertante, Auditor.
- Q: ¿Cómo se mide el contraste sobre vidrio con video de fondo? → A: Con el vidrio sobre el color
  de respaldo y sobre el fotograma más claro y el más oscuro del fondo.

### Session 2026-12-14

Revisión del MVP en el navegador por el responsable del proyecto.

- Q: ¿Las tablas largas se desplazan o se paginan? → A: Se paginan. Toda tabla de más de 25 filas
  muestra 25, 50 o 100 filas por página; el usuario elige y el sistema lo recuerda. Buscar,
  filtrar y ordenar actúan sobre todas las filas. Reemplaza el desplazamiento virtual de 40 000
  filas (FR-021a, FR-022, RI-015).
- Q: ¿Cómo se organiza el detalle de un proceso, que hoy es una página muy larga? → A: En los seis
  pasos de la preparación, cada uno en su propia página con «Anterior» y «Siguiente». Se puede
  volver a cualquier paso ya hecho. Un paso futuro se puede ver, pero sus acciones quedan
  bloqueadas hasta completar el anterior (FR-023a, RI-015).
- Q: ¿Cuándo se construye? → A: La spec y el prototipo se actualizan ahora. El código va en la
  fase 8, cuando se rehacen esas pantallas.

### Session 2026-12-15

Segunda revisión de la web en el navegador por el responsable del proyecto; aprobada con estos cambios.

- Q: ¿Para qué sirven los módulos del menú si el proceso ya tiene todo? → A: Cada módulo muestra con
  detalle lo suyo para el proceso elegido (`?proceso=`): Oferta de plazas, la tabla completa con
  buscador, filtros por región y profesión, orden por columna y densidad; Cargas, el registro y el
  detalle de cada carga con sus errores y dónde subir el archivo corregido; Correcciones y
  Auditoría, lo suyo. Los botones del encabezado del proceso llevan a esos módulos si el rol los ve.
- Q: ¿Qué hacen los números del menú? → A: Cuentan lo que espera una acción del usuario y llevan al
  lugar exacto: procesos inconclusos, oferta y padrón por cargar o por aprobar, correcciones por
  hacer o por decidir, cargas con errores aún sin corregir y avisos sin leer.
- Q: ¿Cómo se agrupa una pantalla? → A: Cada título va en su propio recuadro de vidrio, con su
  insignia de estado junto al título y la densidad en la cabecera del recuadro; la tabla no repite
  el título y sus columnas se alinean a la izquierda. Las huellas SHA-256 van en un recuadro
  celeste claro. Un estado vacío también va en un recuadro.
- Q: ¿Cómo se cambia de tema? → A: Como el prototipo: un botón sol/luna para claro y oscuro, otro
  aparte para el alto contraste y otro para pausar el fondo en video. Los tres temas cambian con un
  revelado circular desde el botón (1,1 s, iniciado por el usuario y sin bloquear nada); con
  reducir el movimiento el cambio es inmediato. Es la única excepción a los 300 ms de FR-028,
  junto con el deslizamiento entre pasos (0,45 s). No hay opción «Como el dispositivo»: el sistema
  sigue al dispositivo solo mientras el usuario no elige.
- Q: ¿Qué tamaño táctil tienen el número de pendientes del menú y los botones de densidad? → A: Son
  controles secundarios: 24 × 24 px como mínimo, como los de dentro de tablas (FR-019).
- Q: ¿Se usa el fondo animado? → A: Sí, el video del prototipo en las páginas del personal, de día
  o de noche según el tema; no en alto contraste.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Una identidad visual común para todo el sistema (Priority: P1)

Quien usa el sistema, sea personal interno o postulante, ve en todas las pantallas la misma
identidad: los mismos colores, tipografía, íconos, botones, campos, tablas, mensajes y diálogos. La
identidad es moderna, formal y profesional, con una paleta de base azul marino y azul que toma
solo algunos acentos de los tonos del MINSA, sin logos ni nombres de instituciones del Estado, y
con un aviso permanente de que es un prototipo académico. Las funcionalidades futuras construyen
sus pantallas con estas mismas piezas, no con piezas propias.

**Why this priority**: es la base de todo lo demás. Sin una identidad común, cada funcionalidad
inventa la suya y el sistema se ve como varios sistemas distintos; además, es lo que impide que las
especificaciones futuras rompan la interfaz.

**Independent Test**: se recorren todas las pantallas de 001 y se comprueba que solo usan los
colores, tamaños de texto, espacios y componentes del sistema de diseño, y que el aviso de
prototipo académico aparece en cada una.

**Acceptance Scenarios**:

1. **Given** cualquier pantalla del sistema, **When** se abre, **Then** usa solo los colores, la
   tipografía Inter, los espacios y los componentes del sistema de diseño.
2. **Given** cualquier pantalla del sistema, **When** se abre, **Then** muestra el aviso «Prototipo
   académico: no es un servicio oficial del Estado» y no muestra logos, escudos ni los nombres MINSA
   o gob.pe.
3. **Given** una funcionalidad futura que añade una pantalla, **When** usa un color, un tamaño o un
   componente que no pertenece al sistema de diseño, **Then** la verificación automática del
   proyecto lo rechaza antes de integrarlo.
4. **Given** un botón, un campo, una tabla o un diálogo, **When** aparece en dos pantallas
   distintas, **Then** se ve y se comporta igual en ambas.

---

### User Story 2 - Navegación del personal con barra lateral y tablero por rol (Priority: P1)

El personal interno (Administrador funcional, Institución ofertante, Aprobador DIGEP, Auditor y los
roles que añadan 003 a 005) entra al sistema y ve primero un tablero con lo que le importa a su
rol: lo pendiente, el estado de sus procesos y los avisos. Navega con una barra lateral a la
izquierda que muestra solo las secciones que su rol puede usar. La barra se despliega con el
nombre de cada sección o se contrae para mostrar solo los íconos, en blanco o transparentes sobre
el fondo de la barra, y recuerda cómo la dejó. La cabecera muestra quién es, su rol y la opción
de cerrar sesión.

**Why this priority**: es el armazón donde se montan todas las pantallas del personal, hoy y en
003 a 005. Una barra superior no alcanza cuando se sumen las secciones de las próximas
funcionalidades.

**Independent Test**: se entra con cada rol de 001, se comprueba que el tablero muestra lo propio
del rol, que la barra solo ofrece las secciones permitidas y que contraerla y recargar la página
la deja contraída.

**Acceptance Scenarios**:

1. **Given** un Administrador funcional, **When** inicia sesión, **Then** ve su tablero: los
   procesos que administra con su estado, lo que le falta a cada uno para quedar listo y las
   cargas con errores pendientes.
2. **Given** un Aprobador DIGEP, **When** inicia sesión, **Then** su tablero muestra primero lo que
   espera su aprobación (ofertas, padrones, reaperturas) y los avisos de integridad.
3. **Given** una Institución ofertante, **When** inicia sesión, **Then** su tablero muestra el
   estado de la oferta de su institución en cada proceso abierto.
4. **Given** un Auditor, **When** inicia sesión, **Then** su tablero muestra los avisos de
   integridad y el acceso a la auditoría, y ninguna acción que cambie datos; solo puede marcar
   avisos como leídos, como ya permite 001.
5. **Given** la barra lateral desplegada, **When** el usuario la contrae, **Then** solo se ven los
   íconos, cada uno con su nombre disponible al pasar el puntero o al enfocarlo con el teclado, y
   al recargar la página sigue contraída.
6. **Given** un rol sin permiso sobre una sección, **When** ve la barra lateral, **Then** esa
   sección no aparece.
7. **Given** cualquier sección del personal, **When** el usuario quiere llegar a ella desde
   cualquier otra, **Then** lo logra con 2 clics o menos.

---

### User Story 3 - Temas claro, oscuro y alto contraste accesibles (Priority: P1)

Cualquier usuario elige entre tema claro, oscuro o de alto contraste. Al entrar por primera vez,
el sistema sigue la preferencia de su dispositivo; después recuerda su elección. Los tres temas
cumplen WCAG 2.2 nivel AA (RNF-14), y todo se puede usar solo con el teclado y con un lector de
pantalla.

**Why this priority**: la accesibilidad es un requisito no funcional de todo el sistema (RNF-14) y
cuesta mucho más añadirla después. Los tres temas deben existir desde la base para que cada
pantalla futura nazca compatible con ellos.

**Independent Test**: se recorren todas las pantallas de 001 en los tres temas con la verificación
automática de accesibilidad y con un lector de pantalla, solo con el teclado.

**Acceptance Scenarios**:

1. **Given** un dispositivo configurado en modo oscuro, **When** el usuario entra por primera vez,
   **Then** el sistema se muestra en tema oscuro.
2. **Given** un usuario que eligió alto contraste, **When** vuelve otro día al mismo dispositivo,
   **Then** el sistema se muestra en alto contraste.
3. **Given** cualquier pantalla en cualquiera de los tres temas, **When** se verifica la
   accesibilidad, **Then** no hay ninguna falla de nivel A ni AA.
4. **Given** un usuario que navega solo con el teclado, **When** recorre una pantalla, **Then**
   siempre ve dónde está el foco, el orden sigue la lectura y puede saltar directo al contenido.
5. **Given** un usuario con lector de pantalla, **When** ocurre un error, un aviso o un cambio de
   estado (por ejemplo, el turno en la sala), **Then** el lector lo anuncia.

---

### User Story 4 - Pantallas adaptadas a cada dispositivo (Priority: P2)

El postulante usa el sistema sobre todo desde su celular: las pantallas de inscripción, de su
avance y de la sala de adjudicación se diseñan primero para celular y se amplían para escritorio.
El personal interno trabaja en computadora: sus pantallas se diseñan para escritorio y siguen
siendo usables en una tableta o un celular. En el celular, la barra lateral se convierte en un
menú que se abre y se cierra.

**Why this priority**: el postulante no está obligado a tener computadora, y en la sala cada
segundo cuenta; pero las pantallas del postulante se construyen en 003 a 005, así que aquí se
fija la regla y se prototipa.

**Independent Test**: se recorren las pantallas de 001 y las del prototipo en anchos de 360, 768
y 1 280 píxeles y se comprueba que no hay desplazamiento horizontal ni contenido cortado.

**Acceptance Scenarios**:

1. **Given** un celular de 360 píxeles de ancho, **When** el postulante abre cualquier pantalla
   suya del prototipo, **Then** no necesita desplazarse en horizontal y los botones se pueden tocar
   con un dedo (al menos 44 × 44 píxeles).
2. **Given** un celular, **When** el personal abre el sistema, **Then** la barra lateral aparece
   como un menú que se abre con un botón y se cierra al elegir una sección. En horizontal, el
   celular usa el mismo diseño de celular.
3. **Given** una tabla ancha (por ejemplo, la oferta de plazas) en un celular, **When** se abre,
   **Then** se puede leer sin romper la página: con desplazamiento dentro de la tabla o en forma
   de tarjetas.
4. **Given** el texto del navegador ampliado al 200 %, **When** se abre cualquier pantalla,
   **Then** no se pierde contenido ni funciones.
5. **Given** una tableta de 768 a 1 279 píxeles, **When** el personal abre el sistema, **Then** la
   barra lateral aparece contraída por defecto.

---

### User Story 5 - Pantallas de 001 rediseñadas sin cambiar su comportamiento (Priority: P2)

Todas las pantallas que ya existen en 001 (procesos, configuración, oferta, padrón, cargas,
correcciones por resolución, avisos de integridad y auditoría) se rehacen con el sistema de
diseño, dentro del nuevo armazón de navegación. Hacen exactamente lo mismo que antes: las mismas
reglas, los mismos permisos, los mismos mensajes de la API.

**Why this priority**: demuestra que el sistema de diseño sirve para pantallas reales y deja a 001
como ejemplo para las funcionalidades siguientes; pero va después de construir la base.

**Independent Test**: se ejecutan todas las pruebas automáticas de 001 y los 40 escenarios de su
recorrido manual sobre las pantallas rediseñadas.

**Acceptance Scenarios**:

1. **Given** las pantallas de 001 rediseñadas, **When** se ejecutan sus pruebas automáticas y de
   extremo a extremo, **Then** todas pasan sin cambiar lo que comprueban.
2. **Given** un flujo de 001 (por ejemplo, cargar la oferta con errores), **When** se recorre con
   la nueva interfaz, **Then** el resultado y los mensajes son los mismos que antes del rediseño.
3. **Given** un error que devuelve la API, **When** se muestra, **Then** dice qué pasó y qué puede
   hacer el usuario, en trato de «usted» y sin términos técnicos.
4. **Given** un proceso en el paso «Oferta de plazas», **When** el administrador abre su detalle,
   **Then** ve los seis pasos con su estado, está en el paso actual, puede volver a
   «Configuración del proceso» y ver «Padrón de postulantes» con sus acciones bloqueadas y el motivo.

---

### User Story 6 - Tablas grandes legibles con densidad elegible (Priority: P2)

El personal revisa tablas de hasta 15 000 plazas y 40 000 postulantes. Las tablas se muestran en
densidad cómoda por defecto y el usuario puede pasar a compacta para ver más filas; el sistema
recuerda su elección. Las tablas largas se dividen en páginas de 25, 50 o 100 filas, los números
se alinean para compararlos y se puede buscar, filtrar y ordenar sin perder el lugar.

**Why this priority**: las tablas son la herramienta principal del personal en 001 y en 003 a
005; una mala tabla vuelve lenta y propensa a errores la revisión de la oferta y el padrón.

**Independent Test**: se abre la oferta de 15 000 plazas, se cambia a densidad compacta y a 100
filas por página, se va a la página 3, se filtra y se ordena, y se recarga la página.

**Acceptance Scenarios**:

1. **Given** una tabla en densidad cómoda, **When** el usuario elige compacta, **Then** se ven más
   filas en la misma pantalla y al recargar sigue compacta.
2. **Given** una tabla de 15 000 filas, **When** se abre, **Then** muestra la primera página de
   25 filas, dice cuántas filas hay en total y permite ir a otra página o cambiar a 50 o 100 filas
   por página; al recargar sigue en la misma página y con el mismo tamaño.
5. **Given** una tabla en la página 4, **When** se filtra o se ordena, **Then** vuelve a la página 1
   y lo anuncia a los lectores de pantalla.
3. **Given** una columna de puntajes o cantidades, **When** se muestra, **Then** los números están
   alineados a la derecha con cifras de igual ancho.
4. **Given** una tabla sin resultados para un filtro, **When** se aplica, **Then** se explica que
   no hay coincidencias y cómo quitar el filtro.

---

### User Story 7 - Inicio de sesión con la misma identidad (Priority: P2)

La pantalla donde el usuario escribe su usuario y contraseña, que hoy es la genérica del
proveedor de identidad, muestra la misma identidad del sistema: colores, tipografía, aviso de
prototipo académico, temas y mensajes en español con trato de «usted».

**Why this priority**: es la primera pantalla que ve todo usuario; si se ve distinta, parece otro
sistema y genera desconfianza, justo donde se escriben las credenciales.

**Independent Test**: se cierra la sesión, se pulsa «Iniciar sesión» y se comprueba la identidad,
los mensajes de error de credenciales y el cumplimiento de accesibilidad.

**Acceptance Scenarios**:

1. **Given** un usuario que pulsa «Iniciar sesión», **When** llega a la pantalla de credenciales,
   **Then** ve la identidad del sistema y el aviso de prototipo académico.
2. **Given** credenciales incorrectas, **When** el usuario intenta entrar, **Then** el mensaje es
   claro, en español y no revela si el usuario existe.
3. **Given** la pantalla de credenciales, **When** se verifica la accesibilidad, **Then** no hay
   fallas de nivel A ni AA.
4. **Given** una cuenta bloqueada por varios intentos fallidos, **When** el usuario intenta entrar,
   **Then** se le dice que espere unos minutos e intente de nuevo.
5. **Given** una página de credenciales vencida o el servicio de identidad no disponible, **When**
   el usuario intenta entrar, **Then** se le dice qué pasó y que vuelva a iniciar sesión o intente
   más tarde, con trato de «usted».

---

### User Story 8 - Prototipo navegable del sistema completo (Priority: P2)

El responsable del proyecto revisa en un prototipo navegable cómo se verá el sistema completo
antes de construirlo: el sistema de diseño (colores, tipografía, componentes, íconos, temas) y
las pantallas de cada rol. Cubre las pantallas de 001 rediseñadas y los flujos clave de las
funcionalidades siguientes: inscripción del postulante y subsanación (003), revisión documental
(003), orden de mérito (004) y sala de adjudicación en vivo (005). Las especificaciones de 003 a
005 parten de estas pantallas.

**Why this priority**: permite aprobar la apariencia antes de invertir en construirla y da a las
funcionalidades futuras una referencia visual fija; sin él, cada una decidiría su apariencia por
su cuenta.

**Independent Test**: el responsable recorre el prototipo de principio a fin con cada rol y aprueba
o pide cambios a cada pantalla.

**Acceptance Scenarios**:

1. **Given** el prototipo, **When** el responsable lo recorre, **Then** puede navegar entre las
   pantallas como en el sistema real, en escritorio y en celular.
2. **Given** el prototipo, **When** se revisa la sala de adjudicación, **Then** muestra arriba el
   turno y la cuenta regresiva grande, abajo el buscador y la lista de plazas con filtros, y la
   confirmación en un diálogo.
3. **Given** el prototipo, **When** se revisan los temas, **Then** cada pantalla clave existe en
   claro, oscuro y alto contraste.
4. **Given** una pantalla del prototipo aprobada, **When** una funcionalidad futura la construye,
   **Then** su especificación la cita y la pantalla construida coincide con ella.

---

### User Story 9 - Movimiento, fotos e ilustraciones con mesura (Priority: P3)

La interfaz usa transiciones y animaciones breves para orientar (abrir un diálogo, contraer la
barra, cambiar de sección, confirmar una acción), ilustraciones sencillas sobre salud en los
estados vacíos y en el tablero, y fotos de personal de salud en el inicio y en las pantallas del
postulante. Nada de esto se interpone en el trabajo: las animaciones son cortas, se desactivan si
el usuario pidió reducir el movimiento y las imágenes no retrasan la carga.

**Why this priority**: hace la experiencia más cercana y profesional, pero el sistema funciona
igual sin ella.

**Independent Test**: se activa en el dispositivo la preferencia de reducir el movimiento y se
comprueba que no queda ninguna animación; se mide la carga de las pantallas con imágenes.

**Acceptance Scenarios**:

1. **Given** un usuario que pidió reducir el movimiento en su dispositivo, **When** usa el
   sistema, **Then** no ve animaciones ni transiciones de desplazamiento.
2. **Given** una transición o animación, **When** ocurre, **Then** dura 300 ms o menos y no
   bloquea la siguiente acción.
3. **Given** una foto o ilustración, **When** se muestra, **Then** tiene un texto alternativo si
   aporta información, o se marca como decorativa si no.
4. **Given** la sala de adjudicación, **When** el postulante tiene su turno, **Then** no hay fotos
   ni animaciones decorativas que distraigan o retrasen la elección.

### Edge Cases

- ¿Qué pasa si el usuario cambia el tema del dispositivo con el sistema abierto y nunca eligió un
  tema? El sistema cambia al nuevo tema sin recargar.
- ¿Qué pasa si una pantalla futura necesita un componente que no existe? Se añade al sistema de
  diseño, con su prueba de accesibilidad, antes de usarlo; nunca se crea solo para esa pantalla.
- ¿Qué pasa si una foto o ilustración no carga? Su espacio se conserva y el contenido sigue usable;
  no aparece un ícono de imagen rota.
- ¿Qué pasa si falla la foto de fondo detrás de un panel de vidrio? El panel se ve sobre un fondo
  liso del tema y su texto conserva el contraste mínimo.
- ¿Qué pasa si el texto es más largo de lo previsto (nombres de establecimientos, mensajes de
  error)? Se ajusta en varias líneas o se recorta con el texto completo disponible; nunca se monta
  sobre otro elemento.
- ¿Qué pasa con la barra lateral contraída para quien usa lector de pantalla? Cada ícono conserva
  su nombre accesible.
- ¿Qué pasa si el usuario cambia el tema o la densidad desde otro dispositivo? Cada dispositivo
  guarda su propia elección.
- ¿Qué pasa si la sesión vence mientras el usuario está en el tablero? Se muestra el aviso de
  sesión cerrada por inactividad de 001, con la nueva identidad.
- ¿Qué pasa si la sesión vence mientras el usuario escribe en un formulario? El aviso de 001 se
  muestra en un diálogo y lo escrito no se pierde, como en 001.
- ¿Qué pasa si el usuario cambia de tema con un diálogo abierto o durante una carga de archivo? El
  diálogo sigue abierto y la carga continúa.
- ¿Qué pasa con nombres largos en la barra contraída, las migas o las insignias? En la barra el
  nombre va en el texto emergente; en migas e insignias el texto se corta con «…» y el completo
  queda disponible al pasar el puntero o al enfocar.
- ¿Qué pasa si falla solo una de las fuentes de un tablero? Solo ese bloque muestra «No
  disponible» y cómo reintentar; el resto del tablero se ve normal.
- ¿Qué pasa en la sala si el postulante tiene activado el alto contraste o la reducción de
  movimiento? La cuenta regresiva y el turno siguen siendo visibles y anunciados, sin animación.

## Requirements *(mandatory)*

### Business Rules

| ID | Regla | Origen |
|----|-------|--------|
| RI-001 | Toda pantalla del sistema usa solo los colores, la tipografía, los espacios, los íconos y los componentes del sistema de diseño. | Equipo — consistencia |
| RI-002 | Ninguna pantalla muestra logos, escudos ni los nombres de instituciones del Estado como marca del sistema, y todas muestran el aviso de prototipo académico. | Constitución, principio IV |
| RI-003 | La paleta tiene base azul marino y azul (estilo «Módulo Boreal»); el rojo se reserva para errores y peligro, y los tonos del MINSA solo inspiran acentos, sin reproducir su identidad institucional. | Responsable del proyecto (2026-12-06, 2026-12-12) |
| RI-004 | Toda pantalla cumple WCAG 2.2 nivel AA en los temas claro, oscuro y alto contraste. | RNF-14 |
| RI-005 | Las pantallas del postulante y de la sala se diseñan primero para celular; las del personal, para escritorio. | Responsable del proyecto (2026-12-06) |
| RI-006 | Los textos tratan al usuario de «usted», usan frases cortas y sin tecnicismos, y todo error dice qué pasó y cómo resolverlo. | RNF-15 |
| RI-007 | Las preferencias de visualización (tema, densidad, estado de la barra lateral y pausa del fondo) se guardan por dispositivo. Si el navegador no permite guardarlas, duran solo la visita, sin mensajes de error. | Equipo |
| RI-008 | Ninguna animación ni transición supera 300 ms ni se muestra si el usuario pidió reducir el movimiento. Los indicadores de carga (por ejemplo, el logo que se dibuja mientras el sistema responde) no son decoración: duran lo que dura la carga y nunca añaden esperas fijas. El video de fondo se rige por FR-003a. | WCAG 2.2 (2.3.3) — Equipo; aclarado el 2026-12-13 |
| RI-009 | Un componente nuevo entra primero al sistema de diseño, con su verificación de accesibilidad, y solo después se usa en una pantalla. | Equipo — consistencia |
| RI-010 | El prototipo se aprueba por etapas: la etapa 1 (sistema de diseño, armazón, tableros, inicio de sesión y pantallas de 001) antes de construir la 002; la etapa 2 (flujos de 003 a 005) antes de especificar cada una de ellas. Las pantallas de 003 a 005 se construyen a partir de las del prototipo aprobado; un cambio de apariencia se aprueba primero en el prototipo. | Responsable del proyecto (2026-12-06, 2026-12-12) |
| RI-011 | Las fotos e ilustraciones son de uso libre y gratuito o propias, y no muestran datos personales reales. | Constitución, principios IV y V |
| RI-012 | Ningún tema (claro, oscuro ni alto contraste) usa amarillo ni ámbar; el foco y los avisos usan azul o cian, blanco y rojo, y las advertencias se distinguen por ícono y texto, no solo por color. Las insignias de estado y los filtros activos llevan texto o ícono además del color (WCAG 1.4.1). | Responsable del proyecto (2026-12-12) |
| RI-013 | El vidrio translúcido sobre foto o video de fondo se usa en el inicio de sesión, en todas las pantallas del personal (tableros, tablas y formularios incluidos) y en las pantallas del postulante; la sala de adjudicación usa superficies sólidas. Las pantallas que lo usan se pueden cambiar con aprobación previa en el prototipo (RI-010). | Responsable del proyecto (2026-12-12; ampliado al aprobar el prototipo, versión 9, el 2026-12-13) |
| RI-014 | El sistema usa un logo propio: el símbolo de cordillera y la sigla **SIGAP** (Sistema Integrado de Gestión y Adjudicación de Plazas), sin bajada. El nombre completo queda como texto alternativo. El logo es blanco en tema oscuro y azul marino en tema claro. «SERUMS» solo nombra el proceso y nunca aparece solo como marca. | Responsable del proyecto (2026-12-12; sigla SIGAP el 2026-12-13); constitución, principio IV |
| RI-015 | Las tablas de más de 25 filas se paginan (25, 50 o 100 filas) en lugar de desplazarse sin fin, y el detalle de un proceso se recorre en seis pasos con «Anterior» y «Siguiente», con vuelta libre a los pasos hechos. | Responsable del proyecto (2026-12-14, al revisar el MVP) |

### Riesgos de seguridad

Exigidos por la constitución (principio VII). Las mitigaciones se detallan en el plan.

| ID | Riesgo | Mitigación |
|----|--------|------------|
| RS-01 | XSS o manipulación en el tema de inicio de sesión | Plantillas mínimas; todo valor de Keycloak se escapa (`?html`, `kcSanitize`); análisis con ZAP en el CI. |
| RS-02 | Revelar si un usuario existe | Un solo mensaje para usuario o contraseña incorrectos (US7-2). |
| RS-03 | Dependencias nuevas con vulnerabilidades | Versiones fijadas; `npm audit` sin altas ni críticas en el CI (RNF-21). |
| RS-04 | Fuga de datos a terceros (IP, uso) | Fuente, íconos y medios servidos desde el propio sitio; ningún recurso de otro dominio. |
| RS-05 | Guion en línea que obliga a relajar la política de seguridad de contenido (CSP) | El guion previo al pintado es un archivo propio, sin código en línea. |
| RS-06 | Preferencias locales usadas para inyectar valores | Un valor fuera de la lista se ignora; las preferencias no guardan datos personales. |

### Functional Requirements

**Sistema de diseño**

- **FR-001**: El sistema MUST definir una paleta de colores con base azul marino y azul (tinta
  `#0D1A2E`, acento `#2B62D6`, acción primaria `#0F2A66`, valores finales del prototipo aprobado;
  la lista completa por tema está en `contracts/tokens.md`), con el rojo reservado para errores y
  peligro, sin amarillo ni ámbar en ningún tema, y con sus variantes para los temas claro, oscuro
  y alto contraste. (RI-003, RI-004, RI-012)
- **FR-002**: El sistema MUST usar la tipografía Inter en toda la interfaz, con una escala cerrada
  de 6 tamaños (13 a 36 px, más el título de página) y cifras de igual ancho en tablas y puntajes.
  (RI-001)
- **FR-003**: El sistema MUST definir escalas cerradas de espacios (7 pasos, de 4 a 48 px),
  radios (4), bordes y sombras, listadas en `contracts/tokens.md`. (RI-001)
- **FR-003a**: El sistema MUST ofrecer una superficie de vidrio translúcido sobre foto o video de
  fondo, usada solo en las pantallas que fija RI-013, y una superficie sólida para el resto. Un
  video de fondo MUST poder pausarse con el botón «Pausar fondo» de la cabecera, junto al tema, y
  MUST NOT reproducirse si el usuario pidió reducir el movimiento. La opacidad y el desenfoque de
  cada tema están en `contracts/tokens.md`. La superficie
  de vidrio MUST volverse sólida en alto contraste, cuando el dispositivo pide reducir la
  transparencia o si el navegador no admite el desenfoque, y su texto MUST cumplir el contraste de SC-002 contra el punto menos favorable de
  la foto. (RI-004, RI-013)
- **FR-004**: El sistema MUST ofrecer un conjunto común de componentes: botones, campos de texto,
  listas, selectores, casillas, carga de archivos, tablas, diálogos, avisos, estados (cargando,
  vacío, error), insignias de estado, pestañas, menús, migas de pan, tarjetas del tablero y
  paginación. Cada componente MUST definir sus estados de reposo, puntero encima, foco, activo,
  deshabilitado y cargando. La carga de archivos MUST ofrecer siempre el botón «Elegir archivo»
  además de arrastrar (WCAG 2.5.7). (RI-001)
- **FR-005**: El sistema MUST usar un único juego de íconos de línea, cada uno con su nombre
  accesible. (RI-001)
- **FR-006**: El sistema MUST mostrar en toda pantalla el aviso «Prototipo académico: no es un
  servicio oficial del Estado» y MUST NOT mostrar logos, escudos ni los nombres MINSA o gob.pe como
  marca. La única marca permitida es el logo propio de RI-014. (RI-002, RI-014)
- **FR-007**: El proyecto MUST verificar automáticamente, antes de integrar un cambio, que las
  pantallas no usan colores, tamaños ni componentes ajenos al sistema de diseño, ni tonos amarillos
  o ámbar. Un componente ajeno es cualquier control interactivo (botón, campo, lista, tabla,
  diálogo) que no viene del sistema de diseño; la maquetación (pilas y rejillas) sí se permite.
  (RI-001, RI-009, RI-012)
- **FR-008**: El proyecto MUST guardar imágenes de referencia de las pantallas principales en los
  tres temas y MUST detectar automáticamente, antes de integrar un cambio, cualquier diferencia
  visual no aprobada. Las pantallas de referencia son 12: acceso, sesión cerrada, los 4 tableros,
  procesos, detalle de proceso, oferta, resultado de carga, comparación de padrón y auditoría,
  cada una en 1 280 y 360 px. (RI-001)
- **FR-009**: La constitución MUST incorporar la regla de que toda funcionalidad construye su
  interfaz con el sistema de diseño y cumple las verificaciones de FR-007, FR-008 y FR-014, para
  que el chequeo de cada plan la exija. (RI-001, RI-009)

**Navegación y tablero**

- **FR-010**: El sistema MUST mostrar al personal interno una barra lateral con las secciones que
  su rol puede usar, que se despliega con nombres o se contrae a solo íconos en blanco o
  transparentes, con su nombre disponible al pasar el puntero o al enfocarlos. (RI-007)
- **FR-011**: El sistema MUST mostrar en la cabecera las migas en una línea dentro de una píldora
  celeste («Inicio / Sección»), el usuario con su avatar azul de iniciales, su rol, su institución si
  tiene, la elección de tema, la pausa del fondo y la opción de cerrar sesión. Los números
  pendientes de la barra lateral van en una píldora azul.
- **FR-012**: El sistema MUST mostrar a cada usuario, al entrar, el tablero de su rol: para el
  Administrador funcional, sus procesos con su estado y lo que les falta; para el Aprobador DIGEP,
  lo que espera su aprobación y los avisos de integridad; para la Institución ofertante, el estado
  de su oferta; para el Auditor, los avisos de integridad y el acceso a la auditoría. Con varios
  roles, MUST mostrar el primero en este orden: Aprobador DIGEP, Administrador funcional,
  Institución ofertante, Auditor. Cada bloque MUST tener sus propios estados de carga, vacío y
  error.
- **FR-013**: El sistema MUST convertir la barra lateral en un menú desplegable en pantallas de
  menos de 768 píxeles de ancho. (RI-005)

**Accesibilidad y temas**

- **FR-014**: El sistema MUST cumplir WCAG 2.2 nivel AA en toda pantalla y en los tres temas,
  comprobado con una verificación automática antes de integrar cada cambio y con una revisión
  manual con teclado y lector de pantalla. Con el espaciado de texto aumentado (WCAG 1.4.12)
  MUST NOT perderse contenido. (RI-004)
- **FR-015**: El sistema MUST ofrecer los temas claro, oscuro y alto contraste; MUST seguir la
  preferencia del dispositivo mientras el usuario no elija uno y MUST recordar su elección.
  (RI-007)
- **FR-016**: El sistema MUST mostrar siempre el foco del teclado con un anillo de 2 px del color
  de foco más 2 px de separación, con contraste de 3:1 contra lo que lo rodea sobre vidrio y sobre
  superficie sólida, y nunca tapado por la cabecera fija ni por la barra (WCAG 2.4.11). MUST ofrecer
  un enlace para saltar al contenido y anunciar a los lectores de pantalla los errores, los avisos,
  los cambios de estado, el orden de una tabla («Ordenado por {columna}, {sentido}») y el
  resultado de un filtro («{N} resultados»). (RI-004)
- **FR-017**: El sistema MUST desactivar animaciones y transiciones de desplazamiento cuando el
  usuario pidió reducir el movimiento. (RI-008)

**Dispositivos**

- **FR-018**: Las pantallas del postulante y de la sala MUST diseñarse primero para celulares de
  360 píxeles de ancho, y las del personal para escritorio de 1 280 píxeles, sin desplazamiento
  horizontal de la página en anchos desde 320 píxeles, que equivale a 1 280 px con zoom al 400 %
  (WCAG 1.4.10). Las tablas anchas se desplazan dentro de su contenedor. (RI-005)
- **FR-019**: Los botones y controles principales MUST medir al menos 44 × 44 píxeles en todas
  las pantallas. Solo los controles secundarios pueden medir 24 × 24 píxeles, con 24 píxeles de
  separación (WCAG 2.5.8): los de dentro de tablas (ordenar, abrir fila), el número de pendientes
  del menú y los botones de densidad «Cómoda» y «Compacta» (aclarado el 2026-12-15). (RI-004, RI-005)

**Tablas**

- **FR-020**: Las tablas MUST ofrecer densidad cómoda (por defecto) y compacta, y el sistema MUST
  recordar la elección. (RI-007)
- **FR-021**: Las tablas MUST mantener visible la cabecera al desplazarse, alinear los números a la
  derecha y permitir buscar, filtrar y ordenar sin perder el lugar.
- **FR-021a**: Toda tabla de más de 25 filas MUST dividirse en páginas de 25, 50 o 100 filas
  (25 por defecto); el sistema MUST recordar el tamaño elegido y llevar la página en la dirección
  para que «Atrás» y la recarga vuelvan al mismo lugar. Buscar, filtrar y ordenar MUST actuar sobre
  todas las filas y volver a la página 1. La paginación MUST indicar «Filas 26 a 50 de 15 000» y
  ofrecer primera, anterior, siguiente y última página, con nombres accesibles. (RI-015)
- **FR-022**: En las tablas de hasta 40 000 filas, cambiar de página, filtrar u ordenar MUST
  mostrar el resultado en 200 ms o menos, medido en un equipo de escritorio típico con los datos
  ya cargados.

**Pantallas de 001 e inicio de sesión**

- **FR-023**: Todas las pantallas existentes de 001 MUST rehacerse con el sistema de diseño y el
  nuevo armazón, sin cambiar su comportamiento, sus permisos ni sus reglas. (RI-001)
- **FR-023a**: El detalle de un proceso MUST organizarse en los seis pasos de la preparación
  (Configuración del proceso, Oferta de plazas, Aprobación de la oferta, Padrón de postulantes,
  Aprobación del padrón y Huellas de integridad), uno por página, con una barra de pasos que
  muestra el estado de cada uno (completo, en curso o bloqueado) y botones «Anterior» y
  «Siguiente». El usuario MUST poder volver a cualquier paso completo y ver un paso futuro, cuyas
  acciones MUST quedar bloqueadas con el motivo («Se habilita cuando se apruebe la oferta»). Al
  abrir un proceso MUST mostrarse el paso en curso. El historial y la auditoría quedan fuera de los
  pasos, como enlaces del encabezado. Los pasos no cambian las reglas ni los permisos de 001.
  (RI-015)
- **FR-024**: Los mensajes al usuario MUST tratarlo de «usted», usar frases cortas sin términos
  técnicos y, en los errores, decir qué pasó y cómo resolverlo. (RI-006)
- **FR-025**: La pantalla de inicio de sesión MUST mostrar la identidad, los temas, el aviso de
  prototipo académico y mensajes en español, y MUST cumplir WCAG 2.2 nivel AA. MUST permitir pegar
  en los campos y usar gestores de contraseñas, sin pruebas cognitivas (WCAG 3.3.8). (RI-002,
  RI-004)

**Recursos gráficos y movimiento**

- **FR-026**: El sistema MUST usar ilustraciones SVG propias, de línea y con los colores del tema,
  sobre salud, en los estados vacíos, en los tableros y en el error de acceso, y fotos de personal de salud en la pantalla de acceso y en las pantallas del postulante, todas
  de uso libre o propias y sin datos personales reales. (RI-011)
- **FR-027**: Cada imagen MUST tener texto alternativo si aporta información o marcarse como
  decorativa si no.
- **FR-028**: Las transiciones y animaciones MUST durar 300 ms o menos, MUST NOT bloquear la
  siguiente acción y MUST NOT usarse como decoración dentro de la sala mientras corre el turno.
  (RI-008) Excepciones aprobadas el 2026-12-15: el revelado circular al cambiar de tema (1,1 s),
  el deslizamiento entre pasos del proceso (0,45 s) y los movimientos del prototipo v9 que la web
  ya tiene: la entrada escalonada de la página (0,75 s), de las filas (0,55 s), de las pestañas y
  las insignias (0,45–0,5 s), la píldora y las transiciones del menú (0,35–0,55 s) y el giro del
  sol/luna (0,4 s); ninguna bloquea clics y ninguna ocurre con
  reducir el movimiento.

**Prototipo**

- **FR-029**: El proyecto MUST contar con un prototipo navegable que muestre el sistema de diseño
  (paleta, tipografía, componentes, íconos, temas) y las pantallas de cada rol: las de 001
  rediseñadas, el tablero de cada rol, el inicio de sesión, la inscripción y la subsanación del
  postulante, la revisión documental, el orden de mérito y la sala de adjudicación en vivo.
  (RI-010)
- **FR-030**: El prototipo MUST mostrar cada pantalla clave en escritorio y en celular, y en los
  tres temas. (RI-004, RI-005)
- **FR-031**: Cada pantalla del prototipo MUST quedar aprobada por el responsable del proyecto
  antes de construirse. La etapa 1 (sistema de diseño, armazón, tableros, inicio de sesión y
  pantallas de 001) MUST estar aprobada antes de construir la 002; la etapa 2 (flujos de 003 a 005)
  MUST estar aprobada antes de especificar la funcionalidad que la usa, y no bloquea el cierre de la
  002. (RI-010)

### Key Entities

- **Preferencia de visualización**: lo que el usuario eligió en un dispositivo: tema, densidad de
  las tablas, estado de la barra lateral y pausa del fondo. No contiene datos personales.
- **Tablero por rol**: las tarjetas que ve cada rol al entrar, con su contenido y a qué sección
  llevan.
- **Pantalla de referencia**: cada pantalla aprobada del prototipo, con su versión para celular y
  escritorio y sus tres temas; las especificaciones futuras la citan.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: El 100 % de las pantallas del sistema pasa la verificación automática de
  accesibilidad sin fallas de nivel A ni AA, en los tres temas.
- **SC-002**: El texto normal tiene un contraste de al menos 4,5:1 y el texto grande y los
  componentes, de al menos 3:1, en los temas claro y oscuro; en alto contraste, el texto alcanza al
  menos 7:1 y los bordes, íconos y foco, al menos 4,5:1. Sobre vidrio, el contraste se mide con el
  vidrio sobre el color de respaldo y sobre el fotograma más claro y el más oscuro del fondo.
- **SC-003**: El 100 % de las pruebas automáticas de 001 y los 40 escenarios de su recorrido manual
  pasan con las pantallas rediseñadas.
- **SC-004**: La verificación automática encuentra 0 colores, tamaños o componentes ajenos al
  sistema de diseño y 0 tonos amarillos o ámbar en el código de la interfaz, en los tres temas.
- **SC-005**: Un cambio visual no aprobado en cualquiera de las pantallas de referencia se detecta
  antes de integrarse en el 100 % de los casos de prueba; una diferencia de más del 0,1 % de los
  píxeles cuenta como cambio.
- **SC-006**: Al menos el 90 % del personal de prueba encuentra lo que tiene pendiente desde su
  tablero en menos de 30 segundos, sin ayuda.
- **SC-007**: Al menos 5 personas sin formación técnica califican la facilidad de uso del
  prototipo con un promedio de 75 o más en la escala SUS. SC-006 y SC-007 se miden con 3 tareas
  guiadas por rol (encontrar lo pendiente, revisar una carga con errores, aprobar una oferta), con
  el prototipo antes de construir y con la web al cerrar la 002.
- **SC-008**: Toda sección del personal se alcanza con 2 clics o menos desde cualquier otra en
  escritorio; en celular, con 2 toques contando el que abre el menú.
- **SC-009**: Las pantallas del postulante en un celular de 360 píxeles no tienen desplazamiento
  horizontal y todos sus elementos táctiles miden al menos 44 × 44 píxeles.
- **SC-010**: Una pantalla del personal muestra su contenido principal en menos de 2 segundos con
  una conexión de escritorio típica (10 Mbps y 40 ms de latencia), y una del postulante, en menos
  de 3 segundos con una conexión móvil 4G típica (perfil «Slow 4G» de Lighthouse), incluidas sus
  imágenes; medido con Lighthouse. En la 002, la pantalla del postulante que se mide es la de
  acceso; las demás se miden en la funcionalidad que las construye.
- **SC-011**: Con la preferencia de reducir el movimiento activa, se observan 0 animaciones; sin
  ella, ninguna dura más de 300 ms, salvo las dos excepciones de FR-028.
- **SC-012**: El prototipo cubre el 100 % de las pantallas de 001 y los flujos de FR-029, cada uno
  en celular y escritorio y en los tres temas, y el responsable del proyecto aprueba cada pantalla:
  las de la etapa 1 antes de construir la 002 y las de la etapa 2 antes de especificar 003 a 005.

## Assumptions

- **Herramienta del prototipo**: por decisión del responsable del proyecto (2026-12-12), el
  prototipo es HTML navegable dentro del repositorio, con los mismos tokens y los tres temas, y se
  publica como página privada para revisarlo en celular y escritorio. El archivo de Figma, iniciado
  con una cuenta gratuita, queda como referencia de lo ya diseñado, porque el plan gratuito limita
  su uso. Las fotos se generan con Gemini (plan del responsable, sin costo nuevo) y las
  ilustraciones son SVG propios que toman los colores de cada tema. Todo cumple el costo USD 0
  (RNF-16).
- **Paleta**: la base es la del estilo «Módulo Boreal» aprobado en el prototipo (azul marino y
  azul); el rojo institucional del MINSA no es color de marca y solo se usa para errores y peligro.
  Los valores de los temas oscuro y alto contraste se fijan y aprueban en el prototipo.
- **Alcance**: esta funcionalidad construye el sistema de diseño, el armazón de navegación, los
  tableros de los roles de 001, el rediseño de las pantallas de 001 y la pantalla de inicio de
  sesión. Las pantallas de 003 a 005 solo se prototipan; se construyen en sus funcionalidades.
- **Fuera de alcance**: la página pública de huellas y las plantillas de correos o notificaciones
  mantienen su apariencia actual.
- **Tableros de roles futuros**: los tableros del postulante, el Revisor, el Comité Central, el
  Conductor de sala y demás roles de 003 a 005 se prototipan aquí, pero su contenido definitivo lo
  fija cada funcionalidad.
- **Preferencias**: se guardan por dispositivo y no viajan con la cuenta; así no hace falta guardar
  nada nuevo en el servidor.
- **Fotos e ilustraciones**: las fotos y los videos de fondo se generan con Gemini y las
  ilustraciones son propias; ninguna muestra a personas reales identificadas como postulantes o
  personal del sistema. Los créditos y prompts están en `prototipo/imagenes/CREDITOS.md` y
  `prototipo/imagenes/prompts.md`.
- **Tema de inicio de sesión**: el tema propio de Keycloak solo cambia la apariencia; el bloqueo
  por intentos fallidos (RNF-19) y las demás protecciones de Keycloak se mantienen.
- **Usabilidad**: las mediciones con personas (SC-006 y SC-007) se hacen con el prototipo y con las
  pantallas construidas, con participantes voluntarios y datos sintéticos.
- **Constitución**: FR-009 es una enmienda MINOR (se añade una regla) que el responsable aprueba al
  aprobar esta especificación.
- **Dependencia**: parte del código de 001 tal como quedó en la rama `001-proceso-oferta-padron`,
  antes de su integración a la rama principal.
