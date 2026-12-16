import { afterEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import App from '../../src/app/App';
import { TEXTO_IDP_NO_DISPONIBLE } from '../../src/app/Entrada';
import { ErrorApi, peticion } from '../../src/api/cliente';
import { clienteConsultas, motivoCierreSesion } from '../../src/api/consultas';
import { json, montar, simularApi } from './apoyo';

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
    simularApi({
      'GET /me': {
        status: 401,
        cuerpo: { title: 'No autenticado', status: 401, codigo: 'NO_AUTENTICADO' },
      },
    });
    montar(<App />);
    expect(await screen.findByRole('link', { name: 'Iniciar sesión' })).toHaveAttribute(
      'href',
      '/api/v1/auth/login',
    );
    expect(screen.queryByText(/15 minutos sin actividad/)).not.toBeInTheDocument();
  });

  it('con la sesión expirada por inactividad lo avisa (RNF-22)', async () => {
    simularApi({
      'GET /me': {
        status: 401,
        cuerpo: { title: 'Sesión expirada', status: 401, codigo: 'SESION_EXPIRADA' },
      },
    });
    montar(<App />);
    expect(await screen.findByText(/15 minutos sin actividad/)).toBeInTheDocument();
  });

  it('si el servicio no responde avisa que el inicio de sesión no está disponible (US7-5)', async () => {
    simularApi({
      'GET /me': { status: 503, cuerpo: { title: 'Servicio no disponible', status: 503 } },
    });
    montar(<App />);
    expect(await screen.findByRole('alert')).toHaveTextContent(TEXTO_IDP_NO_DISPONIBLE);
    expect(screen.queryByRole('link', { name: 'Iniciar sesión' })).not.toBeInTheDocument();
  });

  it('con sesión entra al tablero y muestra al usuario con su rol', async () => {
    simularApi({
      'GET /me': { status: 200, cuerpo: admin },
      'GET /procesos': { status: 200, cuerpo: [] },
      'GET /avisos': { status: 200, cuerpo: [] },
    });
    montar(<App />);
    expect(await screen.findByRole('heading', { level: 1, name: /admin1\.$/ })).toBeInTheDocument();
    expect(screen.getByText('admin1', { selector: 'b' })).toBeInTheDocument();
    expect(screen.getByText('Administrador funcional')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Procesos' })).toHaveAttribute('href', '/procesos');
  });

  it('la Institución ofertante no ve Procesos ni Avisos en la barra', async () => {
    simularApi({
      'GET /me': {
        status: 200,
        cuerpo: { usuario: 'inst1', roles: ['institucion_ofertante'], institucion_id: 'INST-9' },
      },
      'GET /procesos': { status: 200, cuerpo: [] },
    });
    montar(<App />);
    expect(await screen.findByRole('link', { name: 'Oferta de plazas' })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Procesos' })).not.toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Avisos de integridad' })).not.toBeInTheDocument();
  });

  it('el Auditor ve el menú y la página de avisos; una ruta desconocida dice que no existe', async () => {
    simularApi({
      'GET /me': { status: 200, cuerpo: auditor },
      'GET /avisos': { status: 200, cuerpo: [] },
    });
    const { unmount } = montar(<App />, { ruta: '/avisos' });
    expect(
      await screen.findByRole('heading', { name: 'Avisos de integridad' }),
    ).toBeInTheDocument();
    expect(screen.getByText('Auditor (solo lectura) · INST-1')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Avisos de integridad' })).toHaveAttribute(
      'aria-current',
      'page',
    );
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
    expect(await screen.findByText('rol_nuevo')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Cerrar sesión' }));
    await waitFor(() => expect(limpiar).toHaveBeenCalled());
    expect(llamadas.some((l) => l.metodo === 'POST' && l.url === '/auth/logout')).toBe(true);
  });
});

