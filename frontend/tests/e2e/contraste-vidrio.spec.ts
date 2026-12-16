import { expect, test, type Page } from '@playwright/test';
import { abrir, apiDisponible, sinAnimaciones } from './apoyo';

/**
 * T098 (FR-003a, SC-002): el texto, los bordes de los campos y el foco que van sobre el vidrio
 * mantienen el contraste con el fondo en su peor momento. axe no mide sobre una foto o un video
 * (deja esos casos como «incompletos»), así que se mide como lo vería una persona: se congela el
 * video del fondo en su fotograma más claro y en el más oscuro, y también sin video ni foto (color
 * de respaldo); se toma la captura sin el texto y se compara su color con el píxel más
 * desfavorable de la caja que ocupaba. En alto contraste no hay video ni vidrio.
 */

type Fondo = 'claro' | 'oscuro' | 'respaldo';

interface Medida {
  que: string;
  contraste: number;
  minimo: number;
}

// El acceso es la página de Keycloak (tema «sigap»): como en acceso.spec.ts, corre solo si ACCESO_WEB
// apunta a la web conectada al Keycloak local.
const ACCESO = process.env.ACCESO_WEB;

test.beforeEach(async ({ page }, info) => {
  test.skip(info.project.name.startsWith('alto'), 'en alto contraste no hay video ni vidrio');
  if (info.title.startsWith('acceso')) test.skip(!ACCESO, 'Requiere ACCESO_WEB con la web conectada al Keycloak local');
  else test.skip(!(await apiDisponible(page)), 'necesita el servidor de pruebas (Docker)');
});

/** Deja el video del fondo quieto en su fotograma más claro u oscuro (muestrea 24 fotogramas). */
async function congelarVideo(page: Page, fondo: 'claro' | 'oscuro') {
  const t = await page.evaluate(async (buscado) => {
    const v = document.querySelector('video');
    if (!v) return null;
    if (v.readyState < 1) await new Promise((r) => v.addEventListener('loadedmetadata', r, { once: true }));
    v.pause();
    const c = document.createElement('canvas');
    c.width = 64;
    c.height = 36;
    const g = c.getContext('2d', { willReadFrequently: true })!;
    const ir = (s: number) =>
      new Promise<void>((r) => {
        v.addEventListener('seeked', () => r(), { once: true });
        v.currentTime = s;
      });
    let mejor = { s: 0, l: buscado === 'claro' ? -1 : 2 };
    for (let i = 0; i < 24; i++) {
      const s = (v.duration * i) / 24;
      await ir(s);
      g.drawImage(v, 0, 0, c.width, c.height);
      const d = g.getImageData(0, 0, c.width, c.height).data;
      let suma = 0;
      for (let j = 0; j < d.length; j += 4) suma += 0.2126 * d[j] + 0.7152 * d[j + 1] + 0.0722 * d[j + 2];
      const l = suma / (d.length / 4) / 255;
      if (buscado === 'claro' ? l > mejor.l : l < mejor.l) mejor = { s, l };
    }
    await ir(mejor.s);
    return mejor.s;
  }, fondo);
  expect(t, 'la página no tiene video de fondo').not.toBeNull();
}

