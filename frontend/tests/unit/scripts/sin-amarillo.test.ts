import { describe, expect, it } from 'vitest';
import {
  analizarColores,
  contraste,
  leerTemas,
  revisarPares,
} from '../../../scripts/sin-amarillo.mjs';
import tokens from '../../../src/diseno/tokens.css?raw';

describe('sin-amarillo.mjs (R-11, RI-012, SC-002)', () => {
  it('calcula el contraste WCAG', () => {
    expect(contraste('#000000', '#ffffff')).toBeCloseTo(21, 0);
    expect(contraste('#ffffff', '#ffffff')).toBeCloseTo(1, 5);
  });

  it('rechaza amarillo y ámbar (tono 35°–70°, saturación > 25 %)', () => {
    const errores = analizarColores(
      'a { color: #ffbf47; background: #7a4b00; border-color: rgb(255 220 0 / 50%); }',
      'x.css',
    );
    expect(errores).toHaveLength(3);
    expect(errores[0]).toMatch(/x\.css.*#ffbf47/);
  });

  it('acepta azules, rojos, verdes y grises, y los amarillos casi grises', () => {
    expect(
      analizarColores(
        'a { color: #2b62d6; b: #930e22; c: #2f6a45; d: #8a96a8; e: #a8a49a; }',
        'x.css',
      ),
    ).toEqual([]);
  });

  it('rechaza un par texto/fondo bajo el mínimo del tema', () => {
    const css = `:root, :root[data-tema='claro'] { --texto: #999999; --sup: #ffffff; }`;
    const temas = leerTemas(css);
    const errores = revisarPares(temas, [{ texto: '--texto', fondo: '--sup', minimo: 4.5 }]);
    expect(errores[0]).toMatch(/claro: --texto sobre --sup/);
  });

  it('en alto contraste exige 7:1 al texto', () => {
    const css = `:root[data-tema='alto'] { --texto: #949494; --sup: #000000; }`;
    const errores = revisarPares(leerTemas(css), [
      { texto: '--texto', fondo: '--sup', minimo: 4.5, minimoAlto: 7 },
    ]);
    expect(errores).toHaveLength(1);
  });

  it('compone colores translúcidos sobre su respaldo antes de medir', () => {
    const css = `:root[data-tema='claro'] { --texto: #0d1a2e; --vidrio: rgb(255 255 255 / 62%); --respaldo-fondo: #c9d9e6; }`;
    const errores = revisarPares(leerTemas(css), [
      { texto: '--texto', fondo: '--vidrio', sobre: '--respaldo-fondo', minimo: 4.5 },
    ]);
    expect(errores).toEqual([]);
  });

  it('el tokens.css real pasa todas las verificaciones', () => {
    expect(analizarColores(tokens, 'tokens.css')).toEqual([]);
    expect(revisarPares(leerTemas(tokens))).toEqual([]);
  });
});
