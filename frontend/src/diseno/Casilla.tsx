import estilos from './Casilla.module.css';

interface Props {
  etiqueta: string;
  marcada: boolean;
  alCambiar: (marcada: boolean) => void;
  deshabilitada?: boolean;
  nombre?: string;
}

/** Casilla nativa con estilo; toda la fila es el área táctil de 44 px (FR-019). */
export function Casilla({ etiqueta, marcada, alCambiar, deshabilitada, nombre }: Props) {
  return (
    <label className={estilos.casilla} data-deshabilitada={deshabilitada || undefined}>
      <input
        type="checkbox"
        className={estilos.control}
        checked={marcada}
        disabled={deshabilitada}
        name={nombre}
        onChange={(e) => alCambiar(e.target.checked)}
      />
      <span>{etiqueta}</span>
    </label>
  );
}
