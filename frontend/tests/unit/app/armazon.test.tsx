import { afterEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { axe } from 'vitest-axe';
import Armazon, { iniciales, migasDe } from '../../../src/app/Armazon';
import App from '../../../src/app/App';
import { TEXTO_AVISO_PROTOTIPO } from '../../../src/diseno';
import { reiniciarPreferencias } from '../../../src/diseno/preferencias';
import { montar, simularApi } from '../apoyo';

const admin = { usuario: 'admin1', nombre: 'Ana Quispe', roles: ['administrador_funcional' as const], institucion_id: null };
const proceso = { id: 'p1', anio: 2027, periodo: 'I', nombre: '2027-I', estado: 'EN_PREPARACION', version: 1 };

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
      'GET /avisos': { status: 200, cuerpo: [{ id: 'a1', proceso_id: 'p1', texto: 'x', creado_en: '2026-12-01T10:00:00Z', leido: false }] },
      'GET /procesos/p1/cargas?estado=CON_ERRORES&tamano=1': { status: 200, cuerpo: { total: 2, elementos: [] } },
      'GET /procesos/p1/cargas?estado=RECHAZADA&tamano=1': { status: 200, cuerpo: { total: 1, elementos: [] } },
    });
    const { container } = montarArmazon('/procesos');
    expect(screen.getByRole('link', { name: 'Saltar al contenido' })).toHaveAttribute('href', '#contenido');
    expect(screen.getByRole('main')).toHaveAttribute('id', 'contenido');
    expect(screen.getByText(TEXTO_AVISO_PROTOTIPO)).toBeInTheDocument();
    expect(screen.getByText('Ana Quispe')).toBeInTheDocument();
    expect(screen.getByText('Administrador funcional')).toBeInTheDocument();
    expect(screen.getByText('AQ')).toHaveAttribute('aria-hidden', 'true');
    expect(screen.getByRole('button', { name: /Tema:/ })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Cerrar sesión' })).toBeInTheDocument();
    const migas = screen.getByRole('navigation', { name: 'Migas de pan' });
    expect(within(migas).getByRole('link', { name: 'Inicio' })).toHaveAttribute('href', '/tablero');
    expect(within(migas).getByText('Procesos')).toHaveAttribute('aria-current', 'page');
    // Contadores en píldora azul.
    const barra = screen.getByRole('navigation', { name: 'Secciones' });
    expect(await within(barra).findByLabelText('3 pendientes')).toHaveTextContent('3');
    expect(within(barra).getByLabelText('1 pendiente')).toHaveTextContent('1');
    expect(within(barra).getByRole('link', { name: /Procesos/ })).toHaveAttribute('aria-current', 'page');
    expect(await axe(container)).toHaveNoViolations();
  });

  it('contraer guarda serums.barra; contraída cada ícono conserva su nombre y tooltip', async () => {
    simularApi({ 'GET /procesos': { status: 200, cuerpo: [] }, 'GET /avisos': { status: 200, cuerpo: [] } });
    const { container } = montarArmazon();
    await userEvent.click(screen.getByRole('button', { name: 'Contraer menú' }));
    expect(localStorage.getItem('serums.barra')).toBe('contraida');
    expect(screen.getByRole('complementary', { name: 'Menú principal' })).toHaveAttribute('data-contraida', 'true');
    const enlace = screen.getByRole('link', { name: 'Oferta de plazas' });
    expect(enlace).toHaveAttribute('data-nombre', 'Oferta de plazas');
    expect(screen.getByRole('button', { name: 'Desplegar menú' })).toHaveAttribute('aria-expanded', 'false');
    expect(await axe(container)).toHaveNoViolations();
    await userEvent.click(screen.getByRole('button', { name: 'Desplegar menú' }));
    expect(localStorage.getItem('serums.barra')).toBe('desplegada');
  });

  it('«Cerrar sesión» va al pie de la barra lateral y avisa; el fondo es una foto decorativa', async () => {
    simularApi({ 'GET /procesos': { status: 200, cuerpo: [] }, 'GET /avisos': { status: 200, cuerpo: [] } });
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
    expect(migasDe('/procesos/x')).toEqual([['Inicio', '/tablero'], ['Procesos', '/procesos'], ['Detalle']]);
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
    await waitFor(() => expect(llamadas.some((l) => l.metodo === 'POST' && l.url === '/auth/logout')).toBe(true));
  });
});
