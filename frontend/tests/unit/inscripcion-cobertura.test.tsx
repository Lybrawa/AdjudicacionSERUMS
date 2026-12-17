import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router';
import { afterEach, expect, test, vi } from 'vitest';
import { BorradorInscripcion } from '../../src/features/inscripcion/BorradorInscripcion';
import { Cierre } from '../../src/features/inscripcion/Cierre';
import { CargoDisponible, DocumentosInscripcion } from '../../src/features/inscripcion/DocumentosInscripcion';
import { ElegirProcesoRevision, Revision } from '../../src/features/inscripcion/Revision';
import { Subsanacion } from '../../src/features/inscripcion/Subsanacion';

afterEach(() => vi.unstubAllGlobals());

function conCliente(ui: React.ReactElement) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(<QueryClientProvider client={qc}>{ui}</QueryClientProvider>);
}

test('Subsanacion guarda ambos reemplazos y confirma el envío conjunto', async () => {
  let version = 5;
  const servidor = vi.fn((url: string, init?: RequestInit) => {
    if (init?.method === 'PUT') {
      version += 1;
      const tipo = url.endsWith('/PPP') ? 'PPP' : 'COLEGIATURA';
      return Promise.resolve(Response.json(
        { documentoId: tipo === 'PPP' ? 'doc-ppp-2' : 'doc-col-2', tipo },
        { headers: { ETag: `"${version}"` } },
      ));
    }
    return Promise.resolve(Response.json({ recepcionId: 'const-1', instante: '2026-12-16T18:00:00Z' }));
  });
  vi.stubGlobal('fetch', servidor);
  const alConfirmar = vi.fn();
  const u = userEvent.setup();

  conCliente(
    <Subsanacion
      ruta="/procesos/p1/expedientes/e1"
      version={5}
      requeridos={['COLEGIATURA', 'PPP']}
      guardados={[]}
      alConfirmar={alConfirmar}
    />,
  );

  const confirmar = screen.getByRole('button', { name: 'Confirmar subsanación' });
  expect(confirmar).toBeDisabled();

  const inputs = document.querySelectorAll<HTMLInputElement>('input[type="file"]');
  const pdf = new File(['%PDF-1.7'], 'doc.pdf', { type: 'application/pdf' });
  await u.upload(inputs[0], pdf);
  await u.click(screen.getByRole('button', { name: 'Guardar reemplazo de colegiatura' }));
  expect(await screen.findByText('Reemplazo guardado.')).toBeInTheDocument();
  expect(confirmar).toBeDisabled();

  await u.upload(inputs[1], pdf);
  await u.click(screen.getByRole('button', { name: 'Guardar reemplazo de PPP' }));
  expect(await screen.findAllByText('Reemplazo guardado.')).toHaveLength(2);
  expect(confirmar).toBeEnabled();

  await u.click(confirmar);
  expect(alConfirmar.mock.calls[0]?.[0]).toEqual(expect.objectContaining({ recepcionId: 'const-1' }));
});

test('Cierre muestra bloqueos, actualiza totales y confirma el cierre', async () => {
  let listo = false;
  vi.stubGlobal('fetch', vi.fn((_url: string, init?: RequestInit) => {
    if (init?.method === 'POST') {
      return Promise.resolve(Response.json({
        entregaId: 'ent-001', inscritos: 4, aptos: 3, noAptos: 1, version: 1,
      }));
    }
    return Promise.resolve(Response.json(listo
      ? { inscritos: 4, aptos: 3, noAptos: 1, inscripcionTerminada: true, plazoVencido: false, verificacionesPendientes: 0 }
      : { inscritos: 4, aptos: 2, noAptos: 1, inscripcionTerminada: false, plazoVencido: true, verificacionesPendientes: 1 }));
  }));
  const u = userEvent.setup();

  conCliente(<Cierre procesoId="p1" version={3} />);
  expect(await screen.findByText(/Venció el plazo de revisión/)).toBeInTheDocument();
  expect(screen.getByRole('button', { name: 'Cerrar revisión' })).toBeDisabled();

  listo = true;
  await u.click(screen.getByRole('button', { name: 'Actualizar totales' }));
  const cerrar = await screen.findByRole('button', { name: 'Cerrar revisión' });
  await vi.waitFor(() => expect(cerrar).toBeEnabled());

  await u.click(cerrar);
  await u.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Cancelar' }));
  await u.click(cerrar);
  await u.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Confirmar cierre' }));
  expect(await screen.findByText(/Entrega ent-001, versión 1/)).toBeInTheDocument();
});

