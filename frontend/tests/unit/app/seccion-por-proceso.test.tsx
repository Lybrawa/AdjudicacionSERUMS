import { afterEach, describe, expect, it, vi } from 'vitest';
import { screen } from '@testing-library/react';
import { axe } from 'vitest-axe';
import App from '../../../src/app/App';
import { montar, simularApi } from '../apoyo';

const admin = { usuario: 'admin1', roles: ['administrador_funcional'] };
const p1 = { id: 'p1', anio: 2027, periodo: 'I', nombre: '2027-I', estado: 'EN_PREPARACION', version: 3 };

afterEach(() => vi.restoreAllMocks());

describe('Secciones por proceso (oferta, padrón, cargas, correcciones, auditoría)', () => {
  it('piden elegir el proceso y llevan a su parte de la página del proceso', async () => {
    simularApi({ 'GET /me': { status: 200, cuerpo: admin }, 'GET /procesos': { status: 200, cuerpo: [p1] }, 'GET /avisos': { status: 200, cuerpo: [] } });
    const { container } = montar(<App />, { ruta: '/padron' });
    expect(await screen.findByRole('heading', { level: 1, name: 'Padrón' })).toBeInTheDocument();
    expect(await screen.findByRole('link', { name: 'Abrir padrón del proceso 2027-I' })).toHaveAttribute('href', '/procesos/p1#titulo-padron');
    expect(screen.getByRole('link', { name: 'Padrón' })).toHaveAttribute('aria-current', 'page');
    expect(await axe(container)).toHaveNoViolations();
  });

  it('sin procesos lo dice', async () => {
    simularApi({ 'GET /me': { status: 200, cuerpo: admin }, 'GET /procesos': { status: 200, cuerpo: [] }, 'GET /avisos': { status: 200, cuerpo: [] } });
    montar(<App />, { ruta: '/auditoria' });
    expect(await screen.findByText('Aún no hay procesos.')).toBeInTheDocument();
  });
});
