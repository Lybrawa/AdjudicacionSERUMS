import { useId } from 'react';
import estilos from './Campo.module.css';

interface Props {
  etiqueta: string;
  valor: string;
  opciones: readonly (readonly [valor: string, etiqueta: string])[];
  alCambiar: (valor: string) => void;
}

export function Selector({ etiqueta, valor, opciones, alCambiar }: Props) {
  const id = useId();
  return (
    <div className={estilos.campo}>
      <label htmlFor={id} className={estilos.etiqueta}>{etiqueta}</label>
      <select id={id} className={estilos.control} value={valor} onChange={(e) => alCambiar(e.target.value)}>
        {opciones.map(([valorOpcion, texto]) => <option key={valorOpcion} value={valorOpcion}>{texto}</option>)}
      </select>
    </div>
  );
}
