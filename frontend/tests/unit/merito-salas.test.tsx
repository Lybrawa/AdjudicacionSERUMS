import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, it, vi } from 'vitest';
import type { Usuario } from '../../src/api/consultas';
import * as apiMerito from '../../src/api/merito';
import { ProgramacionSalas } from '../../src/features/merito/ProgramacionSalas';

const admin: Usuario = { usuario: 'admin1', roles: ['administrador_funcional'] };
const aprob: Usuario = { usuario: 'aprob1', roles: ['aprobador_digep'] };
const comite: Usuario = { usuario: 'comite1', roles: ['comite_central' as never] };

const progBase: apiMerito.ProgramaAdjudicacion = {
  id: 'prog-1',
  procesoId: 'proc-1',
  fase: 'REMUNERADA',
  estado: 'BORRADOR',
  programadoPor: 'admin1',
  salas: [
    {
      id: 's1',
      profesion: 'MEDICINA',
      nombre: 'Medicina — Sala 1',
      puestoDesde: 1,
      puestoHasta: 10,
      inicio: '2026-10-01T14:00:00Z',
      fin: '2026-10-01T16:00:00Z',
      conductorUsuario: 'conductor1',
    },
  ],
};

describe('ProgramacionSalas', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
    vi.spyOn(apiMerito, 'listarConductores').mockResolvedValue({
      conductores: [{ usuario: 'conductor1', nombre: 'Conductor 1' }],
    });
  });

  it('permite añadir y guardar salas en borrador', async () => {
    vi.spyOn(apiMerito, 'obtenerProgramaSalas').mockRejectedValue(new Error('SIN_PROGRAMA'));
    vi.spyOn(apiMerito, 'guardarSalas').mockResolvedValue(progBase);

    render(<ProgramacionSalas procesoId="proc-1" usuario={admin} />);
    await screen.findByRole('button', { name: 'Añadir sala' });
    fireEvent.click(screen.getByRole('button', { name: 'Añadir sala' }));
    fireEvent.click(screen.getByRole('button', { name: 'Validar y guardar borrador' }));
    await screen.findByText('Programa de salas validado y guardado en borrador.');
  });

  it('permite aprobar como DIGEP y publicar como Comité Central', async () => {
    vi.spyOn(apiMerito, 'obtenerProgramaSalas').mockResolvedValue(progBase);
    vi.spyOn(apiMerito, 'aprobarSalas').mockResolvedValue({ ...progBase, estado: 'APROBADO' });

    const { unmount } = render(<ProgramacionSalas procesoId="proc-1" usuario={aprob} />);
    await screen.findByRole('button', { name: 'Aprobar programa' });
    fireEvent.change(screen.getByLabelText('Resolución Directoral'), { target: { value: 'RD-020-2026' } });
    fireEvent.click(screen.getByRole('button', { name: 'Aprobar programa' }));
    await screen.findByText('Programa de salas aprobado por DIGEP.');
    unmount();

    vi.spyOn(apiMerito, 'obtenerProgramaSalas').mockResolvedValue({ ...progBase, estado: 'APROBADO' });
    vi.spyOn(apiMerito, 'publicarSalas').mockResolvedValue({
      ...progBase,
      estado: 'PUBLICADO',
      huellaEntrega: 'd'.repeat(64),
    });

    render(<ProgramacionSalas procesoId="proc-1" usuario={comite} />);
    await screen.findByRole('button', { name: /Publicar programa/ });
    fireEvent.click(screen.getByRole('button', { name: /Publicar programa/ }));
    await screen.findByText(/turnos congelados para la Spec 005/);
  });
});
