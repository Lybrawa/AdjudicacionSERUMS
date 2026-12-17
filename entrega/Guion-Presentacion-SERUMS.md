# Guion de exposición · Sistema de adjudicación de plazas SERUMS

Duración estimada: 18 a 20 minutos de diapositivas (16, ~1 min 15 s cada una), 10 minutos de demostración en vivo y luego preguntas.
Las frases entre corchetes son acciones, no se dicen.

---

## 1. Portada (30 s)

Buenos días. Mi nombre es Rogger Arce y presento el trabajo final de Arquitectura de Software: un sistema de adjudicación de plazas SERUMS. Tiene tres metas difíciles al mismo tiempo: alta disponibilidad, 4 000 usuarios conectados a la vez y un costo de infraestructura de cero dólares. El sistema ya está desplegado en adjudicacionserums.site.

## 2. Hoy se adjudica por Zoom, con cámara y DNI en pantalla (1 min 30 s)

El SERUMS es requisito para que un profesional de la salud trabaje en el sector público. Cada proceso oferta miles de plazas de MINSA, gobiernos regionales, EsSalud y Sanidades, y los postulantes las eligen en estricto orden de mérito, con turnos de pocos minutos.

¿Cómo se hace hoy? [Señalar la columna izquierda.] Desde 2020, por Zoom. Al postulante le llega el enlace por correo, entra desde una computadora con cámara y, cuando lo llaman, muestra su DNI a la cámara y dice qué plaza elige. Así se sigue haciendo en el proceso 2026-II. Si buscan en YouTube, hay grabaciones de estas salas.

Fue una buena solución de emergencia en la pandemia, pero tiene problemas. Si al postulante se le cae el internet justo cuando lo llaman, puede perder su turno, y muchos están en zonas con mala conexión. Su DNI y su rostro quedan expuestos ante toda la sala y en una grabación. Y la elección se dice de viva voz y se anota a mano, sin nada que impida, de forma automática, adjudicar dos veces la misma plaza.

[Señalar la columna derecha.] Lo actual son sistemas integrados: el postulante inicia sesión con su cuenta, ve la sala en vivo y adjudica con un clic, sin cámara ni DNI en pantalla. El sistema valida el turno y la plaza en una sola transacción y deja una bitácora verificable. Eso es lo que construí, con tres metas: 4 000 usuarios viendo la sala en vivo, cero plazas duplicadas o fuera de turno, y cero dólares de infraestructura.

## 3. Cinco funcionalidades y 22 requisitos medibles (1 min 15 s)

A partir de la normativa, el Decreto Supremo 005-97-SA y el instructivo del proceso, dividí el sistema en cinco funcionalidades. La 001 prepara el proceso, la oferta y el padrón. La 002 es la interfaz y el sistema de diseño. La 003 es la inscripción con revisión documental. La 004 calcula el orden de mérito, hace el sorteo y programa las salas. Y la 005 es la sala de adjudicación en tiempo real.

A la derecha están los atributos de calidad que más pesaron en la arquitectura. Lo importante es que cada uno tiene un número: confirmación en menos de 200 milisegundos, difusión en vivo en un segundo, recuperación en 30 segundos o menos y menos de 0,1 % de errores. Sin número no se puede probar.

## 4. Desarrollo dirigido por especificaciones (1 min 15 s)

Trabajé con desarrollo dirigido por especificaciones usando Spec Kit. El flujo tiene cinco pasos [recorrer los círculos]: primero una constitución del proyecto, que se escribe una sola vez; luego, por cada funcionalidad, la especificación, el plan técnico, las tareas y la implementación. Ningún artefacto avanza sin aprobar el anterior, y cada plan se revisa contra la constitución.

Resultado: 398 de 401 tareas completadas en las cinco especificaciones. La constitución tiene 7 principios no negociables, como la integridad de la adjudicación y el costo cero, y el modelo de datos creció con 24 migraciones versionadas.

## 5. Arquitectura de alto nivel (1 min 30 s)

Esta es la arquitectura de despliegue. El usuario entra por HTTPS al dominio, que compré en Namecheap y delegué a Cloudflare.

