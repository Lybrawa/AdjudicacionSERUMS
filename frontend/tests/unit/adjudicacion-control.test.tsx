import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter, Routes } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as apiAdj from '../../src/api/adjudicacion';
import * as apiMerito from '../../src/api/merito';
import type { Usuario } from '../../src/api/consultas';
import App from '../../src/app/App';
import { rutasDeFuncionalidades } from '../../src/app/rutas';
import { ActaSala } from '../../src/features/adjudicacion/ActaSala';
import { ControlPosterior } from '../../src/features/adjudicacion/ControlPosterior';
import { Tablero } from '../../src/features/tablero/Tablero';

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe('ActaSala', () => {
  it('renderiza el acta verificable con rótulo no cualificado y bitácora', async () => {
    vi.spyOn(apiAdj, 'obtenerActaSala').mockResolvedValue({
      id: 'acta-1',
      salaId: 'sala-1',
      totalTurnos: 3,
      adjudicados: 1,
      desistidos: 1,
      ausentes: 1,
      hashBitacoraFinal: 'a'.repeat(64),
      huellaActa: 'b'.repeat(64),
      rotuloFirma: 'FIRMA NO CUALIFICADA — PROTOTIPO ACADÉMICO SERUMS',
      firmantes: ['conductor1', 'representante_digep'],
      cerradaPor: 'conductor1',
      emitidaEn: '2026-10-01T15:00:00Z',
      cadenaValida: true,
      eventos: [
        {
          id: 1,
          salaId: 'sala-1',
          secuencia: 1,
          tipo: 'SALA_ABIERTA',
          actor: 'conductor1',
          rol: 'conductor_sala',
          payload: {},
          ocurridoEn: '2026-10-01T13:00:00Z',
          hashAnterior: '0'.repeat(64),
          hash: 'a'.repeat(64),
        },
      ],
    });

    render(<ActaSala salaId="sala-1" />);
    expect(await screen.findByText('Cadena SHA-256 íntegra')).toBeInTheDocument();
    expect(screen.getByText(/FIRMA NO CUALIFICADA/)).toBeInTheDocument();
    expect(screen.getByText('SALA_ABIERTA')).toBeInTheDocument();
  });

  it('muestra error si no existe acta', async () => {
    vi.spyOn(apiAdj, 'obtenerActaSala').mockRejectedValue(new Error('Sin acta'));
    render(<ActaSala salaId="sala-x" />);
    expect(await screen.findByText('Sin acta')).toBeInTheDocument();
  });
});

