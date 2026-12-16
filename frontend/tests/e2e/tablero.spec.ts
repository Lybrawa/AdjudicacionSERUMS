import { expect, test } from '@playwright/test';
import { abrir, apiDisponible, sinViolaciones } from './apoyo';

// T047 (US2, SC-008): cada rol entra a /tablero, la barra contraída persiste y toda sección está
// a 2 clics o menos. Solo lee pantallas: corre en cada tema y en 1 280 y 360 px.
test.beforeEach(async ({ page }) => {
  test.skip(!(await apiDisponible(page)), 'necesita el servidor de pruebas (Docker)');
});

const ROLES = [
  ['admin1', /Cargas con errores/],
  ['aprobador1', /Por aprobar/],
  ['inst-diresa-aya', /Su oferta en cada proceso/],
  ['auditor1', /Ir a la auditoría/],
] as const;

for (const [usuario, marca] of ROLES) {
  test(`${usuario} entra a su tablero`, async ({ page }) => {
    await abrir(page, usuario, '/');
    await expect(page).toHaveURL(/\/tablero$/);
    await expect(page.getByText(marca).first()).toBeVisible();
    await sinViolaciones(page, `tablero de ${usuario}`);
  });
}

test('la barra contraída persiste tras recargar', async ({ page }, info) => {
  test.skip(info.project.name.endsWith('-360'), 'en celular la barra es un menú (US4)');
  await abrir(page, 'admin1', '/tablero');
  await page.getByRole('button', { name: 'Contraer menú' }).click();
  await page.reload();
  await expect(page.getByRole('complementary', { name: 'Menú principal' })).toHaveAttribute('data-contraida', 'true');
  await expect(page.getByRole('button', { name: 'Desplegar menú' })).toBeVisible();
  await page.getByRole('button', { name: 'Desplegar menú' }).click();
});

test('cualquier sección se alcanza en 2 clics o menos (SC-008)', async ({ page }, info) => {
  test.skip(info.project.name.endsWith('-360'), 'en celular se abre el menú primero (US4)');
  await abrir(page, 'admin1', '/tablero');
  const barra = page.getByRole('navigation', { name: 'Secciones' });
  // T125: los números del menú son enlaces aparte (llevan a lo pendiente); aquí cuentan las secciones.
  const secciones = barra.getByRole('link').and(barra.locator('[data-nombre]'));
  const enlaces = await secciones.all();
  expect(enlaces.length).toBe(8);
  for (let i = 0; i < enlaces.length; i++) {
    const enlace = secciones.nth(i);
    const destino = await enlace.getAttribute('href');
    await enlace.click();
    await expect(page).toHaveURL(new RegExp(`${destino}$`));
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  }
});