// RNF-22 cierra la sesión tras 15 minutos sin peticiones, pero escribir en un formulario no hace
// peticiones: quien llenaba la configuración durante más de 15 minutos perdía la sesión y lo escrito.
describe('Aviso de actividad al servidor', () => {
  const inicio = new Date('2026-12-06T10:00:00Z').getTime();
  const minutos = (n: number) => inicio + n * 60_000;

  afterEach(() => {
    vi.useRealTimers();
    vi.restoreAllMocks();
  });

  it('mientras el usuario escribe o hace clic avisa como mucho una vez cada 5 minutos', async () => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(inicio);
    const llamadas = simularApi({
      'GET /me': { status: 200, cuerpo: admin },
      'GET /procesos': { status: 200, cuerpo: [] },
    });
    montar(<App />, { ruta: '/procesos' });
    expect(await screen.findByRole('heading', { name: 'Procesos SERUMS' })).toBeInTheDocument();
    const avisos = () => llamadas.filter((l) => l.url === '/me').length;
    const antes = avisos();

    vi.setSystemTime(minutos(4));
    fireEvent.keyDown(document.body, { key: 'a' });
    fireEvent.pointerDown(document.body);
    expect(avisos()).toBe(antes);

    vi.setSystemTime(minutos(14));
    expect(avisos()).toBe(antes); // sin interacción no se avisa nada
    fireEvent.input(document.body);
    await waitFor(() => expect(avisos()).toBe(antes + 1));

    vi.setSystemTime(minutos(15));
    fireEvent.keyDown(document.body, { key: 'b' });
    expect(avisos()).toBe(antes + 1);

    vi.setSystemTime(minutos(19));
    fireEvent.pointerDown(document.body);
    await waitFor(() => expect(avisos()).toBe(antes + 2));
  });

  it('si la sesión ya se cerró por inactividad, al volver a usar la web lo avisa', async () => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(inicio);
    let expirada = false;
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (url) => {
      const ruta = String(url).replace('/api/v1', '');
      if (ruta === '/me' && expirada)
        return json(401, { title: 'Sesión expirada', status: 401, codigo: 'SESION_EXPIRADA' });
      if (ruta === '/me') return json(200, admin);
      return json(200, []);
    });
    montar(<App />, { ruta: '/procesos' });
    expect(await screen.findByRole('heading', { name: 'Procesos SERUMS' })).toBeInTheDocument();

    // Algo escrito en la página antes de que la sesión venza.
    const campo = document.createElement('input');
    campo.setAttribute('aria-label', 'Borrador');
    screen.getByRole('main').append(campo);
    campo.value = 'texto sin guardar';

    expirada = true;
    vi.setSystemTime(minutos(20));
    fireEvent.keyDown(document.body, { key: 'a' });
    // T077 (RNF-22): un diálogo sobre la página, que sigue montada con lo escrito.
    const dialogo = await screen.findByRole('dialog', { name: 'Su sesión se cerró' });
    expect(dialogo).toHaveTextContent('Su sesión se cerró tras 15 minutos sin actividad.');
    expect(within(dialogo).getByRole('link', { name: 'Iniciar sesión de nuevo' })).toHaveAttribute(
      'href',
      '/api/v1/auth/login',
    );
    expect(
      screen.getByRole('heading', { name: 'Procesos SERUMS', hidden: true }),
    ).toBeInTheDocument();
    expect(
      (screen.getByLabelText('Borrador', { selector: 'input' }) as HTMLInputElement).value,
    ).toBe('texto sin guardar');

    // «Seguir en esta página» lo cierra y deja copiar lo escrito.
    fireEvent.click(within(dialogo).getByRole('button', { name: 'Seguir en esta página' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(screen.getByLabelText('Borrador')).toBeInTheDocument();
  });

  it('una sesión que ya no es válida, sin vencer por inactividad, también se avisa en el diálogo', async () => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(inicio);
    let cerrada = false;
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (url) => {
      const ruta = String(url).replace('/api/v1', '');
      if (ruta === '/me' && cerrada)
        return json(401, { title: 'No autenticado', status: 401, codigo: 'NO_AUTENTICADO' });
      if (ruta === '/me') return json(200, admin);
      return json(200, []);
    });
    montar(<App />, { ruta: '/procesos' });
    expect(await screen.findByRole('heading', { name: 'Procesos SERUMS' })).toBeInTheDocument();
    cerrada = true;
    vi.setSystemTime(minutos(6));
    fireEvent.keyDown(document.body, { key: 'a' });
    expect(await screen.findByRole('dialog', { name: 'Su sesión se cerró' })).toHaveTextContent(
      'Su sesión ya no es válida.',
    );
  });

  it('deja de escuchar al cerrar la página', async () => {
    simularApi({
      'GET /me': { status: 200, cuerpo: admin },
      'GET /procesos': { status: 200, cuerpo: [] },
    });
    const quitar = vi.spyOn(document, 'removeEventListener');
    const { unmount } = montar(<App />, { ruta: '/procesos' });
    expect(await screen.findByRole('heading', { name: 'Procesos SERUMS' })).toBeInTheDocument();
    unmount();
    expect(quitar.mock.calls.map(([evento]) => evento)).toEqual(
      expect.arrayContaining(['keydown', 'pointerdown', 'input']),
    );
  });
});

describe('Cliente de consultas', () => {
  afterEach(() => vi.restoreAllMocks());

  it('no reintenta errores 4xx y reintenta hasta dos veces los demás', () => {
    const retry = clienteConsultas.getDefaultOptions().queries!.retry as (
      n: number,
      e: unknown,
    ) => boolean;
    expect(retry(0, new ErrorApi(404, { type: 'about:blank', title: 'x', status: 404 }))).toBe(
      false,
    );
    expect(retry(0, new ErrorApi(503, { type: 'about:blank', title: 'x', status: 503 }))).toBe(
      true,
    );
    expect(retry(2, new Error('red'))).toBe(false);
  });

  it('un 401 en otra petición guarda el motivo del cierre de sesión', async () => {
    simularApi({
      'GET /procesos': {
        status: 401,
        cuerpo: { title: 'x', status: 401, codigo: 'SESION_EXPIRADA' },
      },
    });
    const invalidar = vi.spyOn(clienteConsultas, 'invalidateQueries');
    await expect(peticion('/procesos')).rejects.toBeInstanceOf(ErrorApi);
    expect(motivoCierreSesion()).toBe('SESION_EXPIRADA');
    expect(invalidar).toHaveBeenCalledWith({ queryKey: ['me'] });
  });

  it('si el error no trae JSON usa el texto del estado HTTP', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response('caído', { status: 502, statusText: 'Bad Gateway' }),
    );
    await expect(peticion('/x')).rejects.toThrow('Bad Gateway');
  });

  it('una respuesta que no es JSON se devuelve como archivo', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response('a,b', { status: 200, headers: { 'Content-Type': 'text/csv' } }),
    );
    const r = await peticion<Blob>('/x');
    expect(await r.text()).toBe('a,b');
  });
});
