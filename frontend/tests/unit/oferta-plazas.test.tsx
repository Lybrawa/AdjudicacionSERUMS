import { afterEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { axe } from 'vitest-axe';
import { OfertaPlazas, TODA_LA_OFERTA } from '../../src/features/oferta/OfertaPlazas';
import { montar, simularApi, type Respuesta } from './apoyo';

const ok = (cuerpo: unknown): Respuesta => ({ status: 200, cuerpo });
const proceso = {
  id: 'p1',
  anio: 2026,
  periodo: 'II',
  nombre: '2026-II',
  estado: 'EN_PREPARACION',
  version: 3,
} as never;
const plaza = (
  codigo: string,
  establecimiento: string,
  departamento: string,
  profesion: string,
) => ({
  codigo_renipress: codigo,
  establecimiento,
  institucion_id: 'MINSA',
  departamento,
  provincia: departamento,
  distrito: 'Centro',
  profesion,
  modalidad: 'REMUNERADA',
  grado_dificultad: 2,
  cantidad: 1,
});
const plazas = [
  plaza('00001', 'POSTA AYACUCHO', 'AYACUCHO', 'MEDICINA'),
  plaza('00002', 'CENTRO HUANTA', 'AYACUCHO', 'ENFERMERIA'),
  plaza('00003', 'POSTA CUSCO', 'CUSCO', 'MEDICINA'),
];

afterEach(() => vi.restoreAllMocks());

describe('OfertaPlazas (T119)', () => {
  it('muestra toda la oferta con su estado; busca y filtra por región y profesión; axe sin fallas', async () => {
    const llamadas = simularApi({
      'GET /procesos/p1/oferta': ok({ id: 'v1', numero: 1, estado: 'APROBADA' }),
      'GET /procesos/p1/oferta/versiones/v1/plazas': ok({ total: 3, elementos: plazas }),
    });
    const { container } = montar(<OfertaPlazas proceso={proceso} />);
    expect(screen.getByText('Cargando oferta…')).toBeInTheDocument();
    expect(await screen.findByText('3 filas')).toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 1, name: /Oferta 2026-II/ })).toBeInTheDocument();
    expect(llamadas.some((l) => l.url.includes(`tamano=${TODA_LA_OFERTA}`))).toBe(true);
    const tabla = screen.getByRole('table', { name: 'Plazas de la oferta' });
    expect(within(tabla).getAllByRole('row')).toHaveLength(4);

    await userEvent.type(
      screen.getByRole('searchbox', { name: 'Buscar código o lugar' }),
      'huánta',
    );
    expect(await screen.findByText('1 de 3 filas')).toBeInTheDocument();
    await userEvent.clear(screen.getByRole('searchbox', { name: 'Buscar código o lugar' }));

    await userEvent.click(screen.getByRole('combobox', { name: 'Región' }));
    await userEvent.click(screen.getByRole('option', { name: 'Ayacucho' }));
    await userEvent.click(screen.getByRole('combobox', { name: 'Profesión' }));
    await userEvent.click(screen.getByRole('option', { name: /Medicina/ }));
    expect(await screen.findByText('1 de 3 filas')).toBeInTheDocument();
    expect(within(tabla).getByText('00001')).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    await userEvent.type(screen.getByRole('searchbox', { name: 'Buscar código o lugar' }), 'zzz');
    expect(await screen.findByText(/Ninguna plaza coincide/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Quitar los filtros' }));
    await waitFor(() => expect(screen.getByText('3 filas')).toBeInTheDocument());
  });

  it('sin oferta muestra el estado vacío en un recuadro', async () => {
    simularApi({});
    montar(<OfertaPlazas proceso={proceso} />);
    expect(await screen.findByText('El proceso aún no tiene oferta cargada.')).toBeInTheDocument();
  });

  it('si fallan la oferta o las plazas lo dice', async () => {
    simularApi({ 'GET /procesos/p1/oferta': { status: 500, cuerpo: { title: 'x', status: 500 } } });
    const { unmount } = montar(<OfertaPlazas proceso={proceso} />);
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    unmount();
    vi.restoreAllMocks();
    simularApi({
      'GET /procesos/p1/oferta': ok({ id: 'v1', numero: 1, estado: 'BORRADOR' }),
      'GET /procesos/p1/oferta/versiones/v1/plazas': {
        status: 500,
        cuerpo: { title: 'x', status: 500 },
      },
    });
    montar(<OfertaPlazas proceso={proceso} />);
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });
});
