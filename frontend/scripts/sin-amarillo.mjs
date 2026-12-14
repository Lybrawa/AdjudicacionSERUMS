#!/usr/bin/env node
/**
 * Verificación de colores del sistema de diseño (R-11, RI-012, SC-002, SC-004).
 *
 * 1. Ningún color de tokens.css ni del tema de Keycloak tiene tono amarillo o ámbar: tono entre
 *    35° y 70° con saturación mayor a 25 %.
 * 2. Los pares texto/fondo del contrato (contracts/tokens.md) cumplen el contraste mínimo en cada
 *    tema: 4,5:1 (texto) o 3:1 (bordes y foco) en claro y oscuro; 7:1 y 4,5:1 en alto contraste.
 *
 * Uso: node scripts/sin-amarillo.mjs   (sale con código 1 si hay hallazgos)
 */
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const COLOR = /#[0-9a-f]{3,8}\b|rgba?\([^)]*\)/gi;

/** Convierte un color CSS (#hex, rgb() o rgba(), con comas o espacios) a [r, g, b, a] (0–255, 0–1). */
export function aRgb(texto) {
  const t = texto.trim().toLowerCase();
  if (t.startsWith('#')) {
    let h = t.slice(1);
    if (h.length === 3 || h.length === 4) h = [...h].map((c) => c + c).join('');
    const n = (i) => parseInt(h.slice(i, i + 2), 16);
    return [n(0), n(2), n(4), h.length === 8 ? n(6) / 255 : 1];
  }
  const m = t.match(/rgba?\(([^)]*)\)/);
  if (!m) return null;
  const partes = m[1].split(/[\s,/]+/).filter(Boolean);
  const canal = (p) => (p.endsWith('%') ? (parseFloat(p) * 255) / 100 : parseFloat(p));
  const alfa = partes[3] === undefined ? 1 : partes[3].endsWith('%') ? parseFloat(partes[3]) / 100 : parseFloat(partes[3]);
  return [canal(partes[0]), canal(partes[1]), canal(partes[2]), alfa];
}

/** Tono (0–360) y saturación (0–1) en HSL. */
export function aHsl([r, g, b]) {
  const [R, G, B] = [r / 255, g / 255, b / 255];
  const max = Math.max(R, G, B);
  const min = Math.min(R, G, B);
  const l = (max + min) / 2;
  const d = max - min;
  if (d === 0) return { h: 0, s: 0, l };
  const s = d / (1 - Math.abs(2 * l - 1));
  let h;
  if (max === R) h = ((G - B) / d) % 6;
  else if (max === G) h = (B - R) / d + 2;
  else h = (R - G) / d + 4;
  return { h: (h * 60 + 360) % 360, s, l };
}

