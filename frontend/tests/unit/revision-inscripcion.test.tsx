import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, within, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router';
import { afterEach, expect, test, vi } from 'vitest';
import { Revision } from '../../src/features/inscripcion/Revision';

afterEach(() => vi.unstubAllGlobals());

test('el revisor guarda observaciones y devuelve después de revisar ambos PDF', async () => {
  let version = 1;
  let estado = 'INSCRITO';
  let revisiones: Array<{documentoId: string; decision: string; explicacion?: string}> = [];
  const servidor = vi.fn((url: string, init?: RequestInit) => {
    if (url.endsWith('/expedientes')) return Promise.resolve(Response.json({
      items: [{ expedienteId:'expediente-demo',estado,recibidoEn:'2026-12-16T12:00:00Z',version:String(version) }],
    }));
    if (init?.method === 'PUT') {
      const v = JSON.parse(String(init.body)) as typeof revisiones[number];
      revisiones = [...revisiones.filter((r) => r.documentoId !== v.documentoId),v];
      version += 1;
    }
    if (url.endsWith('/devolucion')) {
      estado = 'OBSERVADO';
      version += 1;
    }
    return Promise.resolve(Response.json({
      expedienteId:'expediente-demo',profesion:'BIOLOGIA',estado,pendientes:['identidad'],
      archivos:[{ documentoId:'colegio',tipo:'COLEGIATURA' },{ documentoId:'ppp',tipo:'PPP' }],
      revisiones,observaciones:[],
    }, { headers: { ETag: `"${version}"` } }));
  });
  vi.stubGlobal('fetch',servidor);
  const u = userEvent.setup();
  render(
    <QueryClientProvider client={new QueryClient()}>
      <MemoryRouter initialEntries={['/revision-inscripcion/demo']}>
        <Routes><Route path="/revision-inscripcion/:procesoId" element={<Revision />} /></Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
  await u.click(await screen.findByRole('button',{name:'Abrir expediente'}));
  const devolver = await screen.findByRole('button',{name:'Devolver con observaciones'});
  expect(devolver).toBeDisabled();

  const tarjeta = (n: number) => within(screen.getAllByRole('heading',{name:/Constancia/})[n].closest('section')!);
  await u.selectOptions(tarjeta(0).getByLabelText('Causal de observación'),'ILEGIBLE');
  await u.type(tarjeta(0).getByLabelText('Explique qué debe corregir el postulante'),'Adjunte otra copia.');
  await u.click(tarjeta(0).getByRole('button',{name:'Guardar observación'}));
  expect(await screen.findByText(/Revisión guardada: Adjunte otra copia/)).toBeInTheDocument();
  expect(devolver).toBeDisabled();

  await u.click(tarjeta(1).getByRole('button',{name:'Marcar conforme'}));
  await waitFor(() => expect(devolver).toBeEnabled());
  await u.click(devolver);
  expect(await screen.findByText(/observaciones ya están disponibles/)).toBeInTheDocument();
  expect(servidor).toHaveBeenCalledWith('/api/v1/procesos/demo/expedientes/expediente-demo/devolucion',expect.objectContaining({
    method:'POST', headers:expect.objectContaining({'If-Match':'"3"'}),
  }));
});

test('el revisor emite Apto tras recuperar la verificación pendiente', async () => {
  let pendientes = ['identidad'];
  let ppp = '';
  const servidor = vi.fn((url: string, init?: RequestInit) => {
    const estado = ppp ? 'APTO' : 'INSCRITO';
    const version = ppp ? 5 : pendientes.length ? 3 : 4;
    if (url.endsWith('/expedientes')) return Promise.resolve(Response.json({
      items: [{ expedienteId: 'expediente-demo', estado, recibidoEn: '2026-12-16T12:00:00Z', version: String(version) }],
    }));
    if (url.endsWith('/dictamen')) {
      const decision = JSON.parse(String(init?.body)) as { ppp: string };
      ppp = decision.ppp;
    }
    return Promise.resolve(Response.json({
      expedienteId: 'expediente-demo', profesion: 'BIOLOGIA', estado, pendientes, ppp, observaciones: [],
      archivos: [{ documentoId: 'colegio', tipo: 'COLEGIATURA' }, { documentoId: 'ppp', tipo: 'PPP' }],
      revisiones: [{ documentoId: 'colegio', decision: 'CONFORME' }, { documentoId: 'ppp', decision: 'CONFORME' }],
    }, { headers: { ETag: '"' + version + '"' } }));
  });
  vi.stubGlobal('fetch', servidor);
  const u = userEvent.setup();
  render(
    <QueryClientProvider client={new QueryClient()}>
      <MemoryRouter initialEntries={['/revision-inscripcion/demo']}>
        <Routes><Route path="/revision-inscripcion/:procesoId" element={<Revision />} /></Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
  await u.click(await screen.findByRole('button', { name: 'Abrir expediente' }));
  const actualizar = await screen.findByRole('button', { name: 'Actualizar verificaciones' });
  expect(screen.queryByRole('button', { name: 'Emitir dictamen Apto' })).toBeNull();
  pendientes = [];
  await u.click(actualizar);
  await u.type(await screen.findByLabelText(/PPP acreditado/), '15,5000');
  await u.click(screen.getByRole('button', { name: 'Emitir dictamen Apto' }));
  expect(await screen.findByText(/Dictamen definitivo.*15.5000/)).toBeInTheDocument();
  expect(servidor).toHaveBeenCalledWith('/api/v1/procesos/demo/expedientes/expediente-demo/dictamen', expect.objectContaining({
    method: 'POST', headers: expect.objectContaining({ 'If-Match': '"4"' }),
    body: JSON.stringify({ resultado: 'APTO', ppp: '15.5000' }),
  }));
});
