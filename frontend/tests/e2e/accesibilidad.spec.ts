import { expect, test } from '@playwright/test';
import { abrir, apiDisponible, sinAnimaciones, sinViolaciones } from './apoyo';

// T060 (US3, FR-016, SC-002): corre en claro, oscuro y alto, a 1 280 y 360 px.

test.describe('sistema de diseño (sin sesión)', () => {
  test('axe 0 fallas A/AA tras las animaciones', async ({ page }) => {
    await page.goto('/diseno');
    await expect(page.getByRole('heading', { level: 1, name: 'Sistema de diseño' })).toBeVisible();
    await sinAnimaciones(page);
    await sinViolaciones(page, 'sistema de diseño');
  });

  test('el foco se ve y no queda tapado', async ({ page }) => {
    await page.goto('/diseno');
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
    for (let i = 0; i < 12; i++) {
      await page.keyboard.press('Tab');
      const info = await page.evaluate(() => {
        const el = document.activeElement as HTMLElement | null;
        if (!el || el === document.body) return null;
        const r = el.getBoundingClientRect();
        const cs = getComputedStyle(el);
        const encima = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
        return {
          anillo: cs.outlineStyle !== 'none' && parseFloat(cs.outlineWidth) >= 2,
          visible: r.width > 0 && r.height > 0,
          libre: !encima || el.contains(encima) || encima.contains(el),
        };
      });
      if (!info) continue;
      expect(info.visible).toBe(true);
      expect(info.anillo).toBe(true);
      expect(info.libre).toBe(true);
    }
  });

  test('ordenar la tabla se anuncia por aria-live', async ({ page }) => {
    await page.goto('/diseno');
    const tabla = page.getByRole('table', { name: /Plazas sintéticas/ });
    await tabla.getByRole('columnheader').first().getByRole('button').click();
    await expect(page.locator('[aria-live="polite"]').filter({ hasText: /^Ordenado por / })).toHaveCount(1);
  });
});

test.describe('armazón y tableros (servidor de pruebas)', () => {
  test.beforeEach(async ({ page }) => {
    test.skip(!(await apiDisponible(page)), 'necesita el servidor de pruebas (Docker)');
  });

  for (const usuario of ['admin1', 'aprobador1', 'inst-diresa-aya', 'auditor1']) {
    test(`tablero de ${usuario}: axe 0 fallas`, async ({ page }) => {
      await abrir(page, usuario, '/tablero');
      await sinAnimaciones(page);
      await sinViolaciones(page, `tablero de ${usuario}`);
    });
  }

  test('«Saltar al contenido» lleva el foco a #contenido', async ({ page }) => {
    await abrir(page, 'admin1', '/tablero');
    await page.keyboard.press('Tab');
    const saltar = page.getByRole('link', { name: 'Saltar al contenido' });
    await expect(saltar).toBeFocused();
    await page.keyboard.press('Enter');
    await expect(page.locator('#contenido')).toBeFocused();
  });

  test('las regiones aria-live del armazón existen desde la carga', async ({ page }) => {
    await abrir(page, 'admin1', '/tablero');
    await expect(page.locator('#region-viva[aria-live="polite"]')).toHaveCount(1);
    await expect(page.locator('#region-alerta[aria-live="assertive"]')).toHaveCount(1);
  });
});
