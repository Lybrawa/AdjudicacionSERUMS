import { useId } from 'react';
import { BotonEnlace } from './Boton';
import estilos from './TarjetaFoto.module.css';

interface Props {
  /** Píldora de arriba («Paso 2 de 6»). */
  chip?: string;
  /** Texto grande visible (nombre corto del proceso). */
  titulo: string;
  /** Prefijo solo para lectores («SERUMS »). */
  tituloOculto?: string;
  /** Avance por pasos: barra segmentada con `role="progressbar"`. */
  avance?: { actual: number; total: number; etiqueta: string };
  enlace: { a: string; texto: string };
}

/**
 * Tarjeta con foto del proceso destacado (prototipo v9, T111): chip, nombre grande, barra de
 * avance segmentada y botón blanco. La foto es decorativa y tiene color de respaldo.
 */
export function TarjetaFoto({ chip, titulo, tituloOculto, avance, enlace }: Props) {
  const id = useId();
  return (
    <article className={estilos.foto} aria-labelledby={id}>
      {chip && <span className={estilos.chip}>{chip}</span>}
      <div>
        <h2 id={id} className={estilos.grande}>
          {tituloOculto && (
            <>
              <span className="solo-lector">{tituloOculto.trim()}</span>{' '}
            </>
          )}
          {titulo}
        </h2>
        {avance && (
          <div
            className={estilos.segmentos}
            role="progressbar"
            aria-label={avance.etiqueta}
            aria-valuemin={0}
            aria-valuemax={avance.total}
            aria-valuenow={avance.actual}
            aria-valuetext={`Paso ${avance.actual} de ${avance.total}`}
          >
            {Array.from({ length: avance.total }, (_, i) => (
              <i key={i} data-estado={i + 1 < avance.actual ? 'hecho' : i + 1 === avance.actual ? 'actual' : undefined} />
            ))}
          </div>
        )}
        <BotonEnlace a={enlace.a} variante="claro" icono="siguiente">
          {enlace.texto}
        </BotonEnlace>
      </div>
    </article>
  );
}
