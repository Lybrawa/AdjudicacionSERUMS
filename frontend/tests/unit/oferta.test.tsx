import { afterEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { CargarOferta } from '../../src/features/oferta/CargarOferta';
import { OfertaVigente } from '../../src/features/oferta/OfertaVigente';
import { HistorialOferta } from '../../src/features/oferta/HistorialOferta';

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
  return render(<QueryClientProvider client={qc}>{ui}</QueryClientProvider>);
}

const totales = {
  total: 4,
  por_profesion: { MEDICINA: 1, ENFERMERIA: 3 },
  por_modalidad: { REMUNERADA: 1, EQUIVALENTE: 3 },
  por_institucion: { 'DIRESA-AYACUCHO': 4 },
};

describe('CargarOferta', () => {
  afterEach(() => vi.restoreAllMocks());

  it('sube el archivo con la versión del proceso y muestra los totales', async () => {
    const llamadas = simularApi({
      'POST /procesos/p1/oferta/cargas': {
        status: 201,
        cuerpo: {
          carga_id: 'c1',
          estado: 'ACEPTADA',
          filas_totales: 2,
          filas_con_error: 0,
          version_id: 'v1',
          totales,
          errores: [],
        },
      },
    });
    conConsultas(<CargarOferta procesoId="p1" versionProceso={3} />);
    expect(screen.getByRole('link', { name: /Plantilla .xlsx/ })).toHaveAttribute(
      'href',
      '/api/v1/plantillas/oferta',
    );

    await userEvent.upload(
      screen.getByLabelText('Archivo de oferta'),
      new File(['x'], 'oferta.csv', { type: 'text/csv' }),
    );
    await userEvent.click(screen.getByRole('button', { name: 'Cargar oferta' }));

    // 002: el selector de archivo también anuncia el archivo elegido (role=status).
    expect(await screen.findByText(/Carga aceptada: 2 filas/)).toBeInTheDocument();
    const post = llamadas.find((l) => l.metodo === 'POST')!;
    expect((post.init?.headers as Record<string, string>)['If-Match']).toBe('"3"');
    expect(post.init?.body).toBeInstanceOf(FormData);
    expect((post.init?.body as FormData).get('archivo')).toBeInstanceOf(File);
    expect(screen.getByRole('cell', { name: 'Enfermería' })).toBeInTheDocument();
  });

  it('con errores muestra cada fila con su motivo y el enlace al reporte', async () => {
    simularApi({
      'POST /procesos/p1/oferta/cargas': {
        status: 422,
        cuerpo: {
          carga_id: 'c2',
          estado: 'CON_ERRORES',
          filas_totales: 10,
          filas_con_error: 1,
          errores: [
            {
              fila: 4,
              columna: 'cantidad',
              valor: '0',
              codigo_motivo: 'CANTIDAD_NO_POSITIVA',
              motivo: 'Debe ser mayor que 0',
            },
          ],
          url_reporte: '/api/v1/cargas/c2/reporte',
        },
      },
    });
    conConsultas(<CargarOferta procesoId="p1" versionProceso={3} />);
    await userEvent.upload(
      screen.getByLabelText('Archivo de oferta'),
      new File(['x'], 'oferta.csv'),
    );
    await userEvent.click(screen.getByRole('button', { name: 'Cargar oferta' }));

    const alerta = await screen.findByRole('alert');
    expect(alerta).toHaveTextContent('No se incorporó ninguna fila');
    const fila = screen.getByRole('row', { name: /CANTIDAD_NO_POSITIVA/ });
    expect(within(fila).getByRole('cell', { name: '4' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Descargar el reporte/ })).toHaveAttribute(
      'href',
      '/api/v1/cargas/c2/reporte',
    );
  });

  it('rechazada por el antivirus lo dice en vez de "no se pudo leer"; ilegible, lo contrario', async () => {
    const rechazo = (codigo: string) => ({
      status: 422,
      cuerpo: {
        carga_id: 'c3',
        estado: 'RECHAZADA',
        filas_totales: 0,
        filas_con_error: 0,
        errores: [
          { fila: null, columna: null, valor: null, codigo_motivo: codigo, motivo: 'motivo' },
        ],
      },
    });
    for (const [codigo, texto, otro] of [
      ['ARCHIVO_INFECTADO', 'El antivirus encontró software malicioso', 'no se pudo leer'],
      ['ARCHIVO_ILEGIBLE', 'El archivo no se pudo leer', 'antivirus'],
    ]) {
      simularApi({ 'POST /procesos/p1/oferta/cargas': rechazo(codigo) });
      const { unmount } = conConsultas(<CargarOferta procesoId="p1" versionProceso={3} />);
      await userEvent.upload(
        screen.getByLabelText('Archivo de oferta'),
        new File(['x'], 'oferta.csv'),
      );
      await userEvent.click(screen.getByRole('button', { name: 'Cargar oferta' }));
      const alerta = await screen.findByRole('alert');
      expect(alerta).toHaveTextContent(texto);
      expect(alerta).not.toHaveTextContent(otro);
      unmount();
      vi.restoreAllMocks();
    }
  });
});

