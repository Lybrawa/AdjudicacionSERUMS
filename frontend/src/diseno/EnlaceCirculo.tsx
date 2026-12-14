import { Link } from 'react-router';
import { Icono, type NombreIcono } from './Icono';
import estilos from './EnlaceCirculo.module.css';

interface Props {
  a: string;
  /** Nombre accesible: dice adónde lleva («Abrir el proceso 2027-I»). */
  etiqueta: string;
  icono?: NombreIcono;
}

/** Enlace redondo con flecha, para abrir una fila de tabla (prototipo v9, T110). */
export function EnlaceCirculo({ a, etiqueta, icono = 'siguiente' }: Props) {
  return (
    <Link to={a} className={estilos.circulo} aria-label={etiqueta} title={etiqueta}>
      <Icono nombre={icono} decorativo />
    </Link>
  );
}
