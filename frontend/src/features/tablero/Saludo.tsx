import { useId, type ReactNode } from 'react';
import estilos from './Tablero.module.css';

interface Props {
  titulo: string;
  fecha?: string;
  intro?: ReactNode;
  accion?: ReactNode;
}

/** Saludo grande del tablero con su resumen y, si la hay, la acción principal (prototipo v9). */
export function Saludo({ titulo, fecha, intro, accion }: Props) {
  const id = useId();
  return (
    <section className={estilos.hola} aria-labelledby={id}>
      <div>
        {fecha && <p className={estilos.fecha}>{fecha}</p>}
        <h1 id={id} className={estilos.saludo}>
          {titulo}
        </h1>
        {intro && <p className={estilos.intro}>{intro}</p>}
      </div>
      {accion}
    </section>
  );
}
