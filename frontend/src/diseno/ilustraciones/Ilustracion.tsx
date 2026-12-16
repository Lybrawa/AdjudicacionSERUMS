import estilos from './Ilustracion.module.css';

/*
 * Ilustraciones propias de línea (T094, FR-026, FR-027): la cordillera del logo SIGAP con un
 * detalle por estado. Toman el color del tema con currentColor, son decorativas y reservan su
 * espacio con aspect-ratio (T096), así no hay salto ni ícono roto: son SVG en línea, no archivos.
 */
export type NombreIlustracion = 'vacio' | 'error';

export function Ilustracion({ nombre }: { nombre: NombreIlustracion }) {
  return (
    <svg className={estilos.ilustracion} data-nombre={nombre} viewBox="0 0 96 64" aria-hidden="true" focusable="false">
      <path className={estilos.suelo} d="M8 56h80" />
      <path d="M12 56 34 26l11 14 9-11 30 27" />
      {nombre === 'vacio' ? (
        <>
          {/* Una bandeja vacía al pie de la cordillera. */}
          <path d="M30 44h36l-4 12H34z" />
          <path className={estilos.suave} d="M40 50h16" />
          <circle cx="72" cy="16" r="5" />
        </>
      ) : (
        <>
          {/* Un círculo con un cruce donde iría el sol. */}
          <circle cx="72" cy="17" r="10" />
          <path d="m67 12 10 10m0-10-10 10" />
        </>
      )}
    </svg>
  );
}
