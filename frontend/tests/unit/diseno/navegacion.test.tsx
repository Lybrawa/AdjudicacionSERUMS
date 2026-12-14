import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { axe } from 'vitest-axe';
import { Menu, Migas, Paginacion, Pestanas } from '../../../src/diseno';
import cssMigas from '../../../src/diseno/Migas.module.css?raw';
import cssPestanas from '../../../src/diseno/Pestanas.module.css?raw';
import { conRutas, tieneEstados } from './apoyo-diseno';

describe('Pestanas (APG tabs)', () => {
  function Prueba() {
    const [activa, setActiva] = useState('oferta');
    return (
      <Pestanas
        etiqueta="Secciones del proceso"
        pestanas={[
          { id: 'oferta', titulo: 'Oferta' },
          { id: 'padron', titulo: 'Padrón' },
          { id: 'cargas', titulo: 'Cargas' },
        ]}
        activa={activa}
        alCambiar={setActiva}
      >
        <p>Contenido de {activa}</p>
      </Pestanas>
    );
  }

  it('tablist con flechas, Inicio y Fin; el panel muestra la activa', async () => {
    const { container } = render(<Prueba />);
    expect(screen.getByRole('tablist', { name: 'Secciones del proceso' })).toBeInTheDocument();
    const oferta = screen.getByRole('tab', { name: 'Oferta' });
    expect(oferta).toHaveAttribute('aria-selected', 'true');
    expect(screen.getByRole('tabpanel', { name: 'Oferta' })).toHaveTextContent('Contenido de oferta');
    oferta.focus();
    await userEvent.keyboard('{ArrowRight}');
    expect(screen.getByRole('tab', { name: 'Padrón' })).toHaveFocus();
    expect(screen.getByRole('tab', { name: 'Padrón' })).toHaveAttribute('aria-selected', 'true');
    await userEvent.keyboard('{End}');
    expect(screen.getByRole('tab', { name: 'Cargas' })).toHaveFocus();
    await userEvent.keyboard('{ArrowRight}');
    expect(screen.getByRole('tab', { name: 'Oferta' })).toHaveFocus();
    await userEvent.keyboard('{ArrowLeft}');
    expect(screen.getByRole('tab', { name: 'Cargas' })).toHaveFocus();
    await userEvent.keyboard('{Home}');
    expect(screen.getByRole('tab', { name: 'Oferta' })).toHaveFocus();
    await userEvent.click(screen.getByRole('tab', { name: 'Cargas' }));
    expect(screen.getByRole('tabpanel')).toHaveTextContent('Contenido de cargas');
    expect(oferta).toHaveAttribute('tabindex', '-1');
    expect(await axe(container)).toHaveNoViolations();
    tieneEstados(cssPestanas, [':hover', ':focus-visible', ':active', "[aria-selected='true']"]);
  });
});