/** Contraste del texto que va directo sobre el vidrio, del borde de los campos y del foco. */
async function medir(page: Page): Promise<Medida[]> {
  await sinAnimaciones(page);
  const alto = await page.evaluate(() => document.documentElement.scrollHeight);
  const ancho = page.viewportSize()!.width;
  await page.setViewportSize({ width: ancho, height: Math.min(alto, 4000) });

  // Los campos se miden en reposo (el acceso enfoca «Usuario» al abrir); el foco se mide aparte.
  await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
  const objetivos = await page.evaluate(() => {
    const transparente = (c: string) => c === 'rgba(0, 0, 0, 0)' || c === 'transparent';
    const vidrios = [...document.querySelectorAll<HTMLElement>('body *')].filter((e) => {
      const f = getComputedStyle(e).backdropFilter;
      return f && f !== 'none';
    });
    // `otro`: un segundo color que también marca el límite (el relleno del campo): vale el mejor de los dos.
    const textos: { que: string; color: string; otro?: string; x: number; y: number; w: number; h: number; minimo: number }[] = [];
    for (const v of vidrios) {
      const tw = document.createTreeWalker(v, NodeFilter.SHOW_TEXT);
      let n: Node | null;
      while ((n = tw.nextNode())) {
        const e = n.parentElement!;
        if (!n.textContent?.trim()) continue;
        // Solo el texto que se ve y cuyo fondo es el vidrio: no el de botones, insignias o campos con
        // fondo propio, ni el que es solo para lectores de pantalla (recortado a 1 px).
        let a: HTMLElement | null = e;
        let propio = false;
        while (a && a !== v) {
          const ca = getComputedStyle(a);
          const soloLector = ca.position === 'absolute' && (parseFloat(ca.width) <= 1 || ca.clip === 'rect(0px, 0px, 0px, 0px)');
          if (soloLector || !transparente(ca.backgroundColor)) {
            propio = true;
            break;
          }
          a = a.parentElement;
        }
        if (propio) continue;
        const cs = getComputedStyle(e);
        if (cs.visibility === 'hidden' || Number(cs.opacity) === 0) continue;
        const rg = document.createRange();
        rg.selectNodeContents(n);
        const r = rg.getBoundingClientRect();
        if (r.width < 2 || r.height < 2 || r.x < 0 || r.right > innerWidth + 1) continue;
        const fs = parseFloat(cs.fontSize);
        const grande = fs >= 24 || (fs >= 18.66 && Number(cs.fontWeight) >= 700);
        textos.push({ que: `texto «${n.textContent.trim().slice(0, 40)}»`, color: cs.color, x: r.x, y: r.y + scrollY, w: r.width, h: r.height, minimo: grande ? 3 : 4.5 });
      }
      // Bordes de los campos sobre el vidrio (WCAG 1.4.11: 3:1): una franja de 1 px bajo el campo.
      for (const c of v.querySelectorAll<HTMLElement>('input:not([type=hidden]), select, textarea')) {
        const r = c.getBoundingClientRect();
        if (r.width < 2) continue;
        const cs = getComputedStyle(c);
        if (transparente(cs.borderBottomColor) || cs.borderBottomStyle === 'none') continue;
        const relleno = transparente(cs.backgroundColor) ? undefined : cs.backgroundColor;
        textos.push({ que: `límite del campo ${c.getAttribute("aria-label") ?? c.id ?? c.tagName} (borde ${cs.borderBottomColor}, relleno ${cs.backgroundColor})`, color: cs.borderBottomColor, otro: relleno, x: r.x, y: r.bottom + scrollY, w: r.width, h: 2, minimo: 3 });
      }
    }
    return textos;
  });

  // Foco: el primer enlace o botón sobre el vidrio, enfocado con el teclado; su anillo contra el fondo.
  const anillo = await page.evaluate(() => {
    // El primer enlace o botón visible sobre un vidrio (en celular el menú lateral está cerrado).
    const visible = (e: HTMLElement) => {
      const r = e.getBoundingClientRect();
      return r.width > 0 && r.height > 0 && r.x >= 0 && r.right <= innerWidth && getComputedStyle(e).visibility !== 'hidden';
    };
    const vidrios = [...document.querySelectorAll<HTMLElement>('body *')].filter((e) => getComputedStyle(e).backdropFilter !== 'none' && visible(e));
    const e = vidrios.flatMap((v) => [...v.querySelectorAll<HTMLElement>('a[href], button')]).find(visible);
    if (!e) return null;
    e.focus({ focusVisible: true } as FocusOptions);
    const cs = getComputedStyle(e);
    const r = e.getBoundingClientRect();
    const off = parseFloat(cs.outlineOffset) || 0;
    const w = parseFloat(cs.outlineWidth) || 0;
    if (cs.outlineStyle === 'none' || w === 0) return { que: 'foco (sin anillo)', color: 'rgb(0, 0, 0)', x: 0, y: 0, w: 0, h: 0, minimo: 3 };
    // El borde inferior del anillo, en la mitad central: en un botón redondo las esquinas de la caja
    // no son anillo.
    const nombre = (e.getAttribute('aria-label') ?? e.textContent ?? '').trim().slice(0, 30);
    return { que: `foco de «${nombre}»`, color: cs.outlineColor, x: r.x + r.width / 4, y: r.bottom + off + scrollY, w: r.width / 2, h: Math.max(1, w), minimo: 3 };
  });
  if (anillo) objetivos.push(anillo);
  expect(objetivos.length, 'no se encontró texto sobre el vidrio').toBeGreaterThan(0);

  // Captura del fondo sin texto, sin íconos y sin anillo de foco.
  await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
  await page.addStyleTag({
    content:
      '* { color: transparent !important; text-shadow: none !important; caret-color: transparent !important; outline: none !important; } svg { visibility: hidden !important; } input, select, textarea { border-color: transparent !important; }',
  });
  await page.waitForTimeout(150);
  const bruto = await page.screenshot({ fullPage: true });
  if (process.env.CONTRASTE_DEPURAR) {
    const { writeFileSync } = await import('node:fs');
    writeFileSync(`${process.env.CONTRASTE_DEPURAR}/captura.png`, bruto);
    writeFileSync(`${process.env.CONTRASTE_DEPURAR}/objetivos.json`, JSON.stringify(objetivos, null, 1));
  }
  const captura = bruto.toString('base64');

  return page.evaluate(
    async ([b64, objetivos]) => {
      const img = new Image();
      img.src = `data:image/png;base64,${b64}`;
      await img.decode();
      const c = document.createElement('canvas');
      c.width = img.width;
      c.height = img.height;
      const g = c.getContext('2d', { willReadFrequently: true })!;
      g.drawImage(img, 0, 0);
      const f = (v: number) => {
        const s = v / 255;
        return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
      };
      const L = (r: number, gg: number, b: number) => 0.2126 * f(r) + 0.7152 * f(gg) + 0.0722 * f(b);
      const salida: { que: string; contraste: number; minimo: number }[] = [];
      for (const o of objetivos) {
        if (o.w === 0) {
          salida.push({ que: o.que, contraste: 0, minimo: o.minimo });
          continue;
        }
        const lum = (color: string) => {
          const m = color.match(/[\d.]+/g)!.map(Number);
          return L(m[0], m[1], m[2]);
        };
        const lt = lum(o.color);
        const x = Math.max(0, Math.round(o.x));
        const y = Math.max(0, Math.round(o.y));
        const w = Math.min(Math.round(o.w), c.width - x);
        const h = Math.min(Math.max(1, Math.round(o.h)), c.height - y);
        if (w < 1 || h < 1) continue;
        const d = g.getImageData(x, y, w, h).data;
        const ls: number[] = [];
        for (let i = 0; i < d.length; i += 4) ls.push(L(d[i], d[i + 1], d[i + 2]));
        ls.sort((a, b) => a - b);
        // El fondo más desfavorable (2 % de los píxeles, para no contar el borde suavizado).
        // Texto oscuro: el peor fondo es el más oscuro; texto claro: el más claro.
        const peor = (l: number) => (l < 0.3 ? ls[Math.floor(ls.length * 0.02)] : ls[Math.floor(ls.length * 0.98)]);
        const fondo = peor(lt);
        const razon = (l: number, bg: number) => (Math.max(l, bg) + 0.05) / (Math.min(l, bg) + 0.05);
        let cr = razon(lt, fondo);
        if (o.otro) {
          // El relleno contra el fondo más desfavorable para él.
          const lo = lum(o.otro);
          cr = Math.max(cr, razon(lo, peor(lo)));
        }
        salida.push({ que: o.que, contraste: Math.round(cr * 100) / 100, minimo: o.minimo });
      }
      return salida;
    },
    [captura, objetivos] as const,
  );
}

