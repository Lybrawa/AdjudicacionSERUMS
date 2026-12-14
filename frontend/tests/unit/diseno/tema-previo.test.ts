import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import codigo from '../../../public/tema-previo.js?raw';

// public/tema-previo.js corre en <head> antes de pintar (R-05). Se evalúa tal cual.
const ejecutar = () => new Function(codigo)();
const html = () => document.documentElement;

function medios(activas: string[]) {
  vi.stubGlobal('matchMedia', (q: string) => ({ matches: activas.includes(q) }));
}

describe('tema-previo.js', () => {
  beforeEach(() => {
    localStorage.clear();
    for (const a of ['data-tema', 'data-tema-elegido', 'data-densidad']) html().removeAttribute(a);
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('usa el tema elegido y lo marca como elegido', () => {
    medios(['(prefers-color-scheme: dark)']);
    localStorage.setItem('serums.tema', 'alto');
    localStorage.setItem('serums.densidad', 'compacta');
    ejecutar();
    expect(html().dataset.tema).toBe('alto');
    expect(html().hasAttribute('data-tema-elegido')).toBe(true);
    expect(html().dataset.densidad).toBe('compacta');
  });

  it('sin elección sigue al dispositivo', () => {
    medios(['(prefers-color-scheme: dark)']);
    ejecutar();
    expect(html().dataset.tema).toBe('oscuro');
    expect(html().hasAttribute('data-tema-elegido')).toBe(false);
    expect(html().dataset.densidad).toBe('comoda');
    medios(['(prefers-contrast: more)']);
    ejecutar();
    expect(html().dataset.tema).toBe('alto');
  });

  it('con un valor corrupto, ignora la elección', () => {
    medios([]);
    localStorage.setItem('serums.tema', '<script>');
    ejecutar();
    expect(html().dataset.tema).toBe('claro');
    expect(html().hasAttribute('data-tema-elegido')).toBe(false);
  });

  it('con localStorage bloqueado y sin matchMedia, deja el tema claro', () => {
    vi.stubGlobal('matchMedia', undefined);
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('bloqueado');
    });
    ejecutar();
    expect(html().dataset.tema).toBe('claro');
    expect(html().dataset.densidad).toBe('comoda');
  });
});
