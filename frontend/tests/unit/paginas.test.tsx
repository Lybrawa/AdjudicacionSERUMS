import { afterEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ListaProcesos } from '../../src/features/procesos/ListaProcesos';
import { DetalleProceso } from '../../src/features/procesos/DetalleProceso';
import { EstadoPadron } from '../../src/features/padron/EstadoPadron';
import { ComparacionPadron } from '../../src/features/padron/ComparacionPadron';
import { CargarPadron } from '../../src/features/padron/CargarPadron';
import type { Usuario } from '../../src/api/consultas';
import { montar, simularApi } from './apoyo';

const admin: Usuario = { usuario: 'admin1', roles: ['administrador_funcional'] };
const aprobador: Usuario = { usuario: 'aprobador1', roles: ['aprobador_digep'] };
const institucion: Usuario = { usuario: 'inst1', roles: ['institucion_ofertante'] };

const proceso = (estado: string) => ({ id: 'p1', anio: 2026, periodo: 'II', nombre: '2026-II', estado, version: 3, creado_por: 'admin1', creado_en: '2026-12-01T15:00:00Z' });

describe('ListaProcesos y CrearProceso (FR-001)', () => {
  afterEach(() => vi.restoreAllMocks());

  it('lista los procesos con enlace y el Administrador funcional crea uno y va a su página', async () => {
    const llamadas = simularApi({
      'GET /procesos': { status: 200, cuerpo: [proceso('EN_PREPARACION'), { ...proceso('LISTO_PARA_CONVOCAR'), id: 'p0', nombre: '2026-I', creado_por: undefined }] },
      'POST /procesos': { status: 201, cuerpo: { ...proceso('EN_PREPARACION'), id: 'p9' } },
    });
    montar(<ListaProcesos usuario={admin} />, { patron: '/' });
    expect(screen.getByRole('status')).toHaveTextContent('Cargando procesos…');
    const tabla = await screen.findByRole('table', { name: 'Procesos registrados' });
    expect(within(tabla).getByRole('link', { name: '2026-II' })).toHaveAttribute('href', '/procesos/p1');
    expect(within(tabla).getByText('Listo para convocar')).toBeInTheDocument();

    await userEvent.clear(screen.getByLabelText(/Año/));
    await userEvent.type(screen.getByLabelText(/Año/), '2027');
    await userEvent.selectOptions(screen.getByLabelText('Periodo'), 'II');
    await userEvent.click(screen.getByRole('button', { name: 'Crear proceso' }));
    expect(await screen.findByText('Otra página')).toBeInTheDocument();
    const post = llamadas.find((l) => l.metodo === 'POST');
    expect(JSON.parse(String(post?.init?.body))).toEqual({ anio: 2027, periodo: 'II' });
  });

  it('un año y periodo repetidos muestran el rechazo (RN-001); sin procesos lo dice', async () => {
    simularApi({
      'GET /procesos': { status: 200, cuerpo: [] },
      'POST /procesos': { status: 409, cuerpo: { title: 'Ya existe', status: 409, codigo: 'PROCESO_DUPLICADO', detail: 'Ya existe el proceso 2026-I.' } },
    });
    montar(<ListaProcesos usuario={admin} />);
    expect(await screen.findByText('Todavía no hay procesos.')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Crear proceso' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('PROCESO_DUPLICADO: Ya existe el proceso 2026-I.');
  });

  it('quien no es Administrador funcional no ve el alta', async () => {
    simularApi({ 'GET /procesos': { status: 500, cuerpo: { title: 'Error interno', status: 500 } } });
    montar(<ListaProcesos usuario={aprobador} />);
    expect(await screen.findByRole('alert')).toHaveTextContent('Error interno');
    expect(screen.queryByRole('button', { name: 'Crear proceso' })).not.toBeInTheDocument();
  });
});

describe('DetalleProceso', () => {
  afterEach(() => vi.restoreAllMocks());

  it('muestra la carga mientras consulta y el error si el proceso no existe', async () => {
    simularApi({});
    montar(<DetalleProceso usuario={admin} />, { ruta: '/procesos/p1', patron: '/procesos/:procesoId' });
    expect(screen.getByRole('status')).toHaveTextContent('Cargando proceso…');
    expect(await screen.findByRole('alert')).toHaveTextContent('Not Found');
  });

  it('en preparación el Administrador funcional ve todas las secciones y la carga de la oferta, sin corrección', async () => {
    simularApi({ 'GET /procesos/p1': { status: 200, cuerpo: proceso('EN_PREPARACION') } });
    montar(<DetalleProceso usuario={admin} />, { ruta: '/procesos/p1', patron: '/procesos/:procesoId' });
    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent('Proceso 2026-II En preparación');
    for (const t of ['Qué falta', 'Configuración', 'Oferta de plazas', 'Padrón de postulantes habilitados', 'Huellas de integridad', 'Auditoría']) {
      expect(screen.getByRole('heading', { name: t })).toBeInTheDocument();
    }
    expect(screen.getByLabelText('Archivo de oferta')).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Corrección por resolución' })).not.toBeInTheDocument();
  });

  it('en corrección solo desbloquea lo que autoriza la reapertura confirmada (RN-032)', async () => {
    const llamadas = simularApi({
      'GET /procesos/p1': { status: 200, cuerpo: proceso('EN_CORRECCION') },
      'GET /procesos/p1/reaperturas': {
        status: 200,
        cuerpo: [{ id: 'r1', proceso_id: 'p1', resolucion_id: 's1', resolucion_numero: 'RD-1', estado: 'CONFIRMADA', solicitada_por: 'admin1', solicitada_en: '2026-12-02T15:00:00Z', elementos_desbloqueados: ['OFERTA'], version: 1 }],
      },
    });
    montar(<DetalleProceso usuario={admin} />, { ruta: '/procesos/p1', patron: '/procesos/:procesoId' });
    expect(await screen.findByRole('heading', { name: 'Corrección por resolución' })).toBeInTheDocument();
    expect(await screen.findByLabelText('Archivo de oferta')).toBeInTheDocument();
    expect(screen.queryByLabelText('Archivo de padrón')).not.toBeInTheDocument();
    expect(llamadas.some((l) => l.url === '/procesos/p1/reaperturas')).toBe(true);
  });

  it('listo para convocar: nada se puede cargar; una institución no ve las secciones internas', async () => {
    simularApi({ 'GET /procesos/p1': { status: 200, cuerpo: proceso('LISTO_PARA_CONVOCAR') } });
    montar(<DetalleProceso usuario={institucion} />, { ruta: '/procesos/p1', patron: '/procesos/:procesoId' });
    expect(await screen.findByRole('heading', { name: 'Oferta de plazas' })).toBeInTheDocument();
    expect(screen.queryByLabelText('Archivo de oferta')).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Padrón de postulantes habilitados' })).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Auditoría' })).not.toBeInTheDocument();
  });
});

