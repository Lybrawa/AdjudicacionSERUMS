import type { Rol, Usuario } from '../api/consultas';
import type { NombreIcono } from '../diseno';

export type ClaveSeccion = 'inicio' | 'procesos' | 'oferta' | 'padron' | 'merito' | 'sala' | 'control' | 'cargas' | 'correcciones' | 'avisos' | 'auditoria';

export interface Seccion {
  clave: ClaveSeccion;
  nombre: string;
  icono: NombreIcono;
  ruta: string;
  /** Roles que la usan (FR-010, US2-6); el servidor sigue aplicando los permisos. */
  roles: readonly string[];
  /** Subruta de la sección dentro de un proceso (`/procesos/:id/<ancla>`), para las secciones por proceso. */
  ancla?: string;
}

const ADMIN: Rol = 'administrador_funcional';
const DIGEP: Rol = 'aprobador_digep';
const INSTITUCION: Rol = 'institucion_ofertante';
const AUDITOR: Rol = 'auditor';
const REVISOR = 'revisor';
const POSTULANTE = 'postulante';
const COMITE = 'comite_central';
const VEEDOR = 'veedor';
const CONDUCTOR = 'conductor_sala';
const REGISTRADOR = 'registrador';
const COORDINADOR = 'coordinador_regional';

/** Secciones de la barra lateral (data-model.md, «Sección de navegación»), en su orden. */
export const SECCIONES: readonly Seccion[] = [
  { clave: 'inicio', nombre: 'Inicio', icono: 'inicio', ruta: '/tablero', roles: [ADMIN, DIGEP, INSTITUCION, AUDITOR, REVISOR, POSTULANTE, COMITE, VEEDOR, CONDUCTOR, REGISTRADOR, COORDINADOR] },
  { clave: 'procesos', nombre: 'Procesos', icono: 'procesos', ruta: '/procesos', roles: [ADMIN, DIGEP, AUDITOR, COMITE, VEEDOR] },
  { clave: 'oferta', nombre: 'Oferta de plazas', icono: 'oferta', ruta: '/oferta', roles: [ADMIN, DIGEP, INSTITUCION], ancla: 'paso/2' },
  { clave: 'padron', nombre: 'Padrón', icono: 'padron', ruta: '/padron', roles: [ADMIN, DIGEP], ancla: 'paso/4' },
  { clave: 'merito', nombre: 'Orden de mérito', icono: 'procesos', ruta: '/merito', roles: [POSTULANTE, COMITE, VEEDOR] },
  { clave: 'sala', nombre: 'Sala de adjudicación', icono: 'oferta', ruta: '/mi-sala', roles: [POSTULANTE, CONDUCTOR, REGISTRADOR] },
  { clave: 'control', nombre: 'Control posterior', icono: 'correcciones', ruta: '/control-posterior', roles: [COMITE, COORDINADOR] },
  { clave: 'cargas', nombre: 'Cargas', icono: 'cargas', ruta: '/cargas', roles: [ADMIN, INSTITUCION], ancla: 'archivos' },
  { clave: 'correcciones', nombre: 'Correcciones', icono: 'correcciones', ruta: '/correcciones', roles: [ADMIN, DIGEP], ancla: 'correccion' },
  { clave: 'avisos', nombre: 'Avisos de integridad', icono: 'avisos', ruta: '/avisos', roles: [ADMIN, DIGEP, AUDITOR] },
  { clave: 'auditoria', nombre: 'Auditoría', icono: 'auditoria', ruta: '/auditoria', roles: [ADMIN, DIGEP, AUDITOR], ancla: 'auditoria' },
];

/** Secciones que ve un usuario según sus roles. */
export function seccionesDe(usuario: Pick<Usuario, 'roles'>): Seccion[] {
  return SECCIONES.filter((s) => usuario.roles.some((r) => s.roles.includes(r)));
}

/** Sección a la que pertenece una ruta (la de un proceso cuelga de «Procesos»). */
export function seccionDeRuta(ruta: string): Seccion | undefined {
  if (ruta.startsWith('/salas/')) return SECCIONES.find((s) => s.clave === 'sala');
  if (/^\/procesos\/[^/]+\/merito$/.test(ruta)) return SECCIONES.find((s) => s.clave === 'merito');
  return [...SECCIONES].reverse().find((s) => ruta === s.ruta || ruta.startsWith(`${s.ruta}/`));
}

export const NOMBRES_ROL: Record<string, string> = {
  administrador_funcional: 'Administrador funcional',
  aprobador_digep: 'Aprobador DIGEP',
  institucion_ofertante: 'Institución ofertante',
  auditor: 'Auditor (solo lectura)',
  revisor: 'Revisor documental',
  postulante: 'Postulante',
  comite_central: 'Comité Central',
  veedor: 'Veedor (solo lectura)',
  conductor_sala: 'Conductor de sala',
  registrador: 'Registrador (contingencia)',
  coordinador_regional: 'Coordinador regional',
};

/** Orden de los roles para elegir el tablero cuando el usuario tiene varios (FR-012). */
export const ORDEN_ROLES: readonly Rol[] = [DIGEP, ADMIN, INSTITUCION, AUDITOR];

export function rolPrincipal(usuario: Pick<Usuario, 'roles'>): Rol | undefined {
  return ORDEN_ROLES.find((r) => usuario.roles.includes(r));
}
