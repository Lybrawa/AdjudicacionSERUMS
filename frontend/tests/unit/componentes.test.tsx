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

  it('acepta un archivo de exactamente 20 MB y quita el error anterior', async () => {
    const onCambio = vi.fn();
    render(<SubirArchivo etiqueta="Archivo de oferta" onCambio={onCambio} />);
    const grande = new File(['x'], 'grande.xlsx');
    Object.defineProperty(grande, 'size', { value: 20 * 1024 * 1024 + 1 });
    await userEvent.upload(screen.getByLabelText('Archivo de oferta'), grande);
    expect(screen.getByRole('alert')).toBeInTheDocument();
    expect(screen.getByLabelText('Archivo de oferta')).toHaveAttribute('aria-invalid', 'true');

    const justo = new File(['x'], 'justo.xlsx');
    Object.defineProperty(justo, 'size', { value: 20 * 1024 * 1024 });
    await userEvent.upload(screen.getByLabelText('Archivo de oferta'), justo);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByText(/justo\.xlsx · 20\.0 MB/)).toBeInTheDocument();
    expect(onCambio).toHaveBeenLastCalledWith(justo);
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

  it('lista lo que falta cuando el problema lo trae', () => {
    const e = new ErrorApi(409, {
      type: 'about:blank', title: 'Conflict', status: 409, codigo: 'PROCESO_INCOMPLETO', detail: 'Faltan elementos',
      faltantes: ['Falta la oferta aprobada', 'Falta el padrón aprobado'],
    });
    render(<MensajeProblema error={e} />);
    const alerta = screen.getByRole('alert');
    expect(alerta).toHaveTextContent('PROCESO_INCOMPLETO: Faltan elementos');
    expect(screen.getAllByRole('listitem').map((li) => li.textContent)).toEqual(['Falta la oferta aprobada', 'Falta el padrón aprobado']);
  });
});
