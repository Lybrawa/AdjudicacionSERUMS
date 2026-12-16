import { afterEach, describe, expect, it, vi } from 'vitest';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { axe } from 'vitest-axe';
import Armazon, { iniciales, migasDe } from '../../../src/app/Armazon';
import App from '../../../src/app/App';
import { TEXTO_AVISO_PROTOTIPO } from '../../../src/diseno';
import {
  CONSULTA_MOVIL,
  CONSULTA_TABLETA,
  reiniciarPreferencias,
} from '../../../src/diseno/preferencias';
import { montar, simularApi } from '../apoyo';

const admin = {
  usuario: 'admin1',
  nombre: 'Ana Quispe',
  roles: ['administrador_funcional' as const],
  institucion_id: null,
};
const proceso = {
  id: 'p1',
  anio: 2027,
  periodo: 'I',
  nombre: '2027-I',
  estado: 'EN_PREPARACION',
  version: 1,
};

function montarArmazon(ruta = '/tablero', alCerrarSesion = () => {}) {
  return montar(
    <Routes>
      <Route element={<Armazon usuario={admin} alCerrarSesion={alCerrarSesion} />}>
        <Route path="*" element={<h1>Contenido</h1>} />
      </Route>
    </Routes>,
    { ruta },
  );
}

afterEach(() => {
  vi.restoreAllMocks();
  reiniciarPreferencias();
});

