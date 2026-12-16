import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor, within } from '@testing-library/react';
import { MemoryRouter, useLocation, useNavigate } from 'react-router';
import userEvent from '@testing-library/user-event';
import { axe } from 'vitest-axe';
import { Boton, Tabla, type Columna } from '../../../src/diseno';
import { reiniciarPreferencias } from '../../../src/diseno/preferencias';
import css from '../../../src/diseno/Tabla.module.css?raw';
import { conRutas } from './apoyo-diseno';

interface Plaza {
  codigo: string;
  establecimiento: string;
  plazas: number;
}

const filas = (n: number): Plaza[] =>
  Array.from({ length: n }, (_, i) => ({
    codigo: `P${String(i + 1).padStart(5, '0')}`,
    establecimiento: `Posta ${i + 1}`,
    plazas: (i * 7) % 13,
  }));

/** Muestra la búsqueda de la dirección y ofrece «Atrás», para probar ?pagina=. */
function Ubicacion() {
  const { search } = useLocation();
  const ir = useNavigate();
  return (
    <>
      <output data-testid="ubicacion">{search}</output>
      <button type="button" onClick={() => void ir(-1)}>
        Atrás
      </button>
    </>
  );
}

const columnas: Columna<Plaza>[] = [
  { titulo: 'Código', celda: (f) => f.codigo, ordenable: (f) => f.codigo },
  {
    titulo: 'Establecimiento',
    celda: (f) => <Boton variante="fantasma">{f.establecimiento}</Boton>,
  },
  { titulo: 'Plazas', celda: (f) => f.plazas, numerica: true, ordenable: (f) => f.plazas },
];

// jsdom no mide: la tabla dice estar a la vista, arriba de la ventana.
beforeEach(() => {
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
    width: 800,
    height: 480,
    top: 0,
    left: 0,
    right: 800,
    bottom: 480,
    x: 0,
    y: 0,
    toJSON: () => ({}),
  });
});
afterEach(() => {
  vi.restoreAllMocks();
  localStorage.clear();
  reiniciarPreferencias();
});

const filasCuerpo = () =>
  within(screen.getByRole('table'))
    .getAllByRole('row')
    .filter((r): r is HTMLTableRowElement => !!r.closest('tbody') && !!r.dataset.clave);

