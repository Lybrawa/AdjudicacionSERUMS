import { expect, test, type Page } from '@playwright/test';
import { sinViolaciones } from './apoyo';

/*
 * Pantalla de acceso con el tema «sigap» de Keycloak (T080, US7). Necesita la web conectada a un
 * Keycloak real (deploy/docker-compose.dev.yml), no al servidor de pruebas: corre solo si
 * ACCESO_WEB apunta a esa web, por ejemplo ACCESO_WEB=http://localhost:5174.
 * La prueba de bloqueo también necesita KC_DEV_PASSWORD (deploy/.env) y deja bloqueada la cuenta
 * inst-essalud unos 60 s (RNF-19).
 */
const WEB = process.env.ACCESO_WEB;
const CLAVE = process.env.KC_DEV_PASSWORD;
const ERROR = 'El usuario o la contraseña no son correctos. Revíselos e intente de nuevo.';

test.skip(!WEB, 'Requiere ACCESO_WEB con la web conectada al Keycloak local');

/** Abre el acceso de Keycloak desde la web, con el tema elegido de antemano si se indica. */
async function abrirAcceso(page: Page, tema?: 'claro' | 'oscuro' | 'alto') {
  // Solo en la primera carga: al recargar debe valer lo que la persona eligió en la página.
  if (tema)
    await page.addInitScript((t) => {
      if (sessionStorage.getItem('tema-inicial')) return;
      sessionStorage.setItem('tema-inicial', '1');
      localStorage.setItem('serums.tema', t);
    }, tema);
  await page.goto(`${WEB}/api/v1/auth/login`);
  await expect(page.getByRole('heading', { level: 1, name: 'Iniciar sesión' })).toBeVisible();
}

async function intentar(page: Page, usuario: string, clave: string) {
  await page.getByLabel('Usuario').fill(usuario);
  await page.getByLabel('Contraseña').fill(clave);
  await page.getByRole('button', { name: 'Iniciar sesión' }).click();
}

test('muestra la identidad SIGAP, el aviso de prototipo y está en español', async ({ page }) => {
  await abrirAcceso(page);
  await expect(page.locator('html')).toHaveAttribute('lang', 'es');
  await expect(page).toHaveTitle('Iniciar sesión · SIGAP');
  await expect(page.getByText('SIGAP', { exact: true })).toBeVisible();
  await expect(page.getByText('Prototipo académico: no es un servicio oficial del Estado')).toBeVisible();
  // Sin recursos de otros dominios (contrato del tema).
  const externos: string[] = [];
  page.on('request', (r) => {
    const u = new URL(r.url());
    if (!['localhost', '127.0.0.1'].includes(u.hostname)) externos.push(r.url());
  });
  await page.reload();
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  expect(externos).toEqual([]);
});

test('sol/luna y alto contraste cambian el tema y lo guardan', async ({ page }) => {
  await abrirAcceso(page, 'claro');
  const html = page.locator('html');
  await page.getByRole('button', { name: 'Cambiar a tema oscuro' }).click();
  await expect(html).toHaveAttribute('data-tema', 'oscuro');
  await expect(page.getByRole('button', { name: 'Cambiar a tema claro' })).toBeVisible();
  expect(await page.evaluate(() => localStorage.getItem('serums.tema'))).toBe('oscuro');

  await page.getByRole('button', { name: 'Activar el alto contraste' }).click();
  await expect(html).toHaveAttribute('data-tema', 'alto');
  await expect(page.getByRole('button', { name: 'Quitar el alto contraste' })).toHaveAttribute('aria-pressed', 'true');
  // En alto contraste no hay video ni botón de pausa (RI-013).
  await expect(page.locator('.fondo')).toBeHidden();
  await expect(page.getByRole('button', { name: /animación del fondo/ })).toBeHidden();

  await page.reload();
  await expect(html).toHaveAttribute('data-tema', 'alto');
  await page.getByRole('button', { name: 'Quitar el alto contraste' }).click();
  await expect(html).toHaveAttribute('data-tema', 'claro');
});

test('el fondo animado se puede pausar', async ({ page }) => {
  await abrirAcceso(page, 'claro');
  await page.getByRole('button', { name: 'Pausar la animación del fondo' }).click();
  const reproducir = page.getByRole('button', { name: 'Reproducir la animación del fondo' });
  await expect(reproducir).toHaveAttribute('aria-pressed', 'true');
  expect(await page.locator('.fondo video').evaluate((v: HTMLVideoElement) => v.paused)).toBe(true);
  await reproducir.click();
});

test('un único mensaje para usuario inexistente y para contraseña mala', async ({ page }) => {
  await abrirAcceso(page);
  await intentar(page, 'usuario-que-no-existe', 'cualquier-cosa');
  await expect(page.getByRole('alert')).toHaveText(ERROR);
  await expect(page.getByLabel('Usuario')).toHaveAttribute('aria-invalid', 'true');
  await expect(page.getByLabel('Contraseña')).toHaveAttribute('aria-invalid', 'true');

  await intentar(page, 'auditor1', 'contrasena-equivocada');
  await expect(page.getByRole('alert')).toHaveText(ERROR);
});

test('se puede pegar la contraseña y el gestor de contraseñas la reconoce (WCAG 3.3.8)', async ({ page }) => {
  await abrirAcceso(page);
  const clave = page.getByLabel('Contraseña');
  await expect(clave).toHaveAttribute('autocomplete', 'current-password');
  await expect(page.getByLabel('Usuario')).toHaveAttribute('autocomplete', 'username');
  const bloqueado = await clave.evaluate((el) => {
    const e = new ClipboardEvent('paste', { bubbles: true, cancelable: true, clipboardData: new DataTransfer() });
    el.dispatchEvent(e);
    return e.defaultPrevented;
  });
  expect(bloqueado).toBe(false);
});

test('la página vencida pide volver a iniciar sesión, con trato de usted', async ({ page }) => {
  await abrirAcceso(page);
  const kc = new URL(page.url());
  await page.goto(`${kc.origin}/realms/serums-dev/login-actions/authenticate?client_id=serums-bff&tab_id=vencido`);
  await expect(page.getByText('La página venció. Vuelva a iniciar sesión.')).toBeVisible();
});

for (const tema of ['claro', 'oscuro', 'alto'] as const) {
  test(`axe sin fallas en el acceso y en el error, tema ${tema}`, async ({ page }) => {
    await abrirAcceso(page, tema);
    await sinViolaciones(page, `acceso (${tema})`);
    await intentar(page, 'usuario-que-no-existe', 'cualquier-cosa');
    await expect(page.getByRole('alert')).toBeVisible();
    await sinViolaciones(page, `acceso con error (${tema})`);
  });
}

test('la cuenta se bloquea tras varios intentos fallidos (RNF-19)', async ({ page }) => {
  test.skip(!CLAVE, 'Requiere KC_DEV_PASSWORD');
  await abrirAcceso(page);
  for (let i = 0; i < 5; i++) {
    await intentar(page, 'inst-essalud', `equivocada-${i}`);
    await expect(page.getByRole('alert')).toBeVisible();
  }
  // Con la cuenta bloqueada, ni la contraseña correcta entra: sigue en el acceso con un aviso.
  await intentar(page, 'inst-essalud', CLAVE!);
  await expect(page.getByRole('alert')).toHaveText(new RegExp(`${ERROR}|Su cuenta está bloqueada por unos minutos`));
  await expect(page.getByRole('heading', { level: 1, name: 'Iniciar sesión' })).toBeVisible();
});
