import { expect, test } from '@playwright/test';
import { abrir, apoyo, pedirApi, sinViolaciones } from './apoyo';

// Escenarios 39 y 40 del quickstart: archivo infectado (T183) y cierre de sesión por inactividad (RNF-22).
test.describe.configure({ mode: 'serial' });

let procesoId = '';
let nombre = '';
const url = () => `/procesos/${procesoId}`;

/** Cadena de prueba EICAR armada en memoria (como antivirus.EICAR), para no escribirla en ningún archivo. */
const EICAR = [`X5O!P%@AP[4\\PZX54(P^)7CC)7}$`, `EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*`].join('');

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage();
  const p = await apoyo<{ id: string; nombre: string }>(page, 'POST', 'proceso-configurado', { anio: 2028, periodo: 'II' });
  procesoId = p.id;
  nombre = p.nombre;
  await page.close();
});

test('39. una oferta con la cadena EICAR se rechaza y nadie puede descargarla', async ({ page }) => {
  await abrir(page, 'admin1', url());
  await page.getByLabel('Archivo de oferta').setInputFiles({ name: 'oferta-eicar.csv', mimeType: 'text/csv', buffer: Buffer.from(EICAR) });
  await page.getByRole('button', { name: 'Cargar oferta' }).click();
  const resultado = page.getByRole('region', { name: 'Resultado de la carga' });
  await expect(resultado.getByRole('alert')).toContainText('Rechazada');
  await expect(resultado.getByRole('alert')).toContainText('El antivirus encontró software malicioso');
  await expect(resultado.getByRole('table', { name: 'Errores encontrados' })).toContainText('ARCHIVO_INFECTADO');
  await sinViolaciones(page, 'carga infectada');

  // 002 (FR-023a): el registro de archivos está fuera de los pasos, en un enlace del encabezado.
  await page.getByRole('navigation', { name: 'Más del proceso' }).getByRole('link', { name: 'Registro de archivos' }).click();
  const registro = page.getByRole('table', { name: /Archivos subidos/ });
  const fila = registro.getByRole('row').filter({ hasText: 'oferta-eicar.csv' });
  await expect(fila).toContainText('Rechazada');
  await expect(fila).toContainText('Bloqueado: el antivirus encontró software malicioso');
  await expect(fila.getByRole('link', { name: /Descargar/ })).toHaveCount(0);

  const { elementos } = await (await pedirApi(page, 'GET', `/procesos/${procesoId}/cargas`)).json();
  const carga = elementos.find((c: { nombre_archivo: string }) => c.nombre_archivo === 'oferta-eicar.csv');
  for (const usuario of ['admin1', 'auditor1']) {
    await abrir(page, usuario, url());
    const r = await pedirApi(page, 'GET', `/cargas/${carga.id}/archivo`);
    expect(r.status(), usuario).toBeGreaterThanOrEqual(400);
    expect(await r.text(), usuario).not.toContain('EICAR');
  }
  expect(nombre).toBe('2028-II');
});

test('40. tras 15 minutos sin actividad la sesión se cierra y hay que iniciarla de nuevo', async ({ page }) => {
  await abrir(page, 'admin1', url());
  await apoyo(page, 'POST', 'inactividad');
  await page.reload();
  await expect(page.getByRole('status')).toContainText('Tu sesión se cerró tras 15 minutos sin actividad');
  await expect(page.getByRole('link', { name: 'Iniciar sesión' })).toBeVisible();
  await sinViolaciones(page, 'sesión cerrada por inactividad');

  // La primera petición tras la inactividad recibió SESION_EXPIRADA y borró la sesión: la cookie
  // anterior ya no sirve para ninguna acción.
  const r = await pedirApi(page, 'GET', `/procesos/${procesoId}`);
  expect(r.status()).toBe(401);
  expect((await r.json()).codigo).toBe('NO_AUTENTICADO');
});
