import type { components } from '../../api/schema';

export type Incidente = components['schemas']['Incidente'];
export type Aviso = components['schemas']['Aviso'];

export const nombresElemento: Record<string, string> = {
  CONFIGURACION: 'Configuración',
  OFERTA: 'Oferta',
  PADRON: 'Padrón',
};

export const accionesCambio: Record<string, string> = {
  AGREGAR: 'Agregado',
  MODIFICAR: 'Modificado',
  RETIRAR: 'Retirado',
};

export const clavesIntegridad = {
  incidentes: (procesoId: string) => ['procesos', procesoId, 'incidentes'] as const,
  incidente: (id: string) => ['incidentes', id] as const,
  avisos: (todos: boolean) => ['avisos', todos] as const,
};
