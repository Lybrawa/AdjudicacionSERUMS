import type { components } from '../../api/schema';

export type Proceso = components['schemas']['Proceso'];
export type ClaveRegla = components['schemas']['ClaveRegla'];
export type Regla = components['schemas']['Regla'];
export type Hito = components['schemas']['Hito'];
export type HitoCatalogo = components['schemas']['HitoCatalogo'];
export type ConfiguracionEntrada = components['schemas']['ConfiguracionEntrada'];
export type Configuracion = components['schemas']['Configuracion'];
export interface EstadoPreparacion {
  puede_cerrarse: boolean;
  faltantes: string[];
}

/** Claves de consulta compartidas para invalidar tras cada cambio. */
export const claves = {
  procesos: ['procesos'] as const,
  proceso: (id: string) => ['procesos', id] as const,
  clavesRegla: ['claves-regla'] as const,
  hitosCronograma: ['hitos-cronograma'] as const,
};

/** Etapas del cronograma, en orden, con su título (RN-048). Los hitos vienen de GET /hitos-cronograma. */
export const ETAPAS: readonly (readonly [HitoCatalogo['etapa'], string])[] = [
  ['CONVOCATORIA', 'Convocatoria'],
  ['INSCRIPCION', 'Inscripción'],
  ['ADJUDICACION_REMUNERADA', 'Adjudicación de plazas remuneradas'],
  ['ADJUDICACION_EQUIVALENTE', 'Adjudicación de plazas equivalentes'],
  ['INICIO_E_INDUCCION', 'Inicio e inducción (opcional)'],
];

const formatoFecha = new Intl.DateTimeFormat('es-PE', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'America/Lima' });

export function fechaHora(iso: string | undefined): string {
  return iso ? formatoFecha.format(new Date(iso)) : '';
}