describe('Menu (APG menu button)', () => {
  it('abre con el botón, navega con flechas y elige con Enter', async () => {
    const claro = vi.fn();
    const oscuro = vi.fn();
    const { container } = render(
      <Menu
        etiqueta="Tema"
        disparador="Tema: claro"
        elementos={[
          { texto: 'Claro', alElegir: claro, marcado: true },
          { texto: 'Oscuro', alElegir: oscuro },
          { texto: 'Alto contraste', alElegir: () => {} },
        ]}
      />,
    );
    const boton = screen.getByRole('button', { name: 'Tema: claro' });
    expect(boton).toHaveAttribute('aria-haspopup', 'menu');
    expect(boton).toHaveAttribute('aria-expanded', 'false');
    boton.focus();
    await userEvent.keyboard('{Enter}');
    expect(screen.getByRole('menu', { name: 'Tema' })).toBeInTheDocument();
    expect(screen.getByRole('menuitemradio', { name: 'Claro' })).toHaveFocus();
    expect(screen.getByRole('menuitemradio', { name: 'Claro' })).toHaveAttribute('aria-checked', 'true');
    await userEvent.keyboard('{ArrowDown}');
    expect(screen.getByRole('menuitemradio', { name: 'Oscuro' })).toHaveFocus();
    await userEvent.keyboard('{Enter}');
    expect(oscuro).toHaveBeenCalled();
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(boton).toHaveFocus();
    expect(await axe(container)).toHaveNoViolations();
  });

  it('Esc cierra; flecha arriba abre en el último; Inicio/Fin y clic', async () => {
    const alto = vi.fn();
    render(
      <>
        <Menu
          etiqueta="Opciones"
          disparador="Opciones"
          elementos={[
            { texto: 'Uno', alElegir: () => {} },
            { texto: 'Dos', alElegir: alto },
          ]}
        />
        <button type="button">Fuera</button>
      </>,
    );
    const boton = screen.getByRole('button', { name: 'Opciones' });
    boton.focus();
    await userEvent.keyboard('{ArrowUp}');
    expect(screen.getByRole('menuitem', { name: 'Dos' })).toHaveFocus();
    await userEvent.keyboard('{Home}');
    expect(screen.getByRole('menuitem', { name: 'Uno' })).toHaveFocus();
    await userEvent.keyboard('{End}{ArrowDown}');
    expect(screen.getByRole('menuitem', { name: 'Uno' })).toHaveFocus();
    await userEvent.keyboard('{ArrowUp}');
    expect(screen.getByRole('menuitem', { name: 'Dos' })).toHaveFocus();
    await userEvent.keyboard('{Escape}');
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(boton).toHaveFocus();
    await userEvent.click(boton);
    await userEvent.click(screen.getByRole('menuitem', { name: 'Dos' }));
    expect(alto).toHaveBeenCalled();
    await userEvent.click(boton);
    await userEvent.click(screen.getByRole('button', { name: 'Fuera' }));
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
  });
});

describe('Migas (FR-011)', () => {
  it('nav en una línea; el último es la página actual', async () => {
    const { container } = conRutas(<Migas pares={[['Inicio', '/tablero'], ['Procesos', '/procesos'], ['2026-II']]} />);
    const nav = screen.getByRole('navigation', { name: 'Migas de pan' });
    expect(screen.getByRole('link', { name: 'Inicio' })).toHaveAttribute('href', '/tablero');
    expect(screen.getByText('2026-II')).toHaveAttribute('aria-current', 'page');
    expect(nav.querySelectorAll('li')).toHaveLength(3);
    expect(await axe(container)).toHaveNoViolations();
  });

  it('texto largo se recorta con «…» y el completo va en title', () => {
    const largo = 'Proceso SERUMS 2026-II de la región con nombre muy largo';
    conRutas(<Migas pares={[['Inicio', '/'], [largo]]} />);
    expect(screen.getByText(largo)).toHaveAttribute('title', largo);
    expect(cssMigas).toMatch(/text-overflow:\s*ellipsis/);
    expect(cssMigas).toMatch(/white-space:\s*nowrap/);
    expect(cssMigas).toMatch(/var\(--az-fondo\)/);
  });
});

describe('Paginacion', () => {
  it('anterior y siguiente con la página anunciada', async () => {
    const alCambiar = vi.fn();
    const { container, rerender } = render(<Paginacion pagina={1} total={3} alCambiar={alCambiar} />);
    expect(screen.getByRole('navigation', { name: 'Paginación' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Anterior/ })).toBeDisabled();
    expect(screen.getByText('Página 1 de 3')).toHaveAttribute('aria-live', 'polite');
    await userEvent.click(screen.getByRole('button', { name: /Siguiente/ }));
    expect(alCambiar).toHaveBeenCalledWith(2);
    rerender(<Paginacion pagina={3} total={3} alCambiar={alCambiar} />);
    expect(screen.getByRole('button', { name: /Siguiente/ })).toBeDisabled();
    await userEvent.click(screen.getByRole('button', { name: /Anterior/ }));
    expect(alCambiar).toHaveBeenCalledWith(2);
    expect(await axe(container)).toHaveNoViolations();
  });

  it('con una sola página no se muestra', () => {
    const { container } = render(<Paginacion pagina={1} total={1} alCambiar={() => {}} />);
    expect(container).toBeEmptyDOMElement();
  });
});
