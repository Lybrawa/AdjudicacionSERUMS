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

async function elegir(nombre: string) {
  await userEvent.click(screen.getByRole('button', { name: /^Tema:/ }));
  await userEvent.click(screen.getByRole('menuitemradio', { name: nombre }));
}

describe('SelectorTema (T059, US3)', () => {
  it('cambia data-tema y guarda serums.tema; axe sin fallas', async () => {
    simularMedios();
    const { container } = render(<SelectorTema />);
    expect(screen.getByRole('button', { name: 'Tema: Claro (del dispositivo)' })).toBeInTheDocument();
    await elegir('Oscuro');
    expect(html().dataset.tema).toBe('oscuro');
    expect(localStorage.getItem('serums.tema')).toBe('oscuro');
    expect(screen.getByRole('button', { name: 'Tema: Oscuro' })).toBeInTheDocument();
    await elegir('Alto contraste');
    expect(html().dataset.tema).toBe('alto');
    expect(await axe(container)).toHaveNoViolations();
  });

  it('sin elección sigue al dispositivo en vivo; «Como el dispositivo» vuelve a seguirlo', async () => {
    const medios = simularMedios(['(prefers-color-scheme: dark)']);
    reiniciarPreferencias();
    render(<SelectorTema />);
    expect(html().dataset.tema).toBe('oscuro');
    medios.cambiar(['(prefers-contrast: more)']);
    expect(html().dataset.tema).toBe('alto');
    await elegir('Claro');
    medios.cambiar(['(prefers-color-scheme: dark)']);
    expect(html().dataset.tema).toBe('claro');
    await elegir('Como el dispositivo');
    expect(localStorage.getItem('serums.tema')).toBeNull();
    expect(html().dataset.tema).toBe('oscuro');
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
          <Dialogo titulo="Confirmar" abierto={abierto} alCerrar={() => setAbierto(false)} acciones={<Boton>Aceptar</Boton>}>
            <p>¿Seguro?</p>
          </Dialogo>
        </>
      );
    }
    render(<Pantalla />);
    await userEvent.upload(screen.getByLabelText('Archivo de la oferta'), new File(['a'], 'oferta.csv', { type: 'text/csv' }));
    // El selector queda bajo el diálogo modal: se cambia el tema como lo haría el atajo del sistema.
    const dialogo = screen.getByRole('dialog', { name: 'Confirmar' });
    act(() => {
      localStorage.setItem('serums.tema', 'oscuro');
    });
    await elegir('Oscuro').catch(() => {});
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
          <Tabla titulo="Plazas" columnas={[{ titulo: 'Código', celda: (f: string) => f, ordenable: (f: string) => f }]} filas={['B', 'A']} clave={(f) => f} />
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
    await userEvent.click(within(screen.getByRole('columnheader', { name: /Código/ })).getByRole('button'));
    await vi.waitFor(() => expect(region).toHaveTextContent('Ordenado por Código, de menor a mayor.'));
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
    await vi.waitFor(() => expect(document.getElementById('region-alerta')).toHaveTextContent('No se pudo guardar.'));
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
