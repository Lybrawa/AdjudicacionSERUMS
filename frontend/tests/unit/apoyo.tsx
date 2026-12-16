import { vi } from 'vitest';
import { render } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter, Route, Routes } from 'react-router';
import type { ReactNode } from 'react';

export function json(status: number, cuerpo: unknown, cabeceras: Record<string, string> = {}) {
  if (status === 204) return new Response(null, { status });
  return new Response(JSON.stringify(cuerpo), {
    status,
    headers: { 'Content-Type': 'application/json', ...cabeceras },
  });
}

export type Respuesta = { status: number; cuerpo: unknown };

/** Simula la API: responde según "MÉTODO /ruta?consulta" o, si no está, "MÉTODO /ruta"; si tampoco, 404. */
export function simularApi(rutas: Record<string, Respuesta>) {
  const llamadas: { metodo: string; url: string; init?: RequestInit }[] = [];
  vi.spyOn(globalThis, 'fetch').mockImplementation(async (url, init) => {
    const metodo = init?.method ?? 'GET';
    const u = String(url).replace('/api/v1', '');
    llamadas.push({ metodo, url: u, init });
    const r = rutas[`${metodo} ${u}`] ?? rutas[`${metodo} ${u.split('?')[0]}`];
    if (!r)
      return json(404, {
        type: 'about:blank',
        title: 'Not Found',
        status: 404,
        codigo: 'NO_ENCONTRADO',
      });
    return json(r.status, r.cuerpo);
  });
  return llamadas;
}

/** Rutas del detalle de un proceso (002, FR-023a): la raíz, cada paso y cada vista del encabezado. */
export const RUTAS_PROCESO = [
  '/procesos/:procesoId',
  '/procesos/:procesoId/paso/:n',
  '/procesos/:procesoId/:vista',
];

/** Renderiza con un cliente de consultas nuevo y un enrutador en memoria. */
export function montar(
  ui: ReactNode,
  {
    ruta = '/',
    patron,
  }: { ruta?: string | { pathname: string; state: unknown }; patron?: string | string[] } = {},
) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter initialEntries={[ruta]}>
        {patron ? (
          <Routes>
            {(Array.isArray(patron) ? patron : [patron]).map((p) => (
              <Route key={p} path={p} element={ui} />
            ))}
            <Route path="*" element={<p>Otra página</p>} />
          </Routes>
        ) : (
          ui
        )}
      </MemoryRouter>
    </QueryClientProvider>,
  );
}
