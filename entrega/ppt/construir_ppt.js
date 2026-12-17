// Presentación del trabajo final SERUMS (pptxgenjs, deck estructurado).
const fs = require('fs');
const path = require('path');
const pptxgen = require('pptxgenjs');

const RAIZ = path.resolve(__dirname, '..', '..');
const FIG = path.resolve(__dirname, '..', 'figuras');
const RES = path.join(RAIZ, 'deploy', 'k6', 'resultados');
const SALIDA = path.resolve(__dirname, '..', 'Presentacion-SERUMS-Arquitectura.pptx');

// ---------- datos k6 ----------
function ultimo(esc) {
  const arch = fs.readdirSync(RES).filter((f) => f.startsWith(esc + '-') && f.endsWith('.json')).sort();
  const validos = arch
    .map((f) => JSON.parse(fs.readFileSync(path.join(RES, f), 'utf8')))
    .filter((d) => (d.metrics.reto_cloudflare?.values.rate ?? 1) === 0);
  return validos.at(-1);
}
const ESC = ['humo', 'carga', 'pico', 'estres'];
const NOM = { humo: 'Humo', carga: 'Carga', pico: 'Pico', estres: 'Estrés' };
const K = Object.fromEntries(ESC.map((e) => [e, ultimo(e)]).filter(([, d]) => d));
const v = (d, m, s) => d.metrics[m]?.values[s];
const r = (d, rec, s) => v(d, `http_req_duration{recurso:${rec}}`, s);
const fmt = (n, dec = 0) => {
  const [ent, frac] = Math.abs(n).toFixed(dec).split('.');
  const conMiles = ent.replace(/\B(?=(\d{3})+(?!\d))/g, '\u00a0');
  return (n < 0 ? '-' : '') + conMiles + (frac ? ',' + frac : '');
};
const totalPet = Object.values(K).reduce((a, d) => a + v(d, 'http_reqs', 'count'), 0);
const estados = (d) =>
  Object.keys(d.metrics)
    .filter((k) => k.startsWith('estado_inesperado{') && d.metrics[k].values.count > 0)
    .map((k) => `${k.match(/estado:(\d+)/)[1]}: ${d.metrics[k].values.count}`);

// ---------- tema ----------
const THEME = {
  name: 'SERUMS Boreal',
  headFontFace: 'Calibri',
  bodyFontFace: 'Calibri',
  colors: {
    dk1: '0F1E36', lt1: 'FFFFFF', dk2: '1E3A5F', lt2: 'EEF3FA',
    accent1: '1D4ED8', accent2: '15803D', accent3: 'EA580C', accent4: 'B91C1C', accent5: '64748B', accent6: '0E7490',
    hlink: '1D4ED8', folHlink: '6D28D9',
  },
};
const pres = new pptxgen();
pres.layout = 'LAYOUT_WIDE'; // 13.33 x 7.5
pres.theme = { headFontFace: THEME.headFontFace, bodyFontFace: THEME.bodyFontFace };
pres.title = 'Sistema de adjudicación de plazas SERUMS';
pres.author = 'Arce Gutiérrez, Rogger Jhoseft';
const C = pres.SchemeColor;
const W = 13.333;