En el borde [señalar la columna naranja], Cloudflare aplica el WAF: bloquea el tráfico fuera del Perú y frena a los bots. Luego un Worker decide la ruta: la aplicación web y sus archivos se sirven desde la CDN global, y solo las rutas de la API y de Keycloak viajan por un VPC Service a la red privada de Oracle Cloud. Las máquinas virtuales no exponen ningún puerto público.

En Oracle [señalar la columna verde] uso tres máquinas virtuales ARM gratuitas en Bogotá. Cada una ejecuta la API en Go sin estado, un HAProxy y un nodo de PostgreSQL 17 administrado por Patroni con etcd. Los documentos van cifrados a Cloudflare R2, con una segunda copia en Backblaze B2. Y GitHub Actions despliega todo automáticamente.

## 6. Una adjudicación: atómica, idempotente y en vivo (1 min 30 s)

Esta secuencia es el corazón del sistema. El postulante envía la adjudicación con una clave de idempotencia. La API valida su sesión, su rol y el límite de peticiones. Luego abre una transacción y bloquea el turno y la plaza con SELECT FOR UPDATE: si dos personas confirman a la vez, la segunda espera, y cuando le toca la plaza ya no está disponible.

La base registra la adjudicación con un evento encadenado por hash y emite un NOTIFY. Las otras instancias de la API escuchan ese canal con LISTEN y reenvían el evento por Server-Sent Events a todos los conectados. Así logré tiempo real entre tres servidores sin Redis ni un bus de mensajes, es decir, sin un componente más ni un costo más.

Si el postulante reintenta con la misma clave, recibe el mismo resultado sin duplicar la plaza. Si el turno venció o la plaza se agotó, recibe un 409 con un error estandarizado.

## 7. Arquitectura de bajo nivel (1 min 15 s)

Dentro del servidor apliqué Clean Architecture, módulo por módulo. Las entidades están en el centro; alrededor, los casos de uso; luego los adaptadores, como el acceso a PostgreSQL y el HTTP; y afuera, los marcos.

La regla clave es que las dependencias apuntan hacia adentro: un caso de uso nunca importa la base de datos ni HTTP. Esto no depende de la disciplina: hay una prueba automática, arquitectura_test.go, que falla en la integración continua si alguien rompe la regla. Esta decisión quedó registrada en el ADR 0001.

## 8. Pruebas automáticas en cada cambio (1 min)

Las pruebas corren en cada cambio. El backend tiene 94,4 % de cobertura y sus 42 paquetes superan el 90 % exigido; además, las pruebas que tocan la base usan PostgreSQL real con testcontainers, no simulaciones. El frontend tiene 337 pruebas unitarias. Hay 320 pruebas de extremo a extremo con Playwright y axe, en tres temas y dos anchos de pantalla, y 72 de 72 pantallas pasan la regresión visual.

Dos pruebas que destaco: diez procesos compitiendo por una sola vacante producen exactamente una adjudicación, y otra prueba conecta 4 000 suscriptores en vivo al mismo tiempo.

## 9. Prototipado: de Figma a React (1 min 15 s)

Antes de escribir una línea de React, validé la interfaz en tres pasos [recorrer las tres capturas de izquierda a derecha]. Primero diseñé las pantallas en Figma. Luego construí un prototipo navegable en HTML, CSS y JavaScript, con datos sintéticos y un panel para cambiar de rol; está en la carpeta prototipo del repositorio. Y recién con el prototipo aprobado implementé la versión final en React.

El prototipo se aprobó en dos etapas: primero el sistema de diseño y los tableros, luego los flujos de inscripción, mérito y sala. Antes de aprobar cada una lo pasé por axe: 318 vistas, en tres temas, dos anchos y cinco roles, con cero fallas de accesibilidad. Así los problemas de diseño se corrigieron cuando cambiar algo costaba minutos, no días. Y el prototipo se apartó de Figma en tres decisiones que quedaron escritas en la especificación: nada de amarillo, logotipo propio y tablas sólidas en lugar de vidrio.

