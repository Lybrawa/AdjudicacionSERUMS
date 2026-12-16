#!/usr/bin/env node
/* Verifica el prototipo navegable (FR-030, SC-012).
   Recorre cada pantalla en los tres temas y a 360 y 1 280 px, corre axe-core (WCAG 2.0, 2.1 y 2.2,
   niveles A y AA), revisa que la página no se desplace a lo ancho y prueba los flujos de la etapa 2.

   Uso (con el prototipo servido en http://127.0.0.1:8777/):
     node prototipo/revision/verificar.cjs            → solo los roles de la etapa 2 (postulante y personal)
     node prototipo/revision/verificar.cjs --roles    → los cinco roles y todas sus pantallas
     node prototipo/revision/verificar.cjs --capturas <carpeta>   → guarda una captura por pantalla

   Usa Playwright y @axe-core/playwright instalados en frontend/node_modules. */
const path = require('path');
const fs = require('fs');
const req = (m) => require(path.join(__dirname, '..', '..', 'frontend', 'node_modules', m));
const { chromium } = req('playwright');
const { default: AxeBuilder } = req('@axe-core/playwright');

const args = process.argv.slice(2);
const TODOS = args.includes('--roles');
const iCap = args.indexOf('--capturas');
const CAPTURAS = iCap >= 0 ? args[iCap + 1] : null;
const URL = process.env.PROTOTIPO_URL || 'http://127.0.0.1:8777/';

/* Igual que PERMISOS en app.js */
const PERMISOS = {
  admin: ['tablero', 'procesos', 'proceso', 'oferta', 'padron', 'carga-errores', 'correcciones', 'revision', 'merito', 'sala', 'avisos', 'auditoria', 'sistema'],
  digep: ['tablero', 'procesos', 'proceso', 'oferta', 'padron', 'correcciones', 'merito', 'sala', 'avisos', 'auditoria'],
  institucion: ['tablero', 'oferta', 'carga-errores'],
  auditor: ['tablero', 'procesos', 'proceso', 'merito', 'sala', 'avisos', 'auditoria'],
  postulante: ['tablero', 'inscripcion', 'subsanacion', 'merito', 'sala'],
};
const ETAPA2 = new Set(['inscripcion', 'subsanacion', 'revision', 'merito', 'sala']);
const LIBRES = ['acceso', 'sesion-cerrada'];
const TEMAS = ['claro', 'oscuro', 'alto'];
const ANCHOS = [360, 1280];
const ETIQUETAS = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'];

const fallas = [];
let revisadas = 0;

async function abrir(page, rol, tema, ruta) {
  await page.goto('about:blank');
  await page.goto(URL);
  await page.evaluate(([r, t]) => { localStorage.clear(); localStorage.setItem('serums.rol', r); localStorage.setItem('serums.tema', t); }, [rol, tema]);
  await page.goto(`${URL}?v=${Date.now()}#${ruta}`);
  await page.waitForSelector('#contenido-principal');
  await page.waitForTimeout(150);
}

async function revisar(page, nombre) {
  revisadas += 1;
  const r = await new AxeBuilder({ page }).withTags(ETIQUETAS).exclude('#proto').analyze();
  r.violations.forEach((v) => fallas.push(`${nombre} · axe ${v.id}: ${v.help} (${v.nodes.length}) → ${v.nodes[0].target.join(' ')}`));
  const ancho = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
  if (ancho > 1) fallas.push(`${nombre} · desplazamiento horizontal de ${ancho} px`);
  if (CAPTURAS) {
    fs.mkdirSync(CAPTURAS, { recursive: true });
    await page.screenshot({ path: path.join(CAPTURAS, `${nombre.replace(/[ ·/]+/g, '_')}.png`), fullPage: true });
  }
}

const esperar = (cond, msg) => { if (!cond) fallas.push(msg); };

