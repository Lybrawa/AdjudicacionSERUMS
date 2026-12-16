import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { axe } from 'vitest-axe';
import { SubirArchivo, formatoTamano } from '../../../src/diseno';
import css from '../../../src/diseno/SubirArchivo.module.css?raw';
import { tieneEstados } from './apoyo-diseno';

const archivo = (nombre: string, bytes: number) =>
  new File([new Uint8Array(bytes)], nombre, { type: 'text/csv' });

describe('SubirArchivo (FR-004, WCAG 2.5.7)', () => {
  it('ofrece el botón «Elegir archivo» además de arrastrar; axe sin fallas', async () => {
    const { container } = render(
      <SubirArchivo etiqueta="Archivo de la oferta" alElegir={() => {}} />,
    );
    expect(screen.getByRole('button', { name: /Elegir archivo/ })).toBeInTheDocument();
    expect(screen.getByText(/arrastre/i)).toBeInTheDocument();
    expect(screen.getByLabelText('Archivo de la oferta')).toHaveAttribute('type', 'file');
    expect(screen.getByText('Formatos .xlsx,.csv; máximo 20.0 MB.')).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it('elegir con el botón anuncia nombre y tamaño', async () => {
    const alElegir = vi.fn();
    render(<SubirArchivo etiqueta="Archivo" alElegir={alElegir} />);
    const input = screen.getByLabelText('Archivo');
    const clic = vi.spyOn(input, 'click');
    await userEvent.click(screen.getByRole('button', { name: /Elegir archivo/ }));
    expect(clic).toHaveBeenCalled();
    await userEvent.upload(input, archivo('oferta.csv', 2048));
    expect(alElegir).toHaveBeenCalledWith(expect.objectContaining({ name: 'oferta.csv' }));
    expect(screen.getByRole('status')).toHaveTextContent('Archivo elegido: oferta.csv · 2.0 KB');
  });

  it('rechaza un archivo mayor al máximo con un mensaje claro', async () => {
    const alElegir = vi.fn();
    render(<SubirArchivo etiqueta="Archivo" tamanoMaximo={1024} alElegir={alElegir} />);
    await userEvent.upload(screen.getByLabelText('Archivo'), archivo('grande.csv', 4096));
    expect(alElegir).toHaveBeenCalledWith(null);
    expect(screen.getByRole('alert')).toHaveTextContent(
      'El archivo pesa 4.0 KB; el máximo es 1.0 KB. Elija un archivo más pequeño.',
    );
    expect(screen.getByLabelText('Archivo')).toHaveAttribute('aria-invalid', 'true');
  });

  it('001: el límite por defecto es 20 MB justos; elegir uno válido quita el error anterior', async () => {
    const alElegir = vi.fn();
    render(<SubirArchivo etiqueta="Archivo de oferta" alElegir={alElegir} />);
    const grande = new File(['x'], 'grande.xlsx');
    Object.defineProperty(grande, 'size', { value: 20 * 1024 * 1024 + 1 });
    await userEvent.upload(screen.getByLabelText('Archivo de oferta'), grande);
    expect(screen.getByRole('alert')).toHaveTextContent('el máximo es 20.0 MB');
    expect(alElegir).toHaveBeenLastCalledWith(null);

    const justo = new File(['x'], 'justo.xlsx');
    Object.defineProperty(justo, 'size', { value: 20 * 1024 * 1024 });
    await userEvent.upload(screen.getByLabelText('Archivo de oferta'), justo);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByLabelText('Archivo de oferta')).not.toHaveAttribute('aria-invalid', 'true');
    expect(screen.getByRole('status')).toHaveTextContent('justo.xlsx · 20.0 MB');
    expect(alElegir).toHaveBeenLastCalledWith(justo);
  });

  it('acepta un archivo soltado en la zona y marca la zona al arrastrar', () => {
    const alElegir = vi.fn();
    render(<SubirArchivo etiqueta="Archivo" alElegir={alElegir} />);
    const zona = screen.getByText(/arrastre/i).closest('[data-zona]') as HTMLElement;
    fireEvent.dragOver(zona, { dataTransfer: { files: [] } });
    expect(zona.dataset.sobre).toBe('true');
    fireEvent.dragLeave(zona);
    expect(zona.dataset.sobre).toBe('false');
    fireEvent.drop(zona, { dataTransfer: { files: [archivo('padron.xlsx', 10)] } });
    expect(alElegir).toHaveBeenCalledWith(expect.objectContaining({ name: 'padron.xlsx' }));
  });

  it('deshabilitado no permite elegir', () => {
    render(<SubirArchivo etiqueta="Archivo" alElegir={() => {}} deshabilitado />);
    expect(screen.getByRole('button', { name: /Elegir archivo/ })).toBeDisabled();
    expect(screen.getByLabelText('Archivo')).toBeDisabled();
  });

  it('formatoTamano en B, KB y MB', () => {
    expect(formatoTamano(500)).toBe('500 B');
    expect(formatoTamano(1536)).toBe('1.5 KB');
    expect(formatoTamano(3 * 1024 * 1024)).toBe('3.0 MB');
  });

  it('su CSS define los estados de la zona', () => {
    tieneEstados(css, [
      ':hover',
      ':focus-within',
      "[data-sobre='true']",
      "[data-deshabilitado='true']",
    ]);
  });
});
