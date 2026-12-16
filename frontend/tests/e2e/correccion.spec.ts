import { expect, test, type Page } from '@playwright/test';
import { abrir, apoyo, padronMinimo, pedirApi, PDF_PRUEBA, sinViolaciones, versionProceso } from './apoyo';

// Escenarios 24 a 31 del quickstart: corrección de un proceso cerrado mediante resolución (historia 7).
test.describe.configure({ mode: 'serial' });

const RESOLUCION = 'RD 100-2027-DIGEP';
let procesoId = '';
let nombre = '';
const url = () => `/procesos/${procesoId}`;
// 002 (FR-023a): el detalle va en pasos; la corrección y los pasos se abren por su dirección.
const paso = (n: number) => `${url()}/paso/${n}`;
const correccion = () => `${url()}/correccion`;

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage();
  const p = await apoyo<{ id: string; nombre: string }>(page, 'POST', 'proceso-cerrado', { anio: 2027, periodo: 'I' });
  procesoId = p.id;
  nombre = p.nombre;
  await page.close();
});

/** 002: las listas son el combobox del sistema de diseño (patrón APG), no un <select>. */
async function elegir(page: Page, lista: string, opcion: string) {
  await page.getByRole('combobox', { name: lista, exact: true }).click();
  await page.getByRole('option', { name: opcion, exact: true }).click();
}

async function subirPadron(page: Page, contenido: string) {
  await page.getByLabel('Archivo de padrón').setInputFiles({ name: 'padron.csv', mimeType: 'text/csv', buffer: Buffer.from(contenido) });
  await page.getByRole('button', { name: 'Cargar padrón' }).click();
  await expect(page.getByRole('region', { name: 'Padrón en curso' })).toBeVisible();
}

/** Doble carga del padrón corregido (admin1 y admin2) y aprobación de aprobador2, por la web. */
async function corregirPadron(page: Page, contenido: string) {
  await abrir(page, 'admin1', paso(4));
  await subirPadron(page, contenido);
  await abrir(page, 'admin2', paso(4));
  await subirPadron(page, contenido);
  await expect(page.getByText('Las dos cargas coinciden registro por registro.')).toBeVisible();
  await abrir(page, 'aprobador2', paso(5));
  await page.getByRole('button', { name: 'Aprobar padrón' }).click();
  await expect(page.getByText(/aprobada por aprobador2/)).toBeVisible();
}

async function marcarListo(page: Page) {
  await abrir(page, 'admin1', paso(6));
  await page.getByRole('button', { name: 'Marcar listo para convocar' }).click();
  await page.getByRole('button', { name: 'Marcar listo', exact: true }).click();
}

test('24. admin1 no puede solicitar una reapertura sin resolución', async ({ page }) => {
  await abrir(page, 'admin1', correccion());
  await expect(page.getByText('No hay resoluciones registradas.')).toBeVisible();
  await sinViolaciones(page, 'corrección sin resoluciones');
  const r = await pedirApi(page, 'POST', `/procesos/${procesoId}/reaperturas`, {});
  expect(r.status()).toBe(422);
  expect((await r.json()).codigo).toBe('RESOLUCION_REQUERIDA');
});

test('25. admin1 registra una resolución que autoriza modificar una nota y solicita la reapertura', async ({ page }) => {
  await abrir(page, 'admin1', correccion());
  await page.getByLabel('Número de resolución').fill(RESOLUCION);
  await page.getByLabel('Fecha', { exact: true }).fill('2027-01-15');
  await elegir(page, 'Tipo', 'Rectificación');
  await page.getByLabel('Motivo', { exact: true }).fill('Rectificación de la nota de un postulante');
  await page.getByLabel('Documento de la resolución (PDF)').setInputFiles({ name: 'resolucion.pdf', mimeType: 'application/pdf', buffer: PDF_PRUEBA });
  await elegir(page, 'Elemento del cambio 1', 'Padrón');
  await page.getByLabel('Clave del cambio 1').fill('90000001|MEDICINA');
  await elegir(page, 'Acción del cambio 1', 'Modificar');
  await sinViolaciones(page, 'registro de una resolución');
  await page.getByRole('button', { name: 'Registrar resolución' }).click();
  await expect(page.getByRole('table', { name: 'Resoluciones de corrección' })).toContainText(RESOLUCION);

  await page.getByRole('button', { name: `Solicitar reapertura con ${RESOLUCION}` }).click();
  await expect(page.getByText('Hay una reapertura solicitada')).toBeVisible();
  await expect(page.getByRole('table', { name: 'Reaperturas' })).toContainText('Solicitada');
});

