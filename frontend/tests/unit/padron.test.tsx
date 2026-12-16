import { afterEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { MemoryRouter } from 'react-router';
import { CargarPadron } from '../../src/features/padron/CargarPadron';
import { ComparacionPadron } from '../../src/features/padron/ComparacionPadron';
import { DecisionPadron } from '../../src/features/padron/DecisionPadron';
import { RegistroArchivos } from '../../src/features/cargas/RegistroArchivos';
import { ConsultaAuditoria } from '../../src/features/auditoria/ConsultaAuditoria';
import type { PadronVersion } from '../../src/features/padron/api';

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

function conConsultas(ui: ReactNode) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter>{ui}</MemoryRouter>
    </QueryClientProvider>,
  );
}

const carga = (id: string, por: string) => ({
  id,
  tipo: 'PADRON',
  nombre_archivo: 'padron.csv',
  sha256_archivo: 'ab'.repeat(32),
  estado: 'ACEPTADA',
  subido_por: por,
  subido_en: '2026-12-05T15:00:00Z',
  filas_totales: 2,
  filas_con_error: 0,
  puede_descargar: true,
  analisis_antivirus: 'LIMPIO',
});

const pendiente = {
  id: 'v1',
  numero: 1,
  estado: 'PENDIENTE_APROBACION',
  carga_a: carga('c1', 'admin1'),
  carga_b: carga('c2', 'admin2'),
  coinciden: false,
  diferencias: 1,
  totales: { total: 2, por_profesion: { MEDICINA: 2 } },
} as unknown as PadronVersion;

describe('CargarPadron', () => {
  afterEach(() => vi.restoreAllMocks());

  it('envía el archivo, el SHA-256 declarado y la versión del proceso, e indica el estado del padrón', async () => {
    const llamadas = simularApi({
      'POST /procesos/p1/padron/cargas': {
        status: 201,
        cuerpo: {
          carga_id: 'c1',
          estado: 'ACEPTADA',
          filas_totales: 2,
          filas_con_error: 0,
          padron_version: {
            ...pendiente,
            estado: 'ESPERANDO_SEGUNDA_CARGA',
            carga_b: null,
            coinciden: null,
          },
          totales: { total: 2, por_profesion: { MEDICINA: 2 } },
          errores: [],
        },
      },
    });
    conConsultas(<CargarPadron procesoId="p1" versionProceso={4} esSegunda={false} />);
    expect(screen.getByText(/primera de las dos cargas/)).toBeInTheDocument();
    await userEvent.upload(
      screen.getByLabelText('Archivo de padrón'),
      new File(['x'], 'padron.csv'),
    );
    await userEvent.type(screen.getByLabelText(/SHA-256 declarado/), 'AB'.repeat(32));
    await userEvent.click(screen.getByRole('button', { name: 'Cargar padrón' }));

    // 002: el selector de archivo también anuncia el archivo elegido (role=status).
    expect(await screen.findByText(/Padrón: Esperando segunda carga/)).toBeInTheDocument();
    const post = llamadas.find((l) => l.metodo === 'POST')!;
    expect((post.init?.headers as Record<string, string>)['If-Match']).toBe('"4"');
    const datos = post.init?.body as FormData;
    expect(datos.get('sha256_declarado')).toBe('ab'.repeat(32));
    expect(datos.get('archivo')).toBeInstanceOf(File);
  });

  it('rechaza un SHA-256 mal escrito antes de enviar', async () => {
    const llamadas = simularApi({});
    conConsultas(<CargarPadron procesoId="p1" versionProceso={4} esSegunda />);
    expect(screen.getByText(/segunda carga/)).toBeInTheDocument();
    await userEvent.upload(
      screen.getByLabelText('Archivo de padrón'),
      new File(['x'], 'padron.csv'),
    );
    await userEvent.type(screen.getByLabelText(/SHA-256 declarado/), 'xyz');
    await userEvent.click(screen.getByRole('button', { name: 'Cargar padrón' }));
    expect(screen.getByText(/64 caracteres hexadecimales/)).toBeInTheDocument();
    expect(llamadas).toHaveLength(0);
  });
});

