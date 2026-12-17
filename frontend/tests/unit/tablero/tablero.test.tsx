import { afterEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { axe } from 'vitest-axe';
import { Tablero } from '../../../src/features/tablero/Tablero';
import { TableroPostulante } from '../../../src/features/tablero/TableroPostulante';
import {
  fechaLarga,
  nombreCorto,
  pasoActual,
  saludo,
} from '../../../src/features/tablero/configuracion';
import { montar, simularApi, type Respuesta } from '../apoyo';

const p1 = {
  id: 'p1',
  anio: 2027,
  periodo: 'I',
  nombre: '2027-I',
  estado: 'EN_PREPARACION',
  version: 3,
};
const p2 = {
  id: 'p2',
  anio: 2026,
  periodo: 'II',
  nombre: '2026-II',
  estado: 'LISTO_PARA_CONVOCAR',
  version: 9,
};
const aviso = {
  id: 'a1',
  proceso_id: 'p1',
  texto: 'Huella de la oferta no coincide',
  creado_en: '2026-12-01T15:00:00Z',
  leido: false,
};

const ok = (cuerpo: unknown): Respuesta => ({ status: 200, cuerpo });
const cargaDe = (id: string, estado: string, subido_en: string, extra = {}) => ({
  id,
  tipo: 'OFERTA',
  estado,
  subido_por: 'admin1',
  subido_en,
  ...extra,
});
/** Celda de la franja de cifras por su etiqueta. */
const celda = (titulo: string) => screen.getByText(titulo).parentElement as HTMLElement;
const usuario = (roles: string[], extra = {}) => ({
  usuario: 'u1',
  nombre: 'Rosa Tello',
  roles: roles as never,
  ...extra,
});

const datosAdmin = {
  'GET /procesos': ok([p1, p2]),
  // T125: cuenta las cargas con errores o rechazadas que aún no tienen una carga corregida.
  'GET /procesos/p1/cargas': ok({
    total: 5,
    elementos: [
      cargaDe('c1', 'CON_ERRORES', '2026-12-01T10:00:00Z'),
      cargaDe('c2', 'CON_ERRORES', '2026-12-01T11:00:00Z', { tipo: 'PADRON' }),
      cargaDe('c3', 'RECHAZADA', '2026-12-01T12:00:00Z', { institucion_id: 'ESSALUD' }),
      cargaDe('c4', 'CON_ERRORES', '2026-12-01T13:00:00Z', { institucion_id: 'MINSA' }),
      cargaDe('c5', 'ACEPTADA', '2026-12-01T14:00:00Z', { institucion_id: 'MINSA' }),
    ],
  }),
  'GET /procesos/p1/oferta/versiones': ok([
    { id: 'v1', estado: 'BORRADOR' },
    { id: 'v0', estado: 'REEMPLAZADA' },
  ]),
  'GET /procesos/p1/padron/versiones': ok([{ id: 'pv', estado: 'PENDIENTE_APROBACION' }]),
  'GET /procesos/p1/reaperturas': ok([
    {
      id: 'r1',
      estado: 'SOLICITADA',
      resolucion_numero: 'RD-12',
      solicitada_por: 'x',
      solicitada_en: '2026-12-01T10:00:00Z',
    },
  ]),
  'GET /procesos/p1/preparacion': ok({
    puede_cerrarse: false,
    faltantes: ['Padrón aprobado', 'Oferta aprobada'],
  }),
};

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

describe('Tablero por rol (contracts/tableros.md)', () => {
  it('Administrador: saludo, franja de 3 cifras, proceso con foto «Paso N de 6» y mis procesos; axe sin fallas', async () => {
    simularApi(datosAdmin);
    const { container } = montar(<Tablero usuario={usuario(['administrador_funcional'])} />);
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(/, Rosa\.$/);
    expect(screen.getByRole('link', { name: 'Nuevo proceso' })).toHaveAttribute(
      'href',
      '/procesos',
    );
    expect(await screen.findByText('Procesos en preparación')).toBeInTheDocument();
    await waitFor(() => expect(celda('Cargas con errores')).toHaveTextContent('3'));
    expect(celda('Procesos en preparación')).toHaveTextContent('1');
    expect(celda('Esperan aprobación DIGEP')).toHaveTextContent('3');
    expect(screen.getByRole('link', { name: 'Revisar errores' })).toHaveAttribute(
      'href',
      '/cargas',
    );
    expect(screen.getByText(/en 1 proceso\./).closest('p')).toHaveTextContent(
      'Tiene 7 tareas pendientes en 1 proceso.',
    );
    const destacado = screen.getByRole('article', { name: 'SERUMS 2027-I' });
    expect(await within(destacado).findByText('Paso 5 de 6')).toBeInTheDocument();
    expect(
      within(destacado).getByRole('progressbar', { name: 'Avance de SERUMS 2027-I' }),
    ).toHaveAttribute('aria-valuenow', '5');
    expect(within(destacado).getByRole('link', { name: /Continuar con 2027-I/ })).toHaveAttribute(
      'href',
      '/procesos/p1',
    );
    const mis = screen.getByRole('region', { name: 'Mis procesos' });
    expect(within(mis).getByText('Listo para convocar')).toBeInTheDocument();
    expect(within(mis).getByRole('link', { name: 'Abrir SERUMS 2026-II' })).toHaveAttribute(
      'href',
      '/procesos/p2',
    );
    expect(await axe(container)).toHaveNoViolations();
  });

  it('Administrador: si falla una fuente, solo esa parte dice «no disponible»', async () => {
    simularApi({
      ...datosAdmin,
      'GET /procesos/p1/preparacion': { status: 500, cuerpo: { title: 'x', status: 500 } },
    });
    montar(<Tablero usuario={usuario(['administrador_funcional'])} />);
    const destacado = await screen.findByRole('article', { name: 'SERUMS 2027-I' });
    expect(
      await within(destacado).findByText('Avance no disponible', {}, { timeout: 5000 }),
    ).toBeInTheDocument();
    expect(within(destacado).queryByRole('progressbar')).not.toBeInTheDocument();
    await waitFor(() => expect(celda('Cargas con errores')).toHaveTextContent('3'));
  });

  it('Administrador: si fallan los procesos, las cifras dicen «No disponible» y el bloque permite reintentar', async () => {
    simularApi({ 'GET /procesos': { status: 500, cuerpo: { title: 'x', status: 500 } } });
    montar(<Tablero usuario={usuario(['administrador_funcional'])} />);
    const mis = await screen.findByRole('region', { name: 'Mis procesos' });
    expect(
      await within(mis).findByRole('button', { name: 'Reintentar' }, { timeout: 5000 }),
    ).toBeInTheDocument();
    expect(celda('Procesos en preparación')).toHaveTextContent('No disponible');
    await userEvent.click(within(mis).getByRole('button', { name: 'Reintentar' }));
  });

  it('Administrador sin procesos: cifras en 0 y estado vacío', async () => {
    simularApi({ 'GET /procesos': ok([]) });
    montar(<Tablero usuario={usuario(['administrador_funcional'])} />);
    expect(await screen.findByText(/Aún no hay procesos/)).toBeInTheDocument();
    expect(celda('Cargas con errores')).toHaveTextContent('0');
    expect(screen.getByText(/en 0 procesos\./).closest('p')).toHaveTextContent(
      'Tiene 0 tareas pendientes en 0 procesos.',
    );
    expect(screen.queryByRole('article')).not.toBeInTheDocument();
  });

  it('Aprobador (también con otros roles): «Por aprobar» primero y avisos; marca avisos como leídos', async () => {
    const llamadas = simularApi({
      ...datosAdmin,
      'GET /avisos': ok([aviso]),
      'POST /avisos/a1/leer': { status: 204, cuerpo: null },
    });
    const { container } = montar(
      <Tablero usuario={usuario(['auditor', 'aprobador_digep', 'administrador_funcional'])} />,
    );
    const regiones = await screen.findAllByRole('region');
    expect(
      regiones.map((r) => r.getAttribute('aria-labelledby') && r.textContent?.slice(0, 11)),
    ).toContain('Por aprobar');
    const por = screen.getByRole('region', { name: 'Por aprobar' });
    await waitFor(() => expect(celda('Ofertas por aprobar')).toHaveTextContent('1'));
    expect(celda('Padrones por aprobar')).toHaveTextContent('1');
    expect(celda('Correcciones pendientes')).toHaveTextContent('1');
    expect(await within(por).findByText('Oferta de plazas')).toBeInTheDocument();
    expect(within(por).getByText('Padrón de postulantes')).toBeInTheDocument();
    expect(within(por).getByText('Reapertura por la resolución RD-12')).toBeInTheDocument();
    expect(
      within(por).getByRole('link', { name: /Revisar oferta de plazas del proceso 2027-I/ }),
    ).toHaveAttribute('href', '/procesos/p1#titulo-oferta');
    expect(screen.getByText(fechaLarga())).toBeInTheDocument();
    expect(await screen.findByText('Huella de la oferta no coincide')).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
    await userEvent.click(screen.getByRole('button', { name: 'Marcar como leído' }));
    await waitFor(() =>
      expect(llamadas.some((l) => l.metodo === 'POST' && l.url === '/avisos/a1/leer')).toBe(true),
    );
  });

  it('Aprobador sin pendientes y con error en los procesos', async () => {
    simularApi({ 'GET /procesos': ok([p2]), 'GET /avisos': ok([]) });
    const { unmount } = montar(<Tablero usuario={usuario(['aprobador_digep'])} />);
    expect(await screen.findByText('No hay nada esperando su aprobación.')).toBeInTheDocument();
    expect(screen.getByText(/No tiene ofertas ni padrones/)).toBeInTheDocument();
    expect(await screen.findByText('No hay avisos sin leer.')).toBeInTheDocument();
    unmount();
    simularApi({
      'GET /procesos': { status: 403, cuerpo: { title: 'x', status: 403 } },
      'GET /avisos': ok([]),
    });
    montar(<Tablero usuario={usuario(['aprobador_digep'])} />);
    const por = await screen.findByRole('region', { name: 'Por aprobar' });
    expect(await within(por).findByText(/No disponible/)).toBeInTheDocument();
    expect(celda('Ofertas por aprobar')).toHaveTextContent('No disponible');
  });

  it('Institución: su oferta en cada proceso', async () => {
    simularApi({
      'GET /procesos': ok([p1, { ...p2, id: 'p3', nombre: '2027-II', estado: 'EN_CORRECCION' }]),
      'GET /procesos/p1/oferta/instituciones': ok([
        { institucion_id: 'I1', nombre: 'DIRESA', cargo: true, total_plazas: 12 },
      ]),
      'GET /procesos/p3/oferta/instituciones': ok([]),
    });
    const { container } = montar(
      <Tablero usuario={usuario(['institucion_ofertante'], { institucion_id: 'I1' })} />,
    );
    const bloque = screen.getByRole('region', { name: 'Su oferta en cada proceso' });
    expect(await within(bloque).findByText('Oferta cargada')).toBeInTheDocument();
    expect(within(bloque).getByText('Falta cargar')).toBeInTheDocument();
    expect(within(bloque).getByText('12')).toBeInTheDocument();
    expect(
      within(bloque).getByRole('link', { name: 'Ir a la oferta del proceso 2027-I' }),
    ).toHaveAttribute('href', '/procesos/p1#titulo-oferta');
    expect(celda('Plazas cargadas')).toHaveTextContent('12');
    expect(celda('Procesos por cargar')).toHaveTextContent('1');
    expect(screen.getByText(/con la oferta por cargar/)).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it('Institución: si fallan los procesos el bloque lo dice', async () => {
    simularApi({ 'GET /procesos': { status: 403, cuerpo: { title: 'x', status: 403 } } });
    montar(<Tablero usuario={usuario(['institucion_ofertante'])} />);
    const bloque = await screen.findByRole('region', { name: 'Su oferta en cada proceso' });
    expect(await within(bloque).findByText(/No disponible/)).toBeInTheDocument();
    expect(celda('Plazas cargadas')).toHaveTextContent('No disponible');
  });

  it('Institución con todo cargado', async () => {
    simularApi({
      'GET /procesos': ok([p1]),
      'GET /procesos/p1/oferta/instituciones': ok([
        { institucion_id: 'I1', nombre: 'DIRESA', cargo: true, total_plazas: 4 },
      ]),
    });
    montar(<Tablero usuario={usuario(['institucion_ofertante'], { institucion_id: 'I1' })} />);
    expect(
      await screen.findByText('Su oferta está cargada en todos los procesos abiertos.'),
    ).toBeInTheDocument();
  });

  it('Auditor: avisos y acceso a la auditoría, sin otras acciones que cambien datos (US2-4)', async () => {
    simularApi({ 'GET /avisos': ok([aviso]) });
    const { container } = montar(<Tablero usuario={usuario(['auditor'])} />);
    expect(await screen.findByText('Huella de la oferta no coincide')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Ir a la auditoría' })).toHaveAttribute(
      'href',
      '/auditoria',
    );
    await waitFor(() => expect(celda('Avisos sin leer')).toHaveTextContent('1'));
    expect(screen.getByText(/sin leer\. Su acceso es de solo lectura\./)).toBeInTheDocument();
    const botones = screen.getAllByRole('button').map((b) => b.textContent);
    expect(botones).toEqual(['Marcar como leído']);
    expect(await axe(container)).toHaveNoViolations();
  });

  it('sin rol conocido explica que falta el acceso', () => {
    montar(<Tablero usuario={usuario([])} />);
    expect(screen.getByText(/no tiene un rol con tablero/)).toBeInTheDocument();
  });
});

describe('Tablero del postulante', () => {
  const vista = <TableroPostulante usuario={usuario(['postulante'])} />;
  const lista = 'GET /inscripcion/mis-procesos';
  const merito = 'GET /procesos/p2/mi-merito?fase=REMUNERADA';

  it('muestra el turno personal y cambia de proceso sin conservar la sala anterior', async () => {
    const user = userEvent.setup();
    simularApi({
      [lista]: ok([p2, p1]),
      [merito]: ok({
        condicion: 'APTO', puesto: 2, puntajeFinal: '17.4000', profesion: 'MEDICINA',
        turno: { numeroTurno: 3, salaId: 's3', salaNombre: 'Medicina', inicio: '2026-12-17T18:00:00Z', fin: '2026-12-18T18:00:00Z' },
      }),
      'GET /procesos/p1/mi-merito': ok({ condicion: 'PENDIENTE' }),
    });
    montar(vista);
    expect(await screen.findByRole('link', { name: 'Ingresar a la sala' })).toHaveAttribute('href', '/salas/s3');
    expect(screen.getByRole('heading', { name: /Rosa/ })).toBeInTheDocument();
    expect(celda('Puntaje final')).toHaveTextContent('17.4000');
    expect(celda('Puesto de mérito')).toHaveTextContent('2');
    expect(celda('Turno de adjudicación')).toHaveTextContent('3');
    await user.selectOptions(screen.getByLabelText('Proceso'), 'p1');
    expect(await screen.findByText(/pendiente de publicación/)).toBeInTheDocument();
    expect(screen.queryByText('Ingresar a la sala')).not.toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Ver inscripción' })).toHaveAttribute('href', '/inscripcion/p1');
    expect(screen.getByRole('link', { name: /Orden de mérito/ })).toHaveAttribute('href', '/procesos/p1/merito');
  });

  it('permite actualizar si aún no hay procesos y evita consultar mérito', async () => {
    const llamadas = simularApi({ [lista]: ok([]) });
    montar(vista);
    await screen.findByText(/Aún no tiene procesos/);
    await userEvent.click(screen.getByRole('button', { name: 'Actualizar procesos' }));
    await waitFor(() => expect(llamadas.map((x) => x.url)).toEqual(['/inscripcion/mis-procesos', '/inscripcion/mis-procesos']));
  });

  it('mantiene accesible el expediente si falla la consulta de mérito', async () => {
    simularApi({ [lista]: ok([p2]), [merito]: { status: 500, cuerpo: {} } });
    montar(vista);
    await screen.findByText(/No se pudo actualizar su orden/);
    expect(screen.getByRole('link', { name: /Mi inscripción/ })).toHaveAttribute('href', '/inscripcion/p2');
  });
});

describe('configuracion.ts', () => {
  it('saludo por la hora: días hasta 12:00, tardes hasta 19:00, noches después', () => {
    expect(saludo(new Date(2026, 11, 1, 11, 59))).toBe('Buenos días');
    expect(saludo(new Date(2026, 11, 1, 12, 0))).toBe('Buenas tardes');
    expect(saludo(new Date(2026, 11, 1, 18, 59))).toBe('Buenas tardes');
    expect(saludo(new Date(2026, 11, 1, 19, 0))).toBe('Buenas noches');
  });

  it('nombre corto, fecha y paso de la preparación', () => {
    expect(nombreCorto({ usuario: 'admin1' })).toBe('admin1');
    expect(nombreCorto({ usuario: 'x', nombre: 'Rosa Tello' })).toBe('Rosa');
    expect(fechaLarga(new Date('2026-12-07T15:00:00Z'))).toMatch(/^Lunes, 7 de diciembre/);
    expect(pasoActual(0)).toBe(6);
    expect(pasoActual(2)).toBe(5);
    expect(pasoActual(9)).toBe(1);
  });
});
