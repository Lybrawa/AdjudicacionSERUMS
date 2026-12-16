import { afterEach, describe, expect, it, vi } from 'vitest';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { AvanceInstituciones } from '../../src/features/oferta/AvanceInstituciones';
import { CargaInstitucion } from '../../src/features/oferta/CargaInstitucion';
import { DetalleProceso } from '../../src/features/procesos/DetalleProceso';
import type { Usuario } from '../../src/api/consultas';
import { montar, simularApi, RUTAS_PROCESO } from './apoyo';

const totales = {
  total: 4,
  por_profesion: { MEDICINA: 4 },
  por_modalidad: { REMUNERADA: 4 },
  por_institucion: { ESSALUD: 4 },
};
const version = (extra: Record<string, unknown> = {}) => ({
  id: 'v1',
  proceso_id: 'p1',
  numero: 1,
  ambito: 'ESSALUD',
  estado: 'BORRADOR',
  origen: 'NORMAL',
  creado_por: 'inst-essalud',
  creado_en: '2026-12-01T15:00:00Z',
  totales,
  ...extra,
});
const avance = [
  {
    institucion_id: 'DIRESA-AYACUCHO',
    nombre: 'DIRESA Ayacucho',
    cargo: true,
    version_id: 'v2',
    total_plazas: 3,
  },
  { institucion_id: 'ESSALUD', nombre: 'EsSalud', cargo: true, version_id: 'v1', total_plazas: 4 },
  { institucion_id: 'MINSA', nombre: 'Minsa', cargo: false, version_id: null },
];

describe('CargaInstitucion (historia 6)', () => {
  afterEach(() => vi.restoreAllMocks());

  it('la institución sube solo sus plazas, ve su carga vigente y sus archivos', async () => {
    const llamadas = simularApi({
      'GET /procesos/p1/oferta': { status: 200, cuerpo: version() },
      'GET /procesos/p1/oferta/versiones/v1/plazas': {
        status: 200,
        cuerpo: { total: 0, elementos: [] },
      },
      'GET /procesos/p1/cargas': {
        status: 200,
        cuerpo: {
          total: 1,
          elementos: [
            {
              id: 'c1',
              tipo: 'OFERTA',
              nombre_archivo: 'essalud.csv',
              subido_por: 'inst-essalud',
              subido_en: '2026-12-01T15:00:00Z',
              estado: 'ACEPTADA',
              puede_descargar: true,
              sha256_archivo: 'a'.repeat(64),
              analisis_antivirus: 'LIMPIO',
            },
          ],
        },
      },
      'POST /procesos/p1/oferta/cargas': {
        status: 422,
        cuerpo: {
          carga_id: 'c2',
          estado: 'CON_ERRORES',
          filas_totales: 2,
          filas_con_error: 1,
          errores: [
            {
              fila: 2,
              columna: 'institucion',
              valor: 'DIRESA-AYACUCHO',
              codigo_motivo: 'INSTITUCION_AJENA',
              motivo: 'La fila es de otra institución',
            },
          ],
        },
      },
    });
    montar(<CargaInstitucion procesoId="p1" versionProceso={3} institucion="ESSALUD" editable />);
    expect(screen.getByText(/Solo puede incluir plazas de ESSALUD/)).toBeInTheDocument();
    expect(await screen.findByText(/Versión 1/)).toBeInTheDocument();
    expect(await screen.findByRole('link', { name: /Descargar/ })).toHaveAttribute(
      'href',
      '/api/v1/cargas/c1/archivo',
    );

    await userEvent.upload(
      screen.getByLabelText('Archivo de oferta'),
      new File(['x'], 'mixta.csv'),
    );
    await userEvent.click(screen.getByRole('button', { name: 'Cargar oferta' }));
    expect(await screen.findByText('La fila es de otra institución')).toBeInTheDocument();
    expect(
      llamadas.some((l) => l.metodo === 'POST' && l.url === '/procesos/p1/oferta/cargas'),
    ).toBe(true);
  });

  it('sin carga propia lo dice y, si el proceso ya no admite cargas, no ofrece subir', async () => {
    simularApi({ 'GET /procesos/p1/cargas': { status: 200, cuerpo: { total: 0, elementos: [] } } });
    montar(
      <CargaInstitucion procesoId="p1" versionProceso={3} institucion="ESSALUD" editable={false} />,
    );
    expect(screen.getByText('El proceso ya no admite cargas de oferta.')).toBeInTheDocument();
    expect(screen.queryByLabelText('Archivo de oferta')).not.toBeInTheDocument();
    expect(
      await screen.findByText('ESSALUD aún no ha cargado plazas en este proceso.'),
    ).toBeInTheDocument();
    expect(await screen.findByText('Aún no se ha subido ningún archivo.')).toBeInTheDocument();
  });
});

