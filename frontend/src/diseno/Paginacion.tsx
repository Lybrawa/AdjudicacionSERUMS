import { Boton } from './Boton';
import estilos from './Paginacion.module.css';

interface Props {
  pagina: number;
  total: number;
  alCambiar: (pagina: number) => void;
  /** Nombre del bloque; distinto cuando hay varias paginaciones en la página. */
  etiqueta?: string;
}

/** Paginación con la página actual anunciada; con una sola página no se muestra. */
export function Paginacion({ pagina, total, alCambiar, etiqueta = 'Paginación' }: Props) {
  if (total <= 1) return null;
  return (
    <nav aria-label={etiqueta} className={estilos.paginacion}>
      <Boton variante="secundario" icono="anterior" disabled={pagina <= 1} onClick={() => alCambiar(pagina - 1)}>
        Anterior
      </Boton>
      <span aria-live="polite" className={estilos.pagina}>
        Página {pagina} de {total}
      </span>
      <Boton variante="secundario" disabled={pagina >= total} onClick={() => alCambiar(pagina + 1)}>
        Siguiente
      </Boton>
    </nav>
  );
}
