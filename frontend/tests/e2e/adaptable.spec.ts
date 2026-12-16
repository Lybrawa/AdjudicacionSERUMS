import { expect, test, type Page } from '@playwright/test';
import { abrir, apiDisponible, sinAnimaciones, sobranteHorizontal } from './apoyo';

// T065 (US4, FR-013, FR-018, FR-019): corre en claro, oscuro y alto, a 1 280 y 360 px.

/** Pantallas de 001 dentro del armazón, por usuario que puede abrirlas. */
const PANTALLAS: [string, string][] = [
  ['admin1', '/tablero'],
  ['admin1', '/procesos'],
  ['admin1', '/oferta'],
  ['admin1', '/padron'],
  ['admin1', '/cargas'],
  ['admin1', '/correcciones'],
  ['aprobador1', '/tablero'],
  ['aprobador1', '/avisos'],
  ['auditor1', '/auditoria'],
  ['inst-diresa-aya', '/tablero'],
];

const esCelular = (nombre: string) => nombre.endsWith('-360');

/**
 * Controles que miden menos de lo debido (FR-019): botones, campos y enlaces con forma de botón o de
 * la barra, 44 × 44 px; dentro de tablas, 24 × 24 px. Los enlaces de texto (migas, «Ver procesos»)
 * piden 24 px de alto (WCAG 2.5.8); los que van dentro de un párrafo quedan exentos («en línea»).
 */
async function controlesChicos(page: Page): Promise<string[]> {
  return page.evaluate(() => {
    const malos: string[] = [];
    const sel = 'button, [role="button"], a[href], input:not([type="hidden"]), select, textarea, [role="tab"]';
    for (const el of document.querySelectorAll<HTMLElement>(sel)) {
      const r = el.getBoundingClientRect();
      if (r.width === 0 || r.height === 0) continue;
      const cs = getComputedStyle(el);
      if (cs.visibility === 'hidden' || el.closest('[aria-hidden="true"], [hidden]')) continue;
      if (el.matches('a') && el.closest('p, li > span, td, dd') && !el.closest('nav')) continue;
      if (el.matches('input[type="checkbox"], input[type="radio"]')) continue;
      if (el.id === 'contenido' || el.matches('a[href="#contenido"]')) continue;
      const enlaceTexto = el.matches('a') && !/boton/i.test(el.className) && !el.closest('nav[aria-label="Secciones"]');
      // Controles secundarios (FR-019, 2026-12-15): dentro de tablas, el número de pendientes del menú
      // y los botones de densidad piden 24 × 24 px; el resto, 44 × 44 px.
      const secundario = el.closest('table, [aria-label="Densidad de la tabla"]') || el.matches('a[title^="Ir a lo pendiente"]');
      const minimo = secundario ? 24 : 44;
      const malo = enlaceTexto ? Math.round(r.height) < 24 : Math.round(r.width) < minimo || Math.round(r.height) < minimo;
      if (malo) {
        const nombre = el.getAttribute('aria-label') ?? el.textContent?.trim().slice(0, 30) ?? el.tagName;
        malos.push(`${el.tagName.toLowerCase()} «${nombre}» ${Math.round(r.width)}×${Math.round(r.height)}`);
      }
    }
    return malos;
  });
}

test.describe('pantallas de 001 en cada ancho', () => {
  test.beforeEach(async ({ page }) => {
    test.skip(!(await apiDisponible(page)), 'necesita el servidor de pruebas (Docker)');
  });

  for (const [usuario, ruta] of PANTALLAS) {
    test(`${ruta} de ${usuario}: sin desplazamiento horizontal y controles tocables`, async ({ page }) => {
      await abrir(page, usuario, ruta);
      await sinAnimaciones(page);
      expect(await sobranteHorizontal(page), `desplazamiento horizontal en ${ruta}`).toBeLessThanOrEqual(1);
      expect(await controlesChicos(page), `controles chicos en ${ruta}`).toEqual([]);
    });
  }

  test('el detalle de un proceso no se desplaza de lado', async ({ page }) => {
    await abrir(page, 'admin1', '/procesos');
    await page.getByRole('table').getByRole('link').first().click();
    // 002 (FR-023a): el detalle abre en el paso en curso.
    await expect(page).toHaveURL(/\/procesos\/[^/]+\/paso\/\d$/);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
    await sinAnimaciones(page);
    expect(await sobranteHorizontal(page)).toBeLessThanOrEqual(1);
  });
});

