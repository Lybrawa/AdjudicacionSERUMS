import { expect, test, type Page } from '@playwright/test';
import { abrir, apoyo, padronMinimo, pedirApi, sinViolaciones, versionProceso } from './apoyo';

// Escenarios 32 a 35 del quickstart: alteración detectada, restauración y resolución (historia 8).
test.describe.configure({ mode: 'serial' });

let procesoId = '';
let nombre = '';
const url = () => `/procesos/${procesoId}`;

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage();
  const p = await apoyo<{ id: string; nombre: string }>(page, 'POST', 'proceso-cerrado', { anio: 2027, periodo: 'II' });
  procesoId = p.id;
  nombre = p.nombre;
  await page.close();
});

const tiposPublicados = async (page: Page) =>
  (await apoyo<{ tipo: string }[]>(page, 'GET', `publico?ruta=procesos/${nombre}.json`)).map((f) => f.tipo);

const incidentes = (page: Page) => page.getByRole('table', { name: 'Incidentes de integridad' });

test('32. una nota alterada en la base se detecta al verificar las huellas', async ({ page }) => {
  await apoyo(page, 'POST', 'alterar-nota', { proceso_id: procesoId });
  await abrir(page, 'auditor1', url());
  await page.getByRole('button', { name: 'Verificar huellas' }).click();
  await expect(page.getByRole('status').filter({ hasText: 'NO coincide' })).toContainText('Padrón: NO coincide');
  await expect(page.getByRole('heading', { level: 1 })).toContainText('Integridad comprometida');
  await expect(incidentes(page)).toContainText('Abierto');
  await sinViolaciones(page, 'proceso con integridad comprometida');

  for (const u of ['aprobador1', 'auditor1']) {
    await abrir(page, u, '/avisos');
    await expect(page.getByRole('region', { name: 'Avisos' }).getByRole('link', { name: 'Ver el proceso' }).first()).toHaveAttribute('href', url());
    await sinViolaciones(page, `avisos (${u})`);
  }
  expect(await tiposPublicados(page)).toEqual(['CIERRE', 'INCIDENTE']);
});

test('33. admin1 no puede cambiar nada del proceso comprometido', async ({ page }) => {
  await abrir(page, 'admin1', url());
  const r = await pedirApi(page, 'POST', `/procesos/${procesoId}/padron/cargas`, undefined, { 'If-Match': await versionProceso(page, procesoId) }, {
    archivo: { name: 'padron.csv', mimeType: 'text/csv', buffer: Buffer.from(padronMinimo(nombre)) },
  });
  expect(r.status()).toBe(409);
  expect((await r.json()).codigo).toBe('INTEGRIDAD_COMPROMETIDA');
});

test('34. aprobador1 restaura desde el snapshot y la verificación vuelve a coincidir', async ({ page }) => {
  await abrir(page, 'aprobador1', url());
  await incidentes(page).getByRole('button', { name: 'Ver detalle' }).click();
  const detalle = page.getByRole('region', { name: 'Detalle del incidente' });
  await expect(detalle.getByRole('table', { name: 'Registros alterados' })).toContainText('MEDICINA');
  await sinViolaciones(page, 'detalle del incidente');
  await detalle.getByRole('button', { name: 'Restaurar la versión publicada' }).click();
  await expect(incidentes(page)).toContainText('Restaurado');
  await expect(page.getByRole('heading', { level: 1 })).toContainText('Listo para convocar');
  // La evidencia de la alteración se conserva tras restaurar.
  await expect(detalle.getByRole('table', { name: 'Registros alterados' })).toBeVisible();

  await abrir(page, 'auditor1', url());
  await page.getByRole('button', { name: 'Verificar huellas' }).click();
  const resultado = page.getByRole('status').filter({ hasText: 'coincide' });
  await expect(resultado).toContainText('Padrón: coincide');
  await expect(resultado).not.toContainText('NO coincide');
});

test('35. aprobador1 registra la resolución que cierra el incidente', async ({ page }) => {
  await abrir(page, 'aprobador1', url());
  await incidentes(page).getByRole('button', { name: 'Ver detalle' }).click();
  const detalle = page.getByRole('region', { name: 'Detalle del incidente' });
  await detalle.getByLabel('Número de resolución').fill('RD 200-2027-DIGEP');
  await detalle.getByLabel('Descripción').fill('Se restauró la nota alterada desde la copia publicada');
  await detalle.getByRole('button', { name: 'Registrar resolución' }).click();
  await expect(detalle).toContainText('Resuelto con la resolución RD 200-2027-DIGEP');
  await expect(incidentes(page)).toContainText('Resuelto');
  await sinViolaciones(page, 'incidente resuelto');
  expect(await tiposPublicados(page)).toEqual(['CIERRE', 'INCIDENTE', 'INCIDENTE_RESUELTO']);
});
