import { useId, useRef, type KeyboardEvent, type ReactNode } from 'react';
import estilos from './Pestanas.module.css';

interface Props {
  etiqueta: string;
  pestanas: { id: string; titulo: string }[];
  activa: string;
  alCambiar: (id: string) => void;
  /** Contenido del panel de la pestaña activa. */
  children?: ReactNode;
}

/** Pestañas con el patrón de APG: flechas izquierda/derecha, Inicio y Fin; activación automática. */
export function Pestanas({ etiqueta, pestanas, activa, alCambiar, children }: Props) {
  const id = useId();
  const refs = useRef<(HTMLButtonElement | null)[]>([]);
  const i = Math.max(0, pestanas.findIndex((p) => p.id === activa));

  const ir = (n: number) => {
    const j = (n + pestanas.length) % pestanas.length;
    alCambiar(pestanas[j].id);
    refs.current[j]?.focus();
  };
  const alTeclear = (e: KeyboardEvent) => {
    const destino: Record<string, number> = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: pestanas.length - 1 };
    if (e.key in destino) {
      e.preventDefault();
      ir(destino[e.key]);
    }
  };

  return (
    <div className={estilos.pestanas}>
      <div role="tablist" aria-label={etiqueta} className={estilos.lista} onKeyDown={alTeclear}>
        {pestanas.map((p, n) => (
          <button
            key={p.id}
            ref={(el) => {
              refs.current[n] = el;
            }}
            type="button"
            role="tab"
            id={`${id}-${p.id}`}
            aria-selected={n === i}
            aria-controls={`${id}-panel`}
            tabIndex={n === i ? 0 : -1}
            className={estilos.pestana}
            onClick={() => alCambiar(p.id)}
          >
            {p.titulo}
          </button>
        ))}
      </div>
      {/* La clave por pestaña repite la entrada del panel al cambiar (prototipo v9). */}
      <div key={activa} role="tabpanel" id={`${id}-panel`} aria-labelledby={`${id}-${pestanas[i]?.id}`} tabIndex={0} className={estilos.panel}>
        {children}
      </div>
    </div>
  );
}
