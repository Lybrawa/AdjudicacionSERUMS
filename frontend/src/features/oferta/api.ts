import type { components } from '../../api/schema';

export type OfertaVersion = components['schemas']['OfertaVersion'];
export type Plaza = components['schemas']['Plaza'];
export type Totales = components['schemas']['Totales'];
export type ResultadoCarga = components['schemas']['ResultadoCarga'];
export type ErrorCarga = components['schemas']['ErrorCarga'];

export interface PaginaPlazas {
  total: number;
  elementos: Plaza[];
}

/** Claves de consulta de la oferta, bajo las del proceso para invalidarlas juntas. */
export const clavesOferta = {
  vigente: (procesoId: string) => ['procesos', procesoId, 'oferta'] as const,
  versiones: (procesoId: string) => ['procesos', procesoId, 'oferta', 'versiones'] as const,
  plazas: (procesoId: string, versionId: string, pagina: number) =>
    ['procesos', procesoId, 'oferta', 'plazas', versionId, pagina] as const,
};