describe('AvanceInstituciones (historia 6)', () => {
  afterEach(() => vi.restoreAllMocks());

  it('muestra el avance y consolida con la versión del proceso', async () => {
    const llamadas = simularApi({
      'GET /procesos/p1/oferta/instituciones': { status: 200, cuerpo: avance },
      'POST /procesos/p1/oferta/consolidar': {
        status: 201,
        cuerpo: {
          ...version({
            id: 'v9',
            numero: 2,
            ambito: 'NACIONAL',
            creado_por: 'admin1',
            totales: { ...totales, total: 7 },
          }),
          instituciones_sin_carga: ['MINSA'],
        },
      },
    });
    montar(<AvanceInstituciones procesoId="p1" versionProceso={5} editable />);
    expect(screen.getByRole('status')).toHaveTextContent('Cargando avance');
    const tabla = await screen.findByRole('table', { name: 'Avance de carga por institución' });
    expect(
      screen.getByText(
        (_, el) =>
          el?.tagName === 'P' && el.textContent === '2 de 3 instituciones cargaron plazas.',
      ),
    ).toBeInTheDocument();
    const minsa = within(tabla).getByRole('cell', { name: 'Minsa' }).closest('tr')!;
    expect(within(minsa).getByText('Falta')).toBeInTheDocument();
    expect(within(minsa).getByRole('cell', { name: '0' })).toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Consolidar oferta nacional' }));
    expect(
      await screen.findByText('Se creó la versión 2 de la oferta nacional con 7 plazas.'),
    ).toBeInTheDocument();
    expect(screen.getByText('Sin carga: MINSA.')).toBeInTheDocument();
    const post = llamadas.find((l) => l.metodo === 'POST')!;
    expect((post.init?.headers as Record<string, string>)['If-Match']).toBe('"5"');
  });

  it('muestra el rechazo de la consolidación; sin cargas no deja consolidar y sin edición no hay botón', async () => {
    simularApi({
      'GET /procesos/p1/oferta/instituciones': { status: 200, cuerpo: avance },
      'POST /procesos/p1/oferta/consolidar': {
        status: 409,
        cuerpo: {
          title: 'Conflicto',
          status: 409,
          codigo: 'VERSION_DESACTUALIZADA',
          detail: 'Otro usuario cambió el proceso.',
        },
      },
    });
    const { unmount } = montar(<AvanceInstituciones procesoId="p1" versionProceso={5} editable />);
    await userEvent.click(
      await screen.findByRole('button', { name: 'Consolidar oferta nacional' }),
    );
    expect(await screen.findByRole('alert')).toHaveTextContent('Otro usuario cambió el proceso.');
    unmount();
    vi.restoreAllMocks();

    simularApi({ 'GET /procesos/p1/oferta/instituciones': { status: 200, cuerpo: [avance[2]] } });
    const otro = montar(<AvanceInstituciones procesoId="p1" versionProceso={5} editable />);
    expect(
      await screen.findByRole('button', { name: 'Consolidar oferta nacional' }),
    ).toBeDisabled();
    otro.unmount();

    montar(<AvanceInstituciones procesoId="p1" versionProceso={5} editable={false} />);
    expect(
      await screen.findByText(
        (_, el) =>
          el?.tagName === 'P' && el.textContent === '0 de 1 instituciones cargaron plazas.',
      ),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: 'Consolidar oferta nacional' }),
    ).not.toBeInTheDocument();
  });

  it('muestra el error si no puede consultar el avance', async () => {
    simularApi({});
    montar(<AvanceInstituciones procesoId="p1" versionProceso={5} editable />);
    expect(await screen.findByRole('alert')).toHaveTextContent('Not Found');
  });
});

describe('DetalleProceso con la historia 6', () => {
  afterEach(() => vi.restoreAllMocks());
  const proceso = {
    id: 'p1',
    anio: 2026,
    periodo: 'II',
    nombre: '2026-II',
    estado: 'EN_PREPARACION',
    version: 3,
    creado_por: 'admin1',
    creado_en: '2026-12-01T15:00:00Z',
  };

  it('una institución ofertante ve su propia carga y no la oferta nacional ni el avance', async () => {
    const essalud: Usuario = {
      usuario: 'inst-essalud',
      roles: ['institucion_ofertante'],
      institucion_id: 'ESSALUD',
    };
    simularApi({ 'GET /procesos/p1': { status: 200, cuerpo: proceso } });
    montar(<DetalleProceso usuario={essalud} />, { ruta: '/procesos/p1', patron: RUTAS_PROCESO });
    expect(await screen.findByRole('heading', { name: 'Su carga vigente' })).toBeInTheDocument();
    expect(screen.getByText(/Solo puede incluir plazas de ESSALUD/)).toBeInTheDocument();
    expect(
      screen.queryByRole('heading', { name: 'Historial de la oferta' }),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByRole('heading', { name: 'Avance de carga por institución' }),
    ).not.toBeInTheDocument();
  });

  it('el Administrador funcional ve el avance por institución junto a la oferta nacional', async () => {
    simularApi({
      'GET /procesos/p1': { status: 200, cuerpo: proceso },
      'GET /procesos/p1/configuracion': { status: 200, cuerpo: { numero: 1, completa: true } },
      'GET /procesos/p1/oferta/instituciones': { status: 200, cuerpo: avance },
    });
    // 002 (FR-023a): con la configuración completa, el proceso abre en el paso 2, el de la oferta.
    montar(<DetalleProceso usuario={{ usuario: 'admin1', roles: ['administrador_funcional'] }} />, {
      ruta: '/procesos/p1',
      patron: RUTAS_PROCESO,
    });
    expect(
      await screen.findByRole('heading', { name: 'Avance de carga por institución' }),
    ).toBeInTheDocument();
    expect(await screen.findByRole('button', { name: 'Consolidar oferta nacional' })).toBeEnabled();
    expect(screen.getByRole('heading', { name: 'Historial de la oferta' })).toBeInTheDocument();
  });
});
