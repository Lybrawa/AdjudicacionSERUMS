import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';
import { axe } from 'vitest-axe';
import { Boton, Logo, Tarjeta, TarjetaCifra } from '../../../src/diseno';
import cssLogo from '../../../src/diseno/Logo.module.css?raw';
import cssTarjeta from '../../../src/diseno/Tarjeta.module.css?raw';
import { conRutas } from './apoyo-diseno';

describe('Tarjeta', () => {
  it('es una sección con nombre, acciones y contenido', async () => {
    const { container } = render(
      <Tarjeta titulo="Mis procesos" acciones={<Boton variante="secundario">Ver todos</Boton>}>
        <p>Contenido</p>
      </Tarjeta>,
    );
    const s = screen.getByRole('region', { name: 'Mis procesos' });
    expect(s).toHaveTextContent('Contenido');
    expect(screen.getByRole('heading', { level: 2, name: 'Mis procesos' })).toBeInTheDocument();
    expect(s.dataset.vidrio).toBe('false');
    expect(await axe(container)).toHaveNoViolations();
  });

  it('vidrio opcional, nivel de título y sin título', () => {
    const { rerender, container } = render(
      <Tarjeta titulo="Por aprobar" vidrio nivel={3}>
        x
      </Tarjeta>,
    );
    expect(screen.getByRole('heading', { level: 3 })).toBeInTheDocument();
    expect(container.querySelector('section')!.dataset.vidrio).toBe('true');
    rerender(<Tarjeta>Solo contenido</Tarjeta>);
    expect(container.querySelector('section')).not.toHaveAttribute('aria-labelledby');
    expect(cssTarjeta).toMatch(/backdrop-filter:\s*var\(--vidrio-desenfoque\)/);
  });
});

describe('TarjetaCifra', () => {
  it('cifra grande con enlace descriptivo', async () => {
    const { container } = conRutas(
      <TarjetaCifra titulo="Cargas con errores" valor={3} tono="error" enlace="/cargas" />,
    );
    const enlace = screen.getByRole('link', { name: 'Cargas con errores: 3' });
    expect(enlace).toHaveAttribute('href', '/cargas');
    expect(enlace.dataset.tono).toBe('error');
    expect(await axe(container)).toHaveNoViolations();
  });

  it('sin valor muestra «No disponible»', () => {
    conRutas(
      <TarjetaCifra titulo="Esperan aprobación" valor={null} tono="acento" enlace="/procesos" />,
    );
    expect(
      screen.getByRole('link', { name: 'Esperan aprobación: No disponible' }),
    ).toBeInTheDocument();
  });
});

describe('Logo (RI-014)', () => {
  it('logo SIGAP con el nombre completo como texto alternativo', async () => {
    const { container } = render(<Logo />);
    expect(screen.getByText('SIGAP')).toBeInTheDocument();
    expect(
      screen.getByText('Sistema Integrado de Gestión y Adjudicación de Plazas', { exact: false }),
    ).toHaveClass('solo-lector');
    expect(container.querySelector('svg')).toHaveAttribute('aria-hidden', 'true');
    expect(await axe(container)).toHaveNoViolations();
  });

  it('variante carga dibuja el trazo y se anuncia como estado', () => {
    render(<Logo variante="carga" />);
    const s = screen.getByRole('status');
    expect(s).toHaveAttribute('aria-busy', 'true');
    expect(s.dataset.variante).toBe('carga');
  });

  it('blanco en oscuro y azul marino en claro, por herencia de color', () => {
    expect(cssLogo).toMatch(/currentColor|currentcolor/);
    expect(cssLogo).toMatch(/data-tema='oscuro'/);
  });
});
