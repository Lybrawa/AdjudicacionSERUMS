import type { ReactNode } from 'react';
import { Boton, Estado, Tarjeta } from '../../diseno';
import estilos from './Tablero.module.css';

interface Fuente<T> {
  datos: T | undefined;
  isPending: boolean;
  error: unknown;
  refetch: () => unknown;
}

interface Props<T> {
  titulo: string;
  fuente: Fuente<T>;
  /** Mensaje cuando no hay nada que mostrar. */
  vacio: string;
  esVacio?: (datos: T) => boolean;
  acciones?: ReactNode;
  children: (datos: T) => ReactNode;
}

/** Bloque del tablero con sus propios estados de carga, vacío y error (FR-012). */
export function Bloque<T>({ titulo, fuente, vacio, esVacio, acciones, children }: Props<T>) {
  let cuerpo: ReactNode;
  if (fuente.error) {
    cuerpo = (
      <Estado
        tipo="error"
        mensaje="No disponible: no se pudo consultar esta información."
        accion={
          <Boton variante="secundario" icono="reintentar" onClick={() => void fuente.refetch()}>
            Reintentar
          </Boton>
        }
      />
    );
  } else if (fuente.isPending || fuente.datos === undefined) {
    cuerpo = <Estado tipo="cargando" mensaje={`Cargando ${titulo.toLowerCase()}…`} />;
  } else if (esVacio?.(fuente.datos)) {
    cuerpo = <Estado tipo="vacio" mensaje={vacio} />;
  } else {
    cuerpo = children(fuente.datos);
  }
  return (
    <Tarjeta titulo={titulo} vidrio acciones={acciones} className={estilos.mis}>
      {cuerpo}
    </Tarjeta>
  );
}

/** Adapta una consulta de TanStack Query a la forma de `Fuente`. */
export function fuenteDe<T>(q: { data: T | undefined; isPending: boolean; error: unknown; refetch: () => unknown }): Fuente<T> {
  return { datos: q.data, isPending: q.isPending, error: q.error, refetch: q.refetch };
}
