import { fireEvent, render, screen } from '@testing-library/react';
import { MemoryRouter, Routes } from 'react-router';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import * as apiAdj from '../../src/api/adjudicacion';
import * as cliente from '../../src/api/cliente';
import type { Usuario } from '../../src/api/consultas';
import * as apiMerito from '../../src/api/merito';
import { rutasDeFuncionalidades } from '../../src/app/rutas';
import { MiMeritoDirecto, MiSalaDirecta } from '../../src/features/merito/MiAccesoPostulante';
import { MiMerito } from '../../src/features/merito/MiMerito';
import { PortalMeritoPublico } from '../../src/features/merito/PortalMeritoPublico';

describe('MiMerito y PortalMeritoPublico', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it('muestra desglose de puntaje, puesto y turno para un postulante APTO', async () => {
    vi.spyOn(apiMerito, 'obtenerMiMerito').mockResolvedValue({
      condicion: 'APTO',
      profesion: 'MEDICINA',
      notaEvaluacion: '16.0000',
      pppVerificado: '15.0000',
      formulaAplicada: 'PPP × 0,3 + Nota × 0,7',
      puntajeFinal: '15.7000',
      puesto: 1,
      inscritoEn: '2026-09-15T15:00:00Z',
      sorteoActaId: 'acta-1',
      turno: {
        salaNombre: 'Medicina — Sala 1',
        inicio: '2026-10-01T14:00:00Z',
        fin: '2026-10-01T16:00:00Z',
        numeroTurno: 1,
      },
    });

    render(<MiMerito procesoId="proc-1" />);
    await screen.findByText('15.7000');
    expect(screen.getByText('Medicina — Sala 1')).toBeTruthy();
    expect(screen.getAllByText('#1').length).toBeGreaterThanOrEqual(2);
  });

  it('muestra causal y sin turno para un postulante NO_APTO y estado PENDIENTE', async () => {
    vi.spyOn(apiMerito, 'obtenerMiMerito').mockResolvedValue({
      condicion: 'NO_APTO',
      profesion: 'MEDICINA',
      causalNoApto: 'SIN_COLEGIATURA',
    });
    const { unmount } = render(<MiMerito procesoId="proc-1" />);
    await screen.findByText('SIN_COLEGIATURA');
    unmount();

    vi.spyOn(apiMerito, 'obtenerMiMerito').mockResolvedValue({ condicion: 'PENDIENTE' });
    render(<MiMerito procesoId="proc-1" />);
    await screen.findByText(/Orden de mérito pendiente/);
  });

  it('muestra portal público enmascarado y fija meta robots noindex, nofollow', async () => {
    vi.spyOn(apiMerito, 'obtenerMeritoPublico').mockResolvedValue({
      procesoCodigo: '2026-II',
      fase: 'REMUNERADA',
      huellaMerito: 'e'.repeat(64),
      huellaPrograma: 'f'.repeat(64),
      aptos: [
        {
          puesto: 1,
          profesion: 'MEDICINA',
          documentoEnmascarado: '12****78',
          nombreCompleto: 'QUISPE ANA',
          notaEvaluacion: '16.0000',
          pppVerificado: '15.0000',
          bonificacionAplicada: '0.0000',
          puntajeFinal: '15.7000',
          inscritoEn: '2026-09-15T15:00:00Z',
          empatePendiente: false,
        },
      ],
      noAptos: [
        {
          profesion: 'MEDICINA',
          documentoEnmascarado: '42****78',
          nombreCompleto: 'FLORES JOSE',
          causal: 'SIN_COLEGIATURA',
        },
      ],
      actasSorteo: [],
      salas: [
        {
          id: 's1',
          profesion: 'MEDICINA',
          nombre: 'Medicina — Sala 1',
          puestoDesde: 1,
          puestoHasta: 1,
          inicio: '2026-10-01T14:00:00Z',
          fin: '2026-10-01T16:00:00Z',
          conductorUsuario: 'conductor1',
        },
      ],
    });

    render(<PortalMeritoPublico procesoId="proc-1" />);
    await screen.findByText('12****78');
    expect(screen.getByRole('link', { name: 'Ver sala pública' })).toHaveAttribute('href', '/publico/salas/s1');
    expect(screen.getByText('42****78')).toBeTruthy();
    const meta = document.querySelector<HTMLMetaElement>('meta[name="robots"]');
    expect(meta?.content).toBe('noindex, nofollow');
    fireEvent.change(screen.getByLabelText('Filtrar por profesión'), { target: { value: 'MEDICINA' } });
    fireEvent.change(screen.getByLabelText('Fase'), { target: { value: 'EQUIVALENTE' } });
  });

  it('muestra avisos de error en MiMerito y PortalMeritoPublico', async () => {
    vi.spyOn(apiMerito, 'obtenerMiMerito').mockRejectedValue(new Error('Sin conexión'));
    const { unmount } = render(<MiMerito procesoId="proc-1" />);
    await screen.findByText('Sin conexión');
    fireEvent.change(screen.getByLabelText('Fase'), { target: { value: 'EQUIVALENTE' } });
    unmount();

    vi.spyOn(apiMerito, 'obtenerMeritoPublico').mockRejectedValue(new Error('No publicado aún'));
    render(<PortalMeritoPublico procesoId="proc-1" />);
    await screen.findByText('No publicado aún');
  });

  it('monta las rutas de mérito, salas y portal público desde Rutas.tsx', async () => {
    vi.spyOn(apiMerito, 'obtenerMiMerito').mockResolvedValue({ condicion: 'PENDIENTE' });
    vi.spyOn(apiMerito, 'obtenerMerito').mockRejectedValue(new Error('Aún no existe'));
    vi.spyOn(apiMerito, 'obtenerProgramaSalas').mockRejectedValue(new Error('SIN_PROGRAMA'));
    vi.spyOn(apiMerito, 'listarConductores').mockResolvedValue({ conductores: [] });
    vi.spyOn(apiMerito, 'obtenerMeritoPublico').mockRejectedValue(new Error('No publicado'));

    const post: Usuario = { usuario: 'post1', roles: ['postulante' as never] };
    const admin: Usuario = { usuario: 'admin1', roles: ['administrador_funcional'] };

    for (const [ruta, usr] of [
      ['/procesos/p1/merito', post],
      ['/procesos/p1/merito', admin],
      ['/procesos/p1/salas', admin],
      ['/publico/procesos/p1/merito', admin],
    ] as const) {
      const { unmount } = render(
        <MemoryRouter initialEntries={[ruta]}>
          <Routes>{rutasDeFuncionalidades(usr)}</Routes>
        </MemoryRouter>,
      );
      unmount();
    }
  });

  it('abre MiMeritoDirecto y MiSalaDirecta para postulante y operador', async () => {
    const post: Usuario = { usuario: 'post1', roles: ['postulante' as never] };
    vi.spyOn(cliente, 'peticion').mockResolvedValueOnce([]);
    const r1 = render(<MiMeritoDirecto />);
    expect(await screen.findByText(/Aún no cuenta con un proceso/)).toBeTruthy();
    r1.unmount();

    vi.spyOn(cliente, 'peticion').mockResolvedValueOnce([{ id: 'p1', nombre: '2026-II' }]);
    vi.spyOn(apiMerito, 'obtenerMiMerito').mockResolvedValue({
      condicion: 'APTO',
      profesion: 'MEDICINA',
      puesto: 1,
      puntajeFinal: '17.9000',
      turno: { salaId: 's1', salaNombre: 'Sala 1', inicio: '2026-10-01', fin: '2026-10-02', numeroTurno: 1 },
    });
    const r2 = render(
      <MemoryRouter>
        <MiMeritoDirecto />
      </MemoryRouter>,
    );
    expect(await screen.findByText('Ingresar a la sala de adjudicación')).toBeTruthy();
    r2.unmount();

    vi.spyOn(cliente, 'peticion').mockResolvedValueOnce([{ id: 'p1', nombre: '2026-II' }]);
    vi.spyOn(apiAdj, 'obtenerEstadoSala').mockRejectedValue(new Error('Sala cargada'));
    vi.spyOn(apiAdj, 'suscribirSalaSSE').mockReturnValue(() => {});
    const r3 = render(<MiSalaDirecta usuario={post} />);
    expect(await screen.findByText('Sala cargada')).toBeTruthy();
    r3.unmount();

    vi.spyOn(cliente, 'peticion').mockResolvedValueOnce([]);
    const r4 = render(<MiSalaDirecta usuario={post} />);
    expect(await screen.findByText(/Aún no tiene una sala de adjudicación/)).toBeTruthy();
    r4.unmount();
  });
});
