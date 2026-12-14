import { afterEach, describe, expect, it } from 'vitest';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { axe } from 'vitest-axe';
import App from '../../../src/app/App';
import { reiniciarPreferencias } from '../../../src/diseno/preferencias';
import { montar, simularApi } from '../apoyo';

afterEach(() => reiniciarPreferencias());

describe('Página «Sistema de diseño» (/diseno, solo desarrollo)', () => {
  it('se abre sin sesión y muestra cada grupo de componentes; axe sin fallas', { timeout: 30_000 }, async () => {
    simularApi({ 'GET /me': { status: 401, cuerpo: { codigo: 'NO_AUTENTICADO' } } });
    const { container } = montar(<App />, { ruta: '/diseno' });
    expect(await screen.findByRole('heading', { level: 1, name: 'Sistema de diseño' }, { timeout: 5000 })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Primario' })).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    await userEvent.click(screen.getByRole('button', { name: 'Abrir diálogo' }));
    await userEvent.click(screen.getByRole('button', { name: 'Aprobar' }));
    await userEvent.click(screen.getByRole('button', { name: 'Abrir diálogo' }));
    await userEvent.click(screen.getByRole('button', { name: 'Cancelar' }));

    await userEvent.click(screen.getByRole('tab', { name: 'Formularios' }));
    expect(screen.getByLabelText('Nombre del proceso (obligatorio)')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('combobox'));
    await userEvent.click(screen.getByRole('option', { name: 'Medicina' }));
    expect(screen.getByRole('combobox', { name: 'Profesión (filtro activo)' })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('checkbox', { name: 'Solo con errores' }));
    expect(await axe(container)).toHaveNoViolations();

    await userEvent.click(screen.getByRole('tab', { name: 'Mensajes' }));
    expect(screen.getByText('Listo para convocar')).toBeInTheDocument();
    const pag = screen.getByRole('navigation', { name: 'Paginación' });
    await userEvent.click(within(pag).getByRole('button', { name: /Siguiente/ }));
    expect(screen.getByText('Página 2 de 4')).toBeInTheDocument();
    expect(screen.getByRole('table', { name: 'Plazas sintéticas (60)' })).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it('la tabla sintética acepta ?filas= y pasa a modo virtual', async () => {
    simularApi({ 'GET /me': { status: 401, cuerpo: { codigo: 'NO_AUTENTICADO' } } });
    montar(<App />, { ruta: '/diseno?filas=40000' });
    const tabla = await screen.findByRole('table', { name: 'Plazas sintéticas (40,000)' }, { timeout: 5000 });
    expect(tabla).toHaveAttribute('aria-rowcount', '40001');
  });

  it('el menú de tema cambia el tema del documento', async () => {
    simularApi({ 'GET /me': { status: 401, cuerpo: { codigo: 'NO_AUTENTICADO' } } });
    montar(<App />, { ruta: '/diseno' });
    await userEvent.click(await screen.findByRole('button', { name: /Tema:/ }, { timeout: 5000 }));
    await userEvent.click(screen.getByRole('menuitemradio', { name: 'Oscuro' }));
    expect(document.documentElement.dataset.tema).toBe('oscuro');
    expect(screen.getByRole('button', { name: 'Tema: Oscuro' })).toBeInTheDocument();
  });
});
