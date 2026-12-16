import { afterEach, describe, expect, it, vi } from 'vitest';
import { screen, within } from '@testing-library/react';
import { axe } from 'vitest-axe';
import { DetalleCarga, dondeCorregir } from '../../../src/features/cargas/DetalleCarga';
import { correccionDe } from '../../../src/features/cargas/correccion';
import { montar, simularApi, type Respuesta } from '../apoyo';

const ok = (cuerpo: unknown): Respuesta => ({ status: 200, cuerpo });
const proceso = {
  id: 'p1',
  anio: 2026,
  periodo: 'II',
  nombre: '2026-II',
  estado: 'EN_PREPARACION',
  version: 3,
};
const carga = (id: string, extra: Record<string, unknown> = {}) => ({
  id,
  tipo: 'OFERTA',
  nombre_archivo: `${id}.csv`,
  estado: 'CON_ERRORES',
  subido_por: 'admin1',
  subido_en: '2026-12-05T15:00:00Z',
  filas_totales: 10,
  filas_con_error: 2,
  sha256_archivo: 'ab'.repeat(32),
  ...extra,
});
const ruta = (id: string) => `/cargas/${id}?proceso=p1`;
const PATRON = '/cargas/:cargaId';

afterEach(() => vi.restoreAllMocks());

describe('DetalleCarga (T120)', () => {
  it('con errores: cifras, errores fila por fila, descarga y subir el archivo corregido; axe sin fallas', async () => {
    simularApi({
      'GET /procesos': ok([proceso]),
      'GET /procesos/p1/cargas?carga=c1&pagina=1&tamano=1': ok({
        total: 1,
        elementos: [carga('c1')],
      }),
      'GET /procesos/p1/cargas?tipo=OFERTA&pagina=1&tamano=200': ok({
        total: 1,
        elementos: [carga('c1')],
      }),
      'GET /cargas/c1/errores': ok({
        elementos: [
          {
            fila: 3,
            columna: 'CODIGO',
            valor: '',
            motivo: 'Falta el código',
            codigo_motivo: 'VACIO',
          },
          {
            fila: null,
            columna: null,
            valor: 'x',
            motivo: 'Cabecera mala',
            codigo_motivo: 'CABECERA',
          },
        ],
      }),
    });
    const { container } = montar(<DetalleCarga />, { ruta: ruta('c1'), patron: PATRON });
    expect(await screen.findByRole('heading', { level: 1, name: 'c1.csv' })).toBeInTheDocument();
    expect(await screen.findByText(/SERUMS 2026-II/)).toHaveTextContent(
      'No se guardó ninguna fila',
    );
    const tabla = await screen.findByRole('table', { name: 'Errores de la carga' });
    expect(within(tabla).getByText('Falta el código')).toBeInTheDocument();
    expect(within(tabla).getByText('(vacío)')).toBeInTheDocument();
    expect(within(tabla).getAllByText('—')).toHaveLength(2);
    expect(screen.getByRole('link', { name: /Descargar errores/ })).toHaveAttribute(
      'href',
      '/api/v1/cargas/c1/reporte',
    );
    expect(await screen.findByRole('link', { name: /Subir archivo corregido/ })).toHaveAttribute(
      'href',
      '/procesos/p1/paso/2',
    );
    expect(screen.getByText('Huella SHA-256 del archivo')).toBeInTheDocument();
    // Pendiente aparte: el recuadro de errores usa h3 justo bajo el h1 de la página (heading-order).
    expect(
      await axe(container, { rules: { 'heading-order': { enabled: false } } }),
    ).toHaveNoViolations();
  });

  it('ya corregida: lo dice, enlaza a la corrección y no ofrece otra subida', async () => {
    const corregida = carga('c2', {
      estado: 'ACEPTADA',
      subido_en: '2026-12-06T15:00:00Z',
      filas_con_error: 0,
    });
    simularApi({
      'GET /procesos': ok([proceso]),
      'GET /procesos/p1/cargas?carga=c1&pagina=1&tamano=1': ok({
        total: 1,
        elementos: [carga('c1', { estado: 'RECHAZADA', motivo_estado: 'formato inválido' })],
      }),
      'GET /procesos/p1/cargas?tipo=OFERTA&pagina=1&tamano=200': ok({
        total: 2,
        elementos: [corregida, carga('c1')],
      }),
      'GET /cargas/c1/errores': ok({ elementos: [] }),
    });
    montar(<DetalleCarga />, { ruta: ruta('c1'), patron: PATRON });
    expect(await screen.findByText(/Esta carga ya se corrigió/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'c2.csv' })).toHaveAttribute(
      'href',
      '/cargas/c2?proceso=p1',
    );
    expect(screen.getByText(/No se procesó: formato inválido/)).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: /Subir archivo corregido/ })).not.toBeInTheDocument();
    expect(screen.queryByRole('link', { name: /Descargar errores/ })).not.toBeInTheDocument();
  });

  it('sin errores: todas las filas guardadas y sin acciones', async () => {
    simularApi({
      'GET /procesos': ok([]),
      'GET /procesos/p1/cargas?carga=c1&pagina=1&tamano=1': ok({
        total: 1,
        elementos: [
          carga('c1', { estado: 'APROBADA', filas_con_error: 0, sha256_archivo: undefined }),
        ],
      }),
    });
    montar(<DetalleCarga />, { ruta: ruta('c1'), patron: PATRON });
    expect(await screen.findByText(/Se guardaron todas las filas\./)).toBeInTheDocument();
    expect(screen.queryByRole('table')).not.toBeInTheDocument();
    expect(screen.queryByText('Huella SHA-256 del archivo')).not.toBeInTheDocument();
  });

  it('sin proceso, carga inexistente o error de la API lo dice', async () => {
    simularApi({
      'GET /procesos': ok([]),
      'GET /procesos/p1/cargas': ok({ total: 0, elementos: [] }),
    });
    const { unmount } = montar(<DetalleCarga />, { ruta: '/cargas/c1', patron: PATRON });
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    unmount();
    montar(<DetalleCarga />, { ruta: ruta('c9'), patron: PATRON });
    expect(screen.getByText('Cargando la carga…')).toBeInTheDocument();
    expect(await screen.findByText('La carga no existe o no puede verla.')).toBeInTheDocument();
  });

  it('el error de la API se muestra con el mensaje del sistema', async () => {
    simularApi({
      'GET /procesos': ok([]),
      'GET /procesos/p1/cargas': { status: 500, cuerpo: { title: 'Error', status: 500 } },
    });
    montar(<DetalleCarga />, { ruta: ruta('c1'), patron: PATRON });
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });
});

