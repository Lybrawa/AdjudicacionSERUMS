import { expect, test, type Locator } from '@playwright/test';

// FR-021a, FR-022 (T115, reemplaza T041): 40 000 filas sintéticas en /diseno (solo en desarrollo,
// sin sesión). Cambiar de página, ordenar y filtrar se ven en 200 ms o menos; la página va en la
// dirección, así que recargar y «Atrás» vuelven al mismo lugar.

/** Hace clic dentro de la página y mide hasta el cuadro siguiente al cambio (incluye el pintado). */
function medir(control: Locator) {
  return control.evaluate(async (el) => {
    const inicio = performance.now();
    (el as HTMLElement).click();
    await new Promise((listo) => requestAnimationFrame(() => requestAnimationFrame(listo)));
    return performance.now() - inicio;
  });
}

test.describe('Tabla grande', () => {
  test('40 000 filas: cambiar de página, ordenar y filtrar en 200 ms o menos', async ({ page }) => {
    await page.goto('/diseno?filas=40000');
    const rango = page.getByText(/^Filas \d/);
    await expect(rango).toHaveText('Filas 1 a 25 de 40 000');
    await expect(page.getByRole('table', { name: /Plazas sintéticas/ }).locator('tbody tr')).toHaveCount(25);

    const tiempos: Record<string, number> = {};
    tiempos.siguiente = await medir(page.getByRole('button', { name: 'Página siguiente' }));
    await expect(rango).toHaveText('Filas 26 a 50 de 40 000');
    tiempos.ultima = await medir(page.getByRole('button', { name: 'Última página' }));
    await expect(rango).toHaveText('Filas 39 976 a 40 000 de 40 000');
    tiempos.ordenar = await medir(page.getByRole('columnheader', { name: /Plazas/ }).getByRole('button'));
    await expect(rango).toHaveText('Filas 1 a 25 de 40 000');
    await page.getByRole('combobox', { name: 'Región', exact: true }).click();
    tiempos.filtrar = await medir(page.getByRole('option', { name: 'Cusco' }));
    await expect(rango).toHaveText(/^Filas 1 a 25 de 6\s66[67]$/);

    for (const [accion, ms] of Object.entries(tiempos)) expect(ms, accion).toBeLessThanOrEqual(200);
  });

  test('recargar conserva la página y el tamaño; «Atrás» vuelve a la página anterior', async ({ page }) => {
    await page.goto('/diseno?filas=40000');
    await page.getByRole('combobox', { name: 'Filas por página' }).selectOption('50');
    await page.getByRole('button', { name: 'Página siguiente' }).click();
    await page.getByRole('button', { name: 'Página siguiente' }).click();
    await expect(page).toHaveURL(/pagina=3/);
    const rango = page.getByText(/^Filas \d/);
    await expect(rango).toHaveText('Filas 101 a 150 de 40 000');

    await page.reload();
    await expect(rango).toHaveText('Filas 101 a 150 de 40 000');
    await expect(page.getByRole('combobox', { name: 'Filas por página' })).toHaveValue('50');

    await page.getByRole('button', { name: 'Página siguiente' }).click();
    await expect(rango).toHaveText('Filas 151 a 200 de 40 000');
    await page.goBack();
    await expect(page).toHaveURL(/pagina=3/);
    await expect(rango).toHaveText('Filas 101 a 150 de 40 000');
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
