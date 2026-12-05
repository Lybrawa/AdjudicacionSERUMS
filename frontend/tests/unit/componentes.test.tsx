import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { SubirArchivo } from '../../src/components/SubirArchivo';
import { Estado } from '../../src/components/Estado';
import { MensajeProblema } from '../../src/components/MensajeProblema';
import { ErrorApi } from '../../src/api/cliente';

describe('SubirArchivo', () => {
  it('rechaza un archivo de más de 20 MB antes de enviarlo', async () => {
    const onCambio = vi.fn();
    render(<SubirArchivo etiqueta="Archivo de oferta" onCambio={onCambio} />);
    const grande = new File(['x'], 'oferta.xlsx');
    Object.defineProperty(grande, 'size', { value: 21 * 1024 * 1024 });
    await userEvent.upload(screen.getByLabelText('Archivo de oferta'), grande);
    expect(screen.getByRole('alert')).toHaveTextContent('el máximo es 20.0 MB');
    expect(onCambio).toHaveBeenLastCalledWith(null);
  });

  it('muestra nombre y tamaño del archivo elegido', async () => {
    const onCambio = vi.fn();
    render(<SubirArchivo etiqueta="Archivo de padrón" onCambio={onCambio} />);
    const f = new File(['proceso\n'], 'padron.csv', { type: 'text/csv' });
    await userEvent.upload(screen.getByLabelText('Archivo de padrón'), f);
    expect(screen.getByText(/padron\.csv · 8 B/)).toBeInTheDocument();
    expect(onCambio).toHaveBeenLastCalledWith(f);
  });
});

describe('Estado y MensajeProblema', () => {
  it('el estado se muestra con texto, no solo con color', () => {
    render(<Estado valor="LISTO_PARA_CONVOCAR" />);
    expect(screen.getByText('Listo para convocar')).toBeInTheDocument();
  });

  it('el problema se anuncia como alerta con su código', () => {
    const e = new ErrorApi(409, { type: 'about:blank', title: 'Conflict', status: 409, codigo: 'PROCESO_CONGELADO', detail: 'Proceso congelado' });
    render(<MensajeProblema error={e} />);
    expect(screen.getByRole('alert')).toHaveTextContent('PROCESO_CONGELADO: Proceso congelado');
  });
});