/** Lista de hallazgos «archivo: color» para cada amarillo o ámbar del texto CSS. */
export function analizarColores(css, archivo) {
  const errores = [];
  for (const m of css.replace(/\/\*[\s\S]*?\*\//g, '').matchAll(COLOR)) {
    const rgb = aRgb(m[0]);
    if (!rgb || rgb[3] === 0) continue;
    const { h, s } = aHsl(rgb);
    if (h >= 35 && h <= 70 && s > 0.25) {
      errores.push(`${archivo}: ${m[0]} es amarillo o ámbar (tono ${h.toFixed(0)}°, saturación ${(s * 100).toFixed(0)} %).`);
    }
  }
  return errores;
}

function luminancia([r, g, b]) {
  const c = (v) => {
    const x = v / 255;
    return x <= 0.03928 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * c(r) + 0.7152 * c(g) + 0.0722 * c(b);
}

/** Contraste WCAG entre dos colores opacos. */
export function contraste(a, b) {
  const la = luminancia(typeof a === 'string' ? aRgb(a) : a);
  const lb = luminancia(typeof b === 'string' ? aRgb(b) : b);
  return (Math.max(la, lb) + 0.05) / (Math.min(la, lb) + 0.05);
}

/** Pinta un color translúcido sobre otro opaco. */
function componer(arriba, abajo) {
  const a = arriba[3];
  return [0, 1, 2].map((i) => arriba[i] * a + abajo[i] * (1 - a)).concat(1);
}

/** Lee los bloques `:root[data-tema='…']` y devuelve { tema: { '--token': 'valor' } }. */
export function leerTemas(css) {
  const temas = {};
  const limpio = css.replace(/\/\*[\s\S]*?\*\//g, '');
  for (const m of limpio.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
    const selector = m[1];
    const t = selector.match(/data-tema=['"](\w+)['"]/);
    if (!t || /@media|@supports/.test(selector)) continue;
    const vars = (temas[t[1]] ??= {});
    for (const d of m[2].matchAll(/(--[\w-]+)\s*:\s*([^;]+);/g)) vars[d[1]] = d[2].trim();
  }
  return temas;
}

/** Pares del contrato (contracts/tokens.md, «Pares de contraste verificados»). */
export const PARES = [
  { texto: '--texto', fondo: '--sup', minimo: 4.5, minimoAlto: 7 },
  { texto: '--texto-2', fondo: '--sup', minimo: 4.5, minimoAlto: 7 },
  { texto: '--texto', fondo: '--vidrio', sobre: '--respaldo-fondo', minimo: 4.5, minimoAlto: 7 },
  { texto: '--texto', fondo: '--vidrio-acceso', sobre: '--respaldo-fondo', minimo: 4.5, minimoAlto: 7 },
  { texto: '--sobre-prim', fondo: '--prim', minimo: 4.5, minimoAlto: 7 },
  { texto: '--sobre-prim-hover', fondo: '--prim-hover', minimo: 4.5, minimoAlto: 7 },
  { texto: '--acento', fondo: '--sup', minimo: 4.5, minimoAlto: 7 },
  { texto: '--az-suave', fondo: '--az-fondo', sobre: '--sup', minimo: 4.5, minimoAlto: 7 },
  { texto: '--az', fondo: '--az-fondo', sobre: '--sup', minimo: 4.5, minimoAlto: 7 },
  { texto: '--blanco', fondo: '--contador', minimo: 4.5, minimoAlto: 7 },
  { texto: '--blanco', fondo: '--azul-solido', minimo: 4.5, minimoAlto: 7 },
  { texto: '--blanco', fondo: '--verde-solido', minimo: 4.5, minimoAlto: 7 },
  { texto: '--blanco', fondo: '--gris-solido', minimo: 4.5, minimoAlto: 7 },
  { texto: '--blanco', fondo: '--rojo', minimo: 4.5, minimoAlto: 7 },
  { texto: '--blanco', fondo: '--rojo-hover', minimo: 4.5, minimoAlto: 7 },
  { texto: '--error', fondo: '--error-fondo', minimo: 4.5, minimoAlto: 7 },
  { texto: '--error', fondo: '--sup', minimo: 4.5, minimoAlto: 7 },
  { texto: '--exito', fondo: '--exito-fondo', minimo: 4.5, minimoAlto: 7 },
  { texto: '--info', fondo: '--info-fondo', minimo: 4.5, minimoAlto: 7 },
  { texto: '--sobre-barra', fondo: '--barra', minimo: 4.5, minimoAlto: 7 },
  { texto: '--sobre-barra-2', fondo: '--barra', minimo: 4.5, minimoAlto: 7 },
  { texto: '--borde', fondo: '--sup', minimo: 3, minimoAlto: 4.5 },
  { texto: '--foco', fondo: '--sup', minimo: 3, minimoAlto: 4.5 },
  { texto: '--foco', fondo: '--vidrio', sobre: '--respaldo-fondo', minimo: 3, minimoAlto: 4.5 },
];

const FIJOS = { '--blanco': '#fff' };

/** Revisa los pares en cada tema; devuelve los que no llegan al mínimo. */
export function revisarPares(temas, pares = PARES) {
  const errores = [];
  for (const [tema, vars] of Object.entries(temas)) {
    const valor = (n) => vars[n] ?? FIJOS[n] ?? temas.claro?.[n];
    for (const p of pares) {
      const [vt, vf] = [valor(p.texto), valor(p.fondo)];
      if (!vt || !vf || /gradient|var\(/.test(vt + vf)) continue;
      let fondo = aRgb(vf);
      if (fondo[3] < 1) {
        const base = aRgb(valor(p.sobre ?? '--sup') ?? '#fff');
        fondo = componer(fondo, base);
      }
      let texto = aRgb(vt);
      if (texto[3] < 1) texto = componer(texto, fondo);
      const c = contraste(texto, fondo);
      const minimo = tema === 'alto' ? (p.minimoAlto ?? p.minimo) : p.minimo;
      if (c < minimo) {
        errores.push(`${tema}: ${p.texto} sobre ${p.fondo} tiene ${c.toFixed(2)}:1; el mínimo es ${minimo}:1.`);
      }
    }
  }
  return errores;
}

function archivosCss(dir) {
  if (!existsSync(dir)) return [];
  return readdirSync(dir, { withFileTypes: true }).flatMap((e) =>
    e.isDirectory() ? archivosCss(path.join(dir, e.name)) : e.name.endsWith('.css') ? [path.join(dir, e.name)] : [],
  );
}

function principal() {
  const raiz = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
  const tokens = path.join(raiz, 'src/diseno/tokens.css');
  const css = [tokens, ...archivosCss(path.join(raiz, 'src')).filter((f) => f !== tokens), ...archivosCss(path.join(raiz, '../deploy/keycloak/temas'))];
  const errores = css.flatMap((f) => analizarColores(readFileSync(f, 'utf8'), path.relative(raiz, f)));
  errores.push(...revisarPares(leerTemas(readFileSync(tokens, 'utf8'))));
  if (errores.length) {
    console.error(`sin-amarillo: ${errores.length} hallazgo(s)\n- ${errores.join('\n- ')}`);
    process.exit(1);
  }
  console.log(`sin-amarillo: ${css.length} archivo(s) CSS sin amarillo ni ámbar; contrastes de tokens.css en regla.`);
}

if (process.argv[1] && fileURLToPath(import.meta.url) === path.resolve(process.argv[1])) principal();
