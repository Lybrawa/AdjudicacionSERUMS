import { expect, test } from '@playwright/test';
import { abrir, apoyo, sinViolaciones } from './apoyo';

// T116, parte e2e (FR-023a): el detalle de un proceso en seis pasos, con avance libre.
test.describe.configure({ mode: 'serial' });

let procesoId = '';
const url = () => `/procesos/${procesoId}`;

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage();
  // Proceso con la configuración completa y sin oferta: el paso en curso es el 2.
  const p = await apoyo<{ id: string }>(page, 'POST', 'proceso-configurado', { anio: 2029, periodo: 'I' });
  procesoId = p.id;
  await page.close();
});

test('abre en el paso en curso, con los seis pasos y su estado en texto', async ({ page }) => {
  await abrir(page, 'admin1', url());
  await expect(page).toHaveURL(new RegExp(`${url()}/paso/2$`));
  await expect(page.getByRole('heading', { level: 2, name: 'Paso 2 de 6: Oferta de plazas' })).toBeVisible();

  const pasos = page.getByRole('navigation', { name: 'Pasos del proceso' });
  await expect(pasos.getByRole('link')).toHaveCount(6);
  await expect(pasos.locator('[aria-current="step"]')).toHaveCount(1);
  await expect(pasos.locator('[aria-current="step"]')).toContainText('Oferta de plazas');
  await expect(pasos.getByRole('link', { name: /Paso 1: Configuración del proceso Completo/ })).toBeVisible();
  for (const n of [3, 4, 5, 6]) await expect(pasos.getByRole('link', { name: new RegExp(`Paso ${n}: .* Bloqueado`) })).toBeVisible();
  await sinViolaciones(page, 'paso en curso');
});

test('volver a un paso completo lleva el foco a su contenido y se puede seguir', async ({ page }) => {
  await abrir(page, 'admin1', `${url()}/paso/2`);
  await page.getByRole('link', { name: /Paso 1: Configuración del proceso/ }).click();
  await expect(page).toHaveURL(new RegExp(`${url()}/paso/1$`));
  const titulo = page.getByRole('heading', { level: 2, name: 'Paso 1 de 6: Configuración del proceso' });
  await expect(titulo).toBeFocused();
  // Un paso completo se puede corregir: sus campos no están bloqueados.
  await expect(page.getByLabel('tiempo_turno_segundos', { exact: true })).toBeEnabled();

  await page.getByRole('link', { name: 'Siguiente: Oferta de plazas' }).click();
  await expect(page.getByRole('heading', { level: 2, name: 'Paso 2 de 6: Oferta de plazas' })).toBeFocused();
  await expect(page.getByLabel('Archivo de oferta')).toBeEnabled();
});

test('un paso bloqueado se ve, dice el motivo y sus acciones están deshabilitadas', async ({ page }) => {
  await abrir(page, 'admin1', `${url()}/paso/2`);
  await page.getByRole('link', { name: /Paso 4: Padrón de postulantes/ }).click();
  await expect(page.getByRole('heading', { level: 2, name: 'Paso 4 de 6: Padrón de postulantes' })).toBeFocused();
  await expect(page.getByText('Este paso aún no está disponible')).toBeVisible();
  await expect(page.getByText('Se habilita cuando se complete «Aprobación de la oferta».')).toBeVisible();
  await expect(page.getByLabel('Archivo de padrón')).toBeDisabled();
  await sinViolaciones(page, 'paso bloqueado');

  await page.getByRole('link', { name: 'Anterior: Aprobación de la oferta' }).click();
  await expect(page).toHaveURL(new RegExp(`${url()}/paso/3$`));
  await expect(page.getByText('Paso 3 de 6', { exact: true })).toBeVisible();
});

test('el historial, los archivos y la auditoría van fuera de los pasos', async ({ page }) => {
  await abrir(page, 'auditor1', url());
  const mas = page.getByRole('navigation', { name: 'Más del proceso' });
  // T126: el auditor ve el módulo Auditoría, así que el botón lleva allí; la vista del proceso sigue por su dirección.
  await expect(mas.getByRole('link', { name: 'Auditoría' })).toHaveAttribute('href', /\/auditoria\?proceso=/);
  await page.goto(`${url()}/auditoria`);
  await expect(page.getByRole('heading', { level: 2, name: 'Auditoría' })).toBeVisible();
  await expect(mas.getByRole('link', { name: 'Corrección' })).toHaveCount(0);
  await page.getByRole('link', { name: 'Volver al paso en curso' }).click();
  await expect(page).toHaveURL(new RegExp(`${url()}/paso/2$`));
});
