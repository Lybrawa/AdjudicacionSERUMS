import { expect, test } from '@playwright/test';

// FR-022 (T041): la tabla con 40 000 filas sintéticas se desplaza con fluidez, la cabecera sigue
// a la vista y la densidad elegida persiste. Usa la página /diseno (solo en desarrollo, sin sesión).
test.describe('Tabla grande', () => {
  test('40 000 filas: desplazamiento ≥ 50 cuadros por segundo con la cabecera a la vista', async ({ page }) => {
    await page.goto('/diseno?filas=40000');
    const tabla = page.getByRole('table', { name: /Plazas sintéticas/ });
    await expect(tabla).toHaveAttribute('aria-rowcount', '40001');
    const caja = page.locator('[data-virtual="true"] > div[data-virtual]');

    const cps = await caja.evaluate(async (el) => {
      const duracion = 2000;
      const inicio = performance.now();
      let cuadros = 0;
      await new Promise<void>((listo) => {
        const paso = (t: number) => {
          cuadros++;
          // Desplazamiento rápido de rueda o de dedo: unos 3 000 px por segundo.
          el.scrollTop = ((t - inicio) / 1000) * 3000;
          if (t - inicio < duracion) requestAnimationFrame(paso);
          else listo();
        };
        requestAnimationFrame(paso);
      });
      return (cuadros * 1000) / (performance.now() - inicio);
    });
    expect(cps).toBeGreaterThanOrEqual(50);

    // La cabecera queda pegada arriba de la caja después de desplazar.
    const [arribaCaja, arribaCabecera] = await Promise.all([
      caja.evaluate((el) => el.getBoundingClientRect().top),
      tabla.locator('thead th').first().evaluate((el) => el.getBoundingClientRect().top),
    ]);
    expect(Math.abs(arribaCabecera - arribaCaja)).toBeLessThanOrEqual(1);
    await expect(tabla.locator('thead th').first()).toBeVisible();
  });

  test('la densidad compacta persiste tras recargar', async ({ page }) => {
    await page.goto('/diseno?filas=40000');
    const grupo = page.getByRole('group', { name: 'Densidad de la tabla' });
    await grupo.getByRole('button', { name: 'Compacta' }).click();
    await page.reload();
    await expect(page.getByRole('group', { name: 'Densidad de la tabla' }).getByRole('button', { name: 'Compacta' })).toHaveAttribute('aria-pressed', 'true');
    await expect(page.locator('html')).toHaveAttribute('data-densidad', 'compacta');
  });
});
