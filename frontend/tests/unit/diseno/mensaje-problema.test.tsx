import { describe, expect, it } from 'vitest';
import { render, screen, within } from '@testing-library/react';
import { axe } from 'vitest-axe';
import { ErrorApi } from '../../../src/api/cliente';
import { MENSAJES, MensajeProblema, porEstado } from '../../../src/diseno';

const problema = (
  status: number,
  codigo?: string,
  detail?: string,
  extra: Record<string, unknown> = {},
) =>
  new ErrorApi(status, {
    type: 'about:blank',
    title: 'Problema',
    status,
    codigo,
    detail,
    ...extra,
  });

// FR-024: trato de «usted», frases cortas, sin términos técnicos; qué pasó y qué hacer.
const TUTEO = /\b(tú|tu|haz|puedes|intenta|vuelve|espera|revisa|recarga|sube|elige|pide)\b/i;
const TECNICO =
  /\b(HTTP|API|JSON|endpoint|backend|servidor|token|status|null|undefined|exception)\b/i;

describe('MensajeProblema (FR-024)', () => {
  it('cada código conocido dice qué pasó y qué hacer, en «usted» y sin términos técnicos', () => {
    for (const [codigo, { que, hacer }] of Object.entries(MENSAJES)) {
      expect(que, codigo).toMatch(/\.$/);
      expect(hacer, codigo).toMatch(/\.$/);
      expect(`${que} ${hacer}`, codigo).not.toMatch(TUTEO);
      expect(`${que} ${hacer}`, codigo).not.toMatch(TECNICO);
    }
  });

  it('los textos por estado también siguen FR-024', () => {
    for (const s of [400, 403, 404, 409, 412, 413, 422, 429, 500, 503, undefined]) {
      const { que, hacer } = porEstado(s);
      expect(`${que} ${hacer}`, String(s)).not.toMatch(TUTEO);
      expect(`${que} ${hacer}`, String(s)).not.toMatch(TECNICO);
    }
  });

  it('un error con código se anuncia como alerta: qué pasó, detalle, qué hacer y código de referencia', async () => {
    const { container } = render(
      <MensajeProblema
        error={problema(409, 'PROCESO_CONGELADO', 'El proceso 2027-I está congelado.')}
      />,
    );
    const alerta = screen.getByRole('alert');
    expect(within(alerta).getByText(MENSAJES.PROCESO_CONGELADO.que)).toBeInTheDocument();
    expect(alerta).toHaveTextContent('El proceso 2027-I está congelado.');
    expect(alerta).toHaveTextContent(`Qué hacer: ${MENSAJES.PROCESO_CONGELADO.hacer}`);
    expect(alerta).toHaveTextContent('Código de referencia: PROCESO_CONGELADO');
    expect(await axe(container)).toHaveNoViolations();
  });

  it('lista lo que falta cuando el problema lo trae', () => {
    render(
      <MensajeProblema
        error={problema(409, 'PROCESO_INCOMPLETO', 'Faltan elementos', {
          faltantes: ['Falta la oferta aprobada', 'Falta el padrón aprobado'],
        })}
      />,
    );
    expect(screen.getAllByRole('listitem').map((li) => li.textContent)).toEqual([
      'Falta la oferta aprobada',
      'Falta el padrón aprobado',
    ]);
  });

  it('un código sin texto propio se explica por su estado', () => {
    render(<MensajeProblema error={problema(403, 'OTRO_CODIGO', 'No puede ver este proceso.')} />);
    const alerta = screen.getByRole('alert');
    expect(alerta).toHaveTextContent(porEstado(403).que);
    expect(alerta).toHaveTextContent(porEstado(403).hacer);
  });

  it('un error que no es de la API sale como error general y sin código', () => {
    const { container, rerender } = render(<MensajeProblema error={null} />);
    expect(container).toBeEmptyDOMElement();
    rerender(<MensajeProblema error={new Error('Failed to fetch')} />);
    const alerta = screen.getByRole('alert');
    expect(alerta).toHaveTextContent(porEstado(undefined).que);
    expect(alerta).not.toHaveTextContent('Código de referencia');
    expect(alerta).not.toHaveTextContent('Failed to fetch');
    rerender(<MensajeProblema error="sin conexión" />);
    expect(screen.getByRole('alert')).toHaveTextContent('sin conexión');
  });

  it('no repite el detalle cuando es igual al título', () => {
    render(<MensajeProblema error={problema(404, undefined, MENSAJES.NO_ENCONTRADO.que)} />);
    expect(screen.getAllByText(MENSAJES.NO_ENCONTRADO.que)).toHaveLength(1);
  });
});
