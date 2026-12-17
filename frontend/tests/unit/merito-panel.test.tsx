import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Usuario } from '../../src/api/consultas';
import * as apiMerito from '../../src/api/merito';
import { PanelMerito } from '../../src/features/merito/PanelMerito';

const admin: Usuario = { usuario: 'admin1', roles: ['administrador_funcional'] };
const aprob: Usuario = { usuario: 'aprob1', roles: ['aprobador_digep'] };
const comite: Usuario = { usuario: 'comite1', roles: ['comite_central' as never] };

const detalleBorrador: apiMerito.DetalleCalculoMerito = {
  calculo: {
    id: 'calc-1',
    procesoId: 'proc-1',
    fase: 'REMUNERADA',
    estado: 'BORRADOR',
    totalAptos: 2,
    totalNoAptos: 1,
    empatesPendientes: 1,
    huellaCalculo: 'a'.repeat(64),
    calculadoPor: 'admin1',
    calculadoEn: '2026-09-20T15:00:00Z',
  },
  posiciones: [
    {
      puesto: 1,
      profesion: 'ENFERMERIA',
      documentoEnmascarado: '12****78',
      nombreCompleto: 'QUISPE ANA',
      notaEvaluacion: '15.0000',
      pppVerificado: '15.0000',
      bonificacionAplicada: '0.0000',
      puntajeFinal: '15.0000',
      inscritoEn: '2026-09-15T15:00:00Z',
      empatePendiente: true,
      grupoEmpate: 'ENFERMERIA-15.0000-1',
    },
    {
      puesto: 2,
      profesion: 'ENFERMERIA',
      documentoEnmascarado: '22****79',
      nombreCompleto: 'PEREZ LUIS',
      notaEvaluacion: '15.0000',
      pppVerificado: '15.0000',
      bonificacionAplicada: '0.0000',
      puntajeFinal: '15.0000',
      inscritoEn: '2026-09-15T15:00:00Z',
      empatePendiente: true,
      grupoEmpate: 'ENFERMERIA-15.0000-1',
    },
  ],
  actasSorteo: [
    {
      id: 'acta-1',
      profesion: 'MEDICINA',
      grupoClave: 'MEDICINA-16.0000-1',
      semillaPublica: 'ACTA-2026-II',
      algoritmo: 'SHA256-SERUMS-V1',
      huellaActa: 'b'.repeat(64),
      resultado: [],
    },
  ],
};

describe('PanelMerito y SorteoVerificable', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it('permite calcular, ejecutar sorteo y verificar acta', async () => {
    vi.spyOn(apiMerito, 'obtenerMerito').mockResolvedValue(detalleBorrador);
    vi.spyOn(apiMerito, 'calcularMerito').mockResolvedValue(detalleBorrador.calculo);
    vi.spyOn(apiMerito, 'ejecutarSorteo').mockResolvedValue(detalleBorrador.actasSorteo[0]);
    vi.spyOn(apiMerito, 'verificarActaSorteo').mockResolvedValue({
      actaId: 'acta-1',
      valido: true,
      huellaEsperada: 'b'.repeat(64),
      huellaCalculada: 'b'.repeat(64),
      algoritmo: 'SHA256-SERUMS-V1',
    });

    render(<PanelMerito procesoId="proc-1" usuario={admin} />);
    await screen.findByText('QUISPE ANA');

    fireEvent.click(screen.getByRole('button', { name: 'Calcular orden de mérito' }));
    await screen.findByText('Orden de mérito calculado con éxito.');

    // Semilla corta muestra error
    fireEvent.click(screen.getByRole('button', { name: 'Ejecutar sorteo' }));
    await screen.findByText(/al menos 4 caracteres/);

    // Semilla válida ejecuta sorteo
    fireEvent.change(screen.getByLabelText('Semilla pública del acto'), { target: { value: 'ACTA-DIGEP-01' } });
    fireEvent.click(screen.getByRole('button', { name: 'Ejecutar sorteo' }));
    await waitFor(() => expect(apiMerito.ejecutarSorteo).toHaveBeenCalled());

    // Verificar acta
    fireEvent.click(screen.getByRole('button', { name: 'Verificar reproducibilidad' }));
    await screen.findByText(/reproducen exactamente la misma huella/);
  });

  it('permite aprobar como DIGEP y publicar como Comité Central', async () => {
    const sinEmpates: apiMerito.DetalleCalculoMerito = {
      ...detalleBorrador,
      calculo: { ...detalleBorrador.calculo, empatesPendientes: 0 },
      posiciones: [{ ...detalleBorrador.posiciones[0], empatePendiente: false, sorteoActaId: 'acta-1' }],
    };
    vi.spyOn(apiMerito, 'obtenerMerito').mockResolvedValue(sinEmpates);
    vi.spyOn(apiMerito, 'aprobarMerito').mockResolvedValue({ ...sinEmpates.calculo, estado: 'APROBADO' });

    const { unmount } = render(<PanelMerito procesoId="proc-1" usuario={aprob} />);
    await screen.findByText('QUISPE ANA');
    fireEvent.change(screen.getByLabelText('Resolución Directoral DIGEP'), { target: { value: 'RD-010-2026' } });
    fireEvent.click(screen.getByRole('button', { name: 'Aprobar orden de mérito' }));
    await screen.findByText('Orden de mérito aprobado por DIGEP.');
    unmount();

    const aprobado: apiMerito.DetalleCalculoMerito = {
      ...sinEmpates,
      calculo: { ...sinEmpates.calculo, estado: 'APROBADO' },
    };
    vi.spyOn(apiMerito, 'obtenerMerito').mockResolvedValue(aprobado);
    vi.spyOn(apiMerito, 'publicarMerito').mockResolvedValue({
      ...aprobado.calculo,
      estado: 'PUBLICADO',
      huellaPublicacion: 'c'.repeat(64),
    });

    render(<PanelMerito procesoId="proc-1" usuario={comite} />);
    await screen.findByRole('button', { name: /Publicar oficialmente/ });
    fireEvent.click(screen.getByRole('button', { name: /Publicar oficialmente/ }));
    await screen.findByText('Listados oficiales de aptos y no aptos publicados.');
  });

  it('maneja errores y estado sin cálculo en PanelMerito', async () => {
    vi.spyOn(apiMerito, 'obtenerMerito').mockRejectedValue(new Error('Aún no existe cálculo'));
    vi.spyOn(apiMerito, 'calcularMerito').mockRejectedValue(new Error('Falta entrega 003'));

    render(<PanelMerito procesoId="proc-1" usuario={admin} />);
    await screen.findByText(/Sin cálculo disponible/);
    fireEvent.change(screen.getByLabelText('Fase'), { target: { value: 'EQUIVALENTE' } });
    fireEvent.click(screen.getByRole('button', { name: 'Calcular orden de mérito' }));
    await screen.findByText('Falta entrega 003');
  });
});
