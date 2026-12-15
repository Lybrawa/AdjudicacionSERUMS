import { useId } from 'react';
import { Boton } from './Boton';
import { cifra } from './formato';
import { TAMANOS_PAGINA, type PorPagina } from './preferencias';
import estilos from './Paginacion.module.css';

interface Props {
  /** Página actual, desde 1. */
  pagina: number;
  /** Total de filas (no de páginas). */
  total: number;
  porPagina: number;
  alCambiar: (pagina: number) => void;
  /** Sin él no se ofrece elegir 25, 50 o 100 filas (por ejemplo, si el servidor fija el tamaño). */
  alCambiarTamano?: (porPagina: PorPagina) => void;
  /** Nombre del bloque; distinto cuando hay varias paginaciones en la página. */
  etiqueta?: string;
}

/**
 * Paginación (FR-021a): «Filas 26 a 50 de 15 000», primera, anterior, siguiente y última página
 * con nombre accesible, y el selector de 25, 50 o 100 filas. Con una sola página y sin selector no
 * se muestra.
 */
export function Paginacion({ pagina, total, porPagina, alCambiar, alCambiarTamano, etiqueta = 'Paginación' }: Props) {
  const idTamano = useId();
  const paginas = Math.max(1, Math.ceil(total / porPagina));
  if (paginas <= 1 && !alCambiarTamano) return null;
  const actual = Math.min(Math.max(1, pagina), paginas);
  const desde = total === 0 ? 0 : (actual - 1) * porPagina + 1;
  const hasta = Math.min(total, actual * porPagina);
  const alInicio = actual <= 1;
  const alFinal = actual >= paginas;
  return (
    <nav aria-label={etiqueta} className={estilos.paginacion}>
      <p aria-live="polite" className={estilos.rango}>
        Filas {cifra(desde)} a {cifra(hasta)} de {cifra(total)}
      </p>
      {alCambiarTamano && (
        <div className={estilos.tamano}>
          <label htmlFor={idTamano}>Filas por página</label>
          <select id={idTamano} value={porPagina} onChange={(e) => alCambiarTamano(Number(e.target.value) as PorPagina)}>
            {TAMANOS_PAGINA.map((t) => (
              <option key={t} value={t}>
                {t}
              </option>
            ))}
          </select>
        </div>
      )}
      <div className={estilos.botones}>
        <Boton variante="secundario" icono="primera" etiqueta="Primera página" disabled={alInicio} onClick={() => alCambiar(1)} />
        <Boton variante="secundario" icono="anterior" etiqueta="Página anterior" disabled={alInicio} onClick={() => alCambiar(actual - 1)} />
        <span className={estilos.pagina}>
          Página {cifra(actual)} de {cifra(paginas)}
        </span>
        <Boton variante="secundario" icono="siguiente" etiqueta="Página siguiente" disabled={alFinal} onClick={() => alCambiar(actual + 1)} />
        <Boton variante="secundario" icono="ultima" etiqueta="Última página" disabled={alFinal} onClick={() => alCambiar(paginas)} />
      </div>
    </nav>
  );
}
