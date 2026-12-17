import { describe, expect, it, vi } from 'vitest';
import * as cliente from '../../src/api/cliente';
import * as merito from '../../src/api/merito';

describe('api/merito', () => {
  it('invoca todas las rutas del contrato OpenAPI de la Spec 004', async () => {
    const spy = vi.spyOn(cliente, 'peticion').mockResolvedValue({} as never);
    await merito.calcularMerito('p1', 'REMUNERADA');
    await merito.obtenerMerito('p1', 'REMUNERADA', 'MEDICINA');
    await merito.obtenerMerito('p1');
    await merito.ejecutarSorteo('p1', { fase: 'REMUNERADA', profesion: 'MEDICINA', grupoClave: 'G1', semillaPublica: 'SEM1' });
    await merito.verificarActaSorteo('a1');
    await merito.aprobarMerito('p1', 'REMUNERADA', 'RD-1');
    await merito.publicarMerito('p1', 'REMUNERADA');
    await merito.obtenerProgramaSalas('p1', 'REMUNERADA');
    await merito.obtenerProgramaSalas('p1');
    await merito.guardarSalas('p1', 'REMUNERADA', []);
    await merito.aprobarSalas('p1', 'REMUNERADA', 'RD-2');
    await merito.publicarSalas('p1', 'REMUNERADA');
    await merito.listarConductores();
    await merito.obtenerMiMerito('p1', 'REMUNERADA');
    await merito.obtenerMiMerito('p1');
    await merito.obtenerMeritoPublico('p1', 'REMUNERADA', 'MEDICINA');
    await merito.obtenerMeritoPublico('p1');
    expect(spy).toHaveBeenCalledTimes(17);
  });
});