const PANTALLAS = [
  { nombre: 'acceso', usuario: null, ruta: `${ACCESO}/api/v1/auth/login` },
  { nombre: 'tablero', usuario: 'admin1', ruta: '/tablero' },
  { nombre: 'procesos', usuario: 'admin1', ruta: '/procesos' },
] as const;

for (const p of PANTALLAS) {
  for (const fondo of ['claro', 'oscuro', 'respaldo'] as Fondo[]) {
    test(`${p.nombre}: contraste sobre el vidrio con el fondo ${fondo === 'respaldo' ? 'de respaldo (sin video ni foto)' : `en su fotograma más ${fondo}`}`, async ({ page }, info) => {
      // Keycloak está en otro origen: el tema del proyecto se fija también allí.
      const tema = info.project.name.split('-')[0];
      await page.addInitScript((t) => localStorage.setItem('serums.tema', t), tema);
      // Sin video ni foto: queda el color de respaldo del fondo.
      if (fondo === 'respaldo') await page.route(/\.(mp4|webp|jpe?g)(\?.*)?$/, (r) => r.abort());
      if (p.usuario) await abrir(page, p.usuario, p.ruta);
      else {
        await page.goto(p.ruta);
        await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
      }
      if (fondo !== 'respaldo') await congelarVideo(page, fondo);
      const medidas = await medir(page);
      const fallas = medidas.filter((m) => m.contraste < m.minimo).map((m) => `${m.que}: ${m.contraste}:1 (mínimo ${m.minimo}:1)`);
      expect(fallas, `contraste insuficiente sobre el vidrio en ${p.nombre}`).toEqual([]);
    });
  }
}
