import { expect, test, type Page } from '@playwright/test';
import { existsSync, readdirSync, readFileSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { DATOS_E2E } from '../../playwright.config';

/**
 * Regresión visual de las 12 pantallas de referencia (FR-008, SC-005, T097) en los 3 temas y en
 * 1 280 y 360 px. La API va simulada: cada pantalla repite las respuestas grabadas en `har/` desde la
 * API real de pruebas, así que no hace falta ningún servidor más que la web. Animaciones desactivadas,
 * video quieto en su póster y fecha fija. Las imágenes de referencia se generan en Linux, dentro de
 * la imagen oficial de Playwright (ver `tests/visual/LEEME.md`).
 *
 * Grabar de nuevo las respuestas (con la API de pruebas en :8080 y la web en WEB_URL):
 *   VISUAL_GRABAR=1 npx playwright test --project=visual
 */

const GRABAR = process.env.VISUAL_GRABAR === '1';
const HAR = path.join(import.meta.dirname, 'har');
const IDS = path.join(HAR, 'ids.json');
const API = 'http://127.0.0.1:8080/api/v1';
const WEB = process.env.WEB_URL ?? 'http://localhost:5173';
const FECHA_FIJA = new Date('2026-12-16T15:00:00Z');

interface Ids {
  proceso: string;
  carga: string;
}

type Usuario = 'admin1' | 'aprobador1' | 'auditor1' | 'inst-diresa-aya';

interface Pantalla {
  nombre: string;
  ruta: (ids: Ids) => string;
  /** Sin usuario: la pantalla de acceso; `me` es el código del 401 que responde la API. */
  usuario?: Usuario;
  me?: 'NO_AUTENTICADO' | 'SESION_EXPIRADA';
}

const PANTALLAS: Pantalla[] = [
  { nombre: 'acceso', ruta: () => '/', me: 'NO_AUTENTICADO' },
  { nombre: 'sesion-cerrada', ruta: () => '/', me: 'SESION_EXPIRADA' },
  { nombre: 'tablero-administrador', ruta: () => '/tablero', usuario: 'admin1' },
  { nombre: 'tablero-aprobador', ruta: () => '/tablero', usuario: 'aprobador1' },
  { nombre: 'tablero-auditor', ruta: () => '/tablero', usuario: 'auditor1' },
  { nombre: 'tablero-institucion', ruta: () => '/tablero', usuario: 'inst-diresa-aya' },
  { nombre: 'procesos', ruta: () => '/procesos', usuario: 'admin1' },
  { nombre: 'detalle-proceso', ruta: (i) => `/procesos/${i.proceso}/paso/1`, usuario: 'admin1' },
  { nombre: 'oferta', ruta: () => '/oferta', usuario: 'admin1' },
  { nombre: 'resultado-carga', ruta: (i) => `/cargas/${i.carga}?proceso=${i.proceso}`, usuario: 'admin1' },
  { nombre: 'comparacion-padron', ruta: (i) => `/procesos/${i.proceso}/paso/4`, usuario: 'aprobador1' },
  { nombre: 'auditoria', ruta: (i) => `/procesos/${i.proceso}/auditoria`, usuario: 'auditor1' },
];

const TEMAS = ['claro', 'oscuro', 'alto'] as const;
const ANCHOS = [
  { nombre: '1280', viewport: { width: 1280, height: 800 }, isMobile: false, hasTouch: false },
  { nombre: '360', viewport: { width: 360, height: 780 }, isMobile: true, hasTouch: true },
] as const;

/** Sesión del usuario de prueba (solo al grabar: al repetir, la API simulada ya responde por él). */
async function entrarComo(page: Page, usuario: string) {
  const r = await page.request.post(`${API}/e2e/sesion`, { data: { usuario } });
  expect(r.ok(), await r.text()).toBe(true);
  const { nombre, valor } = (await r.json()) as { nombre: string; valor: string };
  await page.context().clearCookies();
  await page.context().addCookies([{ name: nombre, value: valor, url: WEB, httpOnly: true, sameSite: 'Strict' }]);
}

async function subir(page: Page, procesoId: string, tipo: 'oferta' | 'padron', archivo: string) {
  const me = await page.request.get(`${WEB}/api/v1/me`);
  const csrf = me.headers()['x-csrf-token'] ?? '';
  const proc = (await (await page.request.get(`${WEB}/api/v1/procesos/${procesoId}`)).json()) as { version: number };
  const nombre = path.basename(archivo);
  const r = await page.request.post(`${WEB}/api/v1/procesos/${procesoId}/${tipo}/cargas`, {
    headers: { 'X-CSRF-Token': csrf, 'If-Match': String(proc.version) },
    multipart: { archivo: { name: nombre, mimeType: 'application/octet-stream', buffer: readFileSync(archivo) } },
  });
  // 422: la carga con errores sembrados se registra igual, con su reporte.
  expect([200, 201, 202, 422], await r.text()).toContain(r.status());
  return (await r.json()) as { carga_id?: string; id?: string };
}

/**
 * Datos de las pantallas, solo al grabar: el proceso 2026-II con la oferta con errores (su
 * resultado de carga), la oferta válida en borrador y el padrón con una segunda copia de 3
 * diferencias, que deja la comparación pendiente de aprobación.
 */
async function prepararDatos(page: Page): Promise<Ids> {
  const r = await page.request.post(`${API}/e2e/proceso-configurado`, { data: { anio: 2026, periodo: 'II' } });
  expect(r.ok(), await r.text()).toBe(true);
  const { id } = (await r.json()) as { id: string };
  const esperado = JSON.parse(readFileSync(path.join(DATOS_E2E, 'esperado.json'), 'utf8')) as { archivos: Record<string, string> };
  const arch = (clave: string) => path.join(DATOS_E2E, esperado.archivos[clave]);
  await entrarComo(page, 'admin1');
  const conErrores = await subir(page, id, 'oferta', arch('oferta_errores'));
  await subir(page, id, 'oferta', arch('oferta_valida'));
  await subir(page, id, 'padron', arch('padron_valido'));
  await entrarComo(page, 'admin2');
  await subir(page, id, 'padron', arch('padron_3_diferencias'));
  return { proceso: id, carga: String(conErrores.carga_id ?? conErrores.id) };
}

let ids: Ids;

interface EntradaHar {
  request: { method: string; url: string };
  response: { status: number; headers: { name: string; value: string }[]; content: { text?: string; encoding?: string; mimeType?: string } };
}

/**
 * Responde la API con lo grabado en `har/<pantalla>.har`, comparando método, ruta y consulta (no el
 * servidor: se grabó en otro puerto que el de la web bajo prueba). Lo que no está se corta.
 */
async function repetir(page: Page, pantalla: string) {
  const har = JSON.parse(readFileSync(path.join(HAR, `${pantalla}.har`), 'utf8')) as { log: { entries: EntradaHar[] } };
  const clave = (metodo: string, url: string) => {
    const u = new URL(url);
    return `${metodo} ${u.pathname}${u.search}`;
  };
  const tabla = new Map<string, EntradaHar>();
  for (const e of har.log.entries) {
    const k = clave(e.request.method, e.request.url);
    if (!tabla.has(k)) tabla.set(k, e);
  }
  await page.route('**/api/v1/**', (ruta) => {
    const k = clave(ruta.request().method(), ruta.request().url());
    const e = tabla.get(k);
    if (!e) {
      console.warn(`[visual] ${pantalla}: sin respuesta grabada para ${k}`);
      return ruta.abort();
    }
    const { text = '', encoding, mimeType } = e.response.content;
    const cabeceras = Object.fromEntries(
      e.response.headers.filter((h) => !/^(content-length|content-encoding|transfer-encoding|set-cookie)$/i.test(h.name)).map((h) => [h.name, h.value]),
    );
    return ruta.fulfill({
      status: e.response.status,
      headers: cabeceras,
      contentType: mimeType,
      body: encoding === 'base64' ? Buffer.from(text, 'base64') : text,
    });
  });
}

test.beforeAll(async ({ browser }) => {
  if (!GRABAR) {
    ids = JSON.parse(readFileSync(IDS, 'utf8')) as Ids;
    return;
  }
  const page = await browser.newPage();
  // Si un fallo reinicia el trabajador, los datos ya están: crearlos otra vez tumbaría la API de pruebas.
  await entrarComo(page, 'admin1');
  const hay = (await (await page.request.get(`${WEB}/api/v1/procesos`)).json()) as { nombre: string }[];
  if (existsSync(IDS) && hay.some((p) => p.nombre === '2026-II')) ids = JSON.parse(readFileSync(IDS, 'utf8')) as Ids;
  else {
    ids = await prepararDatos(page);
    writeFileSync(IDS, JSON.stringify(ids, null, 2) + '\n');
  }
  await page.close();
});

/** Al grabar, quita del HAR las peticiones canceladas (React repite algunas al montar): al repetir, abortarían. */
test.afterAll(() => {
  if (!GRABAR) return;
  for (const f of readdirSync(HAR).filter((n) => n.endsWith('.har'))) {
    type Cabecera = { name: string };
    type Parte = { headers: Cabecera[]; cookies?: unknown[] };
    const har = JSON.parse(readFileSync(path.join(HAR, f), 'utf8')) as { log: { entries: { request: Parte; response: Parte & { status: number } }[] } };
    har.log.entries = har.log.entries.filter((e) => e.response.status > 0);
    // Sin la sesión ni el token CSRF del servidor de pruebas: no hacen falta para repetir y no van a Git.
    const sensible = /^(cookie|set-cookie|x-csrf-token|authorization)$/i;
    for (const e of har.log.entries)
      for (const parte of [e.request, e.response]) {
        parte.headers = parte.headers.filter((h) => !sensible.test(h.name));
        parte.cookies = [];
      }
    writeFileSync(path.join(HAR, f), JSON.stringify(har, null, 1));
  }
});

for (const ancho of ANCHOS) {
  for (const tema of TEMAS) {
    test.describe(`${tema} ${ancho.nombre}`, () => {
      test.use({
        viewport: ancho.viewport,
        isMobile: ancho.isMobile,
        hasTouch: ancho.hasTouch,
        reducedMotion: 'reduce',
        storageState: { cookies: [], origins: [{ origin: WEB, localStorage: [{ name: 'serums.tema', value: tema }] }] },
      });

      for (const p of PANTALLAS) {
        test(p.nombre, async ({ page }) => {
          // Al grabar basta una pasada: las respuestas de la API no dependen del tema ni del ancho.
          test.skip(GRABAR && (tema !== 'claro' || ancho.nombre !== '1280' || !p.usuario), 'solo se graba una vez por pantalla');
          await page.clock.setFixedTime(FECHA_FIJA);
          if (p.me) {
            await page.route('**/api/v1/**', (ruta) =>
              ruta.fulfill({
                status: 401,
                contentType: 'application/problem+json',
                body: JSON.stringify({ type: 'about:blank', title: 'Unauthorized', status: 401, codigo: p.me }),
              }),
            );
          } else {
            if (GRABAR) {
              await entrarComo(page, p.usuario!);
              await page.routeFromHAR(path.join(HAR, `${p.nombre}.har`), { url: '**/api/v1/**', update: true, updateContent: 'embed' });
            } else await repetir(page, p.nombre);
          }
          await page.goto(p.ruta(ids));
          await expect(page.getByRole('heading', { level: 1 }).first()).toBeVisible();
          await page.waitForLoadState('networkidle');
          if (GRABAR) {
            // Algunas consultas salen después de la primera respuesta (p. ej. /preparacion del tablero).
            await page.waitForTimeout(2000);
            await page.waitForLoadState('networkidle');
            return;
          }
          // Esperar a que terminen las consultas secundarias (p. ej. /preparacion en el tablero) antes de capturar.
          await expect(page.locator('[aria-busy="true"]')).toHaveCount(0);
          await page.waitForLoadState('networkidle');
          // Una respuesta que faltara en el HAR dejaría la pantalla con un error en vez de sus datos.
          const fallo = page.getByText(/No se pudo completar|servicio de inicio de sesión no está disponible/);
          expect(await fallo.allInnerTexts(), 'la pantalla muestra un error de la API').toEqual([]);
          await expect(page).toHaveScreenshot(`${p.nombre}-${tema}-${ancho.nombre}.png`, {
            fullPage: true,
            animations: 'disabled',
            caret: 'hide',
            maxDiffPixelRatio: 0.001,
          });
        });
      }
    });
  }
}
