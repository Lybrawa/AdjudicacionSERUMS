import { expect } from 'vitest';
import { render } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import type { ReactNode } from 'react';

/**
 * Estados visuales de FR-004 que cada componente define en su CSS: puntero encima, foco, activo y
 * deshabilitado. El reposo es la regla base y «cargando» se prueba con aria-busy en cada componente.
 */
export function tieneEstados(
  css: string,
  estados: string[] = [':hover', ':focus-visible', ':active', ':disabled'],
) {
  for (const e of estados) expect(css, `falta el estado ${e}`).toContain(e);
}

/** Renderiza dentro de un enrutador en memoria (para enlaces). */
export function conRutas(ui: ReactNode, ruta = '/') {
  return render(<MemoryRouter initialEntries={[ruta]}>{ui}</MemoryRouter>);
}
