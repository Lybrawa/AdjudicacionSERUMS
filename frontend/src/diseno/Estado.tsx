import type { ReactNode } from 'react';
import { Icono } from './Icono';
import estilos from './Estado.module.css';

interface Props {
  tipo: 'cargando' | 'vacio' | 'error';
  mensaje: string;
  /** Acción para salir del estado: crear, quitar el filtro, reintentar… */
  accion?: ReactNode;
}

const ICONO = { cargando: 'reintentar', vacio: 'vacio', error: 'alerta' } as const;

/** Estado de una vista o de un bloque: cargando, vacío o error, siempre con texto (FR-004). */
export function Estado({ tipo, mensaje, accion }: Props) {
  const rol = tipo === 'error' ? 'alert' : tipo === 'cargando' ? 'status' : undefined;
  return (
    <div className={estilos.estado} data-tipo={tipo} role={rol} aria-busy={tipo === 'cargando' || undefined}>
      <span className={estilos.ilustracion}>
        <Icono nombre={ICONO[tipo]} decorativo tamano="grande" />
      </span>
      <p className={estilos.mensaje}>{mensaje}</p>
      {accion}
    </div>
  );
}
