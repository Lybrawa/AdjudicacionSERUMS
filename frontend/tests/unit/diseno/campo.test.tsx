import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { axe } from 'vitest-axe';
import { Campo, Casilla } from '../../../src/diseno';
import cssCampo from '../../../src/diseno/Campo.module.css?raw';
import cssCasilla from '../../../src/diseno/Casilla.module.css?raw';
import { tieneEstados } from './apoyo-diseno';

describe('Campo (FR-004)', () => {
  it('asocia etiqueta, ayuda y error, y marca aria-invalid', async () => {
    const { container } = render(
      <Campo
        etiqueta="Nombre del proceso"
        ayuda="Por ejemplo, 2026-II"
        error="Escriba el nombre."
        required
        value=""
        onChange={() => {}}
      />,
    );
    const input = screen.getByLabelText('Nombre del proceso (obligatorio)');
    expect(input).toHaveAttribute('aria-invalid', 'true');
    expect(input).toHaveAccessibleDescription('Por ejemplo, 2026-II Escriba el nombre.');
    expect(screen.getByText('Escriba el nombre.')).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it('sin error no marca aria-invalid; acepta escribir', async () => {
    function Controlado() {
      const [v, setV] = useState('');
      return <Campo etiqueta="Motivo" value={v} onChange={(e) => setV(e.target.value)} />;
    }
    render(<Controlado />);
    const input = screen.getByLabelText('Motivo');
    expect(input).not.toHaveAttribute('aria-invalid');
    await userEvent.type(input, 'Cambio de cronograma');
    expect(input).toHaveValue('Cambio de cronograma');
  });

  it('multilínea usa <textarea> con las mismas asociaciones', async () => {
    const alCambiar = vi.fn();
    render(
      <Campo
        etiqueta="Observaciones"
        multilinea
        ayuda="Máximo 500 caracteres"
        value=""
        onChange={alCambiar}
      />,
    );
    const t = screen.getByLabelText('Observaciones');
    expect(t.tagName).toBe('TEXTAREA');
    expect(t).toHaveAccessibleDescription('Máximo 500 caracteres');
    await userEvent.type(t, 'x');
    expect(alCambiar).toHaveBeenCalled();
  });

  it('permite pegar y no bloquea gestores de contraseñas (WCAG 3.3.8)', () => {
    render(<Campo etiqueta="Contraseña" type="password" autoComplete="current-password" />);
    const input = screen.getByLabelText('Contraseña');
    expect(input).toHaveAttribute('autocomplete', 'current-password');
    expect(input).not.toHaveAttribute('onpaste');
  });

  it('su CSS mide 44 px de alto y define los estados', () => {
    expect(cssCampo).toMatch(/min-height:\s*var\(--toque\)/);
    tieneEstados(cssCampo);
  });
});

describe('Casilla', () => {
  it('es un checkbox nativo con etiqueta', async () => {
    const alCambiar = vi.fn();
    const { container } = render(
      <Casilla etiqueta="Solo con errores" marcada={false} alCambiar={alCambiar} />,
    );
    const c = screen.getByRole('checkbox', { name: 'Solo con errores' });
    await userEvent.click(c);
    expect(alCambiar).toHaveBeenCalledWith(true);
    expect(await axe(container)).toHaveNoViolations();
  });

  it('deshabilitada no cambia', async () => {
    const alCambiar = vi.fn();
    render(<Casilla etiqueta="Bloqueada" marcada alCambiar={alCambiar} deshabilitada />);
    const c = screen.getByRole('checkbox', { name: 'Bloqueada' });
    expect(c).toBeChecked();
    expect(c).toBeDisabled();
    await userEvent.click(c);
    expect(alCambiar).not.toHaveBeenCalled();
  });

  it('su CSS define los estados y el área táctil', () => {
    expect(cssCasilla).toMatch(/min-height:\s*var\(--toque\)/);
    tieneEstados(cssCasilla);
  });
});
