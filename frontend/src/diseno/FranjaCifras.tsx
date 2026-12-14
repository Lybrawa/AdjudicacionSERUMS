import { Link } from 'react-router';
import estilos from './FranjaCifras.module.css';

export type TonoCelda = 'neutro' | 'error' | 'acento' | 'peligro';

export interface CeldaCifra {
  titulo: string;
  /** `undefined` mientras carga; `null` si la fuente falló («No disponible»). */
  valor: number | string | null | undefined;
  tono?: TonoCelda;
  nota?: string;
  enlace?: string;
  textoEnlace?: string;
}

/**
 * Franja de cifras del tablero (prototipo v9, T110): una sola tarjeta de vidrio con celdas
 * separadas por una línea; cada celda tiene su etiqueta, la cifra grande, una nota y un enlace.
 */
export function FranjaCifras({ celdas }: { celdas: CeldaCifra[] }) {
  return (
    <div className={estilos.franja}>
      {celdas.map((c) => {
        const cargando = c.valor === undefined;
        const sinValor = c.valor === null;
        return (
          <div key={c.titulo} className={estilos.celda} data-tono={c.tono ?? 'neutro'}>
            <span className={estilos.etiqueta}>{c.titulo}</span>
            <span className={estilos.cifra} data-sin-valor={sinValor || undefined} aria-busy={cargando || undefined}>
              {cargando ? (
                <>
                  <span aria-hidden="true">—</span>
                  <span className="solo-lector">Cargando</span>
                </>
              ) : sinValor ? (
                'No disponible'
              ) : (
                c.valor
              )}
            </span>
            {c.nota && <span className={estilos.nota}>{c.nota}</span>}
            {c.enlace && c.textoEnlace && (
              <Link to={c.enlace} className={estilos.enlace}>
                {c.textoEnlace}
              </Link>
            )}
          </div>
        );
      })}
    </div>
  );
}
