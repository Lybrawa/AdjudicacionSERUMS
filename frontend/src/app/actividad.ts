import { useEffect } from 'react';
import { useQueryClient } from '@tanstack/react-query';

/** Cada cuánto, como mucho, se avisa al servidor que el usuario sigue usando la web. */
export const AVISO_ACTIVIDAD_MS = 5 * 60_000;

const EVENTOS = ['keydown', 'pointerdown', 'input'] as const;

/**
 * Avisa al servidor que hay actividad mientras el usuario escribe o hace clic (RNF-22).
 *
 * El servidor cierra la sesión tras 15 minutos sin peticiones, pero escribir en un formulario largo
 * (la configuración del proceso, por ejemplo) no hace ninguna. Con cada tecla, clic o escritura, si
 * pasaron al menos 5 minutos desde el último aviso, se vuelve a consultar /me, que renueva la sesión.
 * Sin interacción no se envía nada: una sesión de verdad inactiva se sigue cerrando a los 15 minutos,
 * y si ya se cerró, la consulta de /me muestra el aviso de inactividad.
 */
export function useAvisarActividad(intervalo = AVISO_ACTIVIDAD_MS) {
  const qc = useQueryClient();
  useEffect(() => {
    let ultimoAviso = Date.now();
    const alActuar = () => {
      if (Date.now() - ultimoAviso < intervalo) return;
      ultimoAviso = Date.now();
      void qc.invalidateQueries({ queryKey: ['me'] });
    };
    for (const e of EVENTOS) document.addEventListener(e, alActuar, { capture: true, passive: true });
    return () => {
      for (const e of EVENTOS) document.removeEventListener(e, alActuar, { capture: true });
    };
  }, [qc, intervalo]);
}
