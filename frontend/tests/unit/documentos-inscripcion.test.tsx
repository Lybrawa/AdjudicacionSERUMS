import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, expect, test, vi } from 'vitest';
import { DocumentosInscripcion } from '../../src/features/inscripcion/DocumentosInscripcion';

afterEach(() => vi.unstubAllGlobals());

test('envía ambos identificadores y solicita autorización y declaración antes del cargo', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => Response.json({
    recepcionId:'cargo-prueba', instante:'2026-12-16T15:00:00Z',
  })));
  const confirmar = vi.fn();
  const usuario = userEvent.setup();
  render(
    <QueryClientProvider client={new QueryClient()}>
      <DocumentosInscripcion ruta="/procesos/demo/expedientes/draft" version={4}
        archivos={[{ documentoId:'uno', tipo:'COLEGIATURA' }, { documentoId:'dos', tipo:'PPP' }]}
        correo="luz@example.test" alAdjuntar={vi.fn()} alConfirmar={confirmar} />
    </QueryClientProvider>,
  );

  const revisar = screen.getByRole('button',{name:'Revisar y confirmar'});
  expect(revisar).toBeDisabled();
  await usuario.click(screen.getByRole('checkbox',{name:/Declaro/}));
  expect(revisar).toBeDisabled();
  await usuario.click(screen.getByRole('checkbox',{name:/Autorizo/}));
  await usuario.click(revisar);
  await usuario.click(within(screen.getByRole('dialog')).getByRole('button',{name:'Emitir cargo'}));
  expect(confirmar.mock.calls[0]?.[0]).toEqual(expect.objectContaining({recepcionId:'cargo-prueba'}));
  expect(fetch).toHaveBeenCalledWith('/api/v1/procesos/demo/expedientes/draft/confirmacion', expect.objectContaining({
    headers: expect.objectContaining({'If-Match':'"4"'}),
    body: JSON.stringify({declaracion:true,autorizaNotificacionCorreo:true,documentos:['uno','dos']}),
  }));
});
