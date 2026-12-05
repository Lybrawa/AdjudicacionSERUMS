import type { components } from '../../api/schema';

export type Resolucion = components['schemas']['Resolucion'];
export type ResolucionEntrada = components['schemas']['ResolucionEntrada'];
export type Reapertura = components['schemas']['Reapertura'];
export type InformeCambios = components['schemas']['InformeCambios'];
export type CambioAlcance = components['schemas']['CambioAlcance'];
export type Elemento = CambioAlcance['elemento'];

export const clavesCorreccion = {
  resoluciones: (procesoId: string) => ['procesos', procesoId, 'resoluciones'] as const,
  reaperturas: (procesoId: string) => ['procesos', procesoId, 'reaperturas'] as const,
  informe: (reaperturaId: string) => ['reaperturas', reaperturaId, 'informe'] as const,
};

/** Formato de la clave de cada elemento (data-model.md), como guía al escribir el alcance. */
export const guiaClave: Record<Elemento, string> = {
  CONFIGURACION: 'regla:tiempo_turno_segundos o hito:INSCRIPCION',
  OFERTA: 'RENIPRESS|PROFESION|MODALIDAD, p. ej. 00003372|MEDICINA|REMUNERADA',
  PADRON: 'DOCUMENTO|PROFESION, p. ej. 90000001|MEDICINA',
};

const formatos: Record<Elemento, RegExp> = {
  CONFIGURACION: /^(regla:[a-z][a-z0-9_]*|hito:[A-Z][A-Z0-9_]*)$/,
  OFERTA: /^[0-9]{8}\|[A-Z][A-Z0-9_]*\|(REMUNERADA|EQUIVALENTE)$/,
  PADRON: /^[A-Za-z0-9]{8,12}\|[A-Z][A-Z0-9_]*$/,
};

/** Indica si la clave tiene el formato de su elemento (la API vuelve a validarlo, RN-036). */
export function claveValida(c: CambioAlcance): boolean {
  return formatos[c.elemento].test(c.clave.trim());
}

/** Tamaño máximo del PDF de una resolución o de una cancelación. */
export const TAMANO_MAXIMO_PDF = 10 * 1024 * 1024;