const carga = (por: string) => ({ id: `c-${por}`, tipo: 'PADRON', nombre_archivo: 'padron.csv', estado: 'ACEPTADA', subido_por: por, subido_en: '2026-12-05T15:00:00Z' });

describe('EstadoPadron (historia 3)', () => {
  afterEach(() => vi.restoreAllMocks());
  const ruta = 'GET /procesos/p1/padron/versiones';

  it('sin versiones: el Administrador funcional ve la primera carga y el aviso de que no hay padrón aprobado', async () => {
    simularApi({ [ruta]: { status: 200, cuerpo: [] } });
    montar(<EstadoPadron procesoId="p1" versionProceso={3} usuario={admin} editable />);
    expect(screen.getByRole('status')).toHaveTextContent('Cargando padrón…');
    expect(await screen.findByText('El proceso aún no tiene padrón aprobado.')).toBeInTheDocument();
    expect(screen.getByText('Aún no hay cargas del padrón.')).toBeInTheDocument();
    expect(screen.getByText(/primera de las dos cargas/)).toBeInTheDocument();
  });

  it('esperando la segunda carga ofrece la segunda; el vigente muestra sus totales y el historial su decisión', async () => {
    simularApi({
      [ruta]: {
        status: 200,
        cuerpo: [
          { id: 'v2', numero: 2, estado: 'ESPERANDO_SEGUNDA_CARGA', carga_a: carga('admin1'), carga_b: null, coinciden: null },
          { id: 'v1', numero: 1, estado: 'APROBADO', carga_a: carga('admin1'), carga_b: carga('admin2'), coinciden: true, decidido_por: 'aprobador1', decidido_en: '2026-12-04T15:00:00Z', totales: { total: 2, por_profesion: { MEDICINA: 2 } } },
          { id: 'v0', numero: 0, estado: 'NO_APROBADO', carga_a: carga('admin1'), carga_b: carga('admin2'), coinciden: false, decidido_por: 'aprobador1', motivo_rechazo: 'Faltan filas' },
        ],
      },
    });
    montar(<EstadoPadron procesoId="p1" versionProceso={3} usuario={admin} editable />);
    expect(await screen.findByRole('heading', { name: /Padrón en curso: versión 2/ })).toBeInTheDocument();
    expect(screen.getByText(/segunda carga/i, { selector: 'p' })).toBeInTheDocument();
    expect(screen.getByText(/Versión 1, aprobada por aprobador1/)).toBeInTheDocument();
    const historial = screen.getByRole('table', { name: 'Versiones del padrón' });
    expect(within(historial).getByText('aprobador1: Faltan filas')).toBeInTheDocument();
    expect(within(historial).getByText('Sí')).toBeInTheDocument();
    expect(within(historial).getByText('No')).toBeInTheDocument();
  });

  it('pendiente de aprobación: el Aprobador ve la comparación y la decisión, no la carga', async () => {
    simularApi({
      [ruta]: { status: 200, cuerpo: [{ id: 'v1', numero: 1, estado: 'PENDIENTE_APROBACION', carga_a: carga('admin1'), carga_b: carga('admin2'), coinciden: true }] },
      'GET /procesos/p1/padron/versiones/v1/comparacion': { status: 200, cuerpo: { coinciden: true, total: 0, elementos: [] } },
    });
    montar(<EstadoPadron procesoId="p1" versionProceso={3} usuario={aprobador} editable />);
    expect(await screen.findByText(/Carga B: admin2/)).toBeInTheDocument();
    expect(await screen.findByRole('button', { name: /Aprobar/ })).toBeInTheDocument();
    expect(screen.queryByLabelText('Archivo de padrón')).not.toBeInTheDocument();
  });

  it('muestra el error de la consulta', async () => {
    simularApi({});
    montar(<EstadoPadron procesoId="p1" versionProceso={3} usuario={admin} editable={false} />);
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('Not Found'));
  });
});