describe('OfertaVigente e historial', () => {
  afterEach(() => vi.restoreAllMocks());

  it('sin oferta lo dice; con oferta muestra estado, totales y plazas paginadas', async () => {
    simularApi({});
    const { unmount } = conConsultas(<OfertaVigente procesoId="p1" />);
    expect(await screen.findByText('El proceso aún no tiene oferta cargada.')).toBeInTheDocument();
    unmount();
    vi.restoreAllMocks();

    const llamadas = simularApi({
      'GET /procesos/p1/oferta': {
        status: 200,
        cuerpo: {
          id: 'v1',
          numero: 1,
          ambito: 'NACIONAL',
          estado: 'BORRADOR',
          creado_por: 'admin1',
          creado_en: '2026-11-21T15:00:00Z',
          totales,
        },
      },
      'GET /procesos/p1/oferta/versiones/v1/plazas?pagina=1&tamano=25': {
        status: 200,
        cuerpo: {
          total: 1,
          elementos: [
            {
              institucion_id: 'DIRESA-AYACUCHO',
              codigo_renipress: '00003372',
              establecimiento: 'P.S. Ejemplo',
              ubigeo: '050101',
              departamento: 'AYACUCHO',
              provincia: 'HUAMANGA',
              distrito: 'AYACUCHO',
              profesion: 'MEDICINA',
              modalidad: 'REMUNERADA',
              grado_dificultad: 'GD-3',
              cantidad: 1,
            },
          ],
        },
      },
    });
    conConsultas(<OfertaVigente procesoId="p1" />);
    expect(await screen.findByText('Borrador')).toBeInTheDocument();
    expect(screen.getByText(/Total de plazas: 4/)).toBeInTheDocument();
    expect(await screen.findByRole('cell', { name: '00003372' })).toBeInTheDocument();
    await waitFor(() => expect(llamadas.some((l) => l.url.includes('/plazas?'))).toBe(true));
  });

  it('el historial lista cada versión con su estado', async () => {
    simularApi({
      'GET /procesos/p1/oferta/versiones': {
        status: 200,
        cuerpo: [
          {
            id: 'v2',
            numero: 2,
            ambito: 'NACIONAL',
            estado: 'BORRADOR',
            creado_por: 'admin1',
            creado_en: '2026-11-21T16:00:00Z',
            totales,
          },
          {
            id: 'v1',
            numero: 1,
            ambito: 'NACIONAL',
            estado: 'REEMPLAZADA',
            creado_por: 'admin1',
            creado_en: '2026-11-21T15:00:00Z',
            totales,
          },
        ],
      },
    });
    conConsultas(<HistorialOferta procesoId="p1" />);
    expect(await screen.findByText('Reemplazada')).toBeInTheDocument();
    expect(screen.getAllByRole('row')).toHaveLength(3);
  });
});
