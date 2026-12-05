import { useState, type ReactNode } from 'react';

export interface Columna<T> {
  titulo: string;
  celda: (fila: T) => ReactNode;
}

interface Props<T> {
  titulo: string;
  columnas: Columna<T>[];
  filas: T[];
  clave: (fila: T, i: number) => string;
  tamanoPagina?: number;
  vacio?: string;
}

/** Tabla accesible con encabezados `scope="col"`, título y paginación local. */
export function Tabla<T>({ titulo, columnas, filas, clave, tamanoPagina = 50, vacio = 'No hay datos.' }: Props<T>) {
  const [pagina, setPagina] = useState(1);
  const total = Math.max(1, Math.ceil(filas.length / tamanoPagina));
  const actual = Math.min(pagina, total);
  const visibles = filas.slice((actual - 1) * tamanoPagina, actual * tamanoPagina);

  if (filas.length === 0) return <p>{vacio}</p>;
  return (
    <div>
      <table className="tabla">
        <caption>{titulo}</caption>
        <thead>
          <tr>
            {columnas.map((c) => (
              <th key={c.titulo} scope="col">
                {c.titulo}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {visibles.map((f, i) => (
            <tr key={clave(f, i)}>
              {columnas.map((c) => (
                <td key={c.titulo}>{c.celda(f)}</td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      {total > 1 && (
        <nav className="paginacion" aria-label={`Paginación de ${titulo}`}>
          <button type="button" className="boton" disabled={actual === 1} onClick={() => setPagina(actual - 1)}>
            Anterior
          </button>
          <span aria-live="polite">
            Página {actual} de {total}
          </span>
          <button type="button" className="boton" disabled={actual === total} onClick={() => setPagina(actual + 1)}>
            Siguiente
          </button>
        </nav>
      )}
    </div>
  );
}
