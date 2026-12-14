import { Icono } from './Icono';
import estilos from './AvisoPrototipo.module.css';

export const TEXTO_AVISO_PROTOTIPO = 'Prototipo académico: no es un servicio oficial del Estado';

/** Aviso fijo de toda pantalla (FR-006, RI-002): el sistema no usa marcas del Estado. */
export function AvisoPrototipo() {
  return (
    <p className={estilos.aviso}>
      <Icono nombre="info" decorativo />
      <span>{TEXTO_AVISO_PROTOTIPO}</span>
    </p>
  );
}
