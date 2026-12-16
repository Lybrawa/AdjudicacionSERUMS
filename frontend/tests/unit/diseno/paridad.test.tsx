import { describe, expect, it } from 'vitest';
import { render, screen, within } from '@testing-library/react';
import { axe } from 'vitest-axe';
import { Boton, EnlaceCirculo, FranjaCifras, TablaLigera, TarjetaFoto } from '../../../src/diseno';
import cssBoton from '../../../src/diseno/Boton.module.css?raw';
import { conRutas } from './apoyo-diseno';

// Componentes de la composición del prototipo v9 (Phase 6b, T110–T111).
describe('FranjaCifras', () => {
  it('muestra etiqueta, cifra, nota y enlace; cargando y «No disponible»', async () => {
    const { container } = conRutas(
      <FranjaCifras
        celdas={[
          {
            titulo: 'Plazas',
            valor: 12,
            nota: 'En 2 procesos',
            enlace: '/oferta',
            textoEnlace: 'Ver oferta',
          },
          { titulo: 'Errores', valor: 3, tono: 'peligro' },
          { titulo: 'Esperan', valor: undefined, tono: 'acento' },
          { titulo: 'Avisos', valor: null, tono: 'error' },
        ]}
      />,
    );
    const celda = (t: string) => screen.getByText(t).parentElement as HTMLElement;
    expect(celda('Plazas')).toHaveTextContent('12');
    expect(celda('Plazas')).toHaveTextContent('En 2 procesos');
    expect(within(celda('Plazas')).getByRole('link', { name: 'Ver oferta' })).toHaveAttribute(
      'href',
      '/oferta',
    );
    expect(celda('Errores').dataset.tono).toBe('peligro');
    expect(celda('Esperan')).toHaveTextContent('Cargando');
    expect(celda('Esperan').querySelector('[aria-busy="true"]')).not.toBeNull();
    expect(celda('Avisos')).toHaveTextContent('No disponible');
    expect(await axe(container)).toHaveNoViolations();
  });
});

describe('TablaLigera y EnlaceCirculo', () => {
  it('tabla con caption, encabezado oculto para la acción y enlace redondo con nombre', async () => {
    const filas = [{ id: 'a', nombre: '2027-I', plazas: 4 }];
    const { container } = conRutas(
      <TablaLigera
        titulo="Procesos"
        filas={filas}
        clave={(f) => f.id}
        columnas={[
          { titulo: 'Proceso', celda: (f) => f.nombre, principal: true },
          { titulo: 'Plazas', celda: (f) => f.plazas, numerica: true },
          {
            titulo: 'Abrir',
            tituloOculto: true,
            celda: (f) => <EnlaceCirculo a={`/procesos/${f.id}`} etiqueta={`Abrir ${f.nombre}`} />,
          },
        ]}
      />,
    );
    const tabla = screen.getByRole('table', { name: 'Procesos' });
    expect(within(tabla).getByRole('columnheader', { name: 'Abrir' })).toBeInTheDocument();
    expect(within(tabla).getByRole('cell', { name: '4' })).toHaveAttribute('data-numerica');
    expect(within(tabla).getByRole('link', { name: 'Abrir 2027-I' })).toHaveAttribute(
      'href',
      '/procesos/a',
    );
    expect(await axe(container)).toHaveNoViolations();
  });
});

describe('TablaLigera desplazable', () => {
  it('la caja de una tabla ancha es una región con nombre que recibe el foco', async () => {
    const { container } = conRutas(
      <TablaLigera
        desplazable
        titulo="Plazas"
        filas={[{ id: 'a' }]}
        clave={(f) => f.id}
        columnas={[{ titulo: 'Código', celda: (f) => f.id }]}
      />,
    );
    const caja = screen.getByRole('region', { name: 'Plazas' });
    expect(caja).toHaveAttribute('tabindex', '0');
    expect(within(caja).getByRole('table', { name: 'Plazas' })).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });
});

describe('TarjetaFoto', () => {
  it('nombre con prefijo para lectores, chip, avance por pasos y botón claro', async () => {
    const { container } = conRutas(
      <TarjetaFoto
        chip="Paso 2 de 6"
        titulo="2027-I"
        tituloOculto="SERUMS "
        avance={{ actual: 2, total: 6, etiqueta: 'Avance' }}
        enlace={{ a: '/p', texto: 'Continuar' }}
      />,
    );
    const t = screen.getByRole('article', { name: 'SERUMS 2027-I' });
    expect(within(t).getByText('Paso 2 de 6')).toBeInTheDocument();
    const barra = within(t).getByRole('progressbar', { name: 'Avance' });
    expect(barra).toHaveAttribute('aria-valuetext', 'Paso 2 de 6');
    expect([...barra.children].map((i) => i.getAttribute('data-estado'))).toEqual([
      'hecho',
      'actual',
      null,
      null,
      null,
      null,
    ]);
    expect(within(t).getByRole('link', { name: 'Continuar' })).toHaveAttribute(
      'data-variante',
      'claro',
    );
    expect(await axe(container)).toHaveNoViolations();
  });

  it('sin chip ni avance', () => {
    conRutas(<TarjetaFoto titulo="2026-II" enlace={{ a: '/p', texto: 'Abrir' }} />);
    expect(screen.getByRole('article', { name: '2026-II' })).toBeInTheDocument();
    expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
  });
});

describe('Boton claro', () => {
  it('existe la variante con sus estados', () => {
    render(<Boton variante="claro">Seguir</Boton>);
    expect(screen.getByRole('button', { name: 'Seguir' })).toHaveAttribute(
      'data-variante',
      'claro',
    );
    expect(cssBoton).toContain("[data-variante='claro']:hover");
  });
});
