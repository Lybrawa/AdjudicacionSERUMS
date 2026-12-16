import { Icono } from './Icono';
import estilos from './Buscador.module.css';

interface Props {
  /** Nombre para lectores de pantalla; también se muestra como texto de ejemplo. */
  etiqueta: string;
  valor: string;
  alCambiar: (valor: string) => void;
}

/** Buscador en píldora con lupa, como el prototipo v9 («Buscar código o lugar»). */
export function Buscador({ etiqueta, valor, alCambiar }: Props) {
  return (
    <label className={estilos.buscador}>
      <span className="solo-lector">{etiqueta}</span>
      <Icono nombre="buscar" decorativo />
      <input type="search" value={valor} placeholder={etiqueta} onChange={(e) => alCambiar(e.target.value)} />
    </label>
  );
}
