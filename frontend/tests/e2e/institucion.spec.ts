import { expect, test, type Page } from '@playwright/test';
import { readFileSync } from 'node:fs';
import path from 'node:path';
import { abrir, apoyo, sinViolaciones } from './apoyo';

// Escenarios 36 y 37 del quickstart: carga de la oferta por institución y consolidación (historia 6).
test.describe.configure({ mode: 'serial' });

let procesoId = '';
let nombre = '';
const url = () => `/procesos/${procesoId}`;

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage();
  const p = await apoyo<{ id: string; nombre: string }>(page, 'POST', 'proceso-configurado', { anio: 2028, periodo: 'I' });
  procesoId = p.id;
  nombre = p.nombre;
  await page.close();
});

/** Archivo de backend/testdata con el nombre del proceso de esta prueba. */
function oferta(archivo: string) {
  const contenido = readFileSync(path.resolve(import.meta.dirname, '../../../backend/testdata', archivo), 'utf8');
  return { name: archivo, mimeType: 'text/csv', buffer: Buffer.from(contenido.replaceAll('2026-II', nombre)) };
}

async function subir(page: Page, archivo: string) {
  await page.getByLabel('Archivo de oferta').setInputFiles(oferta(archivo));
  await page.getByRole('button', { name: 'Cargar oferta' }).click();
}

test('36. inst-diresa-aya no puede subir una fila de EsSalud', async ({ page }) => {
  await abrir(page, 'inst-diresa-aya', url());
  await expect(page.getByText('Solo puede incluir plazas de DIRESA-AYACUCHO')).toBeVisible();
  await sinViolaciones(page, 'carga de la institución');
  await subir(page, 'oferta_aya_con_essalud.csv');
  const errores = page.getByRole('table', { name: 'Errores encontrados' });
  await expect(errores.getByRole('row')).toHaveCount(2);
  await expect(errores).toContainText('INSTITUCION_AJENA');
  await expect(page.getByText('DIRESA-AYACUCHO aún no ha cargado plazas en este proceso.')).toBeVisible();
  await sinViolaciones(page, 'carga de la institución con una fila ajena');
});

test('37. cada institución carga sus plazas y admin1 consolida la oferta nacional', async ({ page }) => {
  // La DIRESA tiene además la carga rechazada del escenario 36; EsSalud, solo la suya.
  for (const [usuario, archivo, filas] of [
    ['inst-diresa-aya', 'oferta_diresa_aya.csv', 3],
    ['inst-essalud', 'oferta_essalud.csv', 2],
  ] as const) {
    await abrir(page, usuario, url());
    await subir(page, archivo);
    await expect(page.getByRole('region', { name: 'Resultado de la carga' }).getByRole('status')).toContainText('Carga aceptada');
    await expect(page.getByRole('heading', { name: 'Su carga vigente' })).toBeVisible();
    // Solo ve sus propios archivos (RN-039).
    await expect(page.getByRole('table', { name: /Archivos subidos/ })).toContainText(archivo);
    const registro = page.getByRole('table', { name: /Archivos subidos/ });
    await expect(registro.getByRole('row')).toHaveCount(filas);
    if (usuario === 'inst-essalud') await expect(registro).not.toContainText('oferta_diresa_aya.csv');
  }

  await abrir(page, 'admin1', url());
  const avance = page.getByRole('table', { name: 'Avance de carga por institución' });
  await expect(page.getByText(/^2 de \d+ instituciones cargaron plazas\.$/)).toBeVisible();
  await sinViolaciones(page, 'avance por institución');
  await page.getByRole('button', { name: 'Consolidar oferta nacional' }).click();
  await expect(page.getByText('Se creó la versión 1 de la oferta nacional con 7 plazas.')).toBeVisible();
  await expect(page.getByText(/^Sin carga: /)).toBeVisible();
  await expect(avance).toBeVisible();
  await expect(page.getByRole('table', { name: 'Versiones de la oferta' })).toContainText('Borrador');
  await sinViolaciones(page, 'oferta consolidada');
});
