import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';
import { axe } from 'vitest-axe';
import { AvisoPrototipo, Icono } from '../../../src/diseno';

describe('Icono (FR-005, FR-027)', () => {
  it('con etiqueta tiene nombre accesible', async () => {
    const { container } = render(<Icono nombre="alerta" etiqueta="Advertencia" />);
    expect(screen.getByRole('img', { name: 'Advertencia' })).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it('decorativo queda oculto para el lector de pantalla', () => {
    const { container } = render(<Icono nombre="inicio" decorativo />);
    const svg = container.querySelector('svg')!;
    expect(svg).toHaveAttribute('aria-hidden', 'true');
    expect(screen.queryByRole('img')).not.toBeInTheDocument();
  });

  it('acepta un tamaño grande', () => {
    const { container } = render(<Icono nombre="procesos" decorativo tamano="grande" />);
    expect(container.querySelector('svg')).toHaveAttribute('width', '28');
  });
});

describe('AvisoPrototipo (FR-006)', () => {
  it('muestra el aviso fijo y no menciona marcas del Estado', async () => {
    const { container } = render(<AvisoPrototipo />);
    expect(
      screen.getByText('Prototipo académico: no es un servicio oficial del Estado'),
    ).toBeInTheDocument();
    expect(container.textContent).not.toMatch(/MINSA|gob\.pe/);
    expect(await axe(container)).toHaveNoViolations();
  });
});
