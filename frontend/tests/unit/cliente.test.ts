import { afterEach, describe, expect, it, vi } from 'vitest';
import { ErrorApi, fijarAlCerrarseLaSesion, fijarTokenCsrf, peticion } from '../../src/api/cliente';

function respuesta(status: number, cuerpo: unknown, cabeceras: Record<string, string> = {}) {
  return new Response(cuerpo === undefined ? null : JSON.stringify(cuerpo), {
    status,
    headers: { 'Content-Type': 'application/json', ...cabeceras },
  });
}

describe('cliente de la API', () => {
  afterEach(() => {
    vi.restoreAllMocks();
    fijarTokenCsrf(null);
  });

  it('envía la cookie, el token CSRF, la clave de idempotencia e If-Match', async () => {
    fijarTokenCsrf('tok-1');
    const f = vi.spyOn(globalThis, 'fetch').mockResolvedValue(respuesta(201, { ok: true }));
    await peticion('/procesos', { metodo: 'POST', cuerpo: { anio: 2026 }, version: 3 });
    const [url, init] = f.mock.calls[0];
    expect(url).toBe('/api/v1/procesos');
    expect(init?.credentials).toBe('include');
    const h = init?.headers as Record<string, string>;
    expect(h['X-CSRF-Token']).toBe('tok-1');
    expect(h['Idempotency-Key']).toMatch(/^[0-9a-f-]{36}$/);
    expect(h['If-Match']).toBe('"3"');
  });

  it('lee el Problema y da un mensaje claro ante 429 con Retry-After', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      respuesta(
        429,
        { type: 'about:blank', title: 'Too Many Requests', status: 429, codigo: 'LIMITE_EXCEDIDO' },
        { 'Retry-After': '7' },
      ),
    );
    const e = await peticion('/procesos').catch((x: unknown) => x);
    expect(e).toBeInstanceOf(ErrorApi);
    const err = e as ErrorApi;
    expect(err.codigo).toBe('LIMITE_EXCEDIDO');
    expect(err.reintentarEn).toBe(7);
    expect(err.message).toContain('Espere 7 segundos');
  });

  it('usa el detalle del Problema como mensaje', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      respuesta(409, {
        type: 'about:blank',
        title: 'Conflict',
        status: 409,
        codigo: 'PROCESO_DUPLICADO',
        detail: 'Ya existe el proceso 2026-II',
      }),
    );
    await expect(peticion('/procesos', { metodo: 'POST', cuerpo: {} })).rejects.toThrow(
      'Ya existe el proceso 2026-II',
    );
  });

  it('guarda el token CSRF que entrega /me', async () => {
    const f = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValueOnce(
        respuesta(200, { usuario: 'admin1', roles: [] }, { 'X-CSRF-Token': 'nuevo' }),
      )
      .mockResolvedValueOnce(respuesta(204, undefined));
    await peticion('/me');
    await peticion('/auth/logout', { metodo: 'POST' });
    const h = f.mock.calls[1][1]?.headers as Record<string, string>;
    expect(h['X-CSRF-Token']).toBe('nuevo');
  });
});

describe('sesión cerrada', () => {
  afterEach(() => {
    vi.restoreAllMocks();
    fijarAlCerrarseLaSesion(null);
  });

  it('un 401 en cualquier petición avisa que la sesión se cerró, con su motivo (RNF-22)', async () => {
    const avisos: (string | undefined)[] = [];
    fijarAlCerrarseLaSesion((codigo) => avisos.push(codigo));
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      respuesta(401, {
        type: 'about:blank',
        title: 'Unauthorized',
        status: 401,
        codigo: 'SESION_EXPIRADA',
      }),
    );
    await expect(peticion('/procesos')).rejects.toBeInstanceOf(ErrorApi);
    expect(avisos).toEqual(['SESION_EXPIRADA']);
  });

  it('el 401 de /me no avisa: es la propia comprobación de la sesión', async () => {
    const avisos: (string | undefined)[] = [];
    fijarAlCerrarseLaSesion((codigo) => avisos.push(codigo));
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      respuesta(401, {
        type: 'about:blank',
        title: 'Unauthorized',
        status: 401,
        codigo: 'NO_AUTENTICADO',
      }),
    );
    await expect(peticion('/me')).rejects.toBeInstanceOf(ErrorApi);
    expect(avisos).toEqual([]);
  });
});