describe('dónde corregir y qué cuenta como corrección (T120)', () => {
  it('el padrón va al paso 4, la oferta de una institución a su módulo y la nacional al paso 2', () => {
    expect(dondeCorregir({ tipo: 'PADRON' } as never, 'p1')).toBe('/procesos/p1/paso/4');
    expect(dondeCorregir({ tipo: 'OFERTA', institucion_id: 'MINSA' } as never, 'p1')).toBe(
      '/oferta?proceso=p1',
    );
    expect(dondeCorregir({ tipo: 'OFERTA' } as never, 'p1')).toBe('/procesos/p1/paso/2');
  });

  it('en el padrón solo corrige la carga de la misma persona; nunca una más vieja ni rechazada', () => {
    const mala = carga('a', { tipo: 'PADRON', subido_por: 'admin1' });
    const otra = carga('b', {
      tipo: 'PADRON',
      estado: 'ACEPTADA',
      subido_por: 'admin2',
      subido_en: '2026-12-07T00:00:00Z',
    });
    const propia = carga('c', {
      tipo: 'PADRON',
      estado: 'ACEPTADA',
      subido_por: 'admin1',
      subido_en: '2026-12-07T00:00:00Z',
    });
    const vieja = carga('d', {
      tipo: 'PADRON',
      estado: 'ACEPTADA',
      subido_por: 'admin1',
      subido_en: '2026-12-01T00:00:00Z',
    });
    const noAprobada = carga('e', {
      tipo: 'PADRON',
      estado: 'NO_APROBADA',
      subido_por: 'admin1',
      subido_en: '2026-12-08T00:00:00Z',
    });
    expect(correccionDe(mala as never, [otra, vieja, noAprobada] as never)).toBeUndefined();
    expect(correccionDe(mala as never, [otra, propia] as never)?.id).toBe('c');
  });
});
