import { afterEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { MemoryRouter } from 'react-router';
import { RegistrarResolucion } from '../../src/features/correccion/RegistrarResolucion';
import { ConfirmarReapertura } from '../../src/features/correccion/ConfirmarReapertura';
import { VistaPreviaCambios } from '../../src/features/correccion/VistaPreviaCambios';
import { HistorialReaperturas } from '../../src/features/correccion/HistorialReaperturas';
import { Correccion } from '../../src/features/correccion/Correccion';
import type { Usuario } from '../../src/api/consultas';
import type { Proceso } from '../../src/features/procesos/api';
import type { Reapertura } from '../../src/features/correccion/api';

/** 002: las listas son el combobox del sistema de diseño (patrón APG), no un <select>. */
async function elegir(lista: string, opcion: string) {
  await userEvent.click(screen.getByRole('combobox', { name: lista }));
  await userEvent.click(screen.getByRole('option', { name: opcion }));
}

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

const pdf = () => new File(['%PDF-1.4\n%%EOF\n'], 'resolucion.pdf', { type: 'application/pdf' });

const admin: Usuario = { usuario: 'admin1', roles: ['administrador_funcional'] };
const aprobador: Usuario = { usuario: 'aprobador1', roles: ['aprobador_digep'] };
const doble: Usuario = {
  usuario: 'admin-aprobador',
  roles: ['administrador_funcional', 'aprobador_digep'],
};

const resolucion = {
  id: 'res1',
  proceso_id: 'p1',
  numero: 'RD N.º 045-2026-DIGEP',
  fecha: '2026-12-05',
  tipo: 'RECTIFICACION',
  motivo: 'Corrige la nota de un postulante',
  alcance: [{ elemento: 'PADRON', clave: '90000001|MEDICINA', accion: 'MODIFICAR' }],
  documento_nombre: 'resolucion.pdf',
  documento_sha256: 'a'.repeat(64),
  documento_analisis: 'LIMPIO',
  registrada_por: 'admin1',
  registrada_en: '2026-12-05T15:00:00Z',
  inmutable: false,
};

const reapertura: Reapertura = {
  id: 'r1',
  proceso_id: 'p1',
  resolucion_id: 'res1',
  resolucion_numero: 'RD N.º 045-2026-DIGEP',
  estado: 'SOLICITADA',
  elementos_desbloqueados: ['PADRON'],
  solicitada_por: 'admin-aprobador',
  solicitada_en: '2026-12-05T15:10:00Z',
  decidida_por: null,
  decidida_en: null,
  motivo_rechazo: null,
  cerrada_en: null,
  huellas_anteriores: [],
  huellas_nuevas: [],
};

describe('RegistrarResolucion (T150)', () => {
  afterEach(() => vi.restoreAllMocks());

  it('envía los datos con el alcance como JSON y el PDF en un multipart', async () => {
    const llamadas = simularApi({
      'POST /procesos/p1/resoluciones': { status: 201, cuerpo: resolucion },
    });
    conConsultas(<RegistrarResolucion procesoId="p1" />);
    const boton = screen.getByRole('button', { name: 'Registrar resolución' });
    expect(boton).toBeDisabled();

    await userEvent.type(screen.getByLabelText('Número de resolución'), 'RD N.º 045-2026-DIGEP');
    await userEvent.type(screen.getByLabelText('Fecha'), '2026-12-05');
    await elegir('Tipo', 'Rectificación');
    await userEvent.type(screen.getByLabelText('Motivo'), 'Corrige la nota de un postulante');
    await userEvent.upload(screen.getByLabelText('Documento de la resolución (PDF)'), pdf());
    await elegir('Elemento del cambio 1', 'Padrón');
    await userEvent.type(screen.getByLabelText('Clave del cambio 1'), '90000001|MEDICINA');
    await elegir('Acción del cambio 1', 'Modificar');
    await userEvent.click(boton);

    await waitFor(() => expect(llamadas.some((l) => l.metodo === 'POST')).toBe(true));
    const envio = llamadas.find((l) => l.metodo === 'POST')!;
    const cuerpo = envio.init?.body as FormData;
    expect(cuerpo.get('documento')).toBeInstanceOf(File);
    expect(JSON.parse(String(cuerpo.get('datos')))).toEqual({
      numero: 'RD N.º 045-2026-DIGEP',
      fecha: '2026-12-05',
      tipo: 'RECTIFICACION',
      motivo: 'Corrige la nota de un postulante',
      alcance: [{ elemento: 'PADRON', clave: '90000001|MEDICINA', accion: 'MODIFICAR' }],
    });
    // 002: el selector de archivo también anuncia el archivo elegido (role=status).
    expect(
      await screen.findByText(/Resolución RD N\.º 045-2026-DIGEP registrada/),
    ).toBeInTheDocument();
  });

  it('señala la clave que no tiene el formato de su elemento y no deja enviar', async () => {
    simularApi({});
    conConsultas(<RegistrarResolucion procesoId="p1" />);
    await elegir('Elemento del cambio 1', 'Oferta');
    await userEvent.type(screen.getByLabelText('Clave del cambio 1'), '90000001|MEDICINA');
    expect(screen.getByText(/no tiene el formato/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Registrar resolución' })).toBeDisabled();
  });

  it('agrega y quita cambios del alcance', async () => {
    simularApi({});
    conConsultas(<RegistrarResolucion procesoId="p1" />);
    await userEvent.click(screen.getByRole('button', { name: 'Agregar cambio' }));
    expect(screen.getByLabelText('Clave del cambio 2')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Quitar cambio 2' }));
    expect(screen.queryByLabelText('Clave del cambio 2')).not.toBeInTheDocument();
  });

  it('muestra el rechazo de la API con sus motivos', async () => {
    simularApi({
      'POST /procesos/p1/resoluciones': {
        status: 409,
        cuerpo: {
          type: 'about:blank',
          title: 'Conflict',
          status: 409,
          codigo: 'RESOLUCION_DUPLICADA',
          detail: 'Ya hay una resolución con ese número',
        },
      },
    });
    conConsultas(<RegistrarResolucion procesoId="p1" />);
    await userEvent.type(screen.getByLabelText('Número de resolución'), 'RD 1-2026');
    await userEvent.type(screen.getByLabelText('Fecha'), '2026-12-05');
    await userEvent.type(screen.getByLabelText('Motivo'), 'Motivo suficiente');
    await userEvent.upload(screen.getByLabelText('Documento de la resolución (PDF)'), pdf());
    await userEvent.type(screen.getByLabelText('Clave del cambio 1'), '90000001|MEDICINA');
    await userEvent.click(screen.getByRole('button', { name: 'Registrar resolución' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('RESOLUCION_DUPLICADA');
  });
});

describe('ConfirmarReapertura (T151, T176)', () => {
  afterEach(() => vi.restoreAllMocks());

  it('muestra el alcance, el documento y su huella', async () => {
    simularApi({ 'GET /resoluciones/res1': { status: 200, cuerpo: resolucion } });
    conConsultas(
      <ConfirmarReapertura
        reapertura={reapertura}
        procesoId="p1"
        versionProceso={7}
        usuario={aprobador}
      />,
    );
    expect(await screen.findByRole('cell', { name: '90000001|MEDICINA' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Descargar el documento/ })).toHaveAttribute(
      'href',
      '/api/v1/resoluciones/res1/documento',
    );
    expect(screen.getByText('a'.repeat(64))).toBeInTheDocument();
  });

  it('el Aprobador confirma con la versión del proceso que vio', async () => {
    const llamadas = simularApi({
      'GET /resoluciones/res1': { status: 200, cuerpo: resolucion },
      'POST /reaperturas/r1/confirmar': {
        status: 200,
        cuerpo: { ...reapertura, estado: 'CONFIRMADA' },
      },
    });
    conConsultas(
      <ConfirmarReapertura
        reapertura={reapertura}
        procesoId="p1"
        versionProceso={7}
        usuario={aprobador}
      />,
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Confirmar reapertura' }));
    await waitFor(() =>
      expect(llamadas.some((l) => l.url === '/reaperturas/r1/confirmar')).toBe(true),
    );
    const envio = llamadas.find((l) => l.url === '/reaperturas/r1/confirmar')!;
    expect((envio.init?.headers as Record<string, string>)['If-Match']).toBe('"7"');
  });

  it('quien la solicitó no puede confirmarla (RN-031)', async () => {
    simularApi({ 'GET /resoluciones/res1': { status: 200, cuerpo: resolucion } });
    conConsultas(
      <ConfirmarReapertura
        reapertura={reapertura}
        procesoId="p1"
        versionProceso={7}
        usuario={doble}
      />,
    );
    expect(await screen.findByText(/Usted solicitó esta reapertura/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Confirmar reapertura' })).not.toBeInTheDocument();
  });

  it('rechazar exige un motivo', async () => {
    const llamadas = simularApi({
      'GET /resoluciones/res1': { status: 200, cuerpo: resolucion },
      'POST /reaperturas/r1/rechazar': {
        status: 200,
        cuerpo: { ...reapertura, estado: 'RECHAZADA' },
      },
    });
    conConsultas(
      <ConfirmarReapertura
        reapertura={reapertura}
        procesoId="p1"
        versionProceso={7}
        usuario={aprobador}
      />,
    );
    const rechazar = await screen.findByRole('button', { name: 'Rechazar solicitud' });
    expect(rechazar).toBeDisabled();
    await userEvent.type(screen.getByLabelText('Motivo del rechazo'), 'Falta la firma');
    await userEvent.click(rechazar);
    await waitFor(() =>
      expect(llamadas.some((l) => l.url === '/reaperturas/r1/rechazar')).toBe(true),
    );
    const envio = llamadas.find((l) => l.url === '/reaperturas/r1/rechazar')!;
    expect(JSON.parse(String(envio.init?.body))).toEqual({ motivo: 'Falta la firma' });
  });

  it('el Aprobador cancela una corrección confirmada con motivo y documento (RN-051)', async () => {
    const llamadas = simularApi({
      'GET /resoluciones/res1': { status: 200, cuerpo: { ...resolucion, inmutable: true } },
      'POST /reaperturas/r1/cancelar': {
        status: 200,
        cuerpo: { ...reapertura, estado: 'CANCELADA' },
      },
    });
    conConsultas(
      <ConfirmarReapertura
        reapertura={{ ...reapertura, estado: 'CONFIRMADA' }}
        procesoId="p1"
        versionProceso={8}
        usuario={aprobador}
      />,
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Cancelar la corrección' }));
    const dialogo = screen.getByRole('dialog', { hidden: true });
    await userEvent.type(
      within(dialogo).getByLabelText('Motivo de la cancelación'),
      'La DIGEP anuló la resolución',
    );
    await userEvent.upload(
      within(dialogo).getByLabelText('Documento que sustenta la cancelación (PDF)'),
      pdf(),
    );
    await userEvent.click(
      within(dialogo).getByRole('button', { name: 'Sí, cancelar la corrección', hidden: true }),
    );
    await waitFor(() =>
      expect(llamadas.some((l) => l.url === '/reaperturas/r1/cancelar')).toBe(true),
    );
    const cuerpo = llamadas.find((l) => l.url === '/reaperturas/r1/cancelar')!.init
      ?.body as FormData;
    expect(cuerpo.get('motivo')).toBe('La DIGEP anuló la resolución');
    expect(cuerpo.get('documento')).toBeInstanceOf(File);
  });

  it('el Administrador funcional no ve las decisiones del Aprobador', async () => {
    simularApi({ 'GET /resoluciones/res1': { status: 200, cuerpo: resolucion } });
    conConsultas(
      <ConfirmarReapertura
        reapertura={reapertura}
        procesoId="p1"
        versionProceso={7}
        usuario={admin}
      />,
    );
    await screen.findByRole('cell', { name: '90000001|MEDICINA' });
    expect(screen.queryByRole('button', { name: 'Confirmar reapertura' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Rechazar solicitud' })).not.toBeInTheDocument();
  });
});

describe('VistaPreviaCambios y HistorialReaperturas (T152)', () => {
  afterEach(() => vi.restoreAllMocks());

  it('señala qué sobra y qué falta frente al alcance', async () => {
    simularApi({
      'GET /reaperturas/r1/informe-cambios': {
        status: 200,
        cuerpo: {
          coincide_con_alcance: false,
          cambios: [
            {
              elemento: 'PADRON',
              clave: 'X12345678|ENFERMERIA',
              accion: 'MODIFICAR',
              campos: ['nota'],
              en_alcance: false,
              valor_anterior: { nota: '12.7000' },
              valor_nuevo: { nota: '13.0000' },
            },
          ],
          faltantes: [{ elemento: 'PADRON', clave: '90000001|MEDICINA', accion: 'MODIFICAR' }],
        },
      },
    });
    conConsultas(<VistaPreviaCambios reaperturaId="r1" />);
    expect(await screen.findByText(/no coinciden con el alcance/)).toBeInTheDocument();
    const fila = screen.getByRole('row', { name: /X12345678\|ENFERMERIA/ });
    expect(fila).toHaveTextContent('Fuera del alcance');
    expect(fila).toHaveTextContent('12.7000 → 13.0000');
    expect(screen.getByRole('listitem')).toHaveTextContent('90000001|MEDICINA');
  });

  it('indica que se puede cerrar cuando coincide', async () => {
    simularApi({
      'GET /reaperturas/r1/informe-cambios': {
        status: 200,
        cuerpo: {
          coincide_con_alcance: true,
          cambios: [
            {
              elemento: 'PADRON',
              clave: '90000001|MEDICINA',
              accion: 'MODIFICAR',
              campos: ['nota'],
              en_alcance: true,
            },
          ],
          faltantes: [],
        },
      },
    });
    conConsultas(<VistaPreviaCambios reaperturaId="r1" />);
    expect(
      await screen.findByText(/coinciden con el alcance de la resolución/),
    ).toBeInTheDocument();
    expect(screen.getByRole('row', { name: /90000001\|MEDICINA/ })).toHaveTextContent('Autorizado');
  });

  it('lista las reaperturas con su resolución, estado y huellas', async () => {
    simularApi({
      'GET /procesos/p1/reaperturas': {
        status: 200,
        cuerpo: [
          {
            ...reapertura,
            estado: 'CERRADA',
            decidida_por: 'aprobador1',
            cerrada_en: '2026-12-05T16:00:00Z',
            huellas_anteriores: [{}, {}, {}],
            huellas_nuevas: [{}, {}, {}],
          },
        ],
      },
    });
    conConsultas(<HistorialReaperturas procesoId="p1" />);
    const fila = await screen.findByRole('row', { name: /RD N.º 045-2026-DIGEP/ });
    expect(fila).toHaveTextContent('Cerrada');
    expect(fila).toHaveTextContent('aprobador1');
    expect(within(fila).getByRole('button', { name: 'Ver informe' })).toBeInTheDocument();
  });

  it('sin reaperturas lo dice', async () => {
    simularApi({ 'GET /procesos/p1/reaperturas': { status: 200, cuerpo: [] } });
    conConsultas(<HistorialReaperturas procesoId="p1" />);
    expect(await screen.findByText('El proceso no ha tenido reaperturas.')).toBeInTheDocument();
  });
});

describe('Correccion', () => {
  afterEach(() => vi.restoreAllMocks());

  const listo: Proceso = {
    id: 'p1',
    anio: 2026,
    periodo: 'II',
    nombre: '2026-II',
    estado: 'LISTO_PARA_CONVOCAR',
    version: 7,
  };

  it('el Administrador solicita la reapertura con una resolución registrada (FR-050)', async () => {
    const llamadas = simularApi({
      'GET /procesos/p1/resoluciones': { status: 200, cuerpo: [resolucion] },
      'GET /procesos/p1/reaperturas': { status: 200, cuerpo: [] },
      'POST /procesos/p1/reaperturas': { status: 201, cuerpo: reapertura },
    });
    conConsultas(<Correccion proceso={listo} usuario={admin} />);
    await userEvent.click(
      await screen.findByRole('button', { name: 'Solicitar reapertura con RD N.º 045-2026-DIGEP' }),
    );
    await waitFor(() =>
      expect(
        llamadas.some((l) => l.metodo === 'POST' && l.url === '/procesos/p1/reaperturas'),
      ).toBe(true),
    );
    const envio = llamadas.find((l) => l.metodo === 'POST')!;
    expect(JSON.parse(String(envio.init?.body))).toEqual({ resolucion_id: 'res1' });
  });

  it('con una reapertura en curso no ofrece solicitar otra (RN-050)', async () => {
    simularApi({
      'GET /procesos/p1/resoluciones': { status: 200, cuerpo: [resolucion] },
      'GET /procesos/p1/reaperturas': { status: 200, cuerpo: [reapertura] },
      'GET /resoluciones/res1': { status: 200, cuerpo: resolucion },
    });
    conConsultas(<Correccion proceso={listo} usuario={admin} />);
    expect(await screen.findByText(/Hay una reapertura solicitada/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Solicitar reapertura/ })).not.toBeInTheDocument();
  });
});
