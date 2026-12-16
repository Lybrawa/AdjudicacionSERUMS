import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { axe } from 'vitest-axe';
import { Boton, BotonEnlace } from '../../../src/diseno';
import css from '../../../src/diseno/Boton.module.css?raw';
import { conRutas, tieneEstados } from './apoyo-diseno';

describe('Boton (FR-004, FR-019)', () => {
  it('es un <button> nativo de tipo button que llama a onClick', async () => {
    const alPulsar = vi.fn();
    const { container } = render(<Boton onClick={alPulsar}>Guardar</Boton>);
    const b = screen.getByRole('button', { name: 'Guardar' });
    expect(b).toHaveAttribute('type', 'button');
    expect(b.dataset.variante).toBe('primario');
    await userEvent.click(b);
    expect(alPulsar).toHaveBeenCalledOnce();
    expect(await axe(container)).toHaveNoViolations();
  });

  it.each(['primario', 'secundario', 'peligro', 'fantasma'] as const)('variante %s', (v) => {
    render(<Boton variante={v}>Acción</Boton>);
    expect(screen.getByRole('button').dataset.variante).toBe(v);
  });

  it('cargando: aria-busy, deshabilitado y anuncia que procesa', async () => {
    const alPulsar = vi.fn();
    render(
      <Boton cargando onClick={alPulsar} icono="check">
        Aprobar
      </Boton>,
    );
    const b = screen.getByRole('button', { name: /Aprobar/ });
    expect(b).toHaveAttribute('aria-busy', 'true');
    expect(b).toBeDisabled();
    expect(b).toHaveTextContent('Procesando');
    await userEvent.click(b);
    expect(alPulsar).not.toHaveBeenCalled();
  });

  it('solo con ícono necesita etiqueta accesible', () => {
    render(<Boton icono="cerrar" etiqueta="Cerrar" variante="fantasma" />);
    expect(screen.getByRole('button', { name: 'Cerrar' })).toBeInTheDocument();
  });

  it('respeta type="submit" y tamaño grande', () => {
    render(
      <Boton type="submit" tamano="grande">
        Enviar
      </Boton>,
    );
    const b = screen.getByRole('button');
    expect(b).toHaveAttribute('type', 'submit');
    expect(b.dataset.tamano).toBe('grande');
  });

  it('su CSS mide al menos 44 × 44 px y define los estados', () => {
    expect(css).toMatch(/min-height:\s*var\(--toque\)/);
    expect(css).toMatch(/min-width:\s*var\(--toque\)/);
    tieneEstados(css);
  });
});

describe('BotonEnlace', () => {
  it('navega con la apariencia de botón', async () => {
    const { container } = conRutas(
      <BotonEnlace a="/procesos" variante="secundario" icono="derecha">
        Ver procesos
      </BotonEnlace>,
    );
    const a = screen.getByRole('link', { name: 'Ver procesos' });
    expect(a).toHaveAttribute('href', '/procesos');
    expect(a.dataset.variante).toBe('secundario');
    expect(await axe(container)).toHaveNoViolations();
  });

  it('con href usa un enlace normal (por ejemplo, al inicio de sesión)', () => {
    render(<BotonEnlace href="/api/v1/auth/login">Iniciar sesión</BotonEnlace>);
    expect(screen.getByRole('link', { name: 'Iniciar sesión' })).toHaveAttribute(
      'href',
      '/api/v1/auth/login',
    );
  });
});