test('DocumentosInscripcion adjunta un PDF y CargoDisponible muestra enlace de descarga', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => Response.json(
    { documentoId: 'doc-1', tipo: 'COLEGIATURA' },
    { headers: { ETag: '"2"' } },
  )));
  const alAdjuntar = vi.fn();
  const u = userEvent.setup();

  conCliente(
    <>
      <DocumentosInscripcion
        ruta="/procesos/p1/expedientes/e1"
        version={1}
        archivos={[]}
        correo=""
        alAdjuntar={alAdjuntar}
        alConfirmar={vi.fn()}
      />
      <CargoDisponible
        ruta="/procesos/p1/expedientes/e1"
        cargo={{ recepcionId: 'c1', instante: '2026-12-16T18:00:00Z' }}
      />
    </>,
  );

  expect(screen.getByText(/Guarde su correo antes de confirmar/)).toBeInTheDocument();
  expect(screen.getByRole('link', { name: 'Descargar cargo en PDF' })).toHaveAttribute(
    'href', '/api/v1/procesos/p1/expedientes/e1/cargos/c1',
  );
  const input = document.querySelectorAll<HTMLInputElement>('input[type="file"]')[0];
  await u.upload(input, new File(['%PDF-1.7'], 'col.pdf', { type: 'application/pdf' }));
  await u.click(screen.getByRole('button', { name: 'Guardar PDF de colegiatura' }));
  expect(alAdjuntar).toHaveBeenCalledWith({ documentoId: 'doc-1', tipo: 'COLEGIATURA' }, 2);
});

test('BorradorInscripcion muestra observaciones con ventana, dictamen Apto/No apto y constancia', async () => {
  const perfil = {
    nombre: 'Ana Quispe', documentoEnmascarado: '****3456',
    profesiones: ['MEDICINA'], avisoPrivacidad: 'Uso exclusivo SERUMS.',
  };
  let expediente: Record<string, unknown> = {
    expedienteId: 'e1', estado: 'OBSERVADO', puedeSubsanar: true,
    pendientes: ['sunedu'],
    contacto: { profesion: 'MEDICINA', correo: 'ana@example.test', paso: 3 },
    archivos: [{ documentoId: 'd1', tipo: 'COLEGIATURA' }],
    recepciones: [{ recepcionId: 'c1', instante: '2026-12-16T14:00:00Z' }],
    observaciones: [{ documentoId: 'd1', explicacion: 'Falta sello.' }],
    ventanaSubsanacion: { inicio: '2026-12-17T08:00:00Z', fin: '2026-12-18T18:00:00Z' },
  };
  vi.stubGlobal('fetch', vi.fn((url: string) => {
    if (url.endsWith('/perfil')) return Promise.resolve(Response.json(perfil));
    return Promise.resolve(Response.json(expediente, { headers: { ETag: '"6"' } }));
  }));

  const vista1 = conCliente(
    <MemoryRouter initialEntries={['/inscripcion/p1']}>
      <Routes><Route path="/inscripcion/:procesoId" element={<BorradorInscripcion />} /></Routes>
    </MemoryRouter>,
  );
  expect(await screen.findByText(/Observaciones de su expediente/)).toBeInTheDocument();
  expect(screen.getByText(/Falta sello/)).toBeInTheDocument();
  expect(screen.getByText(/Verificaciones pendientes: sunedu/)).toBeInTheDocument();
  expect(screen.getByRole('heading', { name: 'Subsanar documentos' })).toBeInTheDocument();
  vista1.unmount();

  expediente = {
    expedienteId: 'e1', estado: 'APTO', ppp: '16.2500',
    contacto: { profesion: 'MEDICINA', correo: 'ana@example.test', paso: 3 },
    archivos: [],
    recepciones: [
      { recepcionId: 'c1', instante: '2026-12-16T14:00:00Z' },
      { recepcionId: 'c2', instante: '2026-12-17T15:00:00Z' },
    ],
  };
  const vista2 = conCliente(
    <MemoryRouter initialEntries={['/inscripcion/p1']}>
      <Routes><Route path="/inscripcion/:procesoId" element={<BorradorInscripcion />} /></Routes>
    </MemoryRouter>,
  );
  expect(await screen.findByText(/Dictamen Apto\. PPP acreditado: 16\.2500/)).toBeInTheDocument();
  expect(screen.getByRole('link', { name: 'Descargar constancia en PDF' })).toBeInTheDocument();
  vista2.unmount();

  expediente = {
    expedienteId: 'e1', estado: 'NO_APTO', causal: 'SIN_SUBSANACION',
    contacto: { profesion: 'MEDICINA', correo: 'ana@example.test', paso: 3 },
    archivos: [],
    recepciones: [{ recepcionId: 'c1', instante: '2026-12-16T14:00:00Z' }],
  };
  conCliente(
    <MemoryRouter initialEntries={['/inscripcion/p1']}>
      <Routes><Route path="/inscripcion/:procesoId" element={<BorradorInscripcion />} /></Routes>
    </MemoryRouter>,
  );
  expect(await screen.findByText(/Venció el plazo sin subsanación/)).toBeInTheDocument();
});