describe('ComparacionPadron y CargarPadron: casos restantes', () => {
  afterEach(() => vi.restoreAllMocks());

  it('pagina las diferencias de 50 en 50 (FR-039)', async () => {
    const dif = { clave: '12345678|MEDICINA', tipo: 'VALORES_DISTINTOS', campos: ['universidad'], valores_a: { universidad: 'U1' }, valores_b: {} };
    const llamadas = simularApi({
      'GET /procesos/p1/padron/versiones/v1/comparacion': { status: 200, cuerpo: { coinciden: false, total: 120, elementos: [dif] } },
    });
    montar(<ComparacionPadron procesoId="p1" versionId="v1" />);
    expect(await screen.findByText('Página 1 de 3')).toBeInTheDocument();
    expect(screen.getByText('universidad: —')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Siguiente' }));
    expect(await screen.findByText('Página 2 de 3')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Anterior' }));
    expect(await screen.findByText('Página 1 de 3')).toBeInTheDocument();
    expect(llamadas.some((l) => l.url.includes('pagina=2'))).toBe(true);
  });

  it('un error que no es de validación se muestra como problema', async () => {
    simularApi({ 'POST /procesos/p1/padron/cargas': { status: 409, cuerpo: { title: 'x', status: 409, codigo: 'VERSION_DESACTUALIZADA', detail: 'Otro usuario cambió el proceso.' } } });
    montar(<CargarPadron procesoId="p1" versionProceso={3} esSegunda={false} />);
    await userEvent.upload(screen.getByLabelText('Archivo de padrón'), new File(['x'], 'padron.csv'));
    await userEvent.type(screen.getByLabelText(/SHA-256/), 'ab'.repeat(32));
    await userEvent.click(screen.getByRole('button', { name: 'Cargar padrón' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('VERSION_DESACTUALIZADA: Otro usuario cambió el proceso.');
  });
});
