import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router';
import { afterEach, expect, test, vi } from 'vitest';
import { BorradorInscripcion } from '../../src/features/inscripcion/BorradorInscripcion';

afterEach(() => vi.unstubAllGlobals());

test('crea el borrador y usa la versión devuelta al guardar otra vez', async () => {
  const trozo = '/procesos/demo/mi-expediente';
  let version = 0;
  const servidor = vi.fn((url: string, init?: RequestInit) => {
    if (url.endsWith('/perfil')) return Promise.resolve(Response.json({
      nombre: 'Ana Prueba', documentoEnmascarado: '*****678',
      profesiones: ['BIOLOGIA', 'ENFERMERIA'], avisoPrivacidad: 'Use datos sintéticos.',
    }));
    if (init?.method === 'PUT') {
      version += 1;
      const contacto: unknown = JSON.parse(String(init.body));
      return Promise.resolve(Response.json({ contacto }, { headers: { ETag: `"${version}"` } }));
    }
    return Promise.resolve(Response.json({ codigo: 'BORRADOR_NO_ENCONTRADO' }, { status: 404 }));
  });
  vi.stubGlobal('fetch',servidor);
  const consultas = new QueryClient();
  const u = userEvent.setup();
  render(
    <QueryClientProvider client={consultas}>
      <MemoryRouter initialEntries={['/inscripcion/demo']}>
        <Routes><Route path="/inscripcion/:procesoId" element={<BorradorInscripcion />} /></Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
  expect(await screen.findByText('Ana Prueba')).toBeInTheDocument();
  await u.click(screen.getByRole('button', {name: 'ENFERMERIA'}));
  await u.type(screen.getByLabelText('Correo electrónico'),'ana@example.test');
  await u.click(screen.getByRole('button', {name: 'Guardar borrador'}));
  expect(await screen.findByText('Borrador guardado.')).toBeInTheDocument();
  expect(servidor).toHaveBeenCalledWith('/api/v1'+trozo,expect.objectContaining({
    method:'PUT', headers:expect.objectContaining({'If-None-Match':'*'}),
    body:expect.stringContaining('"profesion":"ENFERMERIA"'),
  }));
  await u.click(screen.getByRole('button', {name: 'Guardar borrador'}));
  expect(servidor).toHaveBeenCalledWith('/api/v1'+trozo,expect.objectContaining({
    method:'PUT', headers:expect.objectContaining({'If-Match':'"1"'}),
  }));
});
