import { afterEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ConsultaAuditoria } from '../../src/features/auditoria/ConsultaAuditoria';
import { RegistroArchivos } from '../../src/features/cargas/RegistroArchivos';
import { BandejaAvisos } from '../../src/features/integridad/BandejaAvisos';
import { montar, simularApi } from './apoyo';

const entrada = (i: number) => ({
  id: `e${i}`,
  ocurrido_en: '2026-12-05T15:00:00Z',
  usuario: 'admin1',
  rol: 'administrador_funcional',
  accion: 'PADRON_CARGAR',
  elemento_tipo: 'padron',
  elemento_id: 'v1',
  resultado: i % 2 ? 'RECHAZADO' : 'PERMITIDO',
  detalle: i === 0 ? { filas: 2 } : null,
});

describe('ConsultaAuditoria (FR-064, RN-054)', () => {
  afterEach(() => vi.restoreAllMocks());

  it('pagina, filtra por acción y resultado, y avisa si la cadena está rota', async () => {
    const llamadas = simularApi({
      'GET /procesos/p1/auditoria': {
        status: 200,
        cuerpo: {
          total: 120,
          cadena_integra: false,
          acciones: ['OFERTA', 'PADRON'],
          elementos: [entrada(0), entrada(1)],
        },
      },
    });
    montar(<ConsultaAuditoria procesoId="p1" />);
    expect(screen.getByRole('status')).toHaveTextContent('Cargando auditoría…');
    expect(
      await screen.findByText('Cadena rota: alguna entrada de la auditoría fue alterada.'),
    ).toBeInTheDocument();
    const tabla = screen.getByRole('table', { name: 'Auditoría del proceso (120 entradas)' });
    expect(within(tabla).getByText('{"filas":2}')).toBeInTheDocument();
    expect(within(tabla).getByText('Rechazado')).toBeInTheDocument();
    // 002 (FR-021a): 25 filas por página por defecto y la paginación del sistema de diseño.
    expect(screen.getByText('Página 1 de 5')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Página anterior' })).toBeDisabled();

    await userEvent.click(screen.getByRole('button', { name: 'Página siguiente' }));
    expect(await screen.findByText('Página 2 de 5')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Página anterior' }));
    expect(await screen.findByText('Página 1 de 5')).toBeInTheDocument();

    // 002 (T121): sin recuadro de filtros; la acción se elige de la lista que da el servidor.
    await userEvent.click(screen.getByRole('combobox', { name: 'Acción' }));
    await userEvent.click(screen.getByRole('option', { name: 'PADRON' }));
    await userEvent.click(screen.getByRole('combobox', { name: 'Resultado' }));
    await userEvent.click(screen.getByRole('option', { name: 'Rechazado' }));
    await waitFor(() =>
      expect(
        llamadas.some(
          (l) =>
            l.url.includes('accion=PADRON') &&
            l.url.includes('resultado=RECHAZADO') &&
            l.url.includes('pagina=1'),
        ),
      ).toBe(true),
    );
    await userEvent.type(screen.getByRole('searchbox', { name: 'Buscar usuario' }), 'admin2');
    await waitFor(() => expect(llamadas.some((l) => l.url.includes('usuario=admin2'))).toBe(true));
  });

  it('con la cadena íntegra lo confirma y no pagina', async () => {
    simularApi({
      'GET /procesos/p1/auditoria': {
        status: 200,
        cuerpo: { total: 1, cadena_integra: true, elementos: [entrada(0)] },
      },
    });
    montar(<ConsultaAuditoria procesoId="p1" />);
    expect(
      await screen.findByText('Cadena íntegra: ninguna entrada fue alterada.'),
    ).toBeInTheDocument();
    expect(screen.queryByRole('navigation')).not.toBeInTheDocument();
  });
});

const archivo = (id: string, extra: Record<string, unknown>) => ({
  id,
  tipo: 'OFERTA',
  nombre_archivo: `${id}.xlsx`,
  sha256_archivo: 'ab'.repeat(32),
  estado: 'ACEPTADA',
  subido_por: 'admin1',
  subido_en: '2026-12-05T15:00:00Z',
  puede_descargar: true,
  analisis_antivirus: 'LIMPIO',
  ...extra,
});

describe('RegistroArchivos (FR-045 a FR-047, RN-029, RN-039)', () => {
  afterEach(() => vi.restoreAllMocks());

  it('muestra cada archivo con su estado y solo permite descargar los limpios; pagina', async () => {
    simularApi({
      'GET /procesos/p1/cargas': {
        status: 200,
        cuerpo: {
          total: 60,
          elementos: [
            archivo('limpio', {
              tipo: 'PADRON',
              tamano_bytes: 2048,
              filas_totales: 3,
              filas_con_error: 1,
              motivo_estado: 'Una fila con error',
            }),
            archivo('infectado', { analisis_antivirus: 'INFECTADO' }),
            archivo('pendiente', { analisis_antivirus: 'PENDIENTE' }),
            archivo('oculto', { puede_descargar: false, sha256_archivo: null }),
          ],
        },
      },
    });
    montar(<RegistroArchivos procesoId="p1" />);
    expect(screen.getByRole('status')).toHaveTextContent('Cargando registro de archivos…');
    const tabla = await screen.findByRole('table', { name: 'Archivos subidos (60)' });
    expect(within(tabla).getByRole('link', { name: /Descargar limpio.xlsx/ })).toHaveAttribute(
      'href',
      '/api/v1/cargas/limpio/archivo',
    );
    expect(
      within(tabla).getByText('Bloqueado: el antivirus encontró software malicioso'),
    ).toBeInTheDocument();
    expect(within(tabla).getByText('Pendiente de análisis antivirus')).toBeInTheDocument();
    expect(within(tabla).getByText('3 (1 con error)')).toBeInTheDocument();
    expect(within(tabla).getByText('Padrón')).toBeInTheDocument();
    // 002 (FR-021a): 25 filas por página por defecto.
    await userEvent.click(screen.getByRole('button', { name: 'Página siguiente' }));
    expect(await screen.findByText('Página 2 de 3')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Página anterior' }));
    expect(await screen.findByText('Página 1 de 3')).toBeInTheDocument();
  });

  it('sin archivos lo dice y si falla muestra el error', async () => {
    simularApi({ 'GET /procesos/p1/cargas': { status: 200, cuerpo: { total: 0, elementos: [] } } });
    const { unmount } = montar(<RegistroArchivos procesoId="p1" />);
    expect(await screen.findByText('Aún no se ha subido ningún archivo.')).toBeInTheDocument();
    unmount();
    vi.restoreAllMocks();
    simularApi({});
    montar(<RegistroArchivos procesoId="p2" />);
    expect(await screen.findByRole('alert')).toHaveTextContent('Not Found');
  });
});

describe('BandejaAvisos (FR-074)', () => {
  afterEach(() => vi.restoreAllMocks());

  it('sin avisos sin leer no muestra nada; con error lo muestra', async () => {
    simularApi({ 'GET /avisos': { status: 200, cuerpo: [] } });
    const { container, unmount } = montar(<BandejaAvisos />);
    await waitFor(() => expect(globalThis.fetch).toHaveBeenCalled());
    expect(container).toBeEmptyDOMElement();
    unmount();
    vi.restoreAllMocks();
    simularApi({});
    montar(<BandejaAvisos todos />);
    expect(screen.getByRole('status')).toHaveTextContent('Cargando avisos…');
    expect(await screen.findByRole('alert')).toHaveTextContent('Not Found');
  });
});
