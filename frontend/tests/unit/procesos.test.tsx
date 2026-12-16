import { afterEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { ConfiguracionForm } from '../../src/features/procesos/ConfiguracionForm';
import { Preparacion } from '../../src/features/procesos/Preparacion';
import { HistorialConfiguracion } from '../../src/features/procesos/HistorialConfiguracion';

type Ruta = { status: number; cuerpo: unknown };

function json(status: number, cuerpo: unknown) {
  return new Response(JSON.stringify(cuerpo), {
    status,
    headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' },
  });
}

/** Simula la API: responde según "MÉTODO /ruta" y guarda las peticiones. */
function simularApi(rutas: Record<string, Ruta>) {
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

const claves = [
  {
    clave: 'tiempo_turno_segundos',
    tipo_valor: 'entero',
    obligatoria: true,
    descripcion: 'Duración del turno',
  },
  { clave: 'fases', tipo_valor: 'lista_ordenada', obligatoria: true, descripcion: 'Modalidades' },
];

const hitos = [
  {
    codigo: 'INSCRIPCION',
    nombre: 'Periodo de inscripción',
    etapa: 'INSCRIPCION',
    orden: 5,
    obligatorio: true,
  },
  {
    codigo: 'INICIO_SERUMS',
    nombre: 'Inicio del SERUMS',
    etapa: 'INICIO_E_INDUCCION',
    orden: 18,
    obligatorio: false,
  },
];

const vigente = {
  numero: 1,
  completa: false,
  faltantes: ['Falta el hito ADJUDICACION del cronograma'],
  creado_por: 'admin1',
  creado_en: '2026-11-21T15:00:00Z',
  reglas: [
    { clave: 'tiempo_turno_segundos', valor: 60, norma: 'Instructivo, numeral 5' },
    { clave: 'fases', valor: ['REMUNERADA', 'EQUIVALENTE'], norma: 'Instructivo, numeral 6' },
  ],
  cronograma: [],
};

describe('ConfiguracionForm', () => {
  afterEach(() => vi.restoreAllMocks());

  it('envía la versión 1 con valores tipados, su norma e If-Match 0', async () => {
    const llamadas = simularApi({
      'GET /claves-regla': { status: 200, cuerpo: claves },
      'GET /hitos-cronograma': { status: 200, cuerpo: hitos },
      'PUT /procesos/p1/configuracion': { status: 201, cuerpo: { ...vigente } },
    });
    conConsultas(<ConfiguracionForm procesoId="p1" editable />);

    const tiempo = await screen.findByLabelText(/^tiempo_turno_segundos/);
    await userEvent.type(tiempo, '60');
    await userEvent.type(
      screen.getByLabelText(/Norma de tiempo_turno_segundos/),
      'Instructivo, numeral 5',
    );
    await userEvent.type(screen.getByLabelText(/^fases/), 'REMUNERADA, EQUIVALENTE');
    await userEvent.type(screen.getByLabelText(/Norma de fases/), 'Instructivo, numeral 6');
    expect(screen.queryByLabelText(/Motivo del cambio/)).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Guardar versión 1' }));

    await waitFor(() => expect(llamadas.some((l) => l.metodo === 'PUT')).toBe(true));
    const put = llamadas.find((l) => l.metodo === 'PUT')!;
    expect((put.init?.headers as Record<string, string>)['If-Match']).toBe('"0"');
    const cuerpo = JSON.parse(put.init?.body as string);
    expect(cuerpo.reglas).toEqual([
      { clave: 'tiempo_turno_segundos', valor: 60, norma: 'Instructivo, numeral 5' },
      { clave: 'fases', valor: ['REMUNERADA', 'EQUIVALENTE'], norma: 'Instructivo, numeral 6' },
    ]);
    expect(await screen.findByRole('status')).toHaveTextContent('Versión 1 guardada');
  });

  it('una lista vacía con su norma se envía como lista vacía, no como valor ausente (RN-005)', async () => {
    const llamadas = simularApi({
      'GET /claves-regla': {
        status: 200,
        cuerpo: [
          ...claves,
          {
            clave: 'bonificaciones',
            tipo_valor: 'lista',
            obligatoria: true,
            descripcion: 'Bonificaciones',
          },
        ],
      },
      'GET /hitos-cronograma': { status: 200, cuerpo: hitos },
      'PUT /procesos/p1/configuracion': { status: 201, cuerpo: { ...vigente } },
    });
    conConsultas(<ConfiguracionForm procesoId="p1" editable />);
    await userEvent.type(
      await screen.findByLabelText(/Norma de bonificaciones/),
      'Instructivo, numeral 3',
    );
    await userEvent.click(screen.getByRole('button', { name: 'Guardar versión 1' }));
    await waitFor(() => expect(llamadas.some((l) => l.metodo === 'PUT')).toBe(true));
    const cuerpo = JSON.parse(llamadas.find((l) => l.metodo === 'PUT')!.init?.body as string);
    expect(cuerpo.reglas).toEqual([
      { clave: 'bonificaciones', valor: [], norma: 'Instructivo, numeral 3' },
    ]);
  });

  it('desde la versión 2 exige motivo y envía la versión vista', async () => {
    const llamadas = simularApi({
      'GET /claves-regla': { status: 200, cuerpo: claves },
      'GET /hitos-cronograma': { status: 200, cuerpo: hitos },
      'GET /procesos/p1/configuracion': { status: 200, cuerpo: vigente },
      'PUT /procesos/p1/configuracion': {
        status: 409,
        cuerpo: {
          type: 'about:blank',
          title: 'Conflict',
          status: 409,
          codigo: 'VERSION_DESACTUALIZADA',
          detail: 'La configuración cambió',
        },
      },
    });
    conConsultas(<ConfiguracionForm procesoId="p1" editable />);

    expect(await screen.findByDisplayValue('60')).toBeInTheDocument();
    const motivo = screen.getByLabelText(/Motivo del cambio/);
    expect(motivo).toBeRequired();
    await userEvent.type(motivo, 'Ajuste del turno');
    await userEvent.click(screen.getByRole('button', { name: 'Guardar versión 2' }));

    expect(await screen.findByRole('alert')).toHaveTextContent('VERSION_DESACTUALIZADA');
    const put = llamadas.find((l) => l.metodo === 'PUT')!;
    expect((put.init?.headers as Record<string, string>)['If-Match']).toBe('"1"');
    expect(JSON.parse(put.init?.body as string).motivo).toBe('Ajuste del turno');
  });

  it('el cronograma muestra los hitos del catálogo por etapa y envía sus fechas con el código', async () => {
    const llamadas = simularApi({
      'GET /claves-regla': { status: 200, cuerpo: claves },
      'GET /hitos-cronograma': { status: 200, cuerpo: hitos },
      'PUT /procesos/p1/configuracion': { status: 201, cuerpo: { ...vigente } },
    });
    conConsultas(<ConfiguracionForm procesoId="p1" editable />);

    // 002: cada etapa del cronograma va en su pestaña.
    await userEvent.click(await screen.findByRole('tab', { name: 'Inicio e inducción' }));
    expect(
      screen.getByRole('group', { name: 'Inicio e inducción (opcional)' }),
    ).toBeInTheDocument();
    expect(screen.getByText(/INICIO_SERUMS · Opcional/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Adjudicación equivalente' }));
    await userEvent.click(screen.getByRole('tab', { name: /^Inscripción/ }));
    expect(screen.getByText(/INSCRIPCION · Obligatorio/)).toBeInTheDocument();
    await userEvent.type(
      screen.getByLabelText(/Periodo de inscripción: inicio/),
      '2026-08-19T14:00',
    );
    await userEvent.type(screen.getByLabelText(/Periodo de inscripción: fin/), '2026-08-25T18:00');
    await userEvent.click(screen.getByRole('button', { name: 'Guardar versión 1' }));

    await waitFor(() => expect(llamadas.some((l) => l.metodo === 'PUT')).toBe(true));
    const cuerpo = JSON.parse(llamadas.find((l) => l.metodo === 'PUT')!.init?.body as string);
    expect(cuerpo.cronograma).toEqual([
      {
        hito: 'INSCRIPCION',
        inicio: new Date('2026-08-19T14:00').toISOString(),
        fin: new Date('2026-08-25T18:00').toISOString(),
      },
    ]);
  });

  it('sin permiso de edición muestra la configuración solo para leer', async () => {
    simularApi({
      'GET /claves-regla': { status: 200, cuerpo: claves },
      'GET /hitos-cronograma': { status: 200, cuerpo: hitos },
      'GET /procesos/p1/configuracion': { status: 200, cuerpo: vigente },
    });
    conConsultas(<ConfiguracionForm procesoId="p1" editable={false} />);
    expect(await screen.findByDisplayValue('60')).toBeDisabled();
    expect(screen.queryByRole('button', { name: /Guardar/ })).not.toBeInTheDocument();
  });
});

describe('Preparacion e historial', () => {
  afterEach(() => vi.restoreAllMocks());

  it('lista lo que falta para marcar el proceso como listo', async () => {
    simularApi({
      'GET /procesos/p1/preparacion': {
        status: 200,
        cuerpo: {
          puede_cerrarse: false,
          faltantes: ['Falta la regla nota_maxima', 'La oferta de plazas no está aprobada'],
        },
      },
    });
    conConsultas(<Preparacion procesoId="p1" />);
    const items = await screen.findAllByRole('listitem');
    expect(items.map((i) => i.textContent)).toEqual([
      'Falta la regla nota_maxima',
      'La oferta de plazas no está aprobada',
    ]);
  });

  it('muestra cada versión con autor, fecha y motivo', async () => {
    simularApi({
      'GET /procesos/p1/configuracion/versiones': {
        status: 200,
        cuerpo: [{ ...vigente, numero: 2, motivo: 'Ajuste del turno' }, vigente],
      },
    });
    conConsultas(<HistorialConfiguracion procesoId="p1" />);
    expect(await screen.findByRole('cell', { name: 'Ajuste del turno' })).toBeInTheDocument();
    expect(screen.getAllByRole('cell', { name: 'admin1' })).toHaveLength(2);
  });
});
