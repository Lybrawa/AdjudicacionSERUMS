import { Link } from 'react-router';
import estilos from './Migas.module.css';

/** Cada par es [texto, ruta]; el último (la página actual) va sin ruta. */
export type Miga = readonly [string, string?];

/** Migas de pan en una línea dentro de una píldora celeste: «Inicio / Sección» (FR-011). */
export function Migas({ pares }: { pares: readonly Miga[] }) {
  return (
    <nav aria-label="Migas de pan" className={estilos.migas}>
      <ol className={estilos.lista}>
        {pares.map(([texto, ruta], i) => {
          const ultimo = i === pares.length - 1;
          return (
            <li key={`${i}-${texto}`} className={estilos.miga}>
              {ultimo || !ruta ? (
                <span className={estilos.actual} aria-current={ultimo ? 'page' : undefined} title={texto}>
                  {texto}
                </span>
              ) : (
                <Link to={ruta} className={estilos.enlace} title={texto}>
                  {texto}
                </Link>
              )}
            </li>
          );
        })}
      </ol>
    </nav>
  );
}
