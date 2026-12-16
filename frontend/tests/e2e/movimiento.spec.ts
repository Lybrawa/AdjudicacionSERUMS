import { expect, test, type Page } from '@playwright/test';
import { abrir } from './apoyo';

/*
 * Movimiento con mesura (T092, FR-017, FR-028, SC-011, WCAG 2.2.2). Corre en los tres temas y en
 * los dos anchos de referencia.
 */

/**
 * Animaciones aprobadas que duran más de 300 ms (FR-028): el revelado del tema, el paso del
 * proceso y las entradas del prototipo v9 (página, filas, pestañas, insignias y píldora del menú).
 * También las transiciones del menú y del sol/luna del prototipo. Los indicadores de carga se
 * repiten sin fin y no cuentan como transición.
 */
const APROBADAS = /paso-adelante|paso-atras|entra-arriba|entra-fila|entra-escala|pildora/;

interface Animacion {
  nombre: string;
  duracion: number;
  infinita: boolean;
  /** En el menú de secciones o en el botón sol/luna: transiciones del prototipo v9. */
  prototipo: boolean;
}

/** Animaciones y transiciones que corren ahora en la página. */
function animaciones(page: Page): Promise<Animacion[]> {
  return page.evaluate(() =>
    document.getAnimations().map((a) => {
      const t = a.effect!.getTiming();
      const nombre =
        a instanceof CSSAnimation ? a.animationName : a instanceof CSSTransition ? `transición ${a.transitionProperty}` : 'script';
      const el = (a.effect as KeyframeEffect).target;
      const prototipo = !!el?.closest('nav[aria-label="Secciones"], button[aria-label^="Cambiar a tema"]');
      return { nombre, duracion: Number(t.duration) || 0, infinita: t.iterations === Infinity, prototipo };
    }),
  );
}

/** El enlace de una sección; en celular abre antes el menú. */
async function seccion(page: Page, nombre: string) {
  const enlace = page.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: nombre, exact: true });
  if (!(await enlace.isVisible())) await page.getByRole('button', { name: 'Abrir menú' }).click();
  return enlace;
}

test.describe('con «reducir movimiento» del dispositivo', () => {
  test.use({ reducedMotion: 'reduce' });

  test('no hay animaciones ni transiciones al entrar ni al cambiar de sección', async ({ page }) => {
    await abrir(page, 'admin1', '/tablero');
    await (await seccion(page, 'Procesos')).click();
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
    // Lo que queda son restos de 0,01 ms (base.css): nada dura ni se ve.
    const largas = (await animaciones(page)).filter((a) => a.duracion > 1);
    expect(largas).toEqual([]);
  });
});

test('las transiciones duran 300 ms o menos, salvo las aprobadas, y no bloquean clics', async ({ page }) => {
  await abrir(page, 'admin1', '/tablero');
  await (await seccion(page, 'Procesos')).click();
  // Mientras la página aún entra, el siguiente clic funciona.
  await (await seccion(page, 'Oferta de plazas')).click();
  await expect(page).toHaveURL(/\/oferta/);
  const largas = (await animaciones(page)).filter((a) => !a.infinita && !a.prototipo && a.duracion > 300 && !APROBADAS.test(a.nombre));
  expect(largas).toEqual([]);
});

test('el botón «Pausar la animación del fondo» detiene el video (WCAG 2.2.2)', async ({ page }) => {
  await abrir(page, 'admin1', '/tablero');
  const tema = await page.locator('html').getAttribute('data-tema');
  test.skip(tema === 'alto', 'En alto contraste no hay video de fondo');
  const video = page.locator('video');
  await page.getByRole('button', { name: 'Pausar la animación del fondo' }).click();
  await expect(page.getByRole('button', { name: 'Reproducir la animación del fondo' })).toHaveAttribute('aria-pressed', 'true');
  expect(await video.evaluate((v: HTMLVideoElement) => v.paused)).toBe(true);
  // La pausa se recuerda al recargar.
  await page.reload();
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  expect(await page.locator('video').evaluate((v: HTMLVideoElement) => v.paused)).toBe(true);
  await page.getByRole('button', { name: 'Reproducir la animación del fondo' }).click();
});
