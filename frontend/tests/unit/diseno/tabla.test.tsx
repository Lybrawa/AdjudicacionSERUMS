import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { axe } from 'vitest-axe';
import { Boton, Tabla, type Columna } from '../../../src/diseno';
import { reiniciarPreferencias } from '../../../src/diseno/preferencias';
import css from '../../../src/diseno/Tabla.module.css?raw';

interface Plaza {
  codigo: string;
  establecimiento: string;
  plazas: number;
}

const filas = (n: number): Plaza[] =>
  Array.from({ length: n }, (_, i) => ({ codigo: `P${String(i + 1).padStart(5, '0')}`, establecimiento: `Posta ${i + 1}`, plazas: (i * 7) % 13 }));

const columnas: Columna<Plaza>[] = [
  { titulo: 'Código', celda: (f) => f.codigo, ordenable: (f) => f.codigo },
  { titulo: 'Establecimiento', celda: (f) => <Boton variante="fantasma">{f.establecimiento}</Boton> },
  { titulo: 'Plazas', celda: (f) => f.plazas, numerica: true, ordenable: (f) => f.plazas },
];

// jsdom no mide: el contenedor desplazable dice medir 480 px de alto.
beforeEach(() => {
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({ width: 800, height: 480, top: 0, left: 0, right: 800, bottom: 480, x: 0, y: 0, toJSON: () => ({}) });
  vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockReturnValue(480);
  vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(800);
  vi.spyOn(Element.prototype, 'clientHeight', 'get').mockReturnValue(480);
  vi.spyOn(Element.prototype, 'clientWidth', 'get').mockReturnValue(800);
});
afterEach(() => {
  vi.restoreAllMocks();
  reiniciarPreferencias();
});

const filasCuerpo = () =>
  within(screen.getByRole('table'))
    .getAllByRole('row')
    .filter((r): r is HTMLTableRowElement => !!r.closest('tbody') && !!r.dataset.clave);

