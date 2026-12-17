import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  abrirSala,
  adjudicarPlaza,
  ampliarTiempoTurno,
  anularAdjudicacion,
  cerrarSala,
  declararAusente,
  desistirTurno,
  llamarTurno,
  obtenerActaSala,
  obtenerEstadoSala,
  pausarSala,
  reanudarSala,
  registrarIncidenciaAdjudicacion,
  suscribirSalaSSE,
} from '../../src/api/adjudicacion';

const okJson = (body: unknown) =>
  new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  });

afterEach(() => {
  vi.restoreAllMocks();
  vi.useRealTimers();
});

describe('api/adjudicacion', () => {
  it('invoca todos los endpoints de sala, acta y control posterior', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockImplementation(async () => okJson({ ok: true }));

    await obtenerEstadoSala('s1');
    await obtenerEstadoSala('s1', true);
    await abrirSala('s1');
    await pausarSala('s1', 'Audio');
    await reanudarSala('s1');
    await llamarTurno('s1');
    await ampliarTiempoTurno('s1', 30, 'Accesibilidad');
    await declararAusente('s1');
    await adjudicarPlaza('s1', { cupoId: 'c1' }, 'idem-1');
    await desistirTurno('s1', 'Motivo');
    await cerrarSala('s1');
    await obtenerActaSala('s1');
    await anularAdjudicacion('a1', 'RD-1', 'Falsedad');
    await registrarIncidenciaAdjudicacion('a1', 'ABANDONO', 'OF-1', 'No asistió');

    expect(fetchMock).toHaveBeenCalledTimes(14);
    expect(String(fetchMock.mock.calls[0]?.[0])).toContain('/salas/s1/estado');
    expect(String(fetchMock.mock.calls[1]?.[0])).toContain('/publico/salas/s1/estado');
    expect(String(fetchMock.mock.calls[8]?.[0])).toContain('/salas/s1/adjudicar');
    expect(String(fetchMock.mock.calls[12]?.[0])).toContain('/adjudicaciones/a1/anular');
    expect(String(fetchMock.mock.calls[13]?.[0])).toContain('/adjudicaciones/a1/incidencia');
  });

  it('suscribe por SSE y degrada a sondeo ante error o ausencia de EventSource', () => {
    vi.useFakeTimers();
    const eventos: string[] = [];
    const modos: string[] = [];

    // 1. Con EventSource simulado
    class FakeEventSource {
      onopen: (() => void) | null = null;
      onerror: (() => void) | null = null;
      listeners: Record<string, () => void> = {};
      cerrado = false;
      url: string;
      constructor(url: string) {
        this.url = url;
        instancias.push(this);
      }
      addEventListener(tipo: string, fn: () => void) {
        this.listeners[tipo] = fn;
      }
      close() {
        this.cerrado = true;
      }
    }
    const instancias: FakeEventSource[] = [];
    vi.stubGlobal('EventSource', FakeEventSource);

    const stop1 = suscribirSalaSSE('s1', {
      alEvento: (t) => eventos.push(t),
      alCambiarEstado: (m) => modos.push(m),
      intervaloSondeoMs: 1000,
    });
    expect(instancias[0]?.url).toContain('/salas/s1/eventos');
    instancias[0]?.onopen?.();
    instancias[0]?.listeners['TURNO_LLAMADO']?.();
    instancias[0]?.onerror?.();
    vi.advanceTimersByTime(1100);
    // Recuperación limpia
    instancias[0]?.onopen?.();
    stop1();
    expect(instancias[0]?.cerrado).toBe(true);
    expect(eventos).toContain('TURNO_LLAMADO');
    expect(eventos).toContain('SONDEO');
    expect(modos).toContain('sse');
    expect(modos).toContain('sondeo');

    // 2. Sin EventSource (fallback directo a sondeo)
    vi.stubGlobal('EventSource', undefined);
    const ev2: string[] = [];
    const stop2 = suscribirSalaSSE('s2', {
      publica: true,
      alEvento: (t) => ev2.push(t),
      intervaloSondeoMs: 500,
    });
    vi.advanceTimersByTime(600);
    stop2();
    expect(ev2).toEqual(['SONDEO']);
  });
});