describe('Tabla (US6, FR-020 a FR-022, FR-021a)', () => {
  it('caption, scope="col", columnas numéricas y axe sin fallas', async () => {
    const { container } = render(
      <Tabla
        titulo="Plazas ofertadas"
        columnas={columnas}
        filas={filas(3)}
        clave={(f) => f.codigo}
      />,
    );
    expect(screen.getByRole('table', { name: 'Plazas ofertadas' })).toBeInTheDocument();
    for (const th of screen.getAllByRole('columnheader'))
      expect(th).toHaveAttribute('scope', 'col');
    expect(screen.getByRole('columnheader', { name: /Plazas/ })).toHaveAttribute(
      'data-numerica',
      'true',
    );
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
    expect(screen.getByRole('columnheader', { name: 'Establecimiento' })).not.toHaveAttribute(
      'aria-sort',
    );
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
    await userEvent.click(
      within(screen.getByRole('columnheader', { name: /Código/ })).getByRole('button'),
    );
    expect(th).toHaveAttribute('aria-sort', 'none');
    expect(filasCuerpo()[0].cells[0]).toHaveTextContent('P00001');
  });

  it('hasta 25 filas no pagina; con 26 muestra la paginación de 25 en 25 (FR-021a)', async () => {
    const { rerender } = render(
      <Tabla titulo="Plazas" columnas={columnas} filas={filas(25)} clave={(f) => f.codigo} />,
    );
    expect(filasCuerpo()).toHaveLength(25);
    expect(screen.queryByRole('navigation', { name: /Paginación/ })).not.toBeInTheDocument();
    rerender(
      <Tabla titulo="Plazas" columnas={columnas} filas={filas(26)} clave={(f) => f.codigo} />,
    );
    expect(screen.getByRole('navigation', { name: 'Paginación de Plazas' })).toBeInTheDocument();
    expect(filasCuerpo()).toHaveLength(25);
    expect(screen.getByText('Filas 1 a 25 de 26')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Página siguiente' }));
    expect(filasCuerpo()).toHaveLength(1);
    expect(filasCuerpo()[0].cells[0]).toHaveTextContent('P00026');
    expect(screen.getByText('Filas 26 a 26 de 26')).toBeInTheDocument();
  });

  it('la página va en ?pagina= y «Atrás» vuelve a la anterior', async () => {
    conRutas(
      <>
        <Tabla titulo="Plazas" columnas={columnas} filas={filas(120)} clave={(f) => f.codigo} />
        <Ubicacion />
      </>,
      '/plazas?pagina=3',
    );
    expect(filasCuerpo()[0].cells[0]).toHaveTextContent('P00051');
    expect(screen.getByText('Filas 51 a 75 de 120')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Página siguiente' }));
    expect(screen.getByTestId('ubicacion')).toHaveTextContent('?pagina=4');
    expect(filasCuerpo()[0].cells[0]).toHaveTextContent('P00076');
    await userEvent.click(screen.getByRole('button', { name: 'Atrás' }));
    expect(screen.getByTestId('ubicacion')).toHaveTextContent('?pagina=3');
    expect(filasCuerpo()[0].cells[0]).toHaveTextContent('P00051');
    await userEvent.click(screen.getByRole('button', { name: 'Primera página' }));
    // La página 1 no ensucia la dirección.
    expect(screen.getByTestId('ubicacion')).toBeEmptyDOMElement();
  });

  it('una página fuera de rango muestra la última y otro parámetro separa dos tablas', () => {
    conRutas(
      <Tabla
        titulo="Plazas"
        columnas={columnas}
        filas={filas(60)}
        clave={(f) => f.codigo}
        parametro="pag-plazas"
      />,
      '/plazas?pag-plazas=99&pagina=1',
    );
    expect(screen.getByText('Filas 51 a 60 de 60')).toBeInTheDocument();
  });

  it('25, 50 o 100 por página: se recuerda en serums.por-pagina y vuelve a la página 1', async () => {
    const { unmount } = conRutas(
      <Tabla titulo="Plazas" columnas={columnas} filas={filas(240)} clave={(f) => f.codigo} />,
      '/plazas?pagina=2',
    );
    await userEvent.selectOptions(
      screen.getByRole('combobox', { name: 'Filas por página' }),
      '100',
    );
    expect(filasCuerpo()).toHaveLength(100);
    expect(screen.getByText('Filas 1 a 100 de 240')).toBeInTheDocument();
    expect(localStorage.getItem('serums.por-pagina')).toBe('100');
    unmount();
    reiniciarPreferencias();
    render(
      <Tabla titulo="Plazas" columnas={columnas} filas={filas(240)} clave={(f) => f.codigo} />,
    );
    expect(filasCuerpo()).toHaveLength(100);
  });

  it('un tamaño fijo no ofrece elegir', () => {
    render(
      <Tabla
        titulo="Plazas"
        columnas={columnas}
        filas={filas(60)}
        clave={(f) => f.codigo}
        porPagina={50}
      />,
    );
    expect(filasCuerpo()).toHaveLength(50);
    expect(screen.queryByRole('combobox', { name: 'Filas por página' })).not.toBeInTheDocument();
  });

  it('ordenar vuelve a la página 1 y lo anuncia con la página', async () => {
    conRutas(
      <>
        <Tabla titulo="Plazas" columnas={columnas} filas={filas(120)} clave={(f) => f.codigo} />
        <Ubicacion />
      </>,
      '/plazas?pagina=2',
    );
    await userEvent.click(
      within(screen.getByRole('columnheader', { name: /Código/ })).getByRole('button'),
    );
    await userEvent.click(
      within(screen.getByRole('columnheader', { name: /Código/ })).getByRole('button'),
    );
    expect(screen.getByTestId('ubicacion')).toBeEmptyDOMElement();
    expect(filasCuerpo()[0].cells[0]).toHaveTextContent('P00120');
    expect(
      screen.getByText('Ordenado por Código, de mayor a menor. Página 1 de 5.'),
    ).toBeInTheDocument();
  });

  it('filtrar (otras filas) vuelve a la página 1 y lo anuncia; recargar la misma lista no', async () => {
    const vista = (n: number) => (
      <>
        <Tabla titulo="Plazas" columnas={columnas} filas={filas(n)} clave={(f) => f.codigo} />
        <Ubicacion />
      </>
    );
    const { rerender } = conRutas(vista(120), '/plazas?pagina=4');
    // La misma lista recargada (otra instancia, mismas filas) no mueve la página.
    rerender(<MemoryRouter initialEntries={['/plazas?pagina=4']}>{vista(120)}</MemoryRouter>);
    expect(screen.getByTestId('ubicacion')).toHaveTextContent('?pagina=4');
    rerender(<MemoryRouter initialEntries={['/plazas?pagina=4']}>{vista(60)}</MemoryRouter>);
    expect(await screen.findByText('60 filas. Página 1 de 3.')).toBeInTheDocument();
    await waitFor(() => expect(screen.getByTestId('ubicacion')).toBeEmptyDOMElement());
    expect(screen.getByText('Filas 1 a 25 de 60')).toBeInTheDocument();
  });

  it('con 40 000 filas solo dibuja la página visible', () => {
    render(
      <Tabla titulo="Padrón" columnas={columnas} filas={filas(40_000)} clave={(f) => f.codigo} />,
    );
    expect(filasCuerpo()).toHaveLength(25);
    expect(screen.getByText('Filas 1 a 25 de 40 000')).toBeInTheDocument();
    expect(screen.getByText('Página 1 de 1 600')).toBeInTheDocument();
  });

  it('al cambiar de página con la tabla arriba de la vista, vuelve a su inicio', async () => {
    const llevar = vi.fn();
    HTMLElement.prototype.scrollIntoView = llevar;
    vi.mocked(HTMLElement.prototype.getBoundingClientRect).mockReturnValue({
      width: 800,
      height: 480,
      top: -300,
      left: 0,
      right: 800,
      bottom: 180,
      x: 0,
      y: -300,
      toJSON: () => ({}),
    });
    render(<Tabla titulo="Plazas" columnas={columnas} filas={filas(60)} clave={(f) => f.codigo} />);
    await userEvent.click(screen.getByRole('button', { name: 'Página siguiente' }));
    expect(llevar).toHaveBeenCalledWith({ block: 'start' });
  });

  it.each(['claro', 'oscuro', 'alto'])('paginada, axe sin fallas en el tema %s', async (tema) => {
    document.documentElement.dataset.tema = tema;
    const { container } = conRutas(
      <Tabla titulo="Plazas" columnas={columnas} filas={filas(60)} clave={(f) => f.codigo} />,
    );
    expect(await axe(container)).toHaveNoViolations();
    delete document.documentElement.dataset.tema;
  });

  it('densidad: toma la preferencia, la cambia y la guarda (T043)', async () => {
    const { container } = render(
      <Tabla titulo="Plazas" columnas={columnas} filas={filas(3)} clave={(f) => f.codigo} />,
    );
    const caja = container.querySelector('[data-densidad]')!;
    expect(caja).toHaveAttribute('data-densidad', 'comoda');
    const grupo = screen.getByRole('group', { name: 'Densidad de la tabla' });
    expect(within(grupo).getByRole('button', { name: 'Cómoda' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    await userEvent.click(within(grupo).getByRole('button', { name: 'Compacta' }));
    expect(caja).toHaveAttribute('data-densidad', 'compacta');
    expect(document.documentElement.dataset.densidad).toBe('compacta');
    expect(localStorage.getItem('serums.densidad')).toBe('compacta');
    expect(css).toMatch(/var\(--fila-compacta\)/);
  });

  it('sin control de densidad cuando no se pide', () => {
    render(
      <Tabla
        titulo="Plazas"
        columnas={columnas}
        filas={filas(3)}
        clave={(f) => f.codigo}
        controlDensidad={false}
      />,
    );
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
        accionVacio={
          <Boton variante="secundario" onClick={quitar}>
            Quitar filtro
          </Boton>
        }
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
    render(
      <Tabla
        titulo="Plazas"
        columnas={[{ ...columnas[0], ancho: '20%' }, columnas[2]]}
        filas={filas(2)}
        clave={(f) => f.codigo}
      />,
    );
    expect(screen.getByRole('table').querySelector('col')).toHaveStyle({ width: '20%' });
  });
});
