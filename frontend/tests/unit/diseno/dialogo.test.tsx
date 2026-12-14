import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { axe } from 'vitest-axe';
import { Boton, Dialogo } from '../../../src/diseno';

function Prueba({ alCerrar = () => {} }: { alCerrar?: () => void }) {
  const [abierto, setAbierto] = useState(false);
  return (
    <>
      <Boton onClick={() => setAbierto(true)}>Aprobar oferta</Boton>
      <Dialogo
        titulo="¿Aprobar la oferta?"
        abierto={abierto}
        alCerrar={() => {
          setAbierto(false);
          alCerrar();
        }}
        acciones={
          <>
            <Boton variante="secundario" onClick={() => setAbierto(false)}>
              Cancelar
            </Boton>
            <Boton>Aprobar</Boton>
          </>
        }
      >
        <p>La oferta quedará vigente.</p>
      </Dialogo>
    </>
  );
}

describe('Dialogo', () => {
  it('abre como modal con título, contenido y acciones; axe sin fallas', async () => {
    const { container } = render(<Prueba />);
    await userEvent.click(screen.getByRole('button', { name: 'Aprobar oferta' }));
    const d = screen.getByRole('dialog', { name: '¿Aprobar la oferta?' });
    expect(d).toHaveAttribute('open');
    expect(screen.getByText('La oferta quedará vigente.')).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it('Esc llama a alCerrar y el foco vuelve al botón que lo abrió', async () => {
    const alCerrar = vi.fn();
    render(<Prueba alCerrar={alCerrar} />);
    const abrir = screen.getByRole('button', { name: 'Aprobar oferta' });
    await userEvent.click(abrir);
    screen.getByRole('dialog').dispatchEvent(new Event('cancel', { cancelable: true }));
    expect(alCerrar).toHaveBeenCalled();
    await vi.waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(abrir).toHaveFocus();
  });

  it('el botón de cerrar (×) también cierra', async () => {
    const alCerrar = vi.fn();
    render(<Prueba alCerrar={alCerrar} />);
    await userEvent.click(screen.getByRole('button', { name: 'Aprobar oferta' }));
    await userEvent.click(screen.getByRole('button', { name: 'Cerrar' }));
    expect(alCerrar).toHaveBeenCalled();
  });

  it('sin showModal (navegadores sin <dialog>) usa el atributo open', async () => {
    const original = HTMLDialogElement.prototype.showModal;
    // @ts-expect-error simular un navegador sin la API
    HTMLDialogElement.prototype.showModal = undefined;
    try {
      render(<Prueba />);
      await userEvent.click(screen.getByRole('button', { name: 'Aprobar oferta' }));
      expect(screen.getByRole('dialog')).toHaveAttribute('open');
    } finally {
      HTMLDialogElement.prototype.showModal = original;
    }
  });
});
