import { vi } from 'vitest';
import { render } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter, Route, Routes } from 'react-router';
import type { ReactNode } from 'react';

export function json(status: number, cuerpo: unknown, cabeceras: Record<string, string> = {}) {
  if (status === 204) return new Response(null, { status });
  return new Response(JSON.stringify(cuerpo), { status, headers: { 'Content-Type': 'application/json', ...cabeceras } });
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
    if (!r) return json(404, { type: 'about:blank', title: 'Not Found', status: 404, codigo: 'NO_ENCONTRADO' });
    return json(r.status, r.cuerpo);
  });
  return llamadas;
}

/** Renderiza con un cliente de consultas nuevo y un enrutador en memoria. */
export function montar(ui: ReactNode, { ruta = '/', patron }: { ruta?: string; patron?: string } = {}) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter initialEntries={[ruta]}>
        {patron ? (
          <Routes>
            <Route path={patron} element={ui} />
            <Route path="*" element={<p>Otra página</p>} />
          </Routes>
        ) : (
          ui
        )}
      </MemoryRouter>
    </QueryClientProvider>,
  );
}
