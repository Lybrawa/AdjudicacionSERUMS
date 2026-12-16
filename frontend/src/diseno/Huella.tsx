import estilos from './Huella.module.css';

interface Props {
  /** Qué se resume, p. ej. «Huella SHA-256 del archivo». */
  etiqueta: string;
  valor: string;
}

/** Huella SHA-256 en un recuadro celeste claro, como las cifras. */
export function Huella({ etiqueta, valor }: Props) {
  return (
    <p className={estilos.huella}>
      <span>{etiqueta}</span>
      <code className={estilos.valor}>{valor}</code>
    </p>
  );
}
