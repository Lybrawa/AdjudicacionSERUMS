import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { axe } from 'vitest-axe';
import { SelectorTema } from '../../../src/app/SelectorTema';
import { Aviso, Boton, Dialogo, RegionViva, SubirArchivo, Tabla } from '../../../src/diseno';
import { reiniciarPreferencias } from '../../../src/diseno/preferencias';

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
      act(() => oyentes.forEach((f) => f()));
    },
  };
}

const html = () => document.documentElement;

beforeEach(() => {
  localStorage.clear();
  html().removeAttribute('data-tema');
  html().removeAttribute('data-tema-elegido');
  reiniciarPreferencias();
});
afterEach(() => {
  vi.unstubAllGlobals();
  reiniciarPreferencias();
});

const boton = (nombre: string | RegExp) => screen.getByRole('button', { name: nombre });

describe('SelectorTema (T059, T127, US3)', () => {
  it('sol/luna alterna claro y oscuro, alto contraste va aparte, y se guarda serums.tema; axe sin fallas', async () => {
    simularMedios();
    const { container } = render(<SelectorTema />);
    expect(html().dataset.tema).toBe('claro');
    await userEvent.click(boton('Cambiar a tema oscuro'));
    expect(html().dataset.tema).toBe('oscuro');
    expect(localStorage.getItem('serums.tema')).toBe('oscuro');
    expect(boton('Cambiar a tema claro')).toBeInTheDocument();
    await userEvent.click(boton('Activar el alto contraste'));
    expect(html().dataset.tema).toBe('alto');
    expect(boton('Quitar el alto contraste')).toHaveAttribute('aria-pressed', 'true');
    // En alto contraste no hay video, así que tampoco botón de pausa.
    expect(screen.queryByRole('button', { name: /animación del fondo/ })).not.toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
    await userEvent.click(boton('Quitar el alto contraste'));
    expect(html().dataset.tema).toBe('claro');
  });

  it('el botón de pausa detiene y reanuda el fondo y lo recuerda', async () => {
    simularMedios();
    render(<SelectorTema />);
    await userEvent.click(boton('Pausar la animación del fondo'));
    expect(localStorage.getItem('serums.fondo-pausa')).toBe('1');
    expect(boton('Reproducir la animación del fondo')).toHaveAttribute('aria-pressed', 'true');
    await userEvent.click(boton('Reproducir la animación del fondo'));
    expect(localStorage.getItem('serums.fondo-pausa')).toBeNull();
  });

  it('con View Transitions revela el tema en un círculo desde el botón; con menos movimiento cambia de golpe', async () => {
    simularMedios();
    const animate = vi.fn();
    html().animate = animate;
    const startViewTransition = vi.fn((f: () => void) => {
      f();
      return { ready: Promise.resolve() };
    });
    Object.assign(document, { startViewTransition });
    render(<SelectorTema />);
    await userEvent.click(boton('Cambiar a tema oscuro'));
    expect(startViewTransition).toHaveBeenCalledTimes(1);
    expect(html().dataset.tema).toBe('oscuro');
    await vi.waitFor(() => expect(animate).toHaveBeenCalledTimes(1));
    const [marcos, opciones] = animate.mock.calls[0];
    expect(marcos.clipPath[0]).toMatch(/^circle\(0px at /);
    expect(opciones).toMatchObject({
      duration: 1100,
      pseudoElement: '::view-transition-new(root)',
    });

    simularMedios(['(prefers-reduced-motion: reduce)']);
    await userEvent.click(boton('Cambiar a tema claro'));
    expect(startViewTransition).toHaveBeenCalledTimes(1);
    expect(html().dataset.tema).toBe('claro');
    delete (document as { startViewTransition?: unknown }).startViewTransition;
  });

  it('sin elección sigue al dispositivo en vivo', () => {
    const medios = simularMedios(['(prefers-color-scheme: dark)']);
    reiniciarPreferencias();
    render(<SelectorTema />);
    expect(html().dataset.tema).toBe('oscuro');
    expect(boton('Cambiar a tema claro')).toBeInTheDocument();
    medios.cambiar(['(prefers-contrast: more)']);
    expect(html().dataset.tema).toBe('alto');
  });

  it('cambiar de tema deja abierto el diálogo y sigue la carga de archivo elegida', async () => {
    simularMedios();
    const alElegir = vi.fn();
    function Pantalla() {
      const [abierto, setAbierto] = useState(true);
      return (
        <>
          <SelectorTema />
          <SubirArchivo etiqueta="Archivo de la oferta" alElegir={alElegir} />
          <Dialogo
            titulo="Confirmar"
            abierto={abierto}
            alCerrar={() => setAbierto(false)}
            acciones={<Boton>Aceptar</Boton>}
          >
            <p>¿Seguro?</p>
          </Dialogo>
        </>
      );
    }
    render(<Pantalla />);
    await userEvent.upload(
      screen.getByLabelText('Archivo de la oferta'),
      new File(['a'], 'oferta.csv', { type: 'text/csv' }),
    );
    // El selector queda bajo el diálogo modal: se cambia el tema como lo haría el atajo del sistema.
    const dialogo = screen.getByRole('dialog', { name: 'Confirmar' });
    act(() => {
      localStorage.setItem('serums.tema', 'oscuro');
    });
    await userEvent.click(boton('Cambiar a tema oscuro')).catch(() => {});
    expect(dialogo).toHaveAttribute('open');
    expect(screen.getByText('Archivo elegido: oferta.csv · 1 B')).toBeInTheDocument();
    expect(alElegir).toHaveBeenCalledTimes(1);
  });
});

describe('Región aria-live común (T064, FR-016)', () => {
  it('ordenar una tabla y un aviso nuevo se anuncian por la región del armazón', async () => {
    simularMedios();
    function Pantalla() {
      const [guardado, setGuardado] = useState(false);
      return (
        <>
          <Tabla
            titulo="Plazas"
            columnas={[{ titulo: 'Código', celda: (f: string) => f, ordenable: (f: string) => f }]}
            filas={['B', 'A']}
            clave={(f) => f}
          />
          <Boton onClick={() => setGuardado(true)}>Guardar</Boton>
          {guardado && (
            <Aviso tono="exito" vivo>
              Configuración guardada.
            </Aviso>
          )}
          <RegionViva />
        </>
      );
    }
    render(<Pantalla />);
    const region = document.getElementById('region-viva')!;
    await userEvent.click(
      within(screen.getByRole('columnheader', { name: /Código/ })).getByRole('button'),
    );
    await vi.waitFor(() =>
      expect(region).toHaveTextContent('Ordenado por Código, de menor a mayor.'),
    );
    await userEvent.click(screen.getByRole('button', { name: 'Guardar' }));
    await vi.waitFor(() => expect(region).toHaveTextContent('Configuración guardada.'));
    // El aviso no repite el anuncio con su propio rol.
    expect(document.querySelector('[data-tono="exito"]')).not.toHaveAttribute('role');
  });

  it('los errores van a la región de alerta', async () => {
    render(<RegionViva />);
    render(
      <Aviso tono="error" vivo>
        No se pudo guardar.
      </Aviso>,
    );
    await vi.waitFor(() =>
      expect(document.getElementById('region-alerta')).toHaveTextContent('No se pudo guardar.'),
    );
  });
});

describe('colores forzados', () => {
  it('forced-colors: active del dispositivo da alto', () => {
    simularMedios(['(forced-colors: active)']);
    reiniciarPreferencias();
    render(<SelectorTema />);
    expect(html().dataset.tema).toBe('alto');
  });
});
