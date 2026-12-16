import { afterEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { RevisarOferta } from '../../src/features/oferta/RevisarOferta';
import type { OfertaVersion } from '../../src/features/oferta/api';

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

const borrador = {
  id: 'v1',
  numero: 2,
  ambito: 'NACIONAL',
  estado: 'BORRADOR',
  creado_por: 'admin1',
  creado_en: '2026-12-05T15:00:00Z',
  totales: { total: 4 },
} as unknown as OfertaVersion;

describe('RevisarOferta', () => {
  afterEach(() => vi.restoreAllMocks());

  it('aprueba con el número de resolución', async () => {
    const llamadas = simularApi({
      'POST /procesos/p1/oferta/versiones/v1/aprobar': {
        status: 200,
        cuerpo: { ...borrador, estado: 'APROBADA' },
      },
    });
    conConsultas(<RevisarOferta procesoId="p1" version={borrador} usuario="aprobador1" />);
    const aprobar = screen.getByRole('button', { name: 'Aprobar oferta' });
    expect(aprobar).toBeDisabled();
    await userEvent.type(screen.getByLabelText(/Número de resolución/), 'RD 123-2026');
    await userEvent.click(aprobar);
    await waitFor(() => expect(llamadas).toHaveLength(1));
    expect(JSON.parse(llamadas[0].init?.body as string)).toEqual({ resolucion: 'RD 123-2026' });
    expect(await screen.findByRole('status')).toHaveTextContent('Oferta aprobada');
  });

  it('devuelve con observaciones obligatorias', async () => {
    const llamadas = simularApi({
      'POST /procesos/p1/oferta/versiones/v1/devolver': {
        status: 200,
        cuerpo: { ...borrador, estado: 'DEVUELTA' },
      },
    });
    conConsultas(<RevisarOferta procesoId="p1" version={borrador} usuario="aprobador1" />);
    const devolver = screen.getByRole('button', { name: 'Devolver oferta' });
    expect(devolver).toBeDisabled();
    await userEvent.type(screen.getByLabelText(/Observaciones/), 'Falta EsSalud');
    await userEvent.click(devolver);
    await waitFor(() => expect(llamadas[0]?.url).toBe('/procesos/p1/oferta/versiones/v1/devolver'));
  });

  it('a quien la cargó le explica que no puede aprobarla', () => {
    simularApi({});
    conConsultas(<RevisarOferta procesoId="p1" version={borrador} usuario="admin1" />);
    expect(screen.getByText(/Usted cargó esta oferta/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Aprobar oferta' })).not.toBeInTheDocument();
  });

  it('si la versión fue reemplazada lo dice con claridad', async () => {
    simularApi({
      'POST /procesos/p1/oferta/versiones/v1/aprobar': {
        status: 409,
        cuerpo: {
          type: 'about:blank',
          title: 'Conflict',
          status: 409,
          codigo: 'VERSION_REEMPLAZADA',
          detail: 'Esta versión fue reemplazada',
        },
      },
    });
    conConsultas(<RevisarOferta procesoId="p1" version={borrador} usuario="aprobador1" />);
    await userEvent.type(screen.getByLabelText(/Número de resolución/), 'RD 123-2026');
    await userEvent.click(screen.getByRole('button', { name: 'Aprobar oferta' }));
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Se cargó una oferta nueva mientras revisaba',
    );
  });
});