test.describe('barra lateral según el dispositivo', () => {
  test.beforeEach(async ({ page }) => {
    test.skip(!(await apiDisponible(page)), 'necesita el servidor de pruebas (Docker)');
  });

  test('en celular es un menú que se abre con un botón y se cierra al elegir', async ({ page }, info) => {
    test.skip(!esCelular(info.project.name), 'solo en 360 px');
    await abrir(page, 'admin1', '/tablero');
    const menu = page.getByRole('complementary', { name: 'Menú principal' });
    const boton = page.getByRole('button', { name: 'Abrir menú' });
    await expect(menu).toBeHidden();
    await expect(boton).toHaveAttribute('aria-expanded', 'false');
    await boton.click();
    await expect(menu).toBeVisible();
    await expect(page.getByRole('button', { name: 'Cerrar menú' }).first()).toHaveAttribute('aria-expanded', 'true');
    await menu.getByRole('link', { name: 'Procesos', exact: true }).click();
    await expect(page).toHaveURL(/\/procesos$/);
    await expect(menu).toBeHidden();
    await expect(boton).toBeFocused();
    // El estado del menú de celular no se guarda (T067).
    expect(await page.evaluate(() => localStorage.getItem('serums.barra'))).toBeNull();
  });

  test('en celular el menú se cierra con Escape y devuelve el foco', async ({ page }, info) => {
    test.skip(!esCelular(info.project.name), 'solo en 360 px');
    await abrir(page, 'admin1', '/tablero');
    const boton = page.getByRole('button', { name: 'Abrir menú' });
    await boton.click();
    await expect(page.getByRole('complementary', { name: 'Menú principal' })).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(page.getByRole('complementary', { name: 'Menú principal' })).toBeHidden();
    await expect(boton).toBeFocused();
  });

  test('en celular horizontal se usa el diseño de celular', async ({ page }, info) => {
    test.skip(!esCelular(info.project.name), 'solo en 360 px');
    await page.setViewportSize({ width: 780, height: 360 });
    await abrir(page, 'admin1', '/tablero');
    await expect(page.getByRole('button', { name: 'Abrir menú' })).toBeVisible();
    await expect(page.getByRole('complementary', { name: 'Menú principal' })).toBeHidden();
    expect(await sobranteHorizontal(page)).toBeLessThanOrEqual(1);
  });

  test('en tableta la barra empieza contraída', async ({ page }, info) => {
    test.skip(esCelular(info.project.name), 'solo en el proyecto de escritorio');
    await page.setViewportSize({ width: 1024, height: 768 });
    await abrir(page, 'admin1', '/tablero');
    const menu = page.getByRole('complementary', { name: 'Menú principal' });
    await expect(menu).toBeVisible();
    await expect(menu.getByRole('button', { name: 'Desplegar menú' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Abrir menú' })).toHaveCount(0);
    expect(await sobranteHorizontal(page)).toBeLessThanOrEqual(1);
  });

  test('en escritorio la barra empieza desplegada', async ({ page }, info) => {
    test.skip(esCelular(info.project.name), 'solo en el proyecto de escritorio');
    await abrir(page, 'admin1', '/tablero');
    const menu = page.getByRole('complementary', { name: 'Menú principal' });
    await expect(menu.getByRole('button', { name: 'Contraer menú' })).toBeVisible();
  });
});

test.describe('tabla ancha en celular', () => {
  test('se desplaza dentro de su caja, no la página', async ({ page }, info) => {
    test.skip(!esCelular(info.project.name), 'solo en 360 px');
    await page.goto('/diseno');
    const caja = page.getByRole('region', { name: /Plazas sintéticas/ });
    await expect(caja).toBeVisible();
    await expect(caja).toHaveAttribute('tabindex', '0');
    expect(await sobranteHorizontal(page)).toBeLessThanOrEqual(1);
  });
});