test('26. admin1 no puede confirmarla; aprobador1 la confirma viendo el alcance', async ({ page }) => {
  await abrir(page, 'admin1', correccion());
  await expect(page.getByRole('button', { name: 'Confirmar reapertura' })).toHaveCount(0);
  const [reapertura] = await (await pedirApi(page, 'GET', `/procesos/${procesoId}/reaperturas`)).json();
  const r = await pedirApi(page, 'POST', `/reaperturas/${reapertura.id}/confirmar`, undefined, {
    'If-Match': await versionProceso(page, procesoId),
  });
  // admin1 no tiene el rol de Aprobador; quien tiene ambos roles recibe SOLICITANTE_NO_PUEDE_CONFIRMAR
  // (lo prueba backend/tests/integration/correccion_test.go).
  expect(r.status()).toBe(403);

  await abrir(page, 'aprobador1', correccion());
  const enCurso = page.getByRole('region', { name: 'Reapertura en curso' });
  await expect(enCurso.getByRole('table', { name: 'Alcance de la resolución' })).toContainText('90000001|MEDICINA');
  await sinViolaciones(page, 'confirmación de la reapertura');
  await enCurso.getByRole('button', { name: 'Confirmar reapertura' }).click();
  await expect(page.getByRole('heading', { level: 1 })).toContainText('En corrección');
});

test('27. admin1 no puede subir una oferta: solo el padrón está desbloqueado', async ({ page }) => {
  await abrir(page, 'admin1', paso(2));
  await expect(page.getByLabel('Archivo de oferta')).toHaveCount(0);
  await abrir(page, 'admin1', paso(4));
  await expect(page.getByLabel('Archivo de padrón')).toBeVisible();
  const r = await pedirApi(page, 'POST', `/procesos/${procesoId}/oferta/cargas`, undefined, { 'If-Match': await versionProceso(page, procesoId) }, {
    archivo: { name: 'oferta.csv', mimeType: 'text/csv', buffer: Buffer.from('proceso\n') },
  });
  expect(r.status()).toBe(409);
  expect((await r.json()).codigo).toBe('ELEMENTO_NO_AUTORIZADO');
});

test('28. un padrón que cambia también otra nota no puede cerrarse', async ({ page }) => {
  await corregirPadron(page, padronMinimo(nombre, '15.0000', '13.0000'));
  await marcarListo(page);
  const dialogo = page.getByRole('dialog');
  await expect(dialogo.getByRole('alert')).toContainText('CAMBIO_FUERA_DE_ALCANCE');
  await dialogo.getByRole('button', { name: 'Cancelar' }).click();
  await abrir(page, 'admin1', correccion());
  const cambios = page.getByRole('table', { name: 'Cambios hechos en la corrección' });
  await expect(cambios.getByRole('row').filter({ hasText: 'ENFERMERIA' })).toBeVisible();
  await sinViolaciones(page, 'cambios fuera del alcance');
  await expect(page.getByRole('heading', { level: 1 })).toContainText('En corrección');
});

test('29. con solo la nota autorizada el proceso vuelve a cerrarse con huellas nuevas', async ({ page }) => {
  await corregirPadron(page, padronMinimo(nombre, '15.0000'));
  await abrir(page, 'admin1', correccion());
  await expect(page.getByText('Los cambios coinciden con el alcance de la resolución')).toBeVisible();
  await marcarListo(page);
  await expect(page.getByRole('heading', { level: 1 })).toContainText('Listo para convocar');
  const huellas = page.getByRole('table', { name: 'Huellas SHA-256 por cierre' });
  await expect(huellas.getByRole('row').filter({ hasText: 'Corrección' })).toHaveCount(3);
  await expect(huellas.getByRole('row').filter({ hasText: 'Cierre inicial' })).toHaveCount(3);
  await abrir(page, 'admin1', correccion());
  await expect(page.getByRole('table', { name: 'Reaperturas' })).toContainText('Cerrada');

  const filas = await apoyo<{ secuencia: number; tipo: string; resolucion?: string }[]>(page, 'GET', `publico?ruta=procesos/${nombre}.json`);
  expect(filas.map((f) => f.tipo)).toEqual(['CIERRE', 'CORRECCION']);
  expect(filas[1].resolucion).toBe(RESOLUCION);
});

test('30. admin1 no puede reabrir otra vez con la misma resolución', async ({ page }) => {
  await abrir(page, 'admin1', correccion());
  await expect(page.getByRole('table', { name: 'Resoluciones de corrección' })).toContainText('Usada en una reapertura');
  const [res] = await (await pedirApi(page, 'GET', `/procesos/${procesoId}/resoluciones`)).json();
  const r = await pedirApi(page, 'POST', `/procesos/${procesoId}/reaperturas`, { resolucion_id: res.id });
  expect(r.status()).toBe(409);
  expect((await r.json()).codigo).toBe('RESOLUCION_YA_USADA');
});

test('31. la resolución ya usada no se puede modificar', async ({ page }) => {
  await abrir(page, 'admin1', url());
  const [res] = await (await pedirApi(page, 'GET', `/procesos/${procesoId}/resoluciones`)).json();
  const datos = JSON.stringify({ numero: RESOLUCION, fecha: '2027-01-15', tipo: 'RECTIFICACION', motivo: 'Otro motivo', alcance: res.alcance });
  const r = await pedirApi(page, 'PUT', `/resoluciones/${res.id}`, undefined, {}, {
    datos,
    documento: { name: 'otra.pdf', mimeType: 'application/pdf', buffer: PDF_PRUEBA },
  });
  expect(r.status()).toBe(409);
  expect((await r.json()).codigo).toBe('RESOLUCION_INMUTABLE');
});
