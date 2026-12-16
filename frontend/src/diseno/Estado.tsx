import type { ReactNode } from 'react';
import { Icono } from './Icono';
import { Ilustracion } from './ilustraciones';
import estilos from './Estado.module.css';

interface Props {
  tipo: 'cargando' | 'vacio' | 'error';
  mensaje: string;
  /** Acción para salir del estado: crear, quitar el filtro, reintentar… */
  accion?: ReactNode;
}


/** Estado de una vista o de un bloque: cargando, vacío o error, siempre con texto (FR-004). */
export function Estado({ tipo, mensaje, accion }: Props) {
  const rol = tipo === 'error' ? 'alert' : tipo === 'cargando' ? 'status' : undefined;
  return (
    <div className={estilos.estado} data-tipo={tipo} role={rol} aria-busy={tipo === 'cargando' || undefined}>
      {tipo === 'cargando' ? (
        <span className={estilos.icono}>
          <Icono nombre="reintentar" decorativo tamano="grande" />
        </span>
      ) : (
        <span className={estilos.ilustracion}>
          <Ilustracion nombre={tipo} />
        </span>
      )}
      <p className={estilos.mensaje}>{mensaje}</p>
      {accion}
    </div>
  );
}
