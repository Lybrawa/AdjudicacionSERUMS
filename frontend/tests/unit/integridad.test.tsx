import { afterEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { MemoryRouter } from 'react-router';
import { Incidentes } from '../../src/features/integridad/Incidentes';
import { DetalleIncidente } from '../../src/features/integridad/DetalleIncidente';
import { BandejaAvisos } from '../../src/features/integridad/BandejaAvisos';

function json(status: number, cuerpo: unknown) {
  return new Response(status === 204 ? null : JSON.stringify(cuerpo), {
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
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter>{ui}</MemoryRouter>
    </QueryClientProvider>,
  );
}

const incidente = {
  id: 'i1',
  proceso_id: 'p1',
  detectado_en: '2026-12-05T15:00:00Z',
  origen: 'PASO:ABRIR_INSCRIPCION',
  elementos: ['PADRON'],
  estado: 'ABIERTO',
  hay_adjudicaciones: false,
  informe_impacto: {
    registros_alterados: [{ elemento: 'PADRON', clave: '90000001|MEDICINA', accion: 'MODIFICAR' }],
    adjudicaciones_afectadas: [],
  },
  fuente_restauracion: null,
  resolucion_numero: null,
  resuelto_por: null,
  resuelto_en: null,
};

describe('Incidentes', () => {
  afterEach(() => vi.restoreAllMocks());

  it('lista los incidentes con su estado y elementos', async () => {
    simularApi({ 'GET /procesos/p1/incidentes': { status: 200, cuerpo: [incidente] } });
    conConsultas(<Incidentes procesoId="p1" />);
    expect(await screen.findByRole('cell', { name: 'Padrón' })).toBeInTheDocument();
    expect(screen.getByText('Abierto')).toBeInTheDocument();
  });

  it('el detalle muestra los registros alterados y el Aprobador puede restaurar', async () => {
    const llamadas = simularApi({
      'GET /incidentes/i1': { status: 200, cuerpo: incidente },
      'POST /incidentes/i1/restaurar': {
        status: 200,
        cuerpo: { ...incidente, estado: 'RESTAURADO', fuente_restauracion: 'SNAPSHOT' },
      },
    });
    conConsultas(<DetalleIncidente incidenteId="i1" procesoId="p1" puedeDecidir />);
    expect(await screen.findByRole('cell', { name: '90000001|MEDICINA' })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Restaurar la versión publicada' }));
    await waitFor(() =>
      expect(llamadas.some((l) => l.url === '/incidentes/i1/restaurar')).toBe(true),
    );
  });

  it('registrar la resolución exige número y descripción', async () => {
    const llamadas = simularApi({
      'GET /incidentes/i1': { status: 200, cuerpo: { ...incidente, estado: 'RESTAURADO' } },
      'POST /incidentes/i1/resolver': { status: 200, cuerpo: { ...incidente, estado: 'RESUELTO' } },
    });
    conConsultas(<DetalleIncidente incidenteId="i1" procesoId="p1" puedeDecidir />);
    const boton = await screen.findByRole('button', { name: 'Registrar resolución' });
    expect(boton).toBeDisabled();
    await userEvent.type(screen.getByLabelText(/Número de resolución/), 'RD 050-2026');
    await userEvent.type(screen.getByLabelText(/Descripción/), 'Se restauró el padrón');
    await userEvent.click(boton);
    await waitFor(() =>
      expect(llamadas.some((l) => l.url === '/incidentes/i1/resolver')).toBe(true),
    );
    expect(JSON.parse(llamadas.find((l) => l.metodo === 'POST')!.init?.body as string)).toEqual({
      resolucion_numero: 'RD 050-2026',
      descripcion: 'Se restauró el padrón',
    });
  });

  it('sin permiso de decidir no ofrece acciones', async () => {
    simularApi({ 'GET /incidentes/i1': { status: 200, cuerpo: incidente } });
    conConsultas(<DetalleIncidente incidenteId="i1" procesoId="p1" puedeDecidir={false} />);
    await screen.findByRole('cell', { name: '90000001|MEDICINA' });
    expect(screen.queryByRole('button', { name: /Restaurar/ })).not.toBeInTheDocument();
  });
});

describe('BandejaAvisos', () => {
  afterEach(() => vi.restoreAllMocks());

  it('muestra los avisos sin leer y permite marcarlos como leídos', async () => {
    const llamadas = simularApi({
      'GET /avisos': {
        status: 200,
        cuerpo: [
          {
            id: 'a1',
            proceso_id: 'p1',
            incidente_id: 'i1',
            texto: 'Incidente en el proceso 2026-II',
            creado_en: '2026-12-05T15:00:00Z',
            leido: false,
          },
        ],
      },
      'POST /avisos/a1/leer': { status: 204, cuerpo: null },
    });
    conConsultas(<BandejaAvisos />);
    const region = await screen.findByRole('region', { name: /Avisos sin leer/ });
    expect(region).toHaveTextContent('Incidente en el proceso 2026-II');
    await userEvent.click(screen.getByRole('button', { name: /Marcar como leído/ }));
    await waitFor(() => expect(llamadas.some((l) => l.url === '/avisos/a1/leer')).toBe(true));
  });

  it('sin avisos no muestra nada', async () => {
    simularApi({ 'GET /avisos': { status: 200, cuerpo: [] } });
    const { container } = conConsultas(<BandejaAvisos />);
    await waitFor(() => expect(container).toBeEmptyDOMElement());
  });
});