// ---------- notas del orador: salen del guion (## N. Título) ----------
const GUION = fs
  .readFileSync(path.resolve(__dirname, '..', 'Guion-Presentacion-SERUMS.md'), 'utf8')
  .split(/^## /m)
  .filter((b) => /^\d+\./.test(b))
  .map((b) => b.split('\n').slice(1).join('\n').replace(/\n---\s*$/, '').replace(/^### /gm, '').trim());
const addSlideOriginal = pres.addSlide.bind(pres);
let nDiapo = 0;
pres.addSlide = (opciones) => {
  const s = addSlideOriginal(opciones);
  const nota = GUION[nDiapo++];
  if (nota) {
    s.addNotes(nota);
    s.addNotes = () => s; // el guion manda sobre las notas cortas de cada diapositiva
  }
  return s;
};

pres.defineSlideMaster({
  title: 'PORTADA',
  background: { color: THEME.colors.dk1 },
  objects: [
    { placeholder: { options: { name: 'title', type: 'title', x: 0.8, y: 2.2, w: 11.7, h: 1.6, fontSize: 44, bold: true, color: C.background1, valign: 'top' }, text: '' } },
    { placeholder: { options: { name: 'body', type: 'body', x: 0.8, y: 3.9, w: 11.7, h: 1.2, fontSize: 20, color: 'CADCFC', valign: 'top' }, text: '' } },
  ],
});
pres.defineSlideMaster({
  title: 'CONTENIDO',
  background: { color: 'FFFFFF' },
  margin: [0.5, 0.6, 0.6, 0.6],
  objects: [
    { placeholder: { options: { name: 'title', type: 'title', x: 0.6, y: 0.35, w: 12.1, h: 0.9, fontSize: 34, bold: true, color: C.text1, valign: 'middle' }, text: '' } },
    { text: { text: 'Arquitectura de Software · SERUMS', options: { x: 0.6, y: 7.0, w: 6, h: 0.3, fontSize: 10, color: C.accent5 } } },
  ],
  slideNumber: { x: 12.2, y: 7.0, w: 0.6, h: 0.3, fontSize: 10, color: THEME.colors.accent5, align: 'right' },
});

const TOTAL_SECCIONES = [];
function seccion(t) {
  pres.addSection({ title: t });
  TOTAL_SECCIONES.push(t);
}
function diapo(titulo, sec, notas) {
  const s = pres.addSlide({ masterName: 'CONTENIDO', sectionTitle: sec });
  s.addText(titulo, { placeholder: 'title' });
  if (notas) s.addNotes(notas);
  return s;
}
function tarjeta(s, x, y, w, h, fondo = C.background2) {
  s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x, y, w, h, rectRadius: 0.12, fill: { color: fondo }, line: { type: 'none' } });
}
function cifra(s, x, y, w, numero, etiqueta, color = C.accent1) {
  s.addText(numero, { x, y, w, h: 0.9, fontSize: 44, bold: true, color, margin: 0, isTextBox: true });
  s.addText(etiqueta, { x, y: y + 0.9, w, h: 0.7, fontSize: 14, color: C.text2, margin: 0, valign: 'top', isTextBox: true });
}
function vinetas(s, items, x, y, w, h, size = 16) {
  s.addText(
    items.map((t, i) => ({ text: t, options: { bullet: true, breakLine: i < items.length - 1, paraSpaceAfter: 8 } })),
    { x, y, w, h, fontSize: size, color: C.text1, valign: 'top', isTextBox: true },
  );
}
function imagen(s, archivo, x, y, w, h) {
  s.addImage({ path: path.join(FIG, archivo), x, y, w, h, sizing: { type: 'contain', w, h } });
}

// 1. Portada
seccion('Introducción');
{
  const s = pres.addSlide({ masterName: 'PORTADA', sectionTitle: 'Introducción' });
  s.addText('Sistema de adjudicación de plazas SERUMS', { placeholder: 'title' });
  s.addText('Alta disponibilidad, 4 000 usuarios concurrentes y costo USD 0 · adjudicacionserums.site', { placeholder: 'body' });
  // Cabecera institucional: escudo UNSCH, nombre de la universidad y logo del proyecto (SIGAP)
  s.addImage({ path: path.join(FIG, 'escudo-unsch.png'), x: 0.8, y: 0.4, w: 1.12, h: 1.5, altText: 'Escudo de la Universidad Nacional de San Cristóbal de Huamanga', objectName: 'Escudo UNSCH' });
  s.addText([
    { text: 'UNIVERSIDAD NACIONAL DE SAN CRISTÓBAL DE HUAMANGA', options: { bold: true, fontSize: 18, breakLine: true } },
    { text: 'Facultad de Ingeniería de Minas, Geología y Civil', options: { fontSize: 14, breakLine: true } },
    { text: 'Escuela Profesional de Ingeniería de Sistemas', options: { fontSize: 14 } },
  ], { x: 2.2, y: 0.5, w: 8.6, h: 1.3, color: 'FFFFFF', valign: 'middle', margin: 0, isTextBox: true, objectName: 'Universidad' });
  s.addImage({ path: path.join(FIG, 'logo-sigap-blanco.png'), x: 11.45, y: 0.4, w: 1.05, h: 1.05, altText: 'Logo del proyecto SIGAP: cordillera y punto', objectName: 'Logo SIGAP' });
  s.addText('SIGAP', { x: 11.05, y: 1.5, w: 1.85, h: 0.4, fontSize: 16, bold: true, color: 'FFFFFF', align: 'center', charSpacing: 2, margin: 0, isTextBox: true });
  // Datos de la carátula
  const datos = [['ASIGNATURA', 'IS-488 Arquitectura de Software'], ['DOCENTE', 'Richard Zapata Casaverde'], ['ESTUDIANTE', 'Arce Gutiérrez, Rogger Jhoseft']];
  const columnaDatos = (x, w, filas, color, bold) => s.addText(
    filas.map((t, i) => ({ text: t, options: { breakLine: i < filas.length - 1 } })),
    { x, y: 5.15, w, h: 1.5, fontSize: 16, bold, color, valign: 'top', paraSpaceAfter: 4, margin: 0, isTextBox: true });
  columnaDatos(0.9, 1.9, datos.map(([e]) => e), 'CADCFC', true);
  columnaDatos(2.8, 6.5, datos.map(([, v]) => ': ' + v), 'FFFFFF', false);
  s.addText('AYACUCHO - PERÚ\n2026', { x: 9.3, y: 5.75, w: 3.2, h: 0.9, fontSize: 16, bold: true, color: 'FFFFFF', align: 'right', valign: 'bottom', margin: 0, isTextBox: true });
  s.addNotes('Presentación del sistema de adjudicación SERUMS: qué problema resuelve, cómo está construido y cómo se demostró que funciona.');
}

// 2. Problema
{
  const s = diapo('Hoy se adjudica por Zoom, con cámara y DNI en pantalla', 'Introducción');
  const columna = (x, fondo, colorTexto, colorTitulo, titulo, items) => {
    tarjeta(s, x, 1.45, 5.9, 4.95, fondo);
    s.addText(titulo, { x: x + 0.35, y: 1.7, w: 5.2, h: 0.5, fontSize: 20, bold: true, color: colorTitulo, margin: 0, isTextBox: true });
    s.addText(
      items.map((t, i) => ({ text: t, options: { bullet: true, breakLine: i < items.length - 1, paraSpaceAfter: 10 } })),
      { x: x + 0.35, y: 2.4, w: 5.2, h: 3.8, fontSize: 16, color: colorTexto, valign: 'top', isTextBox: true },
    );
  };
  columna(0.6, C.background2, C.text1, C.accent4, 'Desde 2020: videoconferencia en Zoom', [
    'Computadora con cámara, micrófono e internet estable.',
    'El postulante muestra su DNI a la cámara; la sesión queda grabada.',
    'Un corte de conexión en el llamado puede costarle el turno.',
    'La elección se dice de viva voz y se registra a mano, sin control automático de duplicados.',
  ]);
  columna(6.8, C.accent1, C.background1, C.background1, 'Propuesta: sistema integrado', [
    'Inicia sesión con su cuenta: sin cámara ni DNI en pantalla.',
    'Ve la oferta y la sala en vivo y adjudica con un clic.',
    'Turno y plaza se validan en una transacción: 0 duplicados.',
    'Constancia y bitácora verificable, para 4 000 usuarios en vivo.',
  ]);
  s.addText('Fuentes: DIRIS Lima Centro (2020), cartilla de adjudicación virtual SERUMS 2020-2; El Peruano (2026), programa SERUMS 2026-II.',
    { x: 0.6, y: 6.5, w: 12.1, h: 0.35, fontSize: 10, color: C.accent5, margin: 0, isTextBox: true });
}

// 3. Requerimientos
{
  const s = diapo('Cinco funcionalidades y 22 requisitos medibles', 'Introducción',
    'Las especificaciones salen de la normativa: DS 005-97-SA y el instructivo del proceso.');
  const filas = [
    ['001', 'Proceso, oferta y padrón', 'carga validada, aprobación en dos pasos, huellas'],
    ['002', 'Interfaz y diseño', '3 temas, WCAG 2.2 AA, 360 px'],
    ['003', 'Inscripción y revisión', 'PDF con antivirus, doble copia cifrada'],
    ['004', 'Mérito, sorteo y turnos', 'sorteo verificable, salas sin solapes'],
    ['005', 'Sala de adjudicación', 'tiempo real, idempotencia, acta'],
  ];
  s.addTable(
    [[{ text: 'Spec', options: { bold: true, color: 'FFFFFF', fill: { color: THEME.colors.dk1 } } },
      { text: 'Funcionalidad', options: { bold: true, color: 'FFFFFF', fill: { color: THEME.colors.dk1 } } },
      { text: 'Lo esencial', options: { bold: true, color: 'FFFFFF', fill: { color: THEME.colors.dk1 } } }],
     ...filas.map((f, i) => f.map((t) => ({ text: t, options: { fill: { color: i % 2 ? 'FFFFFF' : THEME.colors.lt2 } } })))],
    { x: 0.6, y: 1.5, w: 7.6, colW: [0.8, 2.8, 4.0], fontSize: 14, color: THEME.colors.dk1, border: { type: 'none' }, rowH: 0.62, valign: 'middle' },
  );
  tarjeta(s, 8.6, 1.5, 4.1, 5.0);
  s.addText('Atributos de calidad que guían la arquitectura', { x: 8.9, y: 1.7, w: 3.6, h: 0.7, fontSize: 16, bold: true, color: C.text1, isTextBox: true });
  vinetas(s, ['Integridad: 0 duplicados', 'Rendimiento: p95 < 200 ms', 'Tiempo real: ≤ 1 s', 'Recuperación ≤ 30 s', 'Errores < 0,1 %', 'OWASP Top 10 sin altos'], 8.9, 2.5, 3.6, 3.8, 15);
}

// 4. SDD
seccion('Diseño');
{
  const s = diapo('Desarrollo dirigido por especificaciones con Spec Kit', 'Diseño',
    'Cada artefacto se aprobó antes de generar el siguiente; el plan se verifica contra la constitución.');
  const pasos = ['Constitución', 'Especificación', 'Plan', 'Tareas', 'Implementación'];
  pasos.forEach((p, i) => {
    const x = 0.6 + i * 2.5;
    s.addShape(pres.shapes.OVAL, { x: x + 0.65, y: 1.6, w: 0.8, h: 0.8, fill: { color: C.accent1 }, line: { type: 'none' } });
    s.addText(String(i + 1), { x: x + 0.65, y: 1.6, w: 0.8, h: 0.8, fontSize: 22, bold: true, color: C.background1, align: 'center', valign: 'middle', isTextBox: true });
    s.addText(p, { x, y: 2.5, w: 2.1, h: 0.5, fontSize: 16, bold: true, color: C.text1, align: 'center', isTextBox: true });
    if (i < pasos.length - 1) s.addShape(pres.shapes.RIGHT_ARROW, { x: x + 2.0, y: 1.85, w: 0.5, h: 0.3, fill: { color: C.accent5 }, line: { type: 'none' } });
  });
  tarjeta(s, 0.6, 3.5, 3.8, 3.0);
  cifra(s, 0.9, 3.8, 3.3, '398 / 401', 'tareas completadas en 5 specs');
  tarjeta(s, 4.75, 3.5, 3.8, 3.0);
  cifra(s, 5.05, 3.8, 3.3, '7', 'principios no negociables en la constitución', C.accent2);
  tarjeta(s, 8.9, 3.5, 3.8, 3.0);
  cifra(s, 9.2, 3.8, 3.3, '24', 'migraciones versionadas del modelo de datos', C.accent3);
}

// 5. Alto nivel
seccion('Arquitectura');
{
  const s = diapo('Alto nivel: borde en Cloudflare, núcleo en 3 VM de OCI', 'Arquitectura',
    'El Worker separa lo estático (CDN) de lo dinámico (VPC Service a OCI). Las VM no exponen puertos públicos.');
  imagen(s, 'diagrama-alto.png', 0.6, 1.35, 12.1, 5.55);
}
// 6. Secuencia
{
  const s = diapo('Una adjudicación: atómica, idempotente y en vivo', 'Arquitectura',
    'SELECT FOR UPDATE bloquea turno y plaza; NOTIFY reparte el evento a las 3 API por LISTEN y SSE, sin Redis.');
  imagen(s, 'diagrama-secuencia.png', 0.6, 1.35, 12.1, 5.55);
}
// 7. Bajo nivel
{
  const s = diapo('Bajo nivel: Clean Architecture por módulo', 'Arquitectura',
    'La regla de dependencias la verifica tests/arquitectura_test.go en cada CI; ADR 0001.');
  imagen(s, 'diagrama-bajo.png', 0.6, 1.35, 12.1, 5.55);
}

// 8. Pruebas
seccion('Calidad');
{
  const s = diapo('Pruebas automáticas en cada cambio', 'Calidad',
    'PostgreSQL real con testcontainers; cobertura mínima 90 % en total y por paquete.');
  const datos = [
    ['94,4 %', 'cobertura del backend; 42 paquetes ≥ 90 %', C.accent1],
    ['337', 'pruebas unitarias del frontend (94,48 %)', C.accent2],
    ['320', 'pruebas E2E Playwright + axe, 3 temas × 2 anchos', C.accent3],
    ['72 / 72', 'pantallas de regresión visual', C.accent6],
  ];
  datos.forEach(([n, t, col], i) => {
    const x = 0.6 + (i % 2) * 6.15;
    const y = 1.5 + Math.floor(i / 2) * 2.55;
    tarjeta(s, x, y, 5.95, 2.3);
    cifra(s, x + 0.35, y + 0.3, 5.3, n, t, col);
  });
}
// 9. Prototipado
{
  const s = diapo('Prototipado: de Figma a React, validado antes de programar', 'Calidad');
  imagen(s, 'prototipado-evolucion.png', 0.6, 1.35, 12.1, 2.7);
  [
    ['0 fallas', 'axe en 318 vistas del prototipo: 3 temas, 2 anchos, 5 roles', C.accent2],
    ['2 etapas', 'de prototipo aprobadas antes de escribir el frontend en React', C.accent1],
    ['3 cambios', 'sobre Figma fijados en la spec: sin amarillo, logo propio, tablas sólidas', C.accent1],
  ].forEach(([n, t, col], i) => {
    const x = 0.6 + i * 4.15;
    tarjeta(s, x, 4.35, 3.85, 2.35);
    cifra(s, x + 0.3, 4.55, 3.3, n, t, col);
  });
}
// 10. UI
{
  const s = diapo('Interfaz: sistema de diseño en tres temas', 'Calidad',
    'Claro, oscuro y alto contraste; avisos de color sólido; sin amarillo; adaptable a 360 px.');
  imagen(s, 'ui-tablero-administrador-claro-1280.png', 0.6, 1.4, 6.7, 4.55);
  imagen(s, 'ui-oferta-oscuro-1280.png', 7.55, 1.4, 3.0, 5.35);
  imagen(s, 'ui-tablero-institucion-claro-360.png', 10.8, 1.4, 1.9, 5.35);
  s.addText('Tablero del administrador · oferta en tema oscuro · celular 360 px', { x: 0.6, y: 6.1, w: 6.7, h: 0.4, fontSize: 12, color: C.accent5, isTextBox: true });
}

// 10. Escalabilidad
seccion('Infraestructura');
{
  const s = diapo('Escalabilidad y alta disponibilidad demostradas', 'Infraestructura',
    'Failover real en las 3 VM: se detuvo el líder n2 + e2 y Patroni promovió n3.');
  tarjeta(s, 0.6, 1.5, 3.85, 2.4);
  cifra(s, 0.9, 1.75, 3.3, '24,35 s', 'failover real en OCI, sin pérdida de datos', C.accent2);
  tarjeta(s, 4.75, 1.5, 3.85, 2.4);
  cifra(s, 5.05, 1.75, 3.3, '5,74 s', 'restauración del respaldo cifrado desde R2', C.accent1);
  tarjeta(s, 8.9, 1.5, 3.85, 2.4);
  cifra(s, 9.2, 1.75, 3.3, '4 000', 'suscriptores SSE simultáneos en prueba', C.accent3);
  vinetas(s, [
    'Frontend: SPA en la CDN global; los estáticos con hash nunca llegan al origen.',
    'Backend: API Go sin estado en 3 VM; cualquiera atiende cualquier petición.',
    'Base de datos: PostgreSQL 17 + Patroni + etcd (quórum 2 de 3) + HAProxy, réplica síncrona.',
  ], 0.6, 4.3, 12.1, 2.4, 16);
}
// 11. Dominio y caché
{
  const s = diapo('Dominio, CDN y caché en tres niveles', 'Infraestructura',
    'Namecheap → NS de Cloudflare; Worker en adjudicacionserums.site/*; VPC Service hacia OCI.');
  const niveles = [
    ['Borde', 'Workers Assets sirve la SPA y los archivos con hash como inmutables.'],
    ['API', 'CachePublico en memoria: 2 s para la sala, 15 s para el mérito.'],
    ['Cliente', 'ETag SHA-256 + If-None-Match → 304 Not Modified; cabecera X-Cache.'],
  ];
  niveles.forEach(([t, d], i) => {
    const y = 1.5 + i * 1.75;
    tarjeta(s, 0.6, y, 6.4, 1.5);
    s.addText(t, { x: 0.9, y: y + 0.15, w: 5.8, h: 0.5, fontSize: 18, bold: true, color: C.accent1, isTextBox: true });
    s.addText(d, { x: 0.9, y: y + 0.65, w: 5.8, h: 0.75, fontSize: 15, color: C.text1, valign: 'top', isTextBox: true });
  });
  const hits = Object.values(K).reduce((a, d) => a + (v(d, 'cache_hit', 'count') || 0), 0);
  tarjeta(s, 7.4, 1.5, 5.3, 5.0, C.text1);
  s.addText(fmt(hits), { x: 7.8, y: 2.3, w: 4.6, h: 1.2, fontSize: 60, bold: true, color: C.background1, isTextBox: true, margin: 0 });
  s.addText('respuestas servidas desde la caché de la API durante las pruebas k6, sin tocar PostgreSQL', {
    x: 7.8, y: 3.6, w: 4.6, h: 1.4, fontSize: 16, color: 'CADCFC', isTextBox: true, margin: 0, valign: 'top',
  });
}
// 12. CI/CD
{
  const s = diapo('CI/CD con GitHub Actions', 'Infraestructura',
    'CI en cada push; CD en cada push a main. Secretos en GitHub Secrets.');
  const ci = ['backend: go test + cobertura 90 %', 'gosec · govulncheck', 'gitleaks (secretos)', 'frontend: Vitest + Playwright + axe', 'regresión visual', 'OWASP ZAP'];
  tarjeta(s, 0.6, 1.5, 6.0, 5.0);
  s.addText('CI · cada push y PR', { x: 0.9, y: 1.7, w: 5.4, h: 0.5, fontSize: 18, bold: true, color: C.accent1, isTextBox: true });
  vinetas(s, ci, 0.9, 2.3, 5.4, 4.0, 15);
  tarjeta(s, 6.9, 1.5, 5.8, 5.0);
  s.addText('CD · push a main', { x: 7.2, y: 1.7, w: 5.2, h: 0.5, fontSize: 18, bold: true, color: C.accent2, isTextBox: true });
  vinetas(s, ['npm run build → wrangler deploy a Cloudflare', 'go build estático linux/amd64', 'scp + ssh a las 3 VM de OCI', 'reinicio del proceso de la API'], 7.2, 2.3, 5.2, 4.0, 15);
}

// 13. k6 resultados
seccion('Pruebas de carga');
{
  const s = diapo('k6 contra adjudicacionserums.site', 'Pruebas de carga',
    'Docker grafana/k6; portada, JS, /api/v1/me, mérito y sala por iteración; pausa de 1 a 3 s.');
  const esc = Object.keys(K);
  s.addChart(pres.charts.BAR, [
    { name: 'API /api/v1/me (OCI)', labels: esc.map((e) => NOM[e]), values: esc.map((e) => Math.round(r(K[e], 'api', 'p(95)'))) },
    { name: 'Global (incluye JS de 500 KB)', labels: esc.map((e) => NOM[e]), values: esc.map((e) => Math.round(v(K[e], 'http_req_duration', 'p(95)'))) },
  ], {
    x: 0.6, y: 1.4, w: 7.2, h: 5.2, barDir: 'col', chartColors: [THEME.colors.accent2, THEME.colors.accent5],
    showLegend: true, legendPos: 'b', legendFontSize: 12, legendFontFace: '+mn-lt', legendColor: THEME.colors.dk2,
    showTitle: true, title: 'p95 por escenario (ms)', titleFontSize: 14, titleColor: THEME.colors.dk1, titleFontFace: '+mn-lt',
    showValue: true, dataLabelPosition: 'outEnd', dataLabelFontSize: 12, dataLabelColor: THEME.colors.dk1, dataLabelFontFace: '+mn-lt',
    catAxisLabelColor: THEME.colors.dk2, valAxisLabelColor: THEME.colors.accent5, catAxisLabelFontFace: '+mn-lt', valAxisLabelFontFace: '+mn-lt',
    valGridLine: { color: 'E2E8F0', size: 0.5 }, catGridLine: { style: 'none' },
  });
  tarjeta(s, 8.2, 1.4, 4.5, 5.2);
  const c = K.carga;
  cifra(s, 8.5, 1.6, 4.0, fmt(totalPet), 'peticiones en 4 escenarios');
  if (c) {
    cifra(s, 8.5, 3.15, 4.0, `${fmt(v(c, 'http_req_duration', 'p(95)'))} ms`, 'p95 en carga promedio (50 VU)', C.accent2);
    cifra(s, 8.5, 4.7, 4.0, `${fmt(v(c, 'http_req_failed', 'rate') * 100, 2)} %`, 'errores en carga promedio', C.accent2);
  }
}
// 14. k6 hallazgos
{
  const s = diapo('Lo que revelaron el pico y el estrés', 'Pruebas de carga',
    'El cuello de botella del pico fue el enlace de la máquina de prueba, no los servidores; los 429 son el limitador de RNF-19.');
  const p = K.pico, e = K.estres;
  const filas = [['', 'Pico (200 VU)', 'Estrés (250 VU)']];
  const add = (t, f) => filas.push([t, p ? f(p) : '-', e ? f(e) : '-']);
  add('Peticiones/s', (d) => fmt(v(d, 'http_reqs', 'rate'), 1));
  add('p95 API /me (ms)', (d) => fmt(r(d, 'api', 'p(95)')));
  add('p95 sala (ms)', (d) => fmt(r(d, 'sala', 'p(95)')));
  add('p95 JS 500 KB (ms)', (d) => fmt(r(d, 'estatico', 'p(95)')));
  add('Errores', (d) => `${fmt(v(d, 'http_req_failed', 'rate') * 100, 2)} %`);
  add('Códigos inesperados', (d) => estados(d).join(', ') || 'sin desglose');
  s.addTable(filas.map((f, i) => f.map((t) => ({ text: t, options: i === 0 ? { bold: true, color: 'FFFFFF', fill: { color: THEME.colors.dk1 } } : { fill: { color: i % 2 ? THEME.colors.lt2 : 'FFFFFF' } } }))),
    { x: 0.6, y: 1.5, w: 6.6, colW: [2.6, 2.0, 2.0], fontSize: 14, color: THEME.colors.dk1, rowH: 0.6, border: { type: 'none' }, valign: 'middle' });
  vinetas(s, [
    'Sin la excepción temporal, el 100 % del tráfico de k6 recibió el reto de Cloudflare: el WAF frena a los bots antes de OCI.',
    'El JS de 500 KB por usuario saturó el enlace de la máquina de prueba (6 a 8 MB/s recibidos): el p95 del estático subió, la API siguió bajo 1,5 s.',
    'Todo k6 sale de una sola IP: el límite de 30 pet/s por IP (RNF-19) devolvió 429 a parte de las peticiones a la API.',
  ], 7.5, 1.5, 5.2, 5.2, 15);
}

// 15. Conclusiones
seccion('Cierre');
{
  const s = pres.addSlide({ masterName: 'PORTADA', sectionTitle: 'Cierre' });
  s.addText('Conclusiones', { placeholder: 'title' });
  s.addText(
    [
      'Arquitectura de alto y bajo nivel documentada y verificada automáticamente.',
      'SDD de punta a punta: 5 specs, 398 de 401 tareas con evidencia.',
      'HA real: failover en 24,35 s sin pérdida de datos; USD 0 de infraestructura.',
      `k6 en el dominio público: ${fmt(totalPet)} peticiones; carga promedio con p95 de ${K.carga ? fmt(v(K.carga, 'http_req_duration', 'p(95)')) : '-'} ms.`,
    ].map((t, i, a) => ({ text: t, options: { bullet: true, breakLine: i < a.length - 1, paraSpaceAfter: 10 } })),
    { x: 0.8, y: 3.9, w: 11.7, h: 3.0, fontSize: 18, color: 'FFFFFF', valign: 'top', isTextBox: true },
  );
  s.addNotes('Cerrar con el siguiente paso: prueba autenticada con SSE desde varias regiones y despliegue escalonado.');
}

// 16. Demostración en vivo
{
  const s = diapo('Demostración en vivo · adjudicacionserums.site', 'Cierre');
  const bloques = [
    ['1', 'Acceso, interfaz y CDN', '1 min', 'Tres temas, responsive, /assets desde el borde y Keycloak con BFF'],
    ['2', 'Proceso, oferta y padrón', '2 min', 'Reglas DS 005-97-SA, ClamAV y doble carga, aprobación y auditoría'],
    ['3', 'Inscripción y revisión', '1,5 min', 'Documentos en R2 + B2 y dictamen apto / no apto'],
    ['4', 'Mérito, sorteo y salas', '1,5 min', 'Portal público con caché y ETag, sorteo SHA-256 y turnos'],
    ['5', 'Sala en tiempo real y acta', '3 min', 'Conductor, postulante y veedor en vivo por SSE; acta íntegra'],
    ['6', 'Cierre técnico', '1 min', 'CI/CD en verde, 24 migraciones, k6 y diagrama de despliegue'],
  ];
  bloques.forEach(([n, titulo, tiempo, detalle], i) => {
    const x = 0.6 + (i % 3) * 4.15, y = 1.5 + Math.floor(i / 3) * 2.7, w = 3.85, h = 2.4;
    tarjeta(s, x, y, w, h, i === 4 ? C.accent1 : C.background2);
    const claro = i === 4;
    s.addText(n, { x: x + 0.3, y: y + 0.25, w: 0.7, h: 0.7, fontSize: 36, bold: true, color: claro ? C.background1 : C.accent1, margin: 0, isTextBox: true });
    s.addText(tiempo, { x: x + 1.6, y: y + 0.3, w: w - 1.9, h: 0.4, fontSize: 14, color: claro ? C.background1 : C.accent5, align: 'right', margin: 0, isTextBox: true });
    s.addText(titulo, { x: x + 0.3, y: y + 1.0, w: w - 0.6, h: 0.45, fontSize: 18, bold: true, color: claro ? C.background1 : C.text1, margin: 0, isTextBox: true });
    s.addText(detalle, { x: x + 0.3, y: y + 1.5, w: w - 0.6, h: 0.8, fontSize: 14, color: claro ? C.background1 : C.text2, margin: 0, valign: 'top', isTextBox: true });
  });
}

(async () => {
  await pres.writeFile({ fileName: SALIDA });
  const { applyTheme } = require(process.env.PPTX_SKILL + '/scripts/apply_theme.js');
  await applyTheme(SALIDA, THEME);
  console.log('ok', SALIDA);
})();
