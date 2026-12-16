import { useId, type ReactNode } from 'react';
import { Link } from 'react-router';
import estilos from './Tarjeta.module.css';

interface Props {
  titulo?: string;
  /** Superficie de vidrio sobre el fondo (RI-013); en alto contraste es sólida. */
  vidrio?: boolean;
  acciones?: ReactNode;
  /** Insignia de estado junto al título, como en el encabezado de página. */
  insignia?: ReactNode;
  nivel?: 2 | 3;
  children?: ReactNode;
  className?: string;
}

/** Tarjeta de contenido: una sección con nombre cuando tiene título. */
export function Tarjeta({ titulo, vidrio = false, acciones, insignia, nivel = 2, children, className }: Props) {
  const id = useId();
  const Titulo = `h${nivel}` as const;
  return (
    <section
      className={[estilos.tarjeta, className].filter(Boolean).join(' ')}
      data-vidrio={vidrio}
      aria-labelledby={titulo ? id : undefined}
    >
      {(titulo || acciones) && (
        <div className={estilos.cabecera}>
          {titulo && (
            <div className={estilos.linea}>
              <Titulo id={id} className={estilos.titulo}>
                {titulo}
              </Titulo>
              {insignia}
            </div>
          )}
          {acciones && <div className={estilos.acciones}>{acciones}</div>}
        </div>
      )}
      {children}
    </section>
  );
}

export type TonoCifra = 'neutro' | 'error' | 'acento';

interface PropsCifra {
  titulo: string;
  /** `null` cuando la fuente falló: se muestra «No disponible». */
  valor: number | string | null;
  tono: TonoCifra;
  enlace: string;
}

/** Cifra grande del tablero que lleva a su sección (contracts/tableros.md). */
export function TarjetaCifra({ titulo, valor, tono, enlace }: PropsCifra) {
  const texto = valor === null ? 'No disponible' : String(valor);
  return (
    // El nombre accesible sale del texto visible (WCAG 2.5.3): título y luego cifra; el CSS sube la cifra.
    <Link to={enlace} className={estilos.cifra} data-tono={tono}>
      <span className={estilos.etiquetaCifra}>
        {titulo}
        <span className="solo-lector">:</span>
      </span>{' '}
      <span className={estilos.valor} data-sin-valor={valor === null || undefined}>
        {texto}
      </span>
    </Link>
  );
}
