import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { axe } from 'vitest-axe';
import { Lista } from '../../../src/diseno';
import css from '../../../src/diseno/Lista.module.css?raw';
import { tieneEstados } from './apoyo-diseno';

const OPCIONES = [
  ['', 'Todas las profesiones'],
  ['MED', 'Medicina'],
  ['ENF', 'Enfermería'],
  ['OBS', 'Obstetricia'],
  ['ODO', 'Odontología'],
] as const;

function Controlada({
  alCambiar = () => {},
  ...resto
}: {
  alCambiar?: (v: string) => void;
  activo?: boolean;
  nombre?: string;
}) {
  const [valor, setValor] = useState('');
  return (
    <Lista
      etiqueta="Profesión"
      opciones={OPCIONES}
      valor={valor}
      alCambiar={(v) => {
        setValor(v);
        alCambiar(v);
      }}
      {...resto}
    />
  );
}

describe('Lista: «select-only combobox» de APG (R-08)', () => {
  it('muestra el valor y abre la lista con Enter; axe sin fallas', async () => {
    const { container } = render(<Controlada />);
    const combo = screen.getByRole('combobox', { name: 'Profesión' });
    expect(combo).toHaveTextContent('Todas las profesiones');
    expect(combo).toHaveAttribute('aria-expanded', 'false');
    combo.focus();
    await userEvent.keyboard('{Enter}');
    expect(combo).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getAllByRole('option')).toHaveLength(5);
    expect(await axe(container)).toHaveNoViolations();
  });

  it('flechas, Inicio y Fin mueven la opción activa; Enter elige y cierra', async () => {
    const alCambiar = vi.fn();
    render(<Controlada alCambiar={alCambiar} />);
    const combo = screen.getByRole('combobox');
    combo.focus();
    await userEvent.keyboard('{ArrowDown}');
    expect(combo).toHaveAttribute('aria-expanded', 'true');
    await userEvent.keyboard('{ArrowDown}');
    expect(combo.getAttribute('aria-activedescendant')).toBe(
      screen.getByRole('option', { name: 'Medicina' }).id,
    );
    await userEvent.keyboard('{End}');
    expect(combo.getAttribute('aria-activedescendant')).toBe(
      screen.getByRole('option', { name: 'Odontología' }).id,
    );
    await userEvent.keyboard('{Home}{ArrowDown}{ArrowDown}{ArrowUp}{Enter}');
    expect(alCambiar).toHaveBeenLastCalledWith('MED');
    expect(combo).toHaveAttribute('aria-expanded', 'false');
    expect(combo).toHaveTextContent('Medicina');
  });

  it('escribir busca por la primera letra; Esc cierra sin cambiar', async () => {
    const alCambiar = vi.fn();
    render(<Controlada alCambiar={alCambiar} />);
    const combo = screen.getByRole('combobox');
    combo.focus();
    await userEvent.keyboard('o');
    expect(combo).toHaveAttribute('aria-expanded', 'true');
    expect(combo.getAttribute('aria-activedescendant')).toBe(
      screen.getByRole('option', { name: 'Obstetricia' }).id,
    );
    await userEvent.keyboard('o');
    expect(combo.getAttribute('aria-activedescendant')).toBe(
      screen.getByRole('option', { name: 'Odontología' }).id,
    );
    await userEvent.keyboard('{Escape}');
    expect(combo).toHaveAttribute('aria-expanded', 'false');
    expect(alCambiar).not.toHaveBeenCalled();
  });

  it('con el puntero: abrir, elegir y cerrar al salir', async () => {
    const alCambiar = vi.fn();
    render(
      <>
        <Controlada alCambiar={alCambiar} />
        <button type="button">Otro</button>
      </>,
    );
    await userEvent.click(screen.getByRole('combobox'));
    await userEvent.click(screen.getByRole('option', { name: 'Enfermería' }));
    expect(alCambiar).toHaveBeenCalledWith('ENF');
    await userEvent.click(screen.getByRole('combobox'));
    await userEvent.click(screen.getByRole('button', { name: 'Otro' }));
    expect(screen.getByRole('combobox')).toHaveAttribute('aria-expanded', 'false');
  });

  it('activo marca el filtro con texto además del color (RI-012)', () => {
    render(<Controlada activo />);
    const combo = screen.getByRole('combobox');
    expect(combo.dataset.activo).toBe('true');
    expect(combo).toHaveAccessibleName('Profesión (filtro activo)');
  });

  it('con nombre incluye un <select> oculto para enviar formularios', () => {
    const { container } = render(<Controlada nombre="profesion" />);
    const select = container.querySelector('select[name="profesion"]');
    expect(select).not.toBeNull();
    expect(select).toHaveAttribute('aria-hidden', 'true');
    expect(select).toHaveAttribute('tabindex', '-1');
  });

  it('su CSS define los estados y el área táctil', () => {
    expect(css).toMatch(/min-height:\s*var\(--toque\)/);
    tieneEstados(css, [':hover', ':focus-visible', ':active', '[aria-disabled']);
  });
});
