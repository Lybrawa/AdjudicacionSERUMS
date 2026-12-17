import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, expect, test, vi } from 'vitest';
import { Apertura } from '../../src/features/inscripcion/Apertura';

const endpoint = '/api/v1/procesos/proceso-prueba/inscripcion/apertura';

function presentar() {
  const consultas = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={consultas}>
      <MemoryRouter><Apertura procesoId="proceso-prueba" version={7} /></MemoryRouter>
    </QueryClientProvider>,
  );
}

afterEach(() => vi.unstubAllGlobals());

test('confirma la apertura con la versión del proceso y muestra la fecha registrada', async () => {
  const fecha = '2026-12-16T15:00:00Z';
  let abiertaEn: string | null = null;
  const servidor = vi.fn((_url: string, init?: RequestInit) => {
    if (init?.method === 'POST') abiertaEn = fecha;
    return Promise.resolve(Response.json({ abiertaEn }));
  });
  vi.stubGlobal('fetch', servidor);
  const persona = userEvent.setup();
  presentar();

  await persona.click(await screen.findByRole('button', { name: 'Abrir inscripción' }));
  const dialogo = screen.getByRole('dialog');
  expect(servidor.mock.calls.some(([, init]) => init?.method === 'POST')).toBe(false);
  await persona.click(within(dialogo).getByRole('button', { name: 'Confirmar apertura' }));

  expect(await screen.findByText(/Apertura registrada/)).toBeInTheDocument();
  expect(servidor).toHaveBeenCalledWith(endpoint, expect.objectContaining({
    method: 'POST',
    headers: expect.objectContaining({ 'If-Match': '"7"', 'Idempotency-Key': expect.any(String) }),
  }));
  expect(screen.queryByRole('button', { name: 'Abrir inscripción' })).toBeNull();
});

test('muestra la apertura persistida al volver al proceso sin ofrecer reabrir', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => Response.json({ abiertaEn: '2026-12-16T15:00:00Z' })));
  presentar();

  expect(await screen.findByText(/Apertura registrada/)).toBeInTheDocument();
  expect(screen.queryByRole('button', { name: 'Abrir inscripción' })).toBeNull();
});
