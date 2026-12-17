import { test, expect } from '@playwright/test';

// Ensayo voluntario sobre el prototipo. No guardar trazas de autenticación.
test.use({ trace: 'off', screenshot: 'off', video: 'off', serviceWorkers: 'block' });
const sitio = 'https://adjudicacionserums.site';
const clave = process.env.SERUMS_DEMO_PASSWORD;
const pruebas = [
  ['admin1', '/procesos'],
  ['revisor1', '/inscripcion/revision/mis-procesos'],
  ['postulante1', '/inscripcion/mis-procesos'],
] as const;

for (const [usuario, ruta] of pruebas) {
  test(`003 en OCI, tablero de ${usuario}`, async ({ page }) => {
    test.skip(!clave || process.env.WEB_URL !== sitio, 'Solo para el prototipo en OCI');
    if (process.env.OCI_ORIGEN_SSH === '1') {
      // El canal de prueba termina en el proxy privado de la VM 1.
      await page.route('**/*', async (route) => {
        const url = new URL(route.request().url());
        if (url.origin !== sitio) return route.abort();
        const response = await route.fetch({
          url: 'http://127.0.0.1:25175' + url.pathname + url.search, maxRedirects: 0,
        });
        const location = response.headers().location;
        if (response.status() >= 300 && response.status() < 400 && location) {
          // Playwright solo intercepta la primera petición de una cadena de redirecciones.
          const target = new URL(location, url);
          if (target.origin !== sitio) return route.abort();
          const html = '<meta http-equiv="refresh" content="0;url=' +
            target.href.replaceAll('&', '&amp;').replaceAll('"', '&quot;') + '">';
          await route.fulfill({ response, status: 200, contentType: 'text/html', body: html });
          return;
        }
        await route.fulfill({ response });
      });
    }
    await page.goto(sitio);
    await page.getByRole('link', { name: 'Iniciar sesión' }).click({ timeout: 15000 });
    const campo = page.getByLabel('Usuario');
    await campo.waitFor({ timeout: 15000 });
    const destino = await page.locator('form#kc-form-login').getAttribute('action');
    expect(destino?.startsWith(sitio + '/realms/serums-dev/login-actions/')).toBeTruthy();
    if (process.env.OCI_ORIGEN_SSH !== '1') await page.route('**/*', (route) =>
      new URL(route.request().url()).origin === sitio ? route.continue() : route.abort());
    await campo.fill(usuario);
    await page.locator('input[type=password]').fill(clave!);
    const respuesta = page.waitForResponse(sitio + '/api/v1' + ruta, { timeout: 20000 });
    await page.getByRole('button', { name: 'Iniciar sesión' }).click();
    expect((await respuesta).status()).toBe(200);
    await expect(page).toHaveURL(sitio + '/tablero');
    if (usuario !== 'admin1') {
      const recarga = page.waitForResponse(sitio + '/api/v1' + ruta);
      await page.getByRole('button', { name: 'Actualizar procesos' }).click();
      expect((await recarga).status()).toBe(200);
    }
    await page.unrouteAll({ behavior: 'wait' });
  });
}
