import { expect, type Page } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import { readFileSync } from 'node:fs';
import path from 'node:path';
import { DATOS_E2E } from '../../playwright.config';

const API = 'http://127.0.0.1:8080/api/v1';
/** Web bajo prueba: la misma que usa playwright.config.ts. */
const WEB = process.env.WEB_URL ?? 'http://localhost:5173';

/** Inicia la sesión del usuario de prueba en el navegador (reemplaza el inicio con Keycloak). */
export async function entrarComo(page: Page, usuario: string) {
  const r = await page.request.post(`${API}/e2e/sesion`, { data: { usuario } });
  expect(r.ok(), await r.text()).toBe(true);
  const { nombre, valor } = (await r.json()) as { nombre: string; valor: string };
  await page.context().clearCookies();
  await page.context().addCookies([
    { name: nombre, value: valor, url: WEB, httpOnly: true, sameSite: 'Strict' },
  ]);
}

/** Abre una página como el usuario dado y espera a que cargue su encabezado. */
export async function abrir(page: Page, usuario: string, ruta: string) {
  await entrarComo(page, usuario);
  await page.goto(ruta);
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
}

/** 0 violaciones WCAG 2.2 AA en la pantalla actual (RNF-14, RNF-15). */
export async function sinViolaciones(page: Page, pantalla: string) {
  // El armazón aparece con un fundido de 300 ms (R-10): axe mide cuando ya terminó.
  await sinAnimaciones(page);
  const r = await new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'])
    .analyze();
  const resumen = r.violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`);
  expect(resumen, `violaciones de accesibilidad en ${pantalla}`).toEqual([]);
}

export interface Esperado {
  archivos: Record<string, string>;
  oferta: { total: number; por_profesion: Record<string, number> };
  errores_oferta: { fila: number; columna: string; codigo: string }[];
  padron: { filas: number; por_profesion: Record<string, number> };
  errores_padron: { fila: number; columna: string; codigo: string }[];
  diferencias: { numero_documento: string; profesion: string; tipo: string }[];
}

export function esperado(): Esperado {
  return JSON.parse(readFileSync(path.join(DATOS_E2E, 'esperado.json'), 'utf8')) as Esperado;
}

export function archivo(clave: string): string {
  return path.join(DATOS_E2E, esperado().archivos[clave]);
}

/** Llamada directa a las rutas de apoyo del servidor de pruebas. */
export async function apoyo<T>(page: Page, metodo: 'GET' | 'POST', ruta: string, data?: unknown): Promise<T> {
  const r = metodo === 'GET' ? await page.request.get(`${API}/e2e/${ruta}`) : await page.request.post(`${API}/e2e/${ruta}`, { data });
  expect(r.ok(), await r.text()).toBe(true);
  return r.status() === 204 ? (undefined as T) : ((await r.json()) as T);
}

/** Petición a la API con la sesión del navegador (para pasos que la web no ofrece a ese rol). */
export async function pedirApi(
  page: Page,
  metodo: 'GET' | 'POST' | 'PUT',
  ruta: string,
  data?: unknown,
  cabeceras: Record<string, string> = {},
  multipart?: Record<string, string | { name: string; mimeType: string; buffer: Buffer }>,
) {
  const me = await page.request.get(`${WEB}/api/v1/me`);
  const csrf = me.headers()['x-csrf-token'] ?? '';
  return page.request.fetch(`${WEB}/api/v1${ruta}`, {
    method: metodo,
    ...(multipart ? { multipart } : { data }),
    headers: { 'X-CSRF-Token': csrf, ...cabeceras },
  });
}

/** Versión actual del proceso, para la cabecera If-Match. */
export async function versionProceso(page: Page, procesoId: string): Promise<string> {
  return String((await (await pedirApi(page, 'GET', `/procesos/${procesoId}`)).json()).version);
}

/** Padrón mínimo de testutil.PadronMinimo para el proceso dado. */
export function padronMinimo(proceso: string, notaAna = '14.2500', notaJuan = '12.7000'): string {
  return (
    'proceso,tipo_documento,numero_documento,apellido_paterno,apellido_materno,nombres,profesion,nota,nacio_en_extranjero\n' +
    `${proceso},DNI,90000001,QUISPE,HUAMAN,ANA,MEDICINA,${notaAna},NO\n` +
    `${proceso},CE,X12345678,PEREZ,,JUAN,ENFERMERIA,${notaJuan},SI\n`
  );
}

/** PDF mínimo válido para el documento de una resolución. */
export const PDF_PRUEBA = Buffer.from('%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n');

interface Regla {
  clave: string;
  valor: unknown;
  norma: string;
}
interface Hito {
  hito: string;
  inicio: string;
  fin: string;
}

/** ISO → valor de <input type="datetime-local"> en hora de Lima (UTC-5, sin horario de verano). */
function horaLima(iso: string): string {
  return new Date(new Date(iso).getTime() - 5 * 3600_000).toISOString().slice(0, 16);
}

/** Llena el formulario de configuración con proceso.ConfiguracionDeEjemplo (reglas y cronograma). */
export async function llenarConfiguracion(page: Page) {
  const ejemplo = (await (await page.request.get('http://127.0.0.1:8080/api/v1/e2e/configuracion-ejemplo')).json()) as {
    reglas: Regla[];
    cronograma: Hito[];
  };
  const hitos = (await (await pedirApi(page, 'GET', '/hitos-cronograma')).json()) as { codigo: string; nombre: string; etapa: string }[];
  // 002: las reglas y cada etapa del cronograma van en su pestaña dentro del paso 1.
  const pestanas = page.getByRole('tablist', { name: 'Secciones de la configuración' });
  const TITULOS: Record<string, string> = {
    CONVOCATORIA: 'Convocatoria',
    INSCRIPCION: 'Inscripción',
    ADJUDICACION_REMUNERADA: 'Adjudicación remunerada',
    ADJUDICACION_EQUIVALENTE: 'Adjudicación equivalente',
    INICIO_E_INDUCCION: 'Inicio e inducción',
  };
  await pestanas.getByRole('tab', { name: /^Reglas/ }).click();
  for (const r of ejemplo.reglas) {
    const texto = Array.isArray(r.valor) ? r.valor.join(', ') : String(r.valor);
    await page.getByLabel(r.clave, { exact: true }).fill(texto);
    await page.getByLabel(`Norma de ${r.clave}`, { exact: true }).fill(r.norma);
  }
  for (const h of ejemplo.cronograma) {
    const { nombre, etapa } = hitos.find((x) => x.codigo === h.hito)!;
    await pestanas.getByRole('tab', { name: new RegExp(`^${TITULOS[etapa]}`) }).click();
    await page.getByLabel(`${nombre}: inicio`, { exact: true }).fill(horaLima(h.inicio));
    await page.getByLabel(`${nombre}: fin`, { exact: true }).fill(horaLima(h.fin));
  }
}


/** El servidor de pruebas (Go + testcontainers) responde; sin Docker, las pruebas del armazón se saltan. */
export async function apiDisponible(page: Page): Promise<boolean> {
  try {
    await page.request.get(`${API}/me`, { timeout: 2000 });
    return true;
  } catch {
    return false;
  }
}

/** Espera a que terminen las animaciones de entrada antes de medir con axe. */
export async function sinAnimaciones(page: Page) {
  await page.evaluate(() => Promise.all(document.getAnimations().filter((a) => a.effect?.getTiming().iterations !== Infinity).map((a) => a.finished.catch(() => undefined))));
}

/** Ancho que sobra en horizontal: 0 si la página no se desplaza de lado (FR-018). */
export async function sobranteHorizontal(page: Page): Promise<number> {
  return page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
}