/* Flujos de la etapa 2: estados que no aparecen al abrir la pantalla */
async function flujos(page, tema, ancho) {
  const n = (t) => `${t} · ${tema} · ${ancho}`;
  // Inscripción: correo inválido, documentos, declaración, envío.
  await abrir(page, 'postulante', tema, 'inscripcion');
  await page.fill('#i-correo', 'sin-arroba');
  await page.click('[data-insc="1"]');
  esperar(await page.locator('#i-correo[aria-invalid="true"]').count() === 1, n('inscripción: no marca el correo inválido'));
  await revisar(page, n('inscripcion-error-correo'));
  await page.fill('#i-correo', 'valeria.ccori@correo.example');
  await page.click('[data-insc="1"]');
  await revisar(page, n('inscripcion-documentos'));
  await page.click('[data-insc="2"]');
  await page.click('#enviar-insc');
  esperar(await page.locator('dialog[open]').count() === 0, n('inscripción: deja enviar sin un documento obligatorio'));
  await revisar(page, n('inscripcion-falta-documento'));
  await page.click('.aviso [data-insc="1"]');
  await page.click('[data-subir="1"]');
  await page.click('[data-insc="2"]');
  await page.click('#enviar-insc');
  esperar(await page.locator('#i-acepta[aria-invalid="true"]').count() === 1, n('inscripción: no pide marcar la declaración'));
  await revisar(page, n('inscripcion-revisar'));
  await page.check('#i-acepta');
  await page.click('#enviar-insc');
  await page.waitForSelector('dialog[open]');
  await revisar(page, n('inscripcion-dialogo'));
  await page.click('dialog [value="si"]');
  await page.waitForSelector('text=Inscripción enviada');
  await revisar(page, n('inscripcion-enviada'));

  // Subsanación: subir el documento corregido.
  await abrir(page, 'postulante', tema, 'subsanacion');
  await page.click('[data-subsanar]');
  await page.waitForSelector('text=Documento enviado');
  await revisar(page, n('subsanacion-enviada'));

  // Revisión documental: conforme, observar, devolver.
  await abrir(page, 'admin', tema, 'revision');
  await page.click('[data-ok-doc="3"]');
  await page.click('[data-obs-doc="1"]');
  await page.waitForSelector('dialog[open]');
  await revisar(page, n('revision-dialogo-observar'));
  await page.click('dialog [value="si"]');
  await page.waitForSelector('#rev-panel .insignia:has-text("Observado")');
  esperar(!(await page.locator('[data-dialogo="devolver"]').isDisabled()), n('revisión: «Devolver» sigue desactivado con un documento observado'));
  await revisar(page, n('revision-observado'));

  // Orden de mérito: búsqueda sin resultados.
  await abrir(page, 'digep', tema, 'merito');
  await page.fill('#m-q', 'zzz');
  await page.waitForSelector('text=Nadie coincide');
  await revisar(page, n('merito-vacio'));

  // Sala: saltar al turno propio, elegir y confirmar.
  await abrir(page, 'postulante', tema, 'sala');
  esperar(await page.locator('[data-elegir]').first().isDisabled(), n('sala: se puede elegir fuera de turno'));
  await page.click('[data-sala="mio"]');
  await page.waitForTimeout(100);
  const anuncio = await page.locator('#sala-anuncio').textContent();
  esperar(/Es su turno/.test(anuncio), n(`sala: el turno no se anuncia por aria-live («${anuncio}»)`));
  await revisar(page, n('sala-su-turno'));
  await page.locator('[data-elegir]').first().click();
  await page.waitForSelector('dialog[open]');
  await revisar(page, n('sala-dialogo'));
  await page.click('dialog [value="si"]');
  await page.waitForSelector('text=Plaza adjudicada');
  await revisar(page, n('sala-adjudicada'));
  // Sin vidrio, video ni animación decorativa en la sala.
  const sobria = await page.evaluate(() => {
    const v = document.querySelector('#fondo-personal');
    const conVidrio = [...document.querySelectorAll('#armazon *')].filter((e) => getComputedStyle(e).backdropFilter !== 'none').length;
    const animadas = document.getAnimations().filter((a) => a.playState === 'running').length;
    return { video: !!(v && !v.hidden), conVidrio, animadas };
  });
  esperar(!sobria.video, n('sala: el video de fondo está visible'));
  esperar(sobria.conVidrio === 0, n(`sala: ${sobria.conVidrio} elementos con vidrio`));
  esperar(sobria.animadas === 0, n(`sala: ${sobria.animadas} animaciones en curso`));
}

(async () => {
  const navegador = await chromium.launch();
  const roles = TODOS ? Object.keys(PERMISOS) : ['postulante', 'admin', 'digep'];
  for (const tema of TEMAS) {
    for (const ancho of ANCHOS) {
      const ctx = await navegador.newContext({ viewport: { width: ancho, height: 800 }, reducedMotion: 'reduce', colorScheme: tema === 'oscuro' ? 'dark' : 'light' });
      const page = await ctx.newPage();
      page.on('pageerror', (e) => fallas.push(`error de JavaScript (${tema}, ${ancho}): ${e.message}`));
      for (const rol of roles) {
        const rutas = PERMISOS[rol].filter((r) => TODOS || ETAPA2.has(r) || r === 'tablero');
        for (const ruta of rutas) {
          await abrir(page, rol, tema, ruta);
          await revisar(page, `${rol} · ${ruta} · ${tema} · ${ancho}`);
        }
      }
      if (TODOS) for (const ruta of LIBRES) { await abrir(page, 'admin', tema, ruta); await revisar(page, `libre · ${ruta} · ${tema} · ${ancho}`); }
      await flujos(page, tema, ancho);
      await ctx.close();
      process.stdout.write(`· ${tema} ${ancho} px listo\n`);
    }
  }
  await navegador.close();
  console.log(`\n${revisadas} vistas revisadas en ${TEMAS.length} temas y ${ANCHOS.length} anchos.`);
  const unicas = [...new Set(fallas.filter(Boolean))];
  if (unicas.length) { console.log(`${unicas.length} fallas:`); unicas.forEach((f) => console.log(' ✗ ' + f)); process.exit(1); }
  console.log('0 fallas.');
})().catch((e) => { console.error(e); process.exit(2); });
