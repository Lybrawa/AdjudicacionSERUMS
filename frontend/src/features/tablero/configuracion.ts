import type { Rol, Usuario } from '../../api/consultas';
import type { TonoCifra } from '../../diseno';

/** Cifra del tablero (data-model.md, «Tablero por rol»). */
export interface ConfigCifra {
  titulo: string;
  tono: TonoCifra;
  enlace: string;
  /** Endpoint de 001 del que sale (R-13). */
  fuente: string;
}

export interface ConfigTablero {
  rol: Rol;
  cifras: readonly ConfigCifra[];
  bloques: readonly string[];
}

/** Configuración fija por rol (contracts/tableros.md). */
export const TABLEROS: Record<Rol, ConfigTablero> = {
  administrador_funcional: {
    rol: 'administrador_funcional',
    cifras: [
      { titulo: 'Procesos en preparación', tono: 'neutro', enlace: '/procesos', fuente: 'GET /procesos' },
      { titulo: 'Cargas con errores', tono: 'error', enlace: '/cargas', fuente: 'GET /procesos/{id}/cargas' },
      { titulo: 'Esperan aprobación DIGEP', tono: 'acento', enlace: '/oferta', fuente: 'GET /procesos/{id}/oferta/versiones, /padron/versiones' },
    ],
    bloques: ['Proceso destacado', 'Mis procesos'],
  },
  aprobador_digep: { rol: 'aprobador_digep', cifras: [], bloques: ['Por aprobar', 'Avisos de integridad'] },
  institucion_ofertante: { rol: 'institucion_ofertante', cifras: [], bloques: ['Su oferta en cada proceso'] },
  auditor: { rol: 'auditor', cifras: [], bloques: ['Avisos de integridad', 'Auditoría'] },
};

/** Saludo por la hora local: «Buenos días» hasta las 12:00, «Buenas tardes» hasta las 19:00. */
export function saludo(ahora = new Date()): string {
  const h = ahora.getHours();
  if (h < 12) return 'Buenos días';
  if (h < 19) return 'Buenas tardes';
  return 'Buenas noches';
}

export function nombreCorto(u: Pick<Usuario, 'usuario' | 'nombre'>): string {
  return (u.nombre ?? u.usuario).split(/\s+/)[0]!;
}

const formatoFecha = new Intl.DateTimeFormat('es-PE', { weekday: 'long', day: 'numeric', month: 'long', timeZone: 'America/Lima' });

export function fechaLarga(ahora = new Date()): string {
  const t = formatoFecha.format(ahora);
  return t.charAt(0).toUpperCase() + t.slice(1);
}

/** Pasos de la preparación de un proceso (configuración, cronograma, oferta, padrón, revisión, cierre). */
export const PASOS_PREPARACION = 6;

export function pasoActual(faltantes: number): number {
  return Math.min(PASOS_PREPARACION, Math.max(1, PASOS_PREPARACION - faltantes + 1));
}