describe('Tabla (US6, FR-020 a FR-022)', () => {
  it('caption, scope="col", columnas numéricas y axe sin fallas', async () => {
    const { container } = render(<Tabla titulo="Plazas ofertadas" columnas={columnas} filas={filas(3)} clave={(f) => f.codigo} />);
    expect(screen.getByRole('table', { name: 'Plazas ofertadas' })).toBeInTheDocument();
    for (const th of screen.getAllByRole('columnheader')) expect(th).toHaveAttribute('scope', 'col');
    expect(screen.getByRole('columnheader', { name: /Plazas/ })).toHaveAttribute('data-numerica', 'true');
    expect(css).toMatch(/tabular-nums/);
    expect(css).toMatch(/text-align:\s*right/);
    expect(css).toMatch(/table-layout:\s*fixed/);
    expect(filasCuerpo()).toHaveLength(3);
    expect(await axe(container)).toHaveNoViolations();
  });

  it('ordenar: aria-sort, alterna ascendente y descendente y se anuncia', async () => {
    render(<Tabla titulo="Plazas" columnas={columnas} filas={filas(5)} clave={(f) => f.codigo} />);
    const th = screen.getByRole('columnheader', { name: /Plazas/ });
    expect(th).toHaveAttribute('aria-sort', 'none');
    expect(screen.getByRole('columnheader', { name: 'Establecimiento' })).not.toHaveAttribute('aria-sort');
    await userEvent.click(within(th).getByRole('button'));
    expect(th).toHaveAttribute('aria-sort', 'ascending');
    expect(screen.getByText('Ordenado por Plazas, de menor a mayor.')).toBeInTheDocument();
    const asc = filasCuerpo().map((r) => Number(r.cells[2].textContent));
    expect(asc).toEqual([...asc].sort((a, b) => a - b));
    await userEvent.click(within(th).getByRole('button'));
    expect(th).toHaveAttribute('aria-sort', 'descending');
    expect(screen.getByText('Ordenado por Plazas, de mayor a menor.')).toBeInTheDocument();
    const desc = filasCuerpo().map((r) => Number(r.cells[2].textContent));
    expect(desc).toEqual([...desc].sort((a, b) => b - a));
    await userEvent.click(within(screen.getByRole('columnheader', { name: /Código/ })).getByRole('button'));
    expect(th).toHaveAttribute('aria-sort', 'none');
    expect(filasCuerpo()[0].cells[0]).toHaveTextContent('P00001');
  });

  it('bajo 200 filas pagina como 001; ordenar mantiene a la vista la fila enfocada (FR-021)', async () => {
    render(<Tabla titulo="Plazas" columnas={columnas} filas={filas(120)} clave={(f) => f.codigo} />);
    expect(filasCuerpo()).toHaveLength(50);
    expect(screen.getByText('Página 1 de 3')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: /Siguiente/ }));
    await userEvent.click(screen.getByRole('button', { name: 'Posta 70' }));
    await userEvent.click(within(screen.getByRole('columnheader', { name: /Código/ })).getByRole('button'));
    await userEvent.click(within(screen.getByRole('columnheader', { name: /Código/ })).getByRole('button'));
    // Descendente: «Posta 70» pasa al puesto 51, en la página 2, y sigue a la vista.
    expect(screen.getByRole('button', { name: 'Posta 70' })).toBeInTheDocument();
    expect(screen.getByText('Página 2 de 3')).toBeInTheDocument();
  });

  it('desde 200 filas es virtual: dibuja pocas filas y anuncia el total', () => {
    render(<Tabla titulo="Padrón" columnas={columnas} filas={filas(40_000)} clave={(f) => f.codigo} />);
    const tabla = screen.getByRole('table');
    expect(tabla).toHaveAttribute('aria-rowcount', '40001');
    const dibujadas = filasCuerpo();
    expect(dibujadas.length).toBeGreaterThan(0);
    expect(dibujadas.length).toBeLessThan(60);
    expect(dibujadas[0]).toHaveAttribute('aria-rowindex', '2');
    expect(screen.queryByRole('navigation', { name: /Paginación/ })).not.toBeInTheDocument();
    expect(tabla.closest('[data-virtual]')).toHaveAttribute('data-virtual', 'true');
  });

  it('en modo virtual, ordenar desplaza hasta la fila enfocada', async () => {
    const desplazar = vi.fn();
    vi.spyOn(Element.prototype, 'scrollTop', 'set').mockImplementation(desplazar);
    render(<Tabla titulo="Padrón" columnas={columnas} filas={filas(300)} clave={(f) => f.codigo} />);
    await userEvent.click(screen.getByRole('button', { name: 'Posta 3' }));
    await userEvent.click(within(screen.getByRole('columnheader', { name: /Código/ })).getByRole('button'));
    await userEvent.click(within(screen.getByRole('columnheader', { name: /Código/ })).getByRole('button'));
    // Descendente: «Posta 3» queda en el índice 297; su borde inferior (298 × 48 px) queda sobre el fondo visible.
    expect(desplazar).toHaveBeenLastCalledWith(298 * 48 - (480 - 48));
  });

  it('densidad: toma la preferencia, la cambia y la guarda (T043)', async () => {
    const { container } = render(<Tabla titulo="Plazas" columnas={columnas} filas={filas(3)} clave={(f) => f.codigo} />);
    const caja = container.querySelector('[data-densidad]')!;
    expect(caja).toHaveAttribute('data-densidad', 'comoda');
    const grupo = screen.getByRole('group', { name: 'Densidad de la tabla' });
    expect(within(grupo).getByRole('button', { name: 'Cómoda' })).toHaveAttribute('aria-pressed', 'true');
    await userEvent.click(within(grupo).getByRole('button', { name: 'Compacta' }));
    expect(caja).toHaveAttribute('data-densidad', 'compacta');
    expect(document.documentElement.dataset.densidad).toBe('compacta');
    expect(localStorage.getItem('serums.densidad')).toBe('compacta');
    expect(css).toMatch(/var\(--fila-compacta\)/);
  });

  it('sin control de densidad cuando no se pide', () => {
    render(<Tabla titulo="Plazas" columnas={columnas} filas={filas(3)} clave={(f) => f.codigo} controlDensidad={false} />);
    expect(screen.queryByRole('group', { name: 'Densidad de la tabla' })).not.toBeInTheDocument();
  });

  it('vacía: explica que no hay coincidencias y cómo quitar el filtro (US6-4)', async () => {
    const quitar = vi.fn();
    const { container } = render(
      <Tabla
        titulo="Plazas"
        columnas={columnas}
        filas={[]}
        clave={(f) => f.codigo}
        vacio="Ninguna plaza coincide con «Lima»."
        accionVacio={<Boton variante="secundario" onClick={quitar}>Quitar filtro</Boton>}
      />,
    );
    expect(screen.getByText('Ninguna plaza coincide con «Lima».')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Quitar filtro' }));
    expect(quitar).toHaveBeenCalled();
    expect(screen.queryByRole('table')).not.toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it('vacía sin mensaje usa el texto por defecto', () => {
    render(<Tabla titulo="Plazas" columnas={columnas} filas={[]} clave={(f) => f.codigo} />);
    expect(screen.getByText('No hay datos para mostrar.')).toBeInTheDocument();
  });

  it('columnas con ancho fijo', () => {
    render(<Tabla titulo="Plazas" columnas={[{ ...columnas[0], ancho: '20%' }, columnas[2]]} filas={filas(2)} clave={(f) => f.codigo} />);
    expect(screen.getByRole('table').querySelector('col')).toHaveStyle({ width: '20%' });
  });
});
