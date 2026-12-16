import { useEffect, useRef, useState } from 'react';
import estilos from './FondoVideo.module.css';
import { usePreferencias, useMedio } from './preferencias';

interface Props {
  /** Qué bucle mostrar: el del acceso o el de las páginas del personal. */
  escena: 'acceso' | 'personal';
}

const POSTER: Record<Props['escena'], string> = { acceso: '-1920.webp', personal: '.webp' };

/**
 * Fondo en video del prototipo v9 (T093, FR-003a): un bucle por tema sobre la foto fija, que queda
 * de póster. Va en el armazón, así que el mismo video sigue entre rutas sin reiniciarse. No hay
 * video en alto contraste; se detiene con «Pausar fondo» o si el sistema pide menos movimiento.
 */
export function FondoVideo({ escena }: Props) {
  const { tema, pausaFondo } = usePreferencias();
  const menosMovimiento = useMedio('(prefers-reduced-motion: reduce)');
  const video = useRef<HTMLVideoElement>(null);
  const quieto = pausaFondo || menosMovimiento;
  const nombre = tema === 'oscuro' ? 'noche' : 'dia';
  const src = `/medios/${escena}-${nombre}.mp4`;
  // Si el video no carga, se quita: queda la foto fija o el color --respaldo-fondo del armazón.
  const [fallido, setFallido] = useState<string | null>(null);

  useEffect(() => {
    const v = video.current;
    if (!v) return;
    if (quieto) v.pause();
    else v.play().catch(() => {});
  }, [quieto, nombre]);

  if (tema === 'alto' || fallido === src) return null;
  return (
    <video
      ref={video}
      className={estilos.video}
      src={src}
      poster={`/medios/${escena}-${nombre}${POSTER[escena]}`}
      muted
      loop
      playsInline
      autoPlay={!quieto}
      preload="auto"
      aria-hidden="true"
      tabIndex={-1}
      onError={() => setFallido(src)}
    />
  );
}
