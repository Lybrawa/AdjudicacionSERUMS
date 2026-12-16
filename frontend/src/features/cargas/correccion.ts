import type { components } from '../../api/schema';

type Carga = components['schemas']['Carga'];

/** Estados de una carga cuyo archivo no tuvo errores: aceptada, y luego aprobada o no aprobada. */
export const SIN_ERRORES: readonly Carga['estado'][] = ['ACEPTADA', 'APROBADA', 'NO_APROBADA'];
/** Los que cuentan como corrección: sin errores y no rechazados por el aprobador. */
export const CORRIGEN: readonly Carga['estado'][] = ['ACEPTADA', 'APROBADA'];

/**
 * Carga sin errores, más nueva, que corrige esta: mismo tipo, misma institución y misma reapertura.
 * En el padrón, además, de la misma persona: la carga de otro administrador es la segunda copia
 * (RN-025), no una corrección. Si existe, ya no se ofrece subir otro archivo corregido.
 */
export function correccionDe(c: Carga, otras: readonly Carga[]): Carga | undefined {
  return otras.find(
    (o) =>
      o.id !== c.id &&
      CORRIGEN.includes(o.estado) &&
      o.tipo === c.tipo &&
      (o.institucion_id ?? null) === (c.institucion_id ?? null) &&
      (o.reapertura_id ?? null) === (c.reapertura_id ?? null) &&
      (c.tipo !== 'PADRON' || o.subido_por === c.subido_por) &&
      o.subido_en > c.subido_en,
  );
}

