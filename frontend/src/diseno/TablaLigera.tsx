import type { ReactNode } from 'react';
import estilos from './TablaLigera.module.css';

export interface ColumnaLigera<T> {
  titulo: string;
  celda: (fila: T) => ReactNode;
  numerica?: boolean;
  /** Encabezado solo para lectores de pantalla (columna de acción). */
  tituloOculto?: boolean;
  /** Texto grande (nombre del proceso). */
  principal?: boolean;
}

interface Props<T> {
  /** Nombre de la tabla (caption para lectores de pantalla). */
  titulo: string;
  columnas: ColumnaLigera<T>[];
  filas: readonly T[];
  clave: (fila: T) => string;
  /**
   * Tabla ancha (muchas columnas): su caja se desplaza de lado, con foco de teclado y nombre, para
   * que también se recorra sin ratón (axe `scrollable-region-focusable`).
   */
  desplazable?: boolean;
}

/**
 * Tabla corta del tablero (prototipo v9, T110): cabecera con regla, filas altas y sin fondo, sobre
 * una tarjeta de vidrio. Para listas largas, ordenables o con densidad, use `Tabla`.
 */
export function TablaLigera<T>({ titulo, columnas, filas, clave, desplazable }: Props<T>) {
  const caja = desplazable ? { role: 'region', 'aria-label': titulo, tabIndex: 0 } : {};
  return (
    <div className={estilos.caja} data-desplazable={desplazable || undefined} {...caja}>
      <table className={estilos.tabla}>
        <caption className="solo-lector">{titulo}</caption>
        <thead>
          <tr>
            {columnas.map((c) => (
              <th key={c.titulo} scope="col" data-numerica={c.numerica || undefined}>
                {c.tituloOculto ? <span className="solo-lector">{c.titulo}</span> : c.titulo}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {filas.map((f) => (
            <tr key={clave(f)}>
              {columnas.map((c) => (
                <td key={c.titulo} data-numerica={c.numerica || undefined} data-principal={c.principal || undefined}>
                  {c.celda(f)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
