import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, fireEvent, render, renderHook } from '@testing-library/react';
import { FondoVideo } from '../../../src/diseno';
import { reiniciarPreferencias, usePreferencias } from '../../../src/diseno/preferencias';

const prefs = () => renderHook(() => usePreferencias()).result.current;

function simularMedios(activas: string[] = []) {
  vi.stubGlobal('matchMedia', (q: string) => ({
    matches: activas.includes(q),
    media: q,
    addEventListener: () => {},
    removeEventListener: () => {},
  }));
}

beforeEach(() => {
  localStorage.clear();
  reiniciarPreferencias();
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  reiniciarPreferencias();
});

describe('FondoVideo (T091, T093)', () => {
  it('es decorativo, usa el bucle del tema con su póster y cambia de video sin desmontarse', () => {
    simularMedios();
    const play = vi.spyOn(HTMLMediaElement.prototype, 'play');
    const { container } = render(<FondoVideo escena="personal" />);
    const video = container.querySelector('video')!;
    expect(video).toHaveAttribute('aria-hidden', 'true');
    expect(video).toHaveAttribute('src', '/medios/personal-dia.mp4');
    expect(video).toHaveAttribute('poster', '/medios/personal-dia.webp');
    expect(play).toHaveBeenCalled();
    {
      const p = prefs();
      act(() => p.elegirTema('oscuro'));
    }
    expect(container.querySelector('video')).toBe(video);
    expect(video).toHaveAttribute('src', '/medios/personal-noche.mp4');
  });

  it('el acceso usa su póster grande', () => {
    simularMedios();
    const { container } = render(<FondoVideo escena="acceso" />);
    expect(container.querySelector('video')).toHaveAttribute(
      'poster',
      '/medios/acceso-dia-1920.webp',
    );
  });

  it('se pausa con serums.fondo-pausa=1 y con menos movimiento; no hay video en alto contraste', () => {
    simularMedios();
    const pause = vi.spyOn(HTMLMediaElement.prototype, 'pause');
    const { container } = render(<FondoVideo escena="personal" />);
    {
      const p = prefs();
      act(() => p.elegirPausaFondo(true));
    }
    expect(pause).toHaveBeenCalledTimes(1);
    expect(localStorage.getItem('serums.fondo-pausa')).toBe('1');
    {
      const p = prefs();
      act(() => p.elegirTema('alto'));
    }
    expect(container.querySelector('video')).toBeNull();

    simularMedios(['(prefers-reduced-motion: reduce)']);
    localStorage.clear();
    reiniciarPreferencias();
    const otro = render(<FondoVideo escena="personal" />);
    expect(otro.container.querySelector('video')).not.toHaveAttribute('autoplay');
    expect(pause).toHaveBeenCalledTimes(2);
  });

  it('si el video falla se quita y queda el fondo de respaldo; vuelve a intentar con el otro tema', () => {
    simularMedios();
    const { container } = render(<FondoVideo escena="personal" />);
    fireEvent.error(container.querySelector('video')!);
    expect(container.querySelector('video')).toBeNull();
    {
      const p = prefs();
      act(() => p.elegirTema('oscuro'));
    }
    expect(container.querySelector('video')).toHaveAttribute('src', '/medios/personal-noche.mp4');
  });
});
