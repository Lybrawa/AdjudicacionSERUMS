import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, renderHook } from '@testing-library/react';
import {
  CLAVES,
  almacen,
  reiniciarPreferencias,
  temaDelDispositivo,
  usePreferencias,
} from '../../../src/diseno/preferencias';

/** Simula window.matchMedia con las consultas que deben dar verdadero y permite cambiarlas. */
function simularMedios(activas: string[] = []) {
  const oyentes = new Set<() => void>();
  const estado = new Set(activas);
  vi.stubGlobal(
    'matchMedia',
    vi.fn((q: string) => ({
      get matches() {
        return estado.has(q);
      },
      media: q,
      addEventListener: (_: string, f: () => void) => oyentes.add(f),
      removeEventListener: (_: string, f: () => void) => oyentes.delete(f),
    })),
  );
  return {
    cambiar(nuevas: string[]) {
      estado.clear();
      nuevas.forEach((n) => estado.add(n));
      oyentes.forEach((f) => f());
    },
  };
}

const html = () => document.documentElement;

describe('usePreferencias (contracts/preferencias.md)', () => {
  beforeEach(() => {
    localStorage.clear();
    html().removeAttribute('data-tema');
    html().removeAttribute('data-tema-elegido');
    html().removeAttribute('data-densidad');
    reiniciarPreferencias();
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('usa las claves del prototipo aprobado', () => {
    expect(CLAVES).toEqual({
      tema: 'serums.tema',
      densidad: 'serums.densidad',
      barra: 'serums.barra',
      pausaFondo: 'serums.fondo-pausa',
      porPagina: 'serums.por-pagina',
    });
  });

  it('sin elección sigue al dispositivo: alto contraste primero, luego oscuro, si no claro', () => {
    simularMedios(['(prefers-contrast: more)', '(prefers-color-scheme: dark)']);
    expect(temaDelDispositivo()).toBe('alto');
    simularMedios(['(prefers-color-scheme: dark)']);
    expect(temaDelDispositivo()).toBe('oscuro');
    simularMedios([]);
    expect(temaDelDispositivo()).toBe('claro');
  });

  it('valores por defecto y atributos en <html>', () => {
    simularMedios([]);
    const { result } = renderHook(() => usePreferencias());
    expect(result.current).toMatchObject({
      tema: 'claro',
      temaElegido: false,
      densidad: 'comoda',
      barra: 'desplegada',
      pausaFondo: false,
    });
    expect(html().dataset.tema).toBe('claro');
    expect(html().dataset.densidad).toBe('comoda');
    expect(html().hasAttribute('data-tema-elegido')).toBe(false);
  });

  it('guarda cada elección en localStorage y la aplica a <html>', () => {
    simularMedios([]);
    const { result } = renderHook(() => usePreferencias());
    act(() => result.current.elegirTema('alto'));
    act(() => result.current.elegirDensidad('compacta'));
    act(() => result.current.elegirBarra('contraida'));
    act(() => result.current.elegirPausaFondo(true));
    expect(localStorage.getItem('serums.tema')).toBe('alto');
    expect(localStorage.getItem('serums.densidad')).toBe('compacta');
    expect(localStorage.getItem('serums.barra')).toBe('contraida');
    expect(localStorage.getItem('serums.fondo-pausa')).toBe('1');
    expect(html().dataset.tema).toBe('alto');
    expect(html().hasAttribute('data-tema-elegido')).toBe(true);
    expect(html().dataset.densidad).toBe('compacta');
    act(() => result.current.elegirPausaFondo(false));
    expect(localStorage.getItem('serums.fondo-pausa')).toBeNull();
  });

  it('lee lo guardado e ignora valores que no están en la tabla', () => {
    simularMedios(['(prefers-color-scheme: dark)']);
    localStorage.setItem('serums.tema', 'amarillo');
    localStorage.setItem('serums.densidad', 'enorme');
    localStorage.setItem('serums.barra', 'contraida');
    localStorage.setItem('serums.fondo-pausa', '1');
    reiniciarPreferencias();
    const { result } = renderHook(() => usePreferencias());
    expect(result.current.tema).toBe('oscuro');
    expect(result.current.temaElegido).toBe(false);
    expect(result.current.densidad).toBe('comoda');
    expect(result.current.barra).toBe('contraida');
    expect(result.current.pausaFondo).toBe(true);
  });

  it('sin elección cambia de tema en vivo cuando cambia el dispositivo; con elección, no', () => {
    const medios = simularMedios([]);
    const { result } = renderHook(() => usePreferencias());
    act(() => medios.cambiar(['(prefers-color-scheme: dark)']));
    expect(result.current.tema).toBe('oscuro');
    expect(html().dataset.tema).toBe('oscuro');
    act(() => result.current.elegirTema('claro'));
    act(() => medios.cambiar(['(prefers-contrast: more)']));
    expect(result.current.tema).toBe('claro');
  });

  it('volver a «según el dispositivo» borra la elección', () => {
    simularMedios(['(prefers-color-scheme: dark)']);
    const { result } = renderHook(() => usePreferencias());
    act(() => result.current.elegirTema('claro'));
    act(() => result.current.elegirTema(null));
    expect(localStorage.getItem('serums.tema')).toBeNull();
    expect(result.current).toMatchObject({ tema: 'oscuro', temaElegido: false });
    expect(html().hasAttribute('data-tema-elegido')).toBe(false);
  });

  it('si localStorage falla, trabaja en memoria sin lanzar errores', () => {
    simularMedios([]);
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('bloqueado');
    });
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('bloqueado');
    });
    vi.spyOn(Storage.prototype, 'removeItem').mockImplementation(() => {
      throw new Error('bloqueado');
    });
    reiniciarPreferencias();
    const { result } = renderHook(() => usePreferencias());
    act(() => result.current.elegirTema('oscuro'));
    act(() => result.current.elegirPausaFondo(true));
    act(() => result.current.elegirPausaFondo(false));
    expect(result.current.tema).toBe('oscuro');
    expect(almacen.leer('serums.tema')).toBe('oscuro');
  });

  it('sin matchMedia (navegador antiguo) usa el tema claro', () => {
    vi.stubGlobal('matchMedia', undefined);
    expect(temaDelDispositivo()).toBe('claro');
    const { result } = renderHook(() => usePreferencias());
    expect(result.current.tema).toBe('claro');
  });
});