describe('ControlPosterior', () => {
  it('permite al Comité Central anular y al Coordinador registrar abandono/renuncia', async () => {
    vi.spyOn(apiAdj, 'anularAdjudicacion').mockResolvedValue({
      controlId: 'ctrl-1',
      adjudicacionId: 'adj-1',
      tipo: 'NULIDAD',
      estadoAdjudicacion: 'NULA',
      procesosInhabilitacion: 0,
    });
    vi.spyOn(apiAdj, 'registrarIncidenciaAdjudicacion').mockResolvedValue({
      controlId: 'ctrl-2',
      adjudicacionId: 'adj-1',
      tipo: 'ABANDONO',
      estadoAdjudicacion: 'ABANDONO',
      procesosInhabilitacion: 3,
    });

    const comite = { usuario: 'comite1', nombre: 'Comité', roles: ['comite_central'] } as unknown as Usuario;
    render(<ControlPosterior usuario={comite} />);
    fireEvent.change(screen.getByLabelText('ID de adjudicación'), { target: { value: 'adj-1' } });
    fireEvent.change(screen.getByLabelText('Resolución u oficio'), { target: { value: 'RD-01' } });
    fireEvent.change(screen.getByLabelText('Motivo sustentado'), { target: { value: 'Falsedad' } });
    fireEvent.click(screen.getByRole('button', { name: /Declarar nulidad/i }));
    expect(await screen.findByText(/Acto registrado: NULIDAD/)).toBeInTheDocument();

    cleanup();
    const coord = { usuario: 'coord1', nombre: 'Coordinador', roles: ['coordinador_regional'] } as unknown as Usuario;
    render(<ControlPosterior usuario={coord} />);
    fireEvent.change(screen.getByLabelText('ID de adjudicación'), { target: { value: 'adj-1' } });
    fireEvent.change(screen.getByLabelText('Resolución u oficio'), { target: { value: 'OF-01' } });
    fireEvent.change(screen.getByLabelText('Motivo sustentado'), { target: { value: 'No se presentó' } });
    fireEvent.click(screen.getByRole('button', { name: /Registrar abandono/i }));
    expect(await screen.findByText(/Inhabilitación por 3 procesos SERUMS/)).toBeInTheDocument();
  });

  it('monta las rutas 005 desde rutasDeFuncionalidades', async () => {
    vi.spyOn(apiAdj, 'obtenerActaSala').mockRejectedValue(new Error('Acta pendiente'));
    const u = { usuario: 'comite1', nombre: 'Comité', roles: ['comite_central'] } as unknown as Usuario;
    render(
      <MemoryRouter initialEntries={['/salas/sala-1/acta']}>
        <Routes>{rutasDeFuncionalidades(u)}</Routes>
      </MemoryRouter>,
    );
    await waitFor(() => expect(screen.getByText('Acta pendiente')).toBeInTheDocument());
  });

  it.each([
    '/publico/salas/b26c215e-891e-4a30-86f4-c9f4729cb00b',
    '/publico/2026-ii/sala',
  ])('redirige %s a la sala pública vigente', async (ruta) => {
    const estado = vi.spyOn(apiAdj, 'obtenerEstadoSala').mockRejectedValue(new Error('Sala de prueba'));
    render(<MemoryRouter initialEntries={[ruta]}><App /></MemoryRouter>);
    await screen.findByText('Sala de prueba');
    expect(estado).toHaveBeenCalledWith(import.meta.env.VITE_SALA_ACTIVA_DEMO || '11e74f9d-e2fe-4f23-ac1b-5ee39c806ad1', true);
  });

  it.each([
    '/publico/procesos/8610ad62-a9b9-4348-9cd8-0fda4885064e/merito',
    '/publico/2026-ii/merito',
  ])('redirige %s al mérito público vigente', async (ruta) => {
    const merito = vi.spyOn(apiMerito, 'obtenerMeritoPublico').mockRejectedValue(new Error('Mérito de prueba'));
    render(<MemoryRouter initialEntries={[ruta]}><App /></MemoryRouter>);
    await screen.findByText('Mérito de prueba');
    expect(merito).toHaveBeenCalledWith(import.meta.env.VITE_PROCESO_DEMO || '9c7683ff-b72e-49bc-8314-ce5c97033722', 'REMUNERADA', '');
  });

  it('permite abrir /publico/salas y /publico/procesos/merito en App sin iniciar sesión', async () => {
    vi.spyOn(apiAdj, 'obtenerEstadoSala').mockRejectedValue(new Error('Sala pública en vivo'));
    render(
      <MemoryRouter initialEntries={['/publico/salas/sala-pub']}>
        <App />
      </MemoryRouter>,
    );
    expect(await screen.findByText('Sala pública en vivo')).toBeInTheDocument();

    cleanup();
    vi.spyOn(apiMerito, 'obtenerMeritoPublico').mockRejectedValue(new Error('Mérito público listo'));
    render(
      <MemoryRouter initialEntries={['/publico/procesos/proc-1/merito']}>
        <App />
      </MemoryRouter>,
    );
    expect(await screen.findByText('Mérito público listo')).toBeInTheDocument();
  });

  it('muestra accesos directos en Tablero para roles 004/005', () => {
    const u = { usuario: 'conductor1', nombre: 'Conductor', roles: ['conductor_sala', 'comite_central'] } as unknown as Usuario;
    render(
      <MemoryRouter>
        <Tablero usuario={u} />
      </MemoryRouter>,
    );
    expect(screen.getByText(/Bienvenido, Conductor/)).toBeInTheDocument();
    expect(screen.getByText('Ingresar a la sala activa')).toBeInTheDocument();
    expect(screen.getByText('Control posterior')).toBeInTheDocument();
  });
});