## 10. Interfaz: sistema de diseño en tres temas (1 min)

Así quedó la interfaz final: usa un sistema de diseño propio con tres temas: claro, oscuro y alto contraste. Aquí se ven el tablero del administrador, la oferta de plazas en tema oscuro con búsqueda, filtros y paginación, y la versión para celular en 360 píxeles. Se verificó contra WCAG 2.2 nivel AA, y todas las pantallas aclaran que es un prototipo académico y no un servicio oficial del Estado.

## 11. Escalabilidad y alta disponibilidad demostradas (1 min 30 s)

La escalabilidad se resolvió por capas. El frontend vive en la CDN global, así que la portada ni siquiera llega a mis servidores. El backend es sin estado: cualquiera de las tres instancias atiende cualquier petición, y se pueden agregar más sin tocar el código.

Para la base de datos hice un ensayo real en Oracle. Detuve el nodo líder y Patroni promovió otro: la escritura volvió en 24,35 segundos, por debajo de los 30 exigidos, sin perder ningún dato. También restauré un respaldo cifrado desde R2 en otra máquina en 5,74 segundos, con todas las filas intactas.

## 12. Dominio, CDN y caché en tres niveles (1 min)

La caché trabaja en tres niveles. En el borde, la CDN sirve los archivos con hash como inmutables. En la API, una caché en memoria guarda las lecturas públicas: 2 segundos para el estado de la sala y 15 para el mérito. Y con el cliente, cada respuesta lleva un ETag, así que si nada cambió el servidor responde 304 sin reenviar el contenido.

[Señalar la tarjeta oscura] Durante las pruebas de carga, más de 15 000 respuestas salieron de la caché de la API, es decir, más de 15 000 consultas que PostgreSQL no tuvo que atender.

## 13. CI/CD con GitHub Actions (1 min)

La integración continua corre en cada push: pruebas del backend con la puerta de cobertura, análisis de seguridad con gosec y govulncheck, gitleaks para detectar secretos, pruebas del frontend con Playwright y axe, regresión visual y OWASP ZAP. Si algo falla, el cambio no entra.

El despliegue continuo corre en cada push a main: compila la aplicación web y la publica en Cloudflare con wrangler, y compila el binario de la API y lo copia por SSH a las tres máquinas de Oracle.

## 14. k6 contra adjudicacionserums.site (1 min 30 s)

Para las pruebas de carga usé k6 contra el dominio real, no contra un entorno local. Cada usuario virtual pide la portada, el archivo JavaScript, la API, el mérito publicado y el estado de una sala, con pausas como un usuario real. Corrí cuatro escenarios: humo, carga normal con 50 usuarios, pico con 200 y estrés con 250. En total fueron 41 976 peticiones.

[Señalar las barras verdes] En carga normal el p95 fue de 457 milisegundos con 0 % de errores: cumplió todos los umbrales. Fíjense en las barras verdes: la API se mantuvo por debajo de un segundo incluso con 250 usuarios. Las barras grises, el tiempo global, se disparan en el pico y en el estrés, y eso se explica en la siguiente diapositiva.

## 15. Lo que revelaron el pico y el estrés (1 min 30 s)

El pico y el estrés no cumplieron los umbrales, y analizarlo fue lo más interesante. Encontré tres hallazgos.

Primero: sin una excepción temporal, el 100 % del tráfico de k6 recibió el reto anti-bot de Cloudflare. El WAF frena a los bots antes de que lleguen a Oracle. Para medir la aplicación creé una regla temporal ligada a una cabecera secreta y la borré al terminar.

Segundo: el archivo JavaScript pesa 500 KB, y con 200 usuarios se saturó mi conexión de casa, que recibía entre 6 y 8 megabytes por segundo. Por eso subió el tiempo de ese archivo, pero la API siguió por debajo de un segundo y medio.

Tercero: todo k6 sale de una sola IP, y la API permite 30 peticiones por segundo por IP. Repetí el pico contando los códigos de respuesta: los 44 errores fueron 429 del limitador, ningún error del servidor. El sistema rechazó el exceso de forma controlada en lugar de caerse, que es justo lo que pide el requisito.

