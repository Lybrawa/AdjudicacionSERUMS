import { afterEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { Preparacion } from '../../src/features/procesos/Preparacion';
import { Huellas } from '../../src/features/procesos/Huellas';

function json(status: number, cuerpo: unknown) {
  return new Response(JSON.stringify(cuerpo), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

function simularApi(rutas: Record<string, { status: number; cuerpo: unknown }>) {
  const llamadas: { metodo: string; url: string; init?: RequestInit }[] = [];
  vi.spyOn(globalThis, 'fetch').mockImplementation(async (url, init) => {
    const metodo = init?.method ?? 'GET';
    const u = String(url).replace('/api/v1', '');
    llamadas.push({ metodo, url: u, init });
    const r = rutas[`${metodo} ${u}`];
    return r
      ? json(r.status, r.cuerpo)
      : json(404, { type: 'about:blank', title: 'Not Found', status: 404 });
  });
  return llamadas;
}

function conConsultas(ui: ReactNode) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(<QueryClientProvider client={qc}>{ui}</QueryClientProvider>);
}

const huella = (elemento: string, valor: string) => ({
  cierre: 1,
  elemento,
  version_id: '00000000-0000-0000-0000-000000000001',
  algoritmo: 'SHA-256',
  valor,
  calculada_en: '2026-12-05T15:00:00Z',
  calculada_por: 'admin1',
});

describe('Marcar listo para convocar', () => {
  afterEach(() => vi.restoreAllMocks());

  it('pide confirmación y envía la versión del proceso', async () => {
    const llamadas = simularApi({
      'GET /procesos/p1/preparacion': {
        status: 200,
        cuerpo: { puede_cerrarse: true, faltantes: [] },
      },
      'POST /procesos/p1/listo-para-convocar': {
        status: 200,
        cuerpo: {
          proceso: { id: 'p1', estado: 'LISTO_PARA_CONVOCAR' },
          huellas: [huella('OFERTA', 'ab'.repeat(32))],
        },
      },
    });
    conConsultas(<Preparacion procesoId="p1" puedeCerrar versionProceso={7} />);
    await userEvent.click(
      await screen.findByRole('button', { name: 'Marcar listo para convocar' }),
    );
    const dialogo = screen.getByRole('dialog', { name: /Marcar el proceso como listo/ });
    expect(within(dialogo).getByText(/quedarán congelados/)).toBeInTheDocument();
    await userEvent.click(within(dialogo).getByRole('button', { name: 'Marcar listo' }));
    await waitFor(() => expect(llamadas.some((l) => l.metodo === 'POST')).toBe(true));
    const post = llamadas.find((l) => l.metodo === 'POST')!;
    expect((post.init?.headers as Record<string, string>)['If-Match']).toBe('"7"');
  });

  it('sin todo listo no ofrece el botón', async () => {
    simularApi({
      'GET /procesos/p1/preparacion': {
        status: 200,
        cuerpo: { puede_cerrarse: false, faltantes: ['Falta el padrón'] },
      },
    });
    conConsultas(<Preparacion procesoId="p1" puedeCerrar versionProceso={7} />);
    expect(await screen.findByText('Falta el padrón')).toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: 'Marcar listo para convocar' }),
    ).not.toBeInTheDocument();
  });
});

describe('Huellas', () => {
  afterEach(() => vi.restoreAllMocks());

  it('lista las huellas por cierre y muestra el resultado de verificarlas', async () => {
    const llamadas = simularApi({
      'GET /procesos/p1/huellas': {
        status: 200,
        cuerpo: [huella('CONFIGURACION', 'aa'.repeat(32)), huella('PADRON', 'bb'.repeat(32))],
      },
      'POST /procesos/p1/huellas/verificar': {
        status: 200,
        cuerpo: {
          incidente_id: null,
          resultados: [
            {
              elemento: 'CONFIGURACION',
              guardada: 'aa'.repeat(32),
              recalculada: 'aa'.repeat(32),
              coincide: true,
            },
            {
              elemento: 'PADRON',
              guardada: 'bb'.repeat(32),
              recalculada: 'cc'.repeat(32),
              coincide: false,
            },
          ],
        },
      },
    });
    conConsultas(<Huellas procesoId="p1" />);
    expect(await screen.findByRole('cell', { name: 'aa'.repeat(32) })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Verificar huellas' }));
    const resultado = await screen.findByRole('status');
    expect(resultado).toHaveTextContent('Configuración: coincide');
    expect(resultado).toHaveTextContent('Padrón: NO coincide');
    // Tras verificar se vuelven a pedir las huellas del proceso (y con ellas su estado e incidentes).
    await waitFor(() =>
      expect(
        llamadas.filter((l) => l.metodo === 'GET' && l.url === '/procesos/p1/huellas'),
      ).toHaveLength(2),
    );
  });
});
