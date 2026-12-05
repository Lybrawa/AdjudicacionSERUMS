import type { components } from '../../api/schema';

export type PadronVersion = components['schemas']['PadronVersion'];
export type DiferenciaPadron = components['schemas']['DiferenciaPadron'];
export type Carga = components['schemas']['Carga'];

export interface Comparacion {
  coinciden: boolean;
  huella_carga_a?: string;
  huella_carga_b?: string;
  total: number;
  elementos: DiferenciaPadron[];
}

/** Claves de consulta del padrón, bajo las del proceso para invalidarlas juntas. */
export const clavesPadron = {
  versiones: (procesoId: string) => ['procesos', procesoId, 'padron', 'versiones'] as const,
  comparacion: (procesoId: string, versionId: string, pagina: number) =>
    ['procesos', procesoId, 'padron', 'comparacion', versionId, pagina] as const,
};

export const SHA256 = /^[0-9a-f]{64}$/;
