import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { SnapshotSala } from '../../src/api/adjudicacion';
import * as apiAdj from '../../src/api/adjudicacion';
import type { Usuario } from '../../src/api/consultas';
import { SalaAdjudicacion } from '../../src/features/adjudicacion/SalaAdjudicacion';
import { TemporizadorAccesible } from '../../src/features/adjudicacion/TemporizadorAccesible';

const baseSnap = (override: Partial<SnapshotSala> = {}): SnapshotSala => ({
  salaId: 'sala-1',
  nombre: 'Medicina Sala 1',
  profesion: 'MEDICINA',
  fase: 'REMUNERADA',
  estado: 'ABIERTA',
  turnoActual: 1,
  ahoraServidor: '2026-10-01T13:00:00Z',
  turnos: [
    {
      turnoId: 't1',
      numeroTurno: 1,
      puestoMerito: 1,
      documentoEnmascarado: '****1111',
      nombreCompleto: 'UNO DEMO',
      estado: 'EN_CURSO',
      llamados: 1,
      intentos: 0,
      venceEn: '2026-10-01T13:00:30Z',
      esPropio: true,
    },
    {
      turnoId: 't2',
      numeroTurno: 2,
      puestoMerito: 2,
      documentoEnmascarado: '****2222',
      nombreCompleto: 'DOS DEMO',
      estado: 'ADJUDICADO',
      llamados: 1,
      intentos: 0,
      esPropio: false,
    },
  ],
  plazas: [
    {
      cupoId: 'c1',
      codigoRenipress: '00009001',
      establecimiento: 'P.S. Huamanga Sur',
      institucionId: 'MINSA-AYA',
      gradoDificultad: 'GD-3',
      esFfaaPnp: false,
      total: 1,
      disponibles: 1,
    },
    {
      cupoId: 'c2',
      codigoRenipress: '00009002',
      establecimiento: 'Policlínico PNP',
      institucionId: 'SANIDAD-PNP',
      gradoDificultad: 'GD-2',
      esFfaaPnp: true,
      total: 1,
      disponibles: 0,
    },
  ],
  ultimosEventos: [],
  ...override,
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe('TemporizadorAccesible', () => {
  it('muestra tiempo restante sincronizado y estado inactivo', () => {
    const { rerender } = render(
      <TemporizadorAccesible
        ahoraServidor="2026-10-01T13:00:00Z"
        venceEn="2026-10-01T13:00:10Z"
        activo
      />,
    );
    expect(screen.getByText('Tiempo restante: 00:10')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Quedan 10 segundos');

    rerender(<TemporizadorAccesible ahoraServidor="2026-10-01T13:00:00Z" activo={false} />);
    expect(screen.getByText('Sin turno activo')).toBeInTheDocument();
  });
});

describe('SalaAdjudicacion', () => {
  it('distingue una sala abierta del llamado y conserva las plazas visibles mientras espera', async () => {
    const turno = baseSnap().turnos[0]!;
    vi.spyOn(apiAdj, 'obtenerEstadoSala').mockResolvedValue(baseSnap({
      estado: 'ABIERTA', turnoActual: 0, turnos: [{ ...turno, estado: 'PENDIENTE', llamados: 0 }],
    }));
    vi.spyOn(apiAdj, 'suscribirSalaSSE').mockReturnValue(() => {});
    render(<SalaAdjudicacion salaId="sala-1" usuario={{ usuario: 'post1', roles: ['postulante' as never] }} />);
    expect(await screen.findByText('Sala abierta')).toBeInTheDocument();
    expect(screen.getByText(/Su turno es el siguiente/)).toBeInTheDocument();
    expect(screen.getByText('P.S. Huamanga Sur')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Adjudicar' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Abrir sala' })).not.toBeInTheDocument();
  });

  it('permite al Conductor operar la sala (llamar, ampliar, pausar, ausente, cerrar)', async () => {
    const snap = baseSnap();
    vi.spyOn(apiAdj, 'obtenerEstadoSala').mockResolvedValue(snap);
    vi.spyOn(apiAdj, 'suscribirSalaSSE').mockImplementation((_, op) => {
      op.alCambiarEstado?.('sse');
      return () => {};
    });
    vi.spyOn(apiAdj, 'llamarTurno').mockResolvedValue(snap);
    vi.spyOn(apiAdj, 'ampliarTiempoTurno').mockResolvedValue(snap);
    vi.spyOn(apiAdj, 'declararAusente').mockResolvedValue(snap);
    vi.spyOn(apiAdj, 'pausarSala').mockResolvedValue(baseSnap({ estado: 'PAUSADA', motivoPausa: 'Audio' }));
    vi.spyOn(apiAdj, 'reanudarSala').mockResolvedValue(snap);
    vi.spyOn(apiAdj, 'cerrarSala').mockResolvedValue({
      id: 'acta-1',
      salaId: 'sala-1',
      totalTurnos: 2,
      adjudicados: 1,
      desistidos: 0,
      ausentes: 1,
      hashBitacoraFinal: 'a'.repeat(64),
      huellaActa: 'b'.repeat(64),
      rotuloFirma: 'FIRMA NO CUALIFICADA',
      firmantes: ['conductor1'],
      cerradaPor: 'conductor1',
      emitidaEn: '2026-10-01T14:00:00Z',
      cadenaValida: true,
      eventos: [],
    });

    const conductor = { usuario: 'conductor1', nombre: 'Conductor', roles: ['conductor_sala'] } as unknown as Usuario;
    render(<SalaAdjudicacion salaId="sala-1" usuario={conductor} />);

    expect(await screen.findByText('Medicina Sala 1')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /Llamar siguiente/i }));
    await waitFor(() => expect(apiAdj.llamarTurno).toHaveBeenCalledWith('sala-1'));

    fireEvent.click(screen.getByRole('button', { name: /Ampliar \+30 s/i }));
    await waitFor(() => expect(apiAdj.ampliarTiempoTurno).toHaveBeenCalled());

    fireEvent.click(screen.getByRole('button', { name: /Declarar ausente/i }));
    await waitFor(() => expect(apiAdj.declararAusente).toHaveBeenCalled());

    fireEvent.click(screen.getByRole('button', { name: /Cerrar sala y emitir acta/i }));
    await waitFor(() => expect(apiAdj.cerrarSala).toHaveBeenCalledWith('sala-1'));

    fireEvent.change(screen.getByLabelText('Motivo de pausa'), { target: { value: 'Audio' } });
    fireEvent.click(screen.getByRole('button', { name: /Pausar sala/i }));
    expect(await screen.findByText(/Sala pausada: Audio/)).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: /Reanudar sala/i }));
    await waitFor(() => expect(apiAdj.reanudarSala).toHaveBeenCalledWith('sala-1'));
  });

  it('permite al Postulante filtrar plazas, adjudicar y desistir, y soporta modo Registrador y Público', async () => {
    const snap = baseSnap();
    vi.spyOn(apiAdj, 'obtenerEstadoSala').mockResolvedValue(snap);
    vi.spyOn(apiAdj, 'suscribirSalaSSE').mockReturnValue(() => {});
    vi.spyOn(apiAdj, 'adjudicarPlaza').mockResolvedValue({
      id: 'adj-1',
      salaId: 'sala-1',
      turnoId: 't1',
      codigoRenipress: '00009001',
      establecimiento: 'P.S. Huamanga Sur',
      modo: 'AUTONOMO',
      estado: 'VIGENTE',
      huellaConstancia: 'c'.repeat(64),
      rotuloFirma: 'FIRMA NO CUALIFICADA',
      adjudicadoEn: '2026-10-01T13:00:05Z',
    });
    vi.spyOn(apiAdj, 'desistirTurno').mockResolvedValue(snap);

    const postulante = { usuario: 'post1', nombre: 'Postulante', roles: ['postulante'] } as unknown as Usuario;
    render(<SalaAdjudicacion salaId="sala-1" usuario={postulante} />);

    expect(await screen.findByText(/Es su turno/)).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText('Filtrar plazas'), { target: { value: 'Huamanga' } });
    expect(screen.getByText('P.S. Huamanga Sur')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: 'Adjudicar' }));
    expect(await screen.findByText(/Plaza adjudicada: P\.S\. Huamanga Sur/)).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: /Desistir de adjudicar/i }));
    await waitFor(() => expect(apiAdj.desistirTurno).toHaveBeenCalledWith('sala-1', ''));

    cleanup();
    // Modo Registrador (contingencia)
    const registrador = { usuario: 'reg1', nombre: 'Registrador', roles: ['registrador'] } as unknown as Usuario;
    render(<SalaAdjudicacion salaId="sala-1" usuario={registrador} />);
    expect(await screen.findByText('Registro asistido (contingencia)')).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText('Motivo obligatorio de contingencia'), {
      target: { value: 'Corte de luz' },
    });
    fireEvent.click(screen.getByRole('button', { name: /Desistir de adjudicar/i }));
    await waitFor(() => expect(apiAdj.desistirTurno).toHaveBeenCalledWith('sala-1', 'Corte de luz'));

    cleanup();
    // Modo público (solo lectura)
    render(<SalaAdjudicacion salaId="sala-1" publica />);
    expect(await screen.findByText(/Vista pública \(solo lectura\)/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Adjudicar' })).not.toBeInTheDocument();
  });

  it('maneja error inicial y sala programada', async () => {
    vi.spyOn(apiAdj, 'obtenerEstadoSala').mockRejectedValueOnce(new Error('Sala no encontrada'));
    vi.spyOn(apiAdj, 'suscribirSalaSSE').mockReturnValue(() => {});
    render(<SalaAdjudicacion salaId="sala-x" />);
    expect(await screen.findByText('Sala no encontrada')).toBeInTheDocument();

    cleanup();
    const prog = baseSnap({ estado: 'PROGRAMADA', turnos: [] });
    vi.spyOn(apiAdj, 'obtenerEstadoSala').mockResolvedValue(prog);
    vi.spyOn(apiAdj, 'abrirSala').mockResolvedValue(baseSnap());
    const conductor = { usuario: 'conductor1', nombre: 'Conductor', roles: ['conductor_sala'] } as unknown as Usuario;
    render(<SalaAdjudicacion salaId="sala-1" usuario={conductor} />);
    fireEvent.click(await screen.findByRole('button', { name: 'Abrir sala' }));
    await waitFor(() => expect(apiAdj.abrirSala).toHaveBeenCalledWith('sala-1'));
  });
});
