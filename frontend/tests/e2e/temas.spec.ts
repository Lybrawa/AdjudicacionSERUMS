import { expect, test } from '@playwright/test';

// T061 (US3): sin elección guardada manda el dispositivo; la elección persiste.
// Usa /diseno, que no pide sesión.
test.use({ storageState: { cookies: [], origins: [] } });

const tema = (page: import('@playwright/test').Page) => page.locator('html').getAttribute('data-tema');

test('modo oscuro del dispositivo → oscuro en la primera visita', async ({ page }) => {
  await page.emulateMedia({ colorScheme: 'dark' });
  await page.goto('/diseno');
  expect(await tema(page)).toBe('oscuro');
});

test('más contraste o colores forzados del dispositivo → alto', async ({ page }) => {
  await page.emulateMedia({ contrast: 'more' });
  await page.goto('/diseno');
  expect(await tema(page)).toBe('alto');
  await page.emulateMedia({ contrast: 'no-preference', forcedColors: 'active' });
  await page.goto('/diseno');
  expect(await tema(page)).toBe('alto');
});

test('elegir alto contraste persiste al cerrar y abrir', async ({ page, context }) => {
  await page.emulateMedia({ colorScheme: 'dark' });
  await page.goto('/diseno');
  await page.getByRole('button', { name: /^Tema:/ }).click();
  await page.getByRole('menuitemradio', { name: 'Alto contraste' }).click();
  expect(await tema(page)).toBe('alto');
  await page.close();
  const otra = await context.newPage();
  await otra.goto('/diseno');
  expect(await tema(otra)).toBe('alto');
});