test('el postulante entra al proceso de su padrón desde el tablero', async () => {
  vi.stubGlobal('fetch', vi.fn((url: string) => {
    expect(url).toMatch(/\/inscripcion\/mis-procesos$/);
    return Promise.resolve(Response.json([{ id: 'p1', nombre: '2026-II' }]));
  }));
  conCliente(<MemoryRouter><ElegirProcesoRevision postulante /></MemoryRouter>);
  expect(await screen.findByText('Ver inscripción SERUMS 2026-II')).toHaveAttribute('href', '/inscripcion/p1');
});

test('ElegirProcesoRevision y Revision admin permiten filtrar, paginar y reasignar', async () => {
  vi.stubGlobal('fetch', vi.fn((url: string, init?: RequestInit) => {
    if (url.endsWith('/mis-procesos')) {
      return Promise.resolve(Response.json([{ id: 'p1', nombre: '2026-II' }]));
    }
    if (init?.method === 'POST' && url.endsWith('/reasignacion')) {
      return Promise.resolve(Response.json({ ok: true }));
    }
    if (url.includes('cursor=c2')) {
      return Promise.resolve(Response.json({
        items: [{ expedienteId: 'exp-2', estado: 'APTO', recibidoEn: '2026-12-16T12:00:00Z', version: '4', revisorId: 'rev1' }],
      }));
    }
    return Promise.resolve(Response.json({
      items: [{ expedienteId: 'exp-1', estado: 'INSCRITO', recibidoEn: '2026-12-16T12:00:00Z', version: '2', revisorId: '' }],
      siguiente: 'c2',
    }));
  }));
  const u = userEvent.setup();

  const vista = conCliente(
    <MemoryRouter initialEntries={['/revision-inscripcion/p1']}>
      <ElegirProcesoRevision admin />
      <ElegirProcesoRevision />
      <Routes><Route path="/revision-inscripcion/:procesoId" element={<Revision admin />} /></Routes>
    </MemoryRouter>,
  );
  expect(screen.getByRole('link', { name: 'Ver procesos' })).toBeInTheDocument();
  expect(await screen.findByRole('link', { name: 'Revisar SERUMS 2026-II' })).toBeInTheDocument();
  await u.click(screen.getByRole('button', { name: 'Actualizar procesos' }));

  await u.click(await screen.findByRole('button', { name: 'Gestionar asignación' }));
  await u.type(screen.getByLabelText(/Usuario del revisor/), 'revisor2');
  await u.type(screen.getByLabelText(/Motivo de la asignación/), 'Redistribución de carga');
  await u.click(screen.getByRole('button', { name: 'Guardar asignación' }));
  expect(await screen.findByText('Asignación registrada.')).toBeInTheDocument();

  await u.click(screen.getByRole('button', { name: 'Siguiente página' }));
  await u.click(await screen.findByRole('button', { name: 'Gestionar asignación' }));
  expect(await screen.findByText(/Dictamen definitivo: Apto/)).toBeInTheDocument();
  await u.click(screen.getByRole('button', { name: 'Primera página' }));
  await u.selectOptions(screen.getByLabelText('Estado'), 'INSCRITO');
  vista.unmount();
});