describe('Comparación y decisión', () => {
  afterEach(() => vi.restoreAllMocks());

  it('muestra cada diferencia con el valor de la carga A y de la B', async () => {
    simularApi({
      'GET /procesos/p1/padron/versiones/v1/comparacion?pagina=1&tamano=25': {
        status: 200,
        cuerpo: {
          coinciden: false,
          total: 1,
          elementos: [
            {
              numero_documento: '90000001',
              profesion: 'MEDICINA',
              tipo: 'VALORES_DISTINTOS',
              campos: ['nota'],
              valores_a: { nota: '14.2500' },
              valores_b: { nota: '19.9999' },
            },
          ],
        },
      },
    });
    conConsultas(<ComparacionPadron procesoId="p1" versionId="v1" />);
    const fila = await screen.findByRole('row', { name: /90000001/ });
    expect(within(fila).getByText(/14\.2500/)).toBeInTheDocument();
    expect(within(fila).getByText(/19\.9999/)).toBeInTheDocument();
    expect(screen.getByText(/no coinciden/)).toBeInTheDocument();
  });

  it('no deja aprobar si las cargas no coinciden y exige motivo para rechazar', async () => {
    const llamadas = simularApi({
      'POST /procesos/p1/padron/versiones/v1/rechazar': {
        status: 200,
        cuerpo: { ...pendiente, estado: 'NO_APROBADO' },
      },
    });
    conConsultas(<DecisionPadron procesoId="p1" version={pendiente} />);
    expect(screen.getByRole('button', { name: 'Aprobar padrón' })).toBeDisabled();
    const rechazar = screen.getByRole('button', { name: 'Rechazar padrón' });
    expect(rechazar).toBeDisabled();
    await userEvent.type(screen.getByLabelText(/Motivo del rechazo/), 'Las copias difieren');
    expect(rechazar).toBeEnabled();
    await userEvent.click(rechazar);
    await waitFor(() => expect(llamadas.some((l) => l.metodo === 'POST')).toBe(true));
    expect(JSON.parse(llamadas.find((l) => l.metodo === 'POST')!.init?.body as string)).toEqual({
      motivo: 'Las copias difieren',
    });
  });

  it('con cargas coincidentes deja aprobar', async () => {
    const llamadas = simularApi({
      'POST /procesos/p1/padron/versiones/v1/aprobar': {
        status: 200,
        cuerpo: { ...pendiente, estado: 'APROBADO', coinciden: true },
      },
    });
    conConsultas(
      <DecisionPadron procesoId="p1" version={{ ...pendiente, coinciden: true, diferencias: 0 }} />,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Aprobar padrón' }));
    await waitFor(() => expect(llamadas.some((l) => l.url.endsWith('/aprobar'))).toBe(true));
  });
});

describe('Registro de archivos y auditoría', () => {
  afterEach(() => vi.restoreAllMocks());

  it('ofrece la descarga solo de los archivos que el rol puede descargar', async () => {
    simularApi({
      'GET /procesos/p1/cargas?pagina=1&tamano=25': {
        status: 200,
        cuerpo: {
          total: 3,
          elementos: [
            carga('c1', 'admin1'),
            { ...carga('c2', 'admin2'), puede_descargar: false },
            { ...carga('c3', 'admin2'), analisis_antivirus: 'PENDIENTE' },
          ],
        },
      },
    });
    conConsultas(<RegistroArchivos procesoId="p1" />);
    const enlaces = await screen.findAllByRole('link', { name: /Descargar/ });
    expect(enlaces).toHaveLength(1);
    expect(enlaces[0]).toHaveAttribute('href', '/api/v1/cargas/c1/archivo');
    // FR-083: sin análisis antivirus limpio no hay enlace de descarga.
    expect(screen.getByText('Pendiente de análisis antivirus')).toBeInTheDocument();
  });

  it('indica si la cadena de la auditoría está íntegra', async () => {
    simularApi({
      'GET /procesos/p1/auditoria?pagina=1&tamano=25': {
        status: 200,
        cuerpo: {
          total: 1,
          cadena_integra: true,
          elementos: [
            {
              id: 7,
              ocurrido_en: '2026-12-05T15:00:00Z',
              usuario: 'auditor1',
              rol: 'auditor',
              accion: 'PADRON_DECIDIR',
              elemento_tipo: 'ruta',
              elemento_id: '/api/v1/procesos/p1/padron/versiones/v1/aprobar',
              resultado: 'RECHAZADO',
              hash: 'cd'.repeat(32),
            },
          ],
        },
      },
    });
    conConsultas(<ConsultaAuditoria procesoId="p1" />);
    expect(await screen.findByText(/Cadena íntegra/)).toBeInTheDocument();
    expect(screen.getByRole('cell', { name: 'auditor1' })).toBeInTheDocument();
  });
});
