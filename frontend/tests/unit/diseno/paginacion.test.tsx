import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { axe } from 'vitest-axe';
import { Paginacion, cifra } from '../../../src/diseno';
import css from '../../../src/diseno/Paginacion.module.css?raw';

describe('Paginacion (FR-021a)', () => {
  it('rango «Filas 26 a 50 de 15 000», botones con nombre y deshabilitados en los bordes', async () => {
    const alCambiar = vi.fn();
    const { container, rerender } = render(
      <Paginacion pagina={2} total={15_000} porPagina={25} alCambiar={alCambiar} />,
    );
    const nav = screen.getByRole('navigation', { name: 'Paginación' });
    expect(nav).toBeInTheDocument();
    expect(screen.getByText('Filas 26 a 50 de 15 000')).toHaveAttribute('aria-live', 'polite');
    expect(screen.getByText('Página 2 de 600')).toBeInTheDocument();
    for (const nombre of [
      'Primera página',
      'Página anterior',
      'Página siguiente',
      'Última página',
    ]) {
      expect(screen.getByRole('button', { name: nombre })).toBeEnabled();
    }
    await userEvent.click(screen.getByRole('button', { name: 'Primera página' }));
    expect(alCambiar).toHaveBeenLastCalledWith(1);
    await userEvent.click(screen.getByRole('button', { name: 'Página anterior' }));
    expect(alCambiar).toHaveBeenLastCalledWith(1);
    await userEvent.click(screen.getByRole('button', { name: 'Página siguiente' }));
    expect(alCambiar).toHaveBeenLastCalledWith(3);
    await userEvent.click(screen.getByRole('button', { name: 'Última página' }));
    expect(alCambiar).toHaveBeenLastCalledWith(600);
    expect(await axe(container)).toHaveNoViolations();

    rerender(<Paginacion pagina={1} total={15_000} porPagina={25} alCambiar={alCambiar} />);
    expect(screen.getByRole('button', { name: 'Primera página' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Página anterior' })).toBeDisabled();
    rerender(<Paginacion pagina={600} total={15_000} porPagina={25} alCambiar={alCambiar} />);
    expect(screen.getByText('Filas 14 976 a 15 000 de 15 000')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Página siguiente' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Última página' })).toBeDisabled();
  });

  it('elige 25, 50 o 100 filas por página', async () => {
    const alCambiarTamano = vi.fn();
    render(
      <Paginacion
        pagina={1}
        total={120}
        porPagina={25}
        alCambiar={() => {}}
        alCambiarTamano={alCambiarTamano}
        etiqueta="Paginación de plazas"
      />,
    );
    expect(screen.getByRole('navigation', { name: 'Paginación de plazas' })).toBeInTheDocument();
    const lista = screen.getByRole('combobox', { name: 'Filas por página' });
    expect([...lista.querySelectorAll('option')].map((o) => o.value)).toEqual(['25', '50', '100']);
    await userEvent.selectOptions(lista, '100');
    expect(alCambiarTamano).toHaveBeenCalledWith(100);
  });

  it('con una sola página y sin selector no se muestra; con selector sí', () => {
    const { container, rerender } = render(
      <Paginacion pagina={1} total={20} porPagina={25} alCambiar={() => {}} />,
    );
    expect(container).toBeEmptyDOMElement();
    rerender(
      <Paginacion
        pagina={1}
        total={30}
        porPagina={50}
        alCambiar={() => {}}
        alCambiarTamano={() => {}}
      />,
    );
    expect(screen.getByText('Filas 1 a 30 de 30')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Página siguiente' })).toBeDisabled();
  });

  it('sin filas dice 0 a 0 y una página fuera de rango se acota', () => {
    const { rerender } = render(
      <Paginacion
        pagina={1}
        total={0}
        porPagina={25}
        alCambiar={() => {}}
        alCambiarTamano={() => {}}
      />,
    );
    expect(screen.getByText('Filas 0 a 0 de 0')).toBeInTheDocument();
    rerender(<Paginacion pagina={9} total={60} porPagina={25} alCambiar={() => {}} />);
    expect(screen.getByText('Filas 51 a 60 de 60')).toBeInTheDocument();
  });

  it('cifras con espacio entre millares y botones de 44 px', () => {
    expect(cifra(15_000)).toBe('15 000');
    expect(cifra(1_234_567)).toBe('1 234 567');
    expect(cifra(999)).toBe('999');
    expect(css).toMatch(/min-height:\s*var\(--toque\)/);
    expect(css).toMatch(/tabular-nums/);
  });
});
