import { afterEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import App from '../../src/app/App';
import { ErrorApi, peticion } from '../../src/api/cliente';
import { clienteConsultas, motivoCierreSesion } from '../../src/api/consultas';
import { montar, simularApi } from './apoyo';

const admin = { usuario: 'admin1', roles: ['administrador_funcional'] };
const auditor = { usuario: 'auditor1', roles: ['auditor'], institucion_id: 'INST-1' };

describe('App y navegación', () => {
  afterEach(() => vi.restoreAllMocks());

  it('muestra "Cargando…" mientras consulta la sesión', () => {
    vi.spyOn(globalThis, 'fetch').mockImplementation(() => new Promise(() => {}));
    montar(<App />);
    expect(screen.getByRole('status')).toHaveTextContent('Cargando…');
  });

  it('sin sesión muestra el inicio de sesión', async () => {
    simularApi({ 'GET /me': { status: 401, cuerpo: { title: 'No autenticado', status: 401, codigo: 'NO_AUTENTICADO' } } });
    montar(<App />);
    expect(await screen.findByRole('link', { name: 'Iniciar sesión' })).toHaveAttribute('href', '/api/v1/auth/login');
    expect(screen.queryByText(/15 minutos sin actividad/)).not.toBeInTheDocument();
  });

  it('con la sesión expirada por inactividad lo avisa (RNF-22)', async () => {
    simularApi({ 'GET /me': { status: 401, cuerpo: { title: 'Sesión expirada', status: 401, codigo: 'SESION_EXPIRADA' } } });
    montar(<App />);
    expect(await screen.findByText(/15 minutos sin actividad/)).toBeInTheDocument();
  });

  it('si la API falla por otra causa muestra el error', async () => {
    simularApi({ 'GET /me': { status: 503, cuerpo: { title: 'Servicio no disponible', status: 503 } } });
    montar(<App />);
    expect(await screen.findByRole('alert')).toHaveTextContent('No se pudo conectar con el sistema: Servicio no disponible');
  });

  it('con sesión redirige a la lista de procesos y muestra al usuario sin el menú de avisos', async () => {
    simularApi({ 'GET /me': { status: 200, cuerpo: admin }, 'GET /procesos': { status: 200, cuerpo: [] } });
    montar(<App />);
    expect(await screen.findByRole('heading', { name: 'Procesos SERUMS' })).toBeInTheDocument();
    expect(screen.getByText('admin1 · Administrador funcional')).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Avisos' })).not.toBeInTheDocument();
  });

  it('el Auditor ve el menú y la página de avisos; una ruta desconocida dice que no existe', async () => {
    simularApi({ 'GET /me': { status: 200, cuerpo: auditor }, 'GET /avisos': { status: 200, cuerpo: [] } });
    const { unmount } = montar(<App />, { ruta: '/avisos' });
    expect(await screen.findByRole('heading', { name: 'Avisos de integridad' })).toBeInTheDocument();
    expect(screen.getByText('auditor1 · Auditor (solo lectura) · INST-1')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Avisos' })).toBeInTheDocument();
    expect(await screen.findByText('No hay avisos.')).toBeInTheDocument();
    unmount();
    montar(<App />, { ruta: '/no-existe' });
    expect(await screen.findByText('La página no existe.')).toBeInTheDocument();
  });

  it('cerrar sesión llama a la API y limpia las consultas', async () => {
    const llamadas = simularApi({
      'GET /me': { status: 200, cuerpo: { usuario: 'x', roles: ['rol_nuevo'] } },
      'GET /procesos': { status: 200, cuerpo: [] },
      'POST /auth/logout': { status: 204, cuerpo: null },
    });
    const limpiar = vi.spyOn(clienteConsultas, 'clear');
    montar(<App />);
    expect(await screen.findByText('x · rol_nuevo')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Cerrar sesión' }));
    await waitFor(() => expect(limpiar).toHaveBeenCalled());
    expect(llamadas.some((l) => l.metodo === 'POST' && l.url === '/auth/logout')).toBe(true);
  });
});

describe('Cliente de consultas', () => {
  afterEach(() => vi.restoreAllMocks());

  it('no reintenta errores 4xx y reintenta hasta dos veces los demás', () => {
    const retry = clienteConsultas.getDefaultOptions().queries!.retry as (n: number, e: unknown) => boolean;
    expect(retry(0, new ErrorApi(404, { type: 'about:blank', title: 'x', status: 404 }))).toBe(false);
    expect(retry(0, new ErrorApi(503, { type: 'about:blank', title: 'x', status: 503 }))).toBe(true);
    expect(retry(2, new Error('red'))).toBe(false);
  });

  it('un 401 en otra petición guarda el motivo del cierre de sesión', async () => {
    simularApi({ 'GET /procesos': { status: 401, cuerpo: { title: 'x', status: 401, codigo: 'SESION_EXPIRADA' } } });
    const invalidar = vi.spyOn(clienteConsultas, 'invalidateQueries');
    await expect(peticion('/procesos')).rejects.toBeInstanceOf(ErrorApi);
    expect(motivoCierreSesion()).toBe('SESION_EXPIRADA');
    expect(invalidar).toHaveBeenCalledWith({ queryKey: ['me'] });
  });

  it('si el error no trae JSON usa el texto del estado HTTP', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response('caído', { status: 502, statusText: 'Bad Gateway' }));
    await expect(peticion('/x')).rejects.toThrow('Bad Gateway');
  });

  it('una respuesta que no es JSON se devuelve como archivo', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response('a,b', { status: 200, headers: { 'Content-Type': 'text/csv' } }));
    const r = await peticion<Blob>('/x');
    expect(await r.text()).toBe('a,b');
  });
});
