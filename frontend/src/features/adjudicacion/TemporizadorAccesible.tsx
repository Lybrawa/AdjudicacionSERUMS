import { useEffect, useState } from 'react';
import { Insignia } from '../../diseno';

interface Props {
  ahoraServidor: string;
  venceEn?: string;
  activo: boolean;
}

function calcularRestantes(ahoraServidor: string, venceEn?: string): number {
  if (!venceEn) return 0;
  const diff = Math.ceil((new Date(venceEn).getTime() - new Date(ahoraServidor).getTime()) / 1000);
  return Math.max(0, diff);
}

/**
 * Temporizador sincronizado con el reloj oficial del servidor y compatible con lectores
 * de pantalla mediante anuncios aria-live en hitos clave (FR-003, WCAG 2.2 AA).
 */
export function TemporizadorAccesible({ ahoraServidor, venceEn, activo }: Props) {
  const [segundos, setSegundos] = useState<number>(() => calcularRestantes(ahoraServidor, venceEn));

  useEffect(() => {
    const inicial = calcularRestantes(ahoraServidor, venceEn);
    const baseMs = Date.now();
    const id = setInterval(() => {
      const transcurrido = Math.floor((Date.now() - baseMs) / 1000);
      setSegundos(Math.max(0, inicial - transcurrido));
    }, 1000);
    return () => clearInterval(id);
  }, [ahoraServidor, venceEn]);

  if (!activo || !venceEn) {
    return <Insignia texto="Sin turno activo" tono="neutro" />;
  }

  const min = Math.floor(segundos / 60);
  const seg = segundos % 60;
  const formato = `${String(min).padStart(2, '0')}:${String(seg).padStart(2, '0')}`;
  const tono = segundos === 0 ? 'error' : segundos <= 15 ? 'error' : 'info';
  const anuncio =
    segundos === 0
      ? 'Tiempo de turno vencido.'
      : segundos === 60 || segundos === 30 || segundos === 10
        ? `Quedan ${segundos} segundos para confirmar la plaza.`
        : '';

  return (
    <div className="fila-s" aria-label={`Tiempo restante ${formato}`}>
      <Insignia texto={`Tiempo restante: ${formato}`} tono={tono} />
      <span className="solo-lector" role="status" aria-live="polite" aria-atomic="true">
        {anuncio}
      </span>
    </div>
  );
}