## 16. Conclusiones (1 min)

Para cerrar: la arquitectura de alto y bajo nivel está documentada y, sobre todo, verificada automáticamente. Apliqué SDD de punta a punta, con 398 de 401 tareas con evidencia. La alta disponibilidad es real: failover en 24,35 segundos sin perder datos y con cero dólares de infraestructura. Y las pruebas de carga contra el dominio público dieron un p95 de 457 milisegundos en carga normal.

Como siguiente paso, recomiendo repetir el pico y el estrés desde varias máquinas para repartir el ancho de banda y las IP, y hacer una prueba con sesiones autenticadas y conexiones en vivo desde varias regiones. Ahora les muestro el sistema funcionando.

## 17. Demostración en vivo (10 min)

Antes de exponer: deja abiertas y con sesión iniciada las ventanas de cada rol (una ventana privada o un perfil de navegador por usuario), la sala b26c215e… con turnos pendientes y GitHub en la pestaña de Actions. Comprueba que las rutas /publico/… abran sin iniciar sesión; en una revisión anterior redirigían al inicio de sesión en producción.

### Bloque 1 · Acceso, interfaz y CDN (1 min)

[Abrir https://adjudicacionserums.site/]

Este es el sistema en producción. El diseño sigue WCAG 2.2 nivel AA y tiene tres temas. [Cambiar a oscuro y a alto contraste.] También se adapta al celular. [Reducir el ancho de la ventana.]

[Opcional: DevTools → Network.] Los archivos de /assets llegan directo de la CDN de Cloudflare, marcados como inmutables, así que Oracle no recibe nada de esa carga. Solo /api y /realms viajan por el VPC Service hasta las máquinas virtuales.

[Iniciar sesión.] El inicio de sesión lo hace Keycloak con OIDC, y la API funciona como BFF: el token nunca llega al navegador, solo una cookie de sesión.

### Bloque 2 · Preparación del proceso, oferta y padrón (2 min)

[Como admin1, abrir /procesos.]

Como administrador funcional veo los procesos con su estado: uno en preparación y el 2026-II ya convocado. [Abrir el proceso.] Aquí están las reglas del Decreto Supremo 005-97-SA, como los pesos de 70 y 30 y los llamados e intentos permitidos, y el cronograma.

[Mostrar la carga de oferta y padrón.] Cada archivo pasa por el antivirus ClamAV, se carga dos veces para comparar la versión A con la B, y queda registrado con su huella SHA-256.

[Cambiar a aprobador1.] Aquí se ve la separación de funciones: quien carga no puede aprobar. El aprobador aprueba con un número de resolución.

[Cambiar a auditor1 y abrir Auditoría.] Cada acción queda en un registro encadenado con SHA-256: cada evento incluye la huella del anterior. Si alguien modificara una fila, la verificación de la cadena lo detectaría. [Ejecutar la verificación.]

### Bloque 3 · Inscripción y revisión documental (1 min 30 s)

[Como postulante1.] El postulante arma su inscripción en borrador y sube sus documentos. Cada archivo se escanea con ClamAV y se guarda cifrado en Cloudflare R2, con una segunda copia en Backblaze B2.

[Cambiar al revisor.] El revisor recibe la bandeja, revisa los documentos y emite el dictamen apto o no apto. Al cerrar la entrega, los aptos pasan al cálculo del mérito.

### Bloque 4 · Orden de mérito, sorteo y salas (1 min 30 s)

[Abrir sin sesión https://adjudicacionserums.site/publico/procesos/8610ad62-a9b9-4348-9cd8-0fda4885064e/merito]

Este es el portal público de mérito, sin inicio de sesión. Los DNI están enmascarados y la página pide no ser indexada por buscadores. [Opcional: mostrar en Network las cabeceras X-Cache: HIT y ETag.] La respuesta sale de la caché de 15 segundos. Los empates se resuelven con un sorteo determinista basado en SHA-256: cualquiera puede repetirlo y obtener el mismo orden.

[Como admin1, abrir /procesos/8610ad62-a9b9-4348-9cd8-0fda4885064e/salas] Con el mérito publicado se programan las salas: cada postulante recibe su turno y cada sala, su conductor.

### Bloque 5 · Sala de adjudicación en tiempo real y acta (3 min)

[Tener las ventanas lado a lado.]

Ventana A, la vista pública para veedores: /publico/salas/b26c215e-891e-4a30-86f4-c9f4729cb00b. Muestra el turno en curso, un reloj sincronizado con el servidor y las plazas en vivo. Se actualiza por Server-Sent Events, y el evento llega aunque la acción ocurra en otra de las tres máquinas, gracias a LISTEN/NOTIFY de PostgreSQL, sin Redis.

Ventana B, el conductor1 en /salas/b26c215e…: [Pulsar Ampliar +30 s, o Pausar y Reanudar.] Fíjense en la ventana A: el cambio aparece al instante. Ampliar el tiempo es un ajuste de accesibilidad para quien lo necesite.

Ventana C, el postulante1 en su turno: filtra las plazas por institución [filtrar] y pulsa Adjudicar. La petición lleva una clave de idempotencia y la base bloquea el turno y la plaza con SELECT FOR UPDATE, así que no hay duplicados. Recibe su constancia con huella SHA-256 y el rótulo de firma no cualificada. [Señalar la ventana A.] La vacante ya bajó.

[Cuando no queden turnos, como conductor1, cerrar la sala y abrir /salas/b26c215e…/acta.] Al cerrar la sala se genera el acta con la bitácora completa y la insignia de cadena SHA-256 íntegra.

[Abrir /control-posterior.] Después de la sala, el Comité Central puede anular una adjudicación, y el coordinador regional registra un abandono, que inhabilita por 3 procesos, o una renuncia injustificada, que inhabilita por 2. Nada de esto borra la bitácora: se agrega como un evento nuevo.

### Bloque 6 · Cierre técnico (1 min)

[Abrir GitHub → Actions.] Los cinco trabajos de integración continua en verde: backend, frontend, visual, zap y secretos, más el workflow de despliegue continuo.

[Abrir backend/db/migrations.] Las 24 migraciones versionadas del modelo de datos. [Abrir deploy/k6/resultados.] Y los resultados de las pruebas de carga que acabo de presentar.

[Abrir Arquitectura-SERUMS-HA-4k.drawio.] Y para terminar, el diagrama completo: CDN de Cloudflare, tres máquinas en Oracle con la API en Go, PostgreSQL con Patroni, etcd y HAProxy, y documentos en R2 y B2, todo a costo cero. Muchas gracias; quedo atento a sus preguntas.

---

## Preguntas probables y respuestas cortas

¿Por qué no Redis para el tiempo real?
Porque PostgreSQL ya tiene LISTEN/NOTIFY. Un componente más significaba otro punto de falla y otro costo, y la constitución exige justificar cada componente nuevo.

¿Qué pasa si se cae una VM durante la sala?
Patroni promueve otra réplica en menos de 30 segundos y la réplica síncrona garantiza que no se pierda ninguna adjudicación confirmada. Las otras dos API siguen atendiendo.

¿Cómo evitan la doble adjudicación?
Con SELECT FOR UPDATE sobre el turno y la plaza en la misma transacción, una restricción que impide vacantes negativas y una clave de idempotencia para los reintentos. Hay una prueba con 10 procesos compitiendo por una vacante.

¿Por qué fallaron los umbrales en el pico?
Por el ancho de banda de la máquina de prueba y porque todo salió de una sola IP: los errores fueron 429 del limitador. La API mantuvo su p95 cerca de un segundo.

¿Es realmente gratis?
Sí: Oracle Always Free, el plan gratuito de Cloudflare (Workers, R2, Pages), Backblaze B2 dentro de su capa gratuita y GitHub Actions. El único gasto es el dominio, que ya estaba comprado.

¿Las tres VM no son un punto único de falla?
Comparten cuenta y región, que es una limitación del prototipo académico. Antes de un uso real recomiendo repartirlas en cuentas o regiones distintas.
