import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { axe } from 'vitest-axe';
import { TablaTotales } from '../../src/features/oferta/TablaTotales';

describe('TablaTotales (FR-013)', () => {
  it('cada grupo es una tabla aparte en su pestaña; se ve una a la vez', async () => {
    const { container } = render(
      <TablaTotales
        totales={{
          total: 30,
          por_profesion: { MEDICINA: 20, ENFERMERIA: 10 },
          por_modalidad: { REMUNERADA: 30 },
          por_institucion: { 'DIRESA AYACUCHO': 30 },
        }}
      />,
    );
    expect(screen.getByText('Total de plazas: 30')).toBeInTheDocument();
    expect(screen.getAllByRole('table')).toHaveLength(1);
    expect(screen.getByRole('table', { name: 'Plazas por profesión' })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('tab', { name: 'Por modalidad' }));
    expect(screen.getByRole('table', { name: 'Plazas por modalidad' })).toBeInTheDocument();
    expect(screen.queryByRole('table', { name: 'Plazas por profesión' })).not.toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it('con un solo grupo no muestra pestañas', () => {
    render(<TablaTotales totales={{ total: 5, por_profesion: { MEDICINA: 5 } }} />);
    expect(screen.queryByRole('tablist')).not.toBeInTheDocument();
    expect(screen.getByRole('table', { name: 'Plazas por profesión' })).toBeInTheDocument();
  });
});