describe('Armazón (T050) y barra lateral (T049)', () => {
  it('saltar al contenido, cabecera completa, main#contenido y aviso de prototipo; axe sin fallas', async () => {
    simularApi({
      'GET /procesos': { status: 200, cuerpo: [proceso] },
      'GET /avisos': {
        status: 200,
        cuerpo: [
          {
            id: 'a1',
            proceso_id: 'p1',
            texto: 'x',
            creado_en: '2026-12-01T10:00:00Z',
            leido: false,
          },
        ],
      },
      'GET /procesos/p1/cargas': {
        status: 200,
        cuerpo: {
          total: 3,
          elementos: ['c1', 'c2', 'c3'].map((id, i) => ({
            id,
            tipo: 'OFERTA',
            estado: i ? 'CON_ERRORES' : 'RECHAZADA',
            subido_por: 'admin1',
            subido_en: `2026-12-0${i + 1}T10:00:00Z`,
            institucion_id: id,
          })),
        },
      },
    });
    const { container } = montarArmazon('/procesos');
    expect(screen.getByRole('link', { name: 'Saltar al contenido' })).toHaveAttribute(
      'href',
      '#contenido',
    );
    expect(screen.getByRole('main')).toHaveAttribute('id', 'contenido');
    expect(screen.getByText(TEXTO_AVISO_PROTOTIPO)).toBeInTheDocument();
    expect(screen.getByText('Ana Quispe')).toBeInTheDocument();
    expect(screen.getByText('Administrador funcional')).toBeInTheDocument();
    expect(screen.getByText('AQ')).toHaveAttribute('aria-hidden', 'true');
    expect(screen.getByRole('button', { name: 'Cambiar a tema oscuro' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Activar el alto contraste' })).toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: 'Pausar la animación del fondo' }),
    ).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Cerrar sesión' })).toBeInTheDocument();
    const migas = screen.getByRole('navigation', { name: 'Migas de pan' });
    expect(within(migas).getByRole('link', { name: 'Inicio' })).toHaveAttribute('href', '/tablero');
    expect(within(migas).getByText('Procesos')).toHaveAttribute('aria-current', 'page');
    // Contadores en píldora azul.
    const barra = screen.getByRole('navigation', { name: 'Secciones' });
    // T125: cada número es un enlace aparte que lleva a lo pendiente.
    const cargas = await within(barra).findByRole('link', {
      name: 'Cargas: 3 pendientes, ir al primero',
    });
    expect(cargas).toHaveTextContent('3');
    expect(cargas.getAttribute('href')).toMatch(/^\/cargas\/c\d\?proceso=p1$/);
    expect(
      await within(barra).findByRole('link', { name: 'Procesos: 1 pendiente, ir al primero' }),
    ).toHaveAttribute('href', '/procesos/p1');
    expect(
      within(barra).getByRole('link', { name: 'Avisos de integridad: 1 pendiente, ir al primero' }),
    ).toHaveAttribute('href', '/avisos');
    expect(within(barra).getByRole('link', { name: 'Procesos' })).toHaveAttribute(
      'aria-current',
      'page',
    );
    expect(await axe(container)).toHaveNoViolations();
  });

  it('contraer guarda serums.barra; contraída cada ícono conserva su nombre y tooltip', async () => {
    simularApi({
      'GET /procesos': { status: 200, cuerpo: [] },
      'GET /avisos': { status: 200, cuerpo: [] },
    });
    const { container } = montarArmazon();
    await userEvent.click(screen.getByRole('button', { name: 'Contraer menú' }));
    expect(localStorage.getItem('serums.barra')).toBe('contraida');
    expect(screen.getByRole('complementary', { name: 'Menú principal' })).toHaveAttribute(
      'data-contraida',
      'true',
    );
    const enlace = screen.getByRole('link', { name: 'Oferta de plazas' });
    expect(enlace).toHaveAttribute('data-nombre', 'Oferta de plazas');
    expect(screen.getByRole('button', { name: 'Desplegar menú' })).toHaveAttribute(
      'aria-expanded',
      'false',
    );
    expect(await axe(container)).toHaveNoViolations();
    await userEvent.click(screen.getByRole('button', { name: 'Desplegar menú' }));
    expect(localStorage.getItem('serums.barra')).toBe('desplegada');
  });

  it('«Cerrar sesión» va al pie de la barra lateral y avisa; el fondo es una foto decorativa', async () => {
    simularApi({
      'GET /procesos': { status: 200, cuerpo: [] },
      'GET /avisos': { status: 200, cuerpo: [] },
    });
    const salir = vi.fn();
    const { container } = montarArmazon('/tablero', salir);
    const barra = screen.getByRole('complementary', { name: 'Menú principal' });
    expect(container.querySelector('[aria-hidden="true"][class*="fondo"]')).not.toBeNull();
    await userEvent.click(within(barra).getByRole('button', { name: 'Cerrar sesión' }));
    expect(salir).toHaveBeenCalled();
  });

  it('migas e iniciales', () => {
    expect(migasDe('/tablero')).toEqual([['Inicio', '/tablero'], ['Tablero']]);
    expect(migasDe('/otra')).toEqual([['Inicio', '/tablero'], ['Tablero']]);
    expect(migasDe('/procesos/x')).toEqual([
      ['Inicio', '/tablero'],
      ['Procesos', '/procesos'],
      ['Detalle'],
    ]);
    expect(migasDe('/procesos/x', 'SERUMS 2026-II')).toEqual([
      ['Inicio', '/tablero'],
      ['Procesos', '/procesos'],
      ['SERUMS 2026-II'],
    ]);
    expect(iniciales({ usuario: 'admin1' })).toBe('A');
    expect(iniciales({ usuario: 'x', nombre: 'rosa maría tello' })).toBe('RM');
  });
});

describe('Entrada (T051)', () => {
  it('muestra el logo animado mientras responde /me', () => {
    vi.spyOn(globalThis, 'fetch').mockImplementation(() => new Promise(() => {}));
    montar(<App />);
    const s = screen.getAllByRole('status')[0];
    expect(s).toHaveAttribute('aria-busy', 'true');
    expect(screen.getByText('Cargando…')).toBeInTheDocument();
  });

  it('al cerrar sesión muestra la salida y llama a la API', async () => {
    const llamadas = simularApi({
      'GET /me': { status: 200, cuerpo: admin },
      'GET /procesos': { status: 200, cuerpo: [] },
      'GET /avisos': { status: 200, cuerpo: [] },
      'POST /auth/logout': { status: 204, cuerpo: null },
    });
    montar(<App />);
    fireEvent.click(await screen.findByRole('button', { name: 'Cerrar sesión' }));
    expect(await screen.findByText('Cerrando sesión…')).toBeInTheDocument();
    await waitFor(() =>
      expect(llamadas.some((l) => l.metodo === 'POST' && l.url === '/auth/logout')).toBe(true),
    );
  });
});

describe('Armazón en celular y tableta (T067, US4)', () => {
  /** Hace que solo las consultas dadas se cumplan, como en un celular o una tableta. */
  function simularMedios(activas: string[]) {
    const oyentes = new Set<() => void>();
    vi.stubGlobal('matchMedia', (q: string) => ({
      matches: activas.includes(q),
      media: q,
      addEventListener: (_: string, f: () => void) => oyentes.add(f),
      removeEventListener: (_: string, f: () => void) => oyentes.delete(f),
    }));
    return oyentes;
  }

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('en celular la barra es un menú: se abre, se cierra al elegir y no guarda nada', async () => {
    localStorage.removeItem('serums.barra');
    simularMedios([CONSULTA_MOVIL]);
    simularApi({ 'GET /procesos': { status: 200, cuerpo: [] } });
    const usuario = userEvent.setup();
    montarArmazon('/tablero');
    const menu = document.getElementById('menu-principal')!;
    expect(menu).not.toBeVisible();
    const abrir = screen.getByRole('button', { name: 'Abrir menú' });
    expect(abrir).toHaveAttribute('aria-expanded', 'false');
    expect(abrir).toHaveAttribute('aria-controls', 'menu-principal');
    await usuario.click(abrir);
    expect(menu).toBeVisible();
    await waitFor(() => expect(within(menu).getByRole('link', { name: 'Inicio' })).toHaveFocus());
    expect(screen.getAllByRole('button', { name: 'Cerrar menú' })).toHaveLength(2);
    await usuario.click(within(menu).getByRole('link', { name: 'Procesos' }));
    expect(menu).not.toBeVisible();
    await waitFor(() => expect(screen.getByRole('button', { name: 'Abrir menú' })).toHaveFocus());
    expect(localStorage.getItem('serums.barra')).toBeNull();
  });

  it('en celular Escape, «Cerrar menú», el velo y el logo cierran el menú', async () => {
    simularMedios([CONSULTA_MOVIL]);
    simularApi({ 'GET /procesos': { status: 200, cuerpo: [] } });
    const usuario = userEvent.setup();
    const { container } = montarArmazon('/tablero');
    const menu = document.getElementById('menu-principal')!;
    const abrir = () => usuario.click(screen.getByRole('button', { name: /menú$/ }));

    await abrir();
    await usuario.keyboard('{Escape}');
    expect(menu).not.toBeVisible();

    await abrir();
    await usuario.click(within(menu).getByRole('button', { name: 'Cerrar menú' }));
    expect(menu).not.toBeVisible();

    await abrir();
    fireEvent.click(container.querySelector('[class*="velo"]')!);
    expect(menu).not.toBeVisible();

    await abrir();
    await usuario.click(within(menu).getAllByRole('link')[0]!);
    expect(menu).not.toBeVisible();

    await abrir();
    expect(menu).toBeVisible();
    await usuario.click(screen.getAllByRole('button', { name: 'Cerrar menú' })[0]!);
    expect(menu).not.toBeVisible();
  });

  it('en escritorio no hay botón de menú y la barra se puede contraer', () => {
    simularMedios([]);
    simularApi({ 'GET /procesos': { status: 200, cuerpo: [] } });
    montarArmazon('/tablero');
    expect(screen.queryByRole('button', { name: 'Abrir menú' })).toBeNull();
    expect(screen.getByRole('complementary', { name: 'Menú principal' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Contraer menú' })).toBeInTheDocument();
  });

  it('en tableta la barra empieza contraída si el usuario no eligió', () => {
    simularMedios([CONSULTA_TABLETA]);
    localStorage.removeItem('serums.barra');
    reiniciarPreferencias();
    simularApi({ 'GET /procesos': { status: 200, cuerpo: [] } });
    montarArmazon('/tablero');
    expect(screen.getByRole('button', { name: 'Desplegar menú' })).toBeInTheDocument();
  });

  it('en tableta respeta la barra que el usuario dejó desplegada', () => {
    simularMedios([CONSULTA_TABLETA]);
    localStorage.setItem('serums.barra', 'desplegada');
    reiniciarPreferencias();
    simularApi({ 'GET /procesos': { status: 200, cuerpo: [] } });
    montarArmazon('/tablero');
    expect(screen.getByRole('button', { name: 'Contraer menú' })).toBeInTheDocument();
  });

  it('al girar el celular a escritorio, el menú vuelve a ser barra', () => {
    const activas = [CONSULTA_MOVIL];
    const oyentes = new Set<() => void>();
    vi.stubGlobal('matchMedia', (q: string) => ({
      get matches() {
        return activas.includes(q);
      },
      addEventListener: (_: string, f: () => void) => oyentes.add(f),
      removeEventListener: (_: string, f: () => void) => oyentes.delete(f),
    }));
    simularApi({ 'GET /procesos': { status: 200, cuerpo: [] } });
    montarArmazon('/tablero');
    expect(screen.getByRole('button', { name: 'Abrir menú' })).toBeInTheDocument();
    activas.length = 0;
    act(() => oyentes.forEach((f) => f()));
    expect(screen.queryByRole('button', { name: 'Abrir menú' })).toBeNull();
  });
});
