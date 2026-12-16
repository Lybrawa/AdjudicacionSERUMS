import { afterEach, describe, expect, it, vi } from 'vitest';
import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ListaProcesos } from '../../src/features/procesos/ListaProcesos';
import { DetalleProceso } from '../../src/features/procesos/DetalleProceso';
import { EstadoPadron } from '../../src/features/padron/EstadoPadron';
import { ComparacionPadron } from '../../src/features/padron/ComparacionPadron';
import { CargarPadron } from '../../src/features/padron/CargarPadron';
import type { Usuario } from '../../src/api/consultas';
import { montar, RUTAS_PROCESO, simularApi } from './apoyo';

const admin: Usuario = { usuario: 'admin1', roles: ['administrador_funcional'] };
const aprobador: Usuario = { usuario: 'aprobador1', roles: ['aprobador_digep'] };
const institucion: Usuario = { usuario: 'inst1', roles: ['institucion_ofertante'] };

const proceso = (estado: string) => ({
  id: 'p1',
  anio: 2026,
  periodo: 'II',
  nombre: '2026-II',
  estado,
  version: 3,
  creado_por: 'admin1',
  creado_en: '2026-12-01T15:00:00Z',
});

describe('ListaProcesos y CrearProceso (FR-001)', () => {
  afterEach(() => vi.restoreAllMocks());

  it('lista los procesos con enlace y el Administrador funcional crea uno y va a su página', async () => {
    const llamadas = simularApi({
      'GET /procesos': {
        status: 200,
        cuerpo: [
          proceso('EN_PREPARACION'),
          { ...proceso('LISTO_PARA_CONVOCAR'), id: 'p0', nombre: '2026-I', creado_por: undefined },
        ],
      },
      'POST /procesos': { status: 201, cuerpo: { ...proceso('EN_PREPARACION'), id: 'p9' } },
    });
    montar(<ListaProcesos usuario={admin} />, { patron: '/' });
    expect(screen.getByRole('status')).toHaveTextContent('Cargando procesos…');
    const tabla = await screen.findByRole('table', { name: 'Procesos registrados' });
    expect(within(tabla).getByRole('link', { name: '2026-II' })).toHaveAttribute(
      'href',
      '/procesos/p1',
    );
    expect(within(tabla).getByText('Listo para convocar')).toBeInTheDocument();

    // 002: el alta va en un diálogo, como en el prototipo v9.
    await userEvent.click(screen.getByRole('button', { name: 'Nuevo proceso' }));
    const dialogo = screen.getByRole('dialog', { name: 'Crear proceso' });
    await userEvent.clear(within(dialogo).getByLabelText(/Año/));
    await userEvent.type(within(dialogo).getByLabelText(/Año/), '2027');
    await userEvent.click(within(dialogo).getByRole('combobox', { name: 'Periodo' }));
    await userEvent.click(within(dialogo).getByRole('option', { name: 'II' }));
    await userEvent.click(within(dialogo).getByRole('button', { name: 'Crear proceso' }));
    expect(await screen.findByText('Otra página')).toBeInTheDocument();
    const post = llamadas.find((l) => l.metodo === 'POST');
    expect(JSON.parse(String(post?.init?.body))).toEqual({ anio: 2027, periodo: 'II' });
  });

  it('un año y periodo repetidos muestran el rechazo (RN-001); sin procesos lo dice', async () => {
    simularApi({
      'GET /procesos': { status: 200, cuerpo: [] },
      'POST /procesos': {
        status: 409,
        cuerpo: {
          title: 'Ya existe',
          status: 409,
          codigo: 'PROCESO_DUPLICADO',
          detail: 'Ya existe el proceso 2026-I.',
        },
      },
    });
    montar(<ListaProcesos usuario={admin} />);
    expect(await screen.findByText('Todavía no hay procesos.')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Nuevo proceso' }));
    const dialogo = screen.getByRole('dialog', { name: 'Crear proceso' });
    await userEvent.click(within(dialogo).getByRole('button', { name: 'Crear proceso' }));
    // FR-024: qué pasó, el detalle y el código como referencia.
    const rechazo = await within(dialogo).findByRole('alert');
    expect(rechazo).toHaveTextContent('Ya existe un proceso para ese año y periodo.');
    expect(rechazo).toHaveTextContent('Ya existe el proceso 2026-I.');
    expect(rechazo).toHaveTextContent('Código de referencia: PROCESO_DUPLICADO');
    // Cerrar el diálogo borra el rechazo.
    await userEvent.click(within(dialogo).getByRole('button', { name: 'Cerrar' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('quien no es Administrador funcional no ve el alta', async () => {
    simularApi({
      'GET /procesos': { status: 500, cuerpo: { title: 'Error interno', status: 500 } },
    });
    montar(<ListaProcesos usuario={aprobador} />);
    expect(await screen.findByRole('alert')).toHaveTextContent('Error interno');
    expect(screen.queryByRole('button', { name: 'Nuevo proceso' })).not.toBeInTheDocument();
  });
});

describe('DetalleProceso', () => {
  afterEach(() => vi.restoreAllMocks());

  it('muestra la carga mientras consulta y el error si el proceso no existe', async () => {
    simularApi({});
    montar(<DetalleProceso usuario={admin} />, { ruta: '/procesos/p1', patron: RUTAS_PROCESO });
    expect(screen.getByRole('status')).toHaveTextContent('Cargando proceso…');
    expect(await screen.findByRole('alert')).toHaveTextContent('Not Found');
  });

  it('en preparación abre el paso en curso; los pasos que siguen se ven bloqueados (FR-023a)', async () => {
    simularApi({ 'GET /procesos/p1': { status: 200, cuerpo: proceso('EN_PREPARACION') } });
    montar(<DetalleProceso usuario={admin} />, { ruta: '/procesos/p1', patron: RUTAS_PROCESO });
    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent(
      'SERUMS 2026-II En preparación',
    );
    // Sin configuración completa, el paso en curso es el 1.
    expect(
      await screen.findByRole('heading', { name: 'Paso 1 de 6: Configuración del proceso' }),
    ).toBeInTheDocument();
    expect(screen.getByText('Proceso en preparación · paso 1 de 6')).toBeInTheDocument();
    const pasos = screen.getByRole('navigation', { name: 'Pasos del proceso' });
    expect(within(pasos).getAllByRole('link')).toHaveLength(6);
    expect(
      within(pasos).getByRole('link', { name: /Paso 1:\s*Configuración del proceso/ }),
    ).toHaveAttribute('aria-current', 'step');
    const mas = screen.getByRole('navigation', { name: 'Más del proceso' });
    for (const t of ['Historial', 'Registro de archivos', 'Auditoría'])
      expect(within(mas).getByRole('link', { name: t })).toBeInTheDocument();
    expect(within(mas).queryByRole('link', { name: 'Corrección' })).not.toBeInTheDocument();

    // El paso 2 se puede revisar, pero sus acciones están bloqueadas.
    await userEvent.click(
      within(pasos).getByRole('link', { name: /Paso 2:\s*Oferta de plazas\s*Bloqueado/ }),
    );
    expect(
      await screen.findByRole('heading', { name: 'Paso 2 de 6: Oferta de plazas' }),
    ).toBeInTheDocument();
    expect(screen.getByText('Este paso aún no está disponible')).toBeInTheDocument();
    expect(await screen.findByLabelText('Archivo de oferta')).toBeDisabled();
  });

  it('con la configuración completa y el padrón aprobado el paso en curso es el 6', async () => {
    simularApi({
      'GET /procesos/p1': { status: 200, cuerpo: proceso('EN_PREPARACION') },
      'GET /procesos/p1/configuracion': { status: 200, cuerpo: { numero: 1, completa: true } },
      'GET /procesos/p1/oferta': {
        status: 200,
        cuerpo: { id: 'o1', numero: 1, estado: 'APROBADA' },
      },
      'GET /procesos/p1/padron/versiones': {
        status: 200,
        cuerpo: [{ id: 'v1', numero: 1, estado: 'APROBADO', carga_a: carga('admin1') }],
      },
    });
    montar(<DetalleProceso usuario={admin} />, { ruta: '/procesos/p1', patron: RUTAS_PROCESO });
    expect(
      await screen.findByRole('heading', { name: 'Paso 6 de 6: Huellas de integridad' }),
    ).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Qué falta' })).toBeInTheDocument();
  });

  it('al venir del alta muestra «Proceso X creado» en el paso 1', async () => {
    simularApi({ 'GET /procesos/p1': { status: 200, cuerpo: proceso('EN_PREPARACION') } });
    montar(<DetalleProceso usuario={admin} />, {
      ruta: { pathname: '/procesos/p1/paso/1', state: { creado: '2026-II' } },
      patron: RUTAS_PROCESO,
    });
    expect(await screen.findByText('Proceso 2026-II creado')).toBeInTheDocument();
  });

  it('el aviso «Proceso X creado» se va solo a los pocos segundos', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    try {
      simularApi({ 'GET /procesos/p1': { status: 200, cuerpo: proceso('EN_PREPARACION') } });
      montar(<DetalleProceso usuario={admin} />, {
        ruta: { pathname: '/procesos/p1/paso/1', state: { creado: '2026-II' } },
        patron: RUTAS_PROCESO,
      });
      expect(await screen.findByText('Proceso 2026-II creado')).toBeInTheDocument();
      await act(async () => {
        await vi.advanceTimersByTimeAsync(6000);
      });
      expect(screen.queryByText('Proceso 2026-II creado')).not.toBeInTheDocument();
    } finally {
      vi.useRealTimers();
    }
  });

  it('un error al leer el avance no bloquea ningún paso; un paso o vista inexistente lleva al paso en curso', async () => {
    simularApi({
      'GET /procesos/p1': { status: 200, cuerpo: proceso('EN_PREPARACION') },
      'GET /procesos/p1/configuracion': {
        status: 500,
        cuerpo: { title: 'Error interno', status: 500 },
      },
    });
    montar(<DetalleProceso usuario={admin} />, {
      ruta: '/procesos/p1/paso/9',
      patron: RUTAS_PROCESO,
    });
    expect(
      await screen.findByRole('heading', { name: 'Paso 6 de 6: Huellas de integridad' }),
    ).toBeInTheDocument();
    expect(screen.queryByText('Este paso aún no está disponible')).not.toBeInTheDocument();
  });

  it('una vista desconocida lleva al paso en curso; el historial vuelve a él', async () => {
    simularApi({ 'GET /procesos/p1': { status: 200, cuerpo: proceso('EN_PREPARACION') } });
    montar(<DetalleProceso usuario={admin} />, {
      ruta: '/procesos/p1/otra',
      patron: RUTAS_PROCESO,
    });
    expect(
      await screen.findByRole('heading', { name: 'Paso 1 de 6: Configuración del proceso' }),
    ).toBeInTheDocument();
    await userEvent.click(screen.getByRole('link', { name: 'Historial' }));
    expect(await screen.findByRole('heading', { level: 2, name: 'Historial' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Historial' })).toHaveAttribute('aria-current', 'page');
    expect(
      screen.getByRole('heading', { name: 'Historial de la configuración' }),
    ).toBeInTheDocument();
    await userEvent.click(screen.getByRole('link', { name: 'Volver al paso en curso' }));
    expect(
      await screen.findByRole('heading', { name: 'Paso 1 de 6: Configuración del proceso' }),
    ).toBeInTheDocument();
  });

  it('en corrección solo desbloquea lo que autoriza la reapertura confirmada (RN-032)', async () => {
    const llamadas = simularApi({
      'GET /procesos/p1': { status: 200, cuerpo: proceso('EN_CORRECCION') },
      'GET /procesos/p1/reaperturas': {
        status: 200,
        cuerpo: [
          {
            id: 'r1',
            proceso_id: 'p1',
            resolucion_id: 's1',
            resolucion_numero: 'RD-1',
            estado: 'CONFIRMADA',
            solicitada_por: 'admin1',
            solicitada_en: '2026-12-02T15:00:00Z',
            elementos_desbloqueados: ['OFERTA'],
            version: 1,
          },
        ],
      },
    });
    montar(<DetalleProceso usuario={admin} />, {
      ruta: '/procesos/p1/paso/2',
      patron: RUTAS_PROCESO,
    });
    expect(await screen.findByLabelText('Archivo de oferta')).toBeEnabled();
    await userEvent.click(screen.getByRole('link', { name: /Paso 4:\s*Padrón de postulantes/ }));
    expect(
      await screen.findByRole('heading', { name: 'Paso 4 de 6: Padrón de postulantes' }),
    ).toBeInTheDocument();
    expect(screen.queryByLabelText('Archivo de padrón')).not.toBeInTheDocument();
    // T126: el administrador ve el módulo Correcciones, así que el botón lleva allí con el proceso.
    expect(screen.getByRole('link', { name: 'Corrección' })).toHaveAttribute(
      'href',
      '/correcciones?proceso=p1',
    );
    expect(screen.getByRole('link', { name: 'Auditoría' })).toHaveAttribute(
      'href',
      '/auditoria?proceso=p1',
    );
    expect(llamadas.some((l) => l.url === '/procesos/p1/reaperturas')).toBe(true);
  });

  it('la vista de corrección dentro del proceso sigue disponible por su dirección', async () => {
    simularApi({
      'GET /procesos/p1': { status: 200, cuerpo: proceso('EN_CORRECCION') },
      'GET /procesos/p1/reaperturas': { status: 200, cuerpo: [] },
    });
    montar(<DetalleProceso usuario={admin} />, {
      ruta: '/procesos/p1/correccion',
      patron: RUTAS_PROCESO,
    });
    expect(
      await screen.findByRole('heading', { level: 2, name: 'Corrección' }),
    ).toBeInTheDocument();
    expect(
      await screen.findByRole('heading', { name: 'Resoluciones registradas' }),
    ).toBeInTheDocument();
  });

  it('listo para convocar: la institución ve solo su oferta, sin pasos ni secciones internas', async () => {
    simularApi({ 'GET /procesos/p1': { status: 200, cuerpo: proceso('LISTO_PARA_CONVOCAR') } });
    montar(<DetalleProceso usuario={institucion} />, {
      ruta: '/procesos/p1',
      patron: RUTAS_PROCESO,
    });
    expect(await screen.findByRole('heading', { name: 'Oferta de plazas' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Configuración' })).toBeInTheDocument();
    expect(screen.queryByLabelText('Archivo de oferta')).not.toBeInTheDocument();
    expect(screen.queryByRole('navigation', { name: 'Pasos del proceso' })).not.toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Auditoría' })).not.toBeInTheDocument();
  });
});

const carga = (por: string) => ({
  id: `c-${por}`,
  tipo: 'PADRON',
  nombre_archivo: 'padron.csv',
  estado: 'ACEPTADA',
  subido_por: por,
  subido_en: '2026-12-05T15:00:00Z',
});

describe('EstadoPadron (historia 3)', () => {
  afterEach(() => vi.restoreAllMocks());
  const ruta = 'GET /procesos/p1/padron/versiones';

  it('sin versiones: el Administrador funcional ve la primera carga y el aviso de que no hay padrón aprobado', async () => {
    simularApi({ [ruta]: { status: 200, cuerpo: [] } });
    montar(
      <EstadoPadron titulo="Padrón" procesoId="p1" versionProceso={3} usuario={admin} editable />,
    );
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
          {
            id: 'v2',
            numero: 2,
            estado: 'ESPERANDO_SEGUNDA_CARGA',
            carga_a: carga('admin1'),
            carga_b: null,
            coinciden: null,
          },
          {
            id: 'v1',
            numero: 1,
            estado: 'APROBADO',
            carga_a: carga('admin1'),
            carga_b: carga('admin2'),
            coinciden: true,
            decidido_por: 'aprobador1',
            decidido_en: '2026-12-04T15:00:00Z',
            totales: { total: 2, por_profesion: { MEDICINA: 2 } },
          },
          {
            id: 'v0',
            numero: 0,
            estado: 'NO_APROBADO',
            carga_a: carga('admin1'),
            carga_b: carga('admin2'),
            coinciden: false,
            decidido_por: 'aprobador1',
            motivo_rechazo: 'Faltan filas',
          },
        ],
      },
    });
    montar(
      <EstadoPadron titulo="Padrón" procesoId="p1" versionProceso={3} usuario={admin} editable />,
    );
    expect(
      await screen.findByRole('heading', { name: /Padrón en curso: versión 2/ }),
    ).toBeInTheDocument();
    expect(screen.getByText(/segunda carga/i, { selector: 'p' })).toBeInTheDocument();
    expect(
      screen.getByText(
        (_, el) =>
          el?.tagName === 'P' &&
          /^Versión 1\s*Aprobado\s*· aprobada por aprobador1/.test(el.textContent ?? ''),
      ),
    ).toBeInTheDocument();
    const historial = screen.getByRole('table', { name: 'Versiones del padrón' });
    expect(within(historial).getByText('aprobador1: Faltan filas')).toBeInTheDocument();
    expect(within(historial).getByText('Sí')).toBeInTheDocument();
    expect(within(historial).getByText('No')).toBeInTheDocument();
  });

  it('pendiente de aprobación: el Aprobador ve la comparación y la decisión, no la carga', async () => {
    simularApi({
      [ruta]: {
        status: 200,
        cuerpo: [
          {
            id: 'v1',
            numero: 1,
            estado: 'PENDIENTE_APROBACION',
            carga_a: carga('admin1'),
            carga_b: carga('admin2'),
            coinciden: true,
          },
        ],
      },
      'GET /procesos/p1/padron/versiones/v1/comparacion': {
        status: 200,
        cuerpo: { coinciden: true, total: 0, elementos: [] },
      },
    });
    montar(
      <EstadoPadron
        titulo="Padrón"
        procesoId="p1"
        versionProceso={3}
        usuario={aprobador}
        editable
      />,
    );
    expect(await screen.findByText(/Carga B: admin2/)).toBeInTheDocument();
    expect(await screen.findByRole('button', { name: /Aprobar/ })).toBeInTheDocument();
    expect(screen.queryByLabelText('Archivo de padrón')).not.toBeInTheDocument();
  });

  it('muestra el error de la consulta', async () => {
    simularApi({});
    montar(
      <EstadoPadron
        titulo="Padrón"
        procesoId="p1"
        versionProceso={3}
        usuario={admin}
        editable={false}
      />,
    );
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('Not Found'));
  });
});

describe('ComparacionPadron y CargarPadron: casos restantes', () => {
  afterEach(() => vi.restoreAllMocks());

  it('pagina las diferencias de 25 en 25 por defecto (FR-039, FR-021a)', async () => {
    const dif = {
      clave: '12345678|MEDICINA',
      tipo: 'VALORES_DISTINTOS',
      campos: ['universidad'],
      valores_a: { universidad: 'U1' },
      valores_b: {},
    };
    const llamadas = simularApi({
      'GET /procesos/p1/padron/versiones/v1/comparacion': {
        status: 200,
        cuerpo: { coinciden: false, total: 120, elementos: [dif] },
      },
    });
    montar(<ComparacionPadron procesoId="p1" versionId="v1" />);
    expect(await screen.findByText('Página 1 de 5')).toBeInTheDocument();
    expect(screen.getByText('universidad: —')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Página siguiente' }));
    expect(await screen.findByText('Página 2 de 5')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Página anterior' }));
    expect(await screen.findByText('Página 1 de 5')).toBeInTheDocument();
    expect(llamadas.some((l) => l.url.includes('pagina=2&tamano=25'))).toBe(true);
    // Con 50 filas por página son 3 páginas y vuelve a la primera.
    await userEvent.selectOptions(screen.getByLabelText('Filas por página'), '50');
    expect(await screen.findByText('Página 1 de 3')).toBeInTheDocument();
    expect(llamadas.some((l) => l.url.includes('tamano=50'))).toBe(true);
  });

  it('un error que no es de validación se muestra como problema', async () => {
    simularApi({
      'POST /procesos/p1/padron/cargas': {
        status: 409,
        cuerpo: {
          title: 'x',
          status: 409,
          codigo: 'VERSION_DESACTUALIZADA',
          detail: 'Otro usuario cambió el proceso.',
        },
      },
    });
    montar(<CargarPadron procesoId="p1" versionProceso={3} esSegunda={false} />);
    await userEvent.upload(
      screen.getByLabelText('Archivo de padrón'),
      new File(['x'], 'padron.csv'),
    );
    await userEvent.type(screen.getByLabelText(/SHA-256/), 'ab'.repeat(32));
    await userEvent.click(screen.getByRole('button', { name: 'Cargar padrón' }));
    const alerta = await screen.findByRole('alert');
    expect(alerta).toHaveTextContent('Otra persona cambió estos datos mientras usted los veía.');
    expect(alerta).toHaveTextContent('Otro usuario cambió el proceso.');
    expect(alerta).toHaveTextContent('Código de referencia: VERSION_DESACTUALIZADA');
  });
});
