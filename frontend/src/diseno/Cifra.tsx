import type { ReactNode } from 'react';
import estilos from './Cifra.module.css';

/**
 * Cifra resaltada en un cuadro celeste, para contar dentro de una frase: «⟦3⟧ de ⟦12⟧ reglas
 * llenas». Úsela donde un número sea lo que la persona busca de un vistazo.
 */
export function Cifra({ children }: { children: ReactNode }) {
  return <span className={estilos.cifra}>{children}</span>;
}
