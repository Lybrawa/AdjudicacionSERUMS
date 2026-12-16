import { afterEach, describe, expect, it, vi } from 'vitest';
import { act, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes, useParams } from 'react-router';
import { axe } from 'vitest-axe';
import { Boton, Campo, Pasos, RegionViva, type Paso } from '../../../src/diseno';
import css from '../../../src/diseno/Pasos.module.css?raw';
import { conRutas } from './apoyo-diseno';

const PASOS: Paso[] = [
  { titulo: 'Configuración del proceso', estado: 'completo', ruta: '/p/1' },
  { titulo: 'Oferta de plazas', estado: 'actual', ruta: '/p/2' },
  {
    titulo: 'Aprobación de la oferta',
    estado: 'bloqueado',
    motivo: 'Se habilita cuando se apruebe la oferta.',
    ruta: '/p/3',
  },
  { titulo: 'Padrón de postulantes', estado: 'bloqueado', ruta: '/p/4' },
  { titulo: 'Aprobación del padrón', estado: 'bloqueado', ruta: '/p/5' },
  { titulo: 'Huellas de integridad', estado: 'bloqueado', ruta: '/p/6' },
];

function Detalle() {
  const n = Number(useParams().n);
  return (
    <Pasos pasos={PASOS} actual={n - 1}>
      <Campo etiqueta={`Dato del paso ${n}`} />
      <Boton>Guardar</Boton>
    </Pasos>
  );
}

const abrir = (n: number) =>
  conRutas(
    <>
      <RegionViva />
      <Routes>
        <Route path="/p/:n" element={<Detalle />} />
      </Routes>
    </>,
    `/p/${n}`,
  );

afterEach(() => vi.useRealTimers());

describe('Pasos (FR-023a)', () => {
  it('seis pasos con estado en texto e ícono y aria-current en el visto; axe sin fallas', async () => {
    const { container } = abrir(2);
    const barra = screen.getByRole('navigation', { name: 'Pasos del proceso' });
    const enlaces = within(barra).getAllByRole('link');
    expect(enlaces).toHaveLength(6);
    expect(barra.querySelector('ol')).toBeInTheDocument();
    expect(enlaces[0]).toHaveTextContent('Paso 1: Configuración del procesoCompleto');
    expect(enlaces[1]).toHaveTextContent('En curso');
    expect(enlaces[2]).toHaveTextContent('Bloqueado');
    expect(enlaces[1]).toHaveAttribute('aria-current', 'step');
    expect(enlaces.filter((e) => e.hasAttribute('aria-current'))).toHaveLength(1);
    // El estado no depende solo del color: cada paso lleva marca (número o ícono) y texto.
    expect(enlaces[0].querySelector('svg')).toBeInTheDocument();
    expect(enlaces[2].querySelector('svg')).toBeInTheDocument();
    expect(
      screen.getByRole('heading', { level: 2, name: 'Paso 2 de 6: Oferta de plazas' }),
    ).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it('«Anterior» y «Siguiente» al pie; en el primero y el último solo uno', async () => {
    abrir(1);
    expect(screen.queryByRole('link', { name: /^Anterior/ })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('link', { name: 'Siguiente: Oferta de plazas' }));
    expect(screen.getByRole('heading', { level: 2 })).toHaveTextContent('Paso 2 de 6');
    await userEvent.click(
      screen.getByRole('link', { name: 'Anterior: Configuración del proceso' }),
    );
    expect(screen.getByRole('heading', { level: 2 })).toHaveTextContent('Paso 1 de 6');
    await userEvent.click(
      within(screen.getByRole('navigation', { name: 'Pasos del proceso' })).getByRole('link', {
        name: /Huellas/,
      }),
    );
    expect(screen.queryByRole('link', { name: /^Siguiente/ })).not.toBeInTheDocument();
    expect(
      screen.getByRole('link', { name: 'Anterior: Aprobación del padrón' }),
    ).toBeInTheDocument();
  });

  it('un paso completo se puede volver a ver con sus acciones habilitadas', () => {
    abrir(1);
    expect(screen.getByRole('textbox', { name: 'Dato del paso 1' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Guardar' })).toBeEnabled();
    expect(screen.queryByText('Este paso aún no está disponible')).not.toBeInTheDocument();
  });

  it('un paso bloqueado se ve, sus acciones quedan deshabilitadas y dicen el motivo', () => {
    abrir(3);
    expect(
      screen.getByRole('heading', { level: 2, name: 'Paso 3 de 6: Aprobación de la oferta' }),
    ).toBeInTheDocument();
    expect(screen.getByText('Este paso aún no está disponible')).toBeInTheDocument();
    const guardar = screen.getByRole('button', { name: 'Guardar' });
    expect(guardar).toBeDisabled();
    expect(screen.getByRole('textbox', { name: 'Dato del paso 3' })).toBeDisabled();
    const grupo = guardar.closest('fieldset')!;
    expect(grupo).toHaveAccessibleDescription(
      /Se habilita cuando se apruebe la oferta\. Puede revisarlo, pero sus acciones están bloqueadas\./,
    );
  });

  it('sin motivo propio dice que espera al paso anterior', () => {
    abrir(4);
    expect(
      screen.getByText(/Se habilita cuando se complete el paso anterior\./),
    ).toBeInTheDocument();
  });

  it('al cambiar de paso el foco va a su título y se anuncia «Paso N de 6»; al abrir, no', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    abrir(2);
    const titulo = screen.getByRole('heading', { level: 2 });
    expect(titulo).not.toHaveFocus();
    await userEvent.click(screen.getByRole('link', { name: 'Siguiente: Aprobación de la oferta' }));
    expect(screen.getByRole('heading', { level: 2 })).toHaveFocus();
    act(() => vi.advanceTimersByTime(60));
    expect(screen.getByRole('status')).toHaveTextContent('Paso 3 de 6: Aprobación de la oferta');
  });

  it('estilos: barra de 6, 3 y 1 columnas; marca con color sólido y alto del paso por token', () => {
    expect(css).toMatch(/repeat\(6, minmax\(0, 1fr\)\)/);
    expect(css).toMatch(/repeat\(3, minmax\(0, 1fr\)\)/);
    expect(css).toMatch(/grid-template-columns:\s*1fr/);
    expect(css).toMatch(/var\(--verde-solido\)/);
    expect(css).toMatch(/var\(--paso-alto\)/);
    expect(css).toMatch(/\[aria-current='step'\]/);
  });
});
