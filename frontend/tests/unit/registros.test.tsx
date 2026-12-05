import { afterEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ConsultaAuditoria } from '../../src/features/auditoria/ConsultaAuditoria';
import { RegistroArchivos } from '../../src/features/cargas/RegistroArchivos';
import { BandejaAvisos } from '../../src/features/integridad/BandejaAvisos';
import { Dialogo } from '../../src/components/Dialogo';
import { MensajeProblema } from '../../src/components/MensajeProblema';
import { Tabla } from '../../src/components/Tabla';
import { Estado, textoEstado } from '../../src/components/Estado';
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
      'GET /procesos/p1/auditoria': { status: 200, cuerpo: { total: 120, cadena_integra: false, elementos: [entrada(0), entrada(1)] } },
    });
    montar(<ConsultaAuditoria procesoId="p1" />);
    expect(screen.getByRole('status')).toHaveTextContent('Cargando auditoría…');
    expect(await screen.findByText('Cadena rota: alguna entrada de la auditoría fue alterada.')).toBeInTheDocument();
    const tabla = screen.getByRole('table', { name: 'Auditoría del proceso (120 entradas)' });
    expect(within(tabla).getByText('{"filas":2}')).toBeInTheDocument();
    expect(within(tabla).getByText('Rechazado')).toBeInTheDocument();
    expect(screen.getByText('Página 1 de 3')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Anterior' })).toBeDisabled();

    await userEvent.click(screen.getByRole('button', { name: 'Siguiente' }));
    expect(await screen.findByText('Página 2 de 3')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Anterior' }));
    expect(await screen.findByText('Página 1 de 3')).toBeInTheDocument();

    await userEvent.type(screen.getByLabelText('Acción'), 'padron');
    await userEvent.selectOptions(screen.getByLabelText('Resultado'), 'RECHAZADO');
    fireEvent.submit(screen.getByLabelText('Acción').closest('form')!);
    await waitFor(() =>
      expect(llamadas.some((l) => l.url.includes('accion=PADRON') && l.url.includes('resultado=RECHAZADO') && l.url.includes('pagina=1'))).toBe(true),
    );
  });

  it('con la cadena íntegra lo confirma y no pagina', async () => {
    simularApi({ 'GET /procesos/p1/auditoria': { status: 200, cuerpo: { total: 1, cadena_integra: true, elementos: [entrada(0)] } } });
    montar(<ConsultaAuditoria procesoId="p1" />);
    expect(await screen.findByText('Cadena íntegra: ninguna entrada fue alterada.')).toBeInTheDocument();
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
            archivo('limpio', { tipo: 'PADRON', tamano_bytes: 2048, filas_totales: 3, filas_con_error: 1, motivo_estado: 'Una fila con error' }),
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
    expect(within(tabla).getByRole('link', { name: /Descargar limpio.xlsx/ })).toHaveAttribute('href', '/api/v1/cargas/limpio/archivo');
    expect(within(tabla).getByText('Bloqueado: el antivirus encontró software malicioso')).toBeInTheDocument();
    expect(within(tabla).getByText('Pendiente de análisis antivirus')).toBeInTheDocument();
    expect(within(tabla).getByText('3 (1 con error)')).toBeInTheDocument();
    expect(within(tabla).getByText('Padrón')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Siguiente' }));
    expect(await screen.findByText('Página 2 de 2')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Anterior' }));
    expect(await screen.findByText('Página 1 de 2')).toBeInTheDocument();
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

describe('Componentes comunes', () => {
  it('Dialogo: Escape cancela', async () => {
    const cancelar = vi.fn();
    render(
      <Dialogo abierto titulo="¿Seguro?" onConfirmar={() => {}} onCancelar={cancelar}>
        <p>Texto</p>
      </Dialogo>,
    );
    fireEvent(screen.getByText('Texto').closest('dialog')!, new Event('cancel', { cancelable: true }));
    expect(cancelar).toHaveBeenCalled();
  });

  it('MensajeProblema: muestra errores que no son de la API y nada sin error', () => {
    const { container, rerender } = render(<MensajeProblema error={null} />);
    expect(container).toBeEmptyDOMElement();
    rerender(<MensajeProblema error="sin conexión" />);
    expect(screen.getByRole('alert')).toHaveTextContent('sin conexión');
    rerender(<MensajeProblema error={new Error('falló')} />);
    expect(screen.getByRole('alert')).toHaveTextContent('falló');
  });

  it('Tabla: pagina localmente', async () => {
    const filas = Array.from({ length: 5 }, (_, i) => ({ n: i + 1 }));
    render(<Tabla titulo="Números" filas={filas} clave={(f) => String(f.n)} tamanoPagina={2} columnas={[{ titulo: 'N', celda: (f) => f.n }]} />);
    expect(screen.getByText('Página 1 de 3')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Siguiente' }));
    expect(screen.getByText('Página 2 de 3')).toBeInTheDocument();
    expect(screen.getByText('3')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Anterior' }));
    expect(screen.getByText('Página 1 de 3')).toBeInTheDocument();
  });

  it('Estado: un valor desconocido se muestra tal cual', () => {
    render(<Estado valor="OTRO" />);
    expect(screen.getByText('OTRO')).toHaveClass('estado-neutro');
    expect(textoEstado('APROBADO')).toBe('Aprobado');
    expect(textoEstado('OTRO')).toBe('OTRO');
  });
});
