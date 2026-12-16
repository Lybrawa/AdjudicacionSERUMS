import type { ReactNode } from 'react';
import estilos from './EncabezadoPagina.module.css';

interface Props {
  titulo: ReactNode;
  /** Insignia de estado junto al título («Pendiente», «Aprobada»…). */
  insignia?: ReactNode;
  /** Frase bajo el título, en gris. */
  detalle?: ReactNode;
  /** Controles a la derecha: «Cómoda / Compacta», «Nuevo proceso»… */
  acciones?: ReactNode;
}

/**
 * Encabezado de página como el prototipo v9: título grande y frase a la izquierda; acciones a la
 * derecha. Lo usan la lista de procesos y las secciones por proceso, para que se vean iguales.
 */
export function EncabezadoPagina({ titulo, insignia, detalle, acciones }: Props) {
  return (
    <div className={estilos.encabezado}>
      <div className={estilos.cabeza}>
        {insignia ? (
          <div className={estilos.linea}>
            <h1 className={estilos.titulo}>{titulo}</h1>
            {insignia}
          </div>
        ) : (
          <h1 className={estilos.titulo}>{titulo}</h1>
        )}
        {detalle && <p className={estilos.detalle}>{detalle}</p>}
      </div>
      {acciones && <div className={estilos.acciones}>{acciones}</div>}
    </div>
  );
}
