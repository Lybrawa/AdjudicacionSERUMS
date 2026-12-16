import { afterEach, describe, expect, it, vi } from 'vitest';
import { screen } from '@testing-library/react';
import { axe } from 'vitest-axe';
import App from '../../../src/app/App';
import { procesoElegido } from '../../../src/app/SeccionPorProceso';
import { montar, simularApi } from '../apoyo';

const admin = { usuario: 'admin1', roles: ['administrador_funcional'] };
const p1 = {
  id: 'p1',
  anio: 2027,
  periodo: 'I',
  nombre: '2027-I',
  estado: 'EN_PREPARACION',
  version: 3,
};

afterEach(() => vi.restoreAllMocks());

describe('Secciones por proceso (oferta, padrón, cargas, correcciones, auditoría)', () => {
  it('abren su módulo con el proceso en curso y enlazan a su paso', async () => {
    simularApi({
      'GET /me': { status: 200, cuerpo: admin },
      'GET /procesos': { status: 200, cuerpo: [p1] },
      'GET /avisos': { status: 200, cuerpo: [] },
      'GET /procesos/p1/padron/versiones': { status: 200, cuerpo: [] },
    });
    const { container } = montar(<App />, { ruta: '/padron' });
    expect(await screen.findByRole('heading', { level: 1, name: 'Padrón' })).toBeInTheDocument();
    expect(screen.getByText('Proceso SERUMS 2027-I')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Ir al paso' })).toHaveAttribute(
      'href',
      '/procesos/p1/paso/4',
    );
    expect(screen.getByRole('link', { name: 'Padrón' })).toHaveAttribute('aria-current', 'page');
    expect(await axe(container)).toHaveNoViolations();
  }, 20000);

  it('sin procesos lo dice', async () => {
    simularApi({
      'GET /me': { status: 200, cuerpo: admin },
      'GET /procesos': { status: 200, cuerpo: [] },
      'GET /avisos': { status: 200, cuerpo: [] },
    });
    montar(<App />, { ruta: '/auditoria' });
    expect(await screen.findByText('Aún no hay procesos.')).toBeInTheDocument();
  });

  it('eligen primero el proceso en curso y respetan el que se pide', () => {
    const cerrado = { ...p1, id: 'p0', nombre: '2026-I', estado: 'CERRADO' };
    expect(procesoElegido([cerrado, p1] as never, null)?.id).toBe('p1');
    expect(procesoElegido([cerrado, p1] as never, 'p0')?.id).toBe('p0');
    expect(procesoElegido([cerrado] as never, 'x')?.id).toBe('p0');
    expect(procesoElegido([], null)).toBeUndefined();
  });
});
