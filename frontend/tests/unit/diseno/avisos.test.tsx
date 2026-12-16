import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { axe } from 'vitest-axe';
import { Aviso, Boton, Estado, Insignia, textoEstado } from '../../../src/diseno';
import cssInsignia from '../../../src/diseno/Insignia.module.css?raw';

describe('Aviso', () => {
  it.each([
    ['info', 'Información'],
    ['exito', 'Listo'],
    ['error', 'Error'],
  ] as const)('tono %s lleva ícono con nombre y texto, nunca solo color', async (tono, nombre) => {
    const { container } = render(
      <Aviso tono={tono} titulo="Título">
        Detalle
      </Aviso>,
    );
    expect(screen.getByRole('img', { name: nombre })).toBeInTheDocument();
    expect(screen.getByText('Título')).toBeInTheDocument();
    expect(screen.getByText('Detalle')).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it('vivo: status para info y éxito, alert para error', () => {
    const { rerender } = render(
      <Aviso tono="exito" vivo>
        Guardado
      </Aviso>,
    );
    expect(screen.getByRole('status')).toHaveTextContent('Guardado');
    rerender(
      <Aviso tono="error" vivo>
        Falló
      </Aviso>,
    );
    expect(screen.getByRole('alert')).toHaveTextContent('Falló');
  });

  it('sin vivo no se anuncia', () => {
    render(<Aviso tono="info">Nota</Aviso>);
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });
});

describe('Estado (cargando, vacío, error)', () => {
  it('cargando: aria-busy y anuncio', async () => {
    const { container } = render(<Estado tipo="cargando" mensaje="Cargando los procesos…" />);
    expect(screen.getByRole('status')).toHaveAttribute('aria-busy', 'true');
    expect(screen.getByRole('status')).toHaveTextContent('Cargando los procesos…');
    expect(await axe(container)).toHaveNoViolations();
  });

  it('vacío con acción; error con reintentar', async () => {
    const reintentar = vi.fn();
    const { rerender, container } = render(
      <Estado tipo="vacio" mensaje="No hay procesos." accion={<Boton>Crear proceso</Boton>} />,
    );
    expect(screen.getByText('No hay procesos.')).toBeInTheDocument();
    // Ilustración propia de línea, decorativa (T094).
    expect(container.querySelector('svg[data-nombre="vacio"]')).toHaveAttribute('aria-hidden', 'true');
    expect(screen.getByRole('button', { name: 'Crear proceso' })).toBeInTheDocument();
    rerender(
      <Estado
        tipo="error"
        mensaje="No disponible."
        accion={<Boton onClick={reintentar}>Reintentar</Boton>}
      />,
    );
    expect(screen.getByRole('alert')).toHaveTextContent('No disponible.');
    expect(container.querySelector('svg[data-nombre="error"]')).toHaveAttribute('aria-hidden', 'true');
    await userEvent.click(screen.getByRole('button', { name: 'Reintentar' }));
    expect(reintentar).toHaveBeenCalled();
  });
});

describe('Insignia', () => {
  it('muestra el texto del estado de 001 con su tono', async () => {
    const { container } = render(<Insignia estado="LISTO_PARA_CONVOCAR" />);
    const i = screen.getByText('Listo para convocar');
    expect(i.closest('[data-tono]')).toHaveAttribute('data-tono', 'exito');
    expect(await axe(container)).toHaveNoViolations();
  });

  it.each([
    ['EN_PREPARACION', 'info'],
    ['CON_ERRORES', 'error'],
    ['REEMPLAZADA', 'neutro'],
  ])('%s tiene tono %s', (estado, tono) => {
    render(<Insignia estado={estado} />);
    expect(screen.getByText(textoEstado(estado)).closest('[data-tono]')).toHaveAttribute(
      'data-tono',
      tono,
    );
  });

  it('un estado desconocido muestra su código en tono neutro', () => {
    render(<Insignia estado="NUEVO" />);
    expect(screen.getByText('NUEVO').closest('[data-tono]')).toHaveAttribute('data-tono', 'neutro');
  });

  it('texto largo: se recorta con «…» y el completo queda en title', () => {
    render(<Insignia texto="Institución con un nombre muy largo para una insignia" tono="info" />);
    const i = screen
      .getByText('Institución con un nombre muy largo para una insignia')
      .closest('[data-tono]')!;
    expect(i).toHaveAttribute('title', 'Institución con un nombre muy largo para una insignia');
    expect(cssInsignia).toMatch(/text-overflow:\s*ellipsis/);
  });
});
