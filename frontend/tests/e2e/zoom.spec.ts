import { expect, test, type Page } from '@playwright/test';
import { abrir, apiDisponible, sinAnimaciones, sobranteHorizontal } from './apoyo';

// T066 (US4, FR-014, FR-018): zoom al 200 % y al 400 % sobre 1 280 × 800 px, y espaciado de texto
// aumentado (WCAG 1.4.4, 1.4.10 y 1.4.12). El zoom del navegador equivale a una vista más chica en
// píxeles CSS: 200 % = 640 × 400 y 400 % = 320 × 200. Corre solo en los proyectos de escritorio.

const RUTAS = ['/tablero', '/procesos', '/oferta', '/cargas'];

/** Espaciado de texto de WCAG 1.4.12, aplicado sobre todo el documento. */
const ESPACIADO = `* { line-height: 1.5 !important; letter-spacing: 0.12em !important; word-spacing: 0.16em !important; }
p { margin-bottom: 2em !important; }`;

/** Textos que quedan cortados: el contenido no cabe y la caja lo esconde. */
async function textoCortado(page: Page): Promise<string[]> {
  return page.evaluate(() => {
    const malos: string[] = [];
    for (const el of document.querySelectorAll<HTMLElement>('button, a[href], h1, h2, h3, label, th, p')) {
      const r = el.getBoundingClientRect();
      if (r.width === 0 || r.height === 0 || el.closest('[aria-hidden="true"], [hidden]')) continue;
      const cs = getComputedStyle(el);
      const oculta = cs.overflowX !== 'visible' || cs.overflowY !== 'visible';
      // Un recorte con puntos suspensivos y el texto completo a mano (título o nombre) no pierde nada.
      if (cs.textOverflow === 'ellipsis' && (el.title || el.getAttribute('aria-label'))) continue;
      if (oculta && (el.scrollWidth > el.clientWidth + 1 || el.scrollHeight > el.clientHeight + 1)) {
        malos.push(`${el.tagName.toLowerCase()} «${el.textContent?.trim().slice(0, 30)}»`);
      }
    }
    return malos;
  });
}

test.describe('zoom y espaciado de texto', () => {
  test.beforeEach(async ({ page }, info) => {
    test.skip(info.project.name.endsWith('-360'), 'solo en los proyectos de escritorio');
    test.skip(!(await apiDisponible(page)), 'necesita el servidor de pruebas (Docker)');
  });

  for (const [zoom, vista] of [
    ['200 %', { width: 640, height: 400 }],
    ['400 %', { width: 320, height: 200 }],
  ] as const) {
    for (const ruta of RUTAS) {
      test(`${ruta} con zoom al ${zoom}: sin desplazamiento de lado y con el menú a mano`, async ({ page }) => {
        await page.setViewportSize(vista);
        await abrir(page, 'admin1', ruta);
        await sinAnimaciones(page);
        expect(await sobranteHorizontal(page), `desplazamiento horizontal en ${ruta}`).toBeLessThanOrEqual(1);
        // Ninguna función se pierde: las secciones siguen al alcance desde el menú.
        await page.getByRole('button', { name: 'Abrir menú' }).click();
        await expect(page.getByRole('complementary', { name: 'Menú principal' }).getByRole('link', { name: 'Auditoría' })).toBeVisible();
      });
    }
  }

  for (const ruta of RUTAS) {
    test(`${ruta} con espaciado de texto aumentado: nada se corta ni se desborda`, async ({ page }) => {
      await abrir(page, 'admin1', ruta);
      await page.addStyleTag({ content: ESPACIADO });
      await sinAnimaciones(page);
      expect(await sobranteHorizontal(page)).toBeLessThanOrEqual(1);
      expect(await textoCortado(page), `texto cortado en ${ruta}`).toEqual([]);
    });
  }
});
