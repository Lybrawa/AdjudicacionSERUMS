import { correccionDe } from '../cargas/correccion';
import { useQueries, type UseQueryResult } from '@tanstack/react-query';
import { peticion } from '../../api/cliente';
import { tieneRol, useConsulta, type Usuario } from '../../api/consultas';
import type { components } from '../../api/schema';
import { clavesIntegridad, type Aviso } from '../integridad/api';
import { claves, type EstadoPreparacion, type Proceso } from '../procesos/api';

export type Carga = components['schemas']['Carga'];
export type Reapertura = components['schemas']['Reapertura'];
export type OfertaVersion = components['schemas']['OfertaVersion'];
export type PadronVersion = components['schemas']['PadronVersion'];
export interface AvanceInstitucion {
  institucion_id: string;
  nombre: string;
  cargo: boolean;
  version_id?: string | null;
  total_plazas?: number;
}
interface Pagina<T> {
  total: number;
  elementos: T[];
}

/**
 * Consultas del tablero (R-13): solo endpoints de 001, en paralelo con TanStack Query. Cada una
 * tiene su propio estado, así un bloque que falla no rompe a los demás.
 */

/** Procesos activos: los que aún se preparan o se corrigen. */
export const activos = (ps: readonly Proceso[] = []) => ps.filter((p) => p.estado === 'EN_PREPARACION' || p.estado === 'EN_CORRECCION');

export function useProcesos(habilitado = true) {
  return useConsulta<Proceso[]>(claves.procesos, habilitado ? '/procesos' : null);
}

export function useAvisos(usuario: Usuario) {
  const puede = tieneRol(usuario, 'administrador_funcional', 'aprobador_digep', 'auditor');
  return useConsulta<Aviso[]>(clavesIntegridad.avisos(false), puede ? '/avisos' : null);
}

/** Una consulta por proceso; `combinar` resume todas en un valor con su estado común. */
export function usePorProceso<T, R>(procesos: readonly Proceso[], clave: (id: string) => readonly unknown[], ruta: (id: string) => string, combinar: (datos: T[], ps: readonly Proceso[]) => R, consulta?: Record<string, string | number>) {
  return useQueries({
    queries: procesos.map((p) => ({
      queryKey: clave(p.id),
      queryFn: ({ signal }: { signal: AbortSignal }) => peticion<T>(ruta(p.id), { senal: signal, consulta }),
    })),
    combine: (rs: UseQueryResult<T>[]) => ({
      datos: rs.every((r) => r.isSuccess) ? combinar(rs.map((r) => r.data as T), procesos) : undefined,
      isPending: rs.some((r) => r.isPending),
      error: rs.find((r) => r.error)?.error ?? null,
      refetch: () => Promise.all(rs.map((r) => r.refetch())),
    }),
  });
}

export function usePreparacion(procesos: readonly Proceso[]) {
  return usePorProceso<EstadoPreparacion, Map<string, EstadoPreparacion>>(
    procesos,
    (id) => ['procesos', id, 'preparacion'],
    (id) => `/procesos/${id}/preparacion`,
    (ds, ps) => new Map(ps.map((p, i) => [p.id, ds[i]])),
  );
}

/** Las cargas que esperan un archivo corregido: con errores o rechazadas y aún sin corrección. */
function sinCorregir(cargas: readonly Carga[]): Carga[] {
  return cargas.filter((c) => (c.estado === 'CON_ERRORES' || c.estado === 'RECHAZADA') && !correccionDe(c, cargas));
}

/**
 * Cargas con errores o rechazadas en los procesos activos que nadie ha corregido, y la más
 * reciente: el número del menú lleva a su detalle, donde se sube el archivo corregido.
 */
export function useCargasConErrores(procesos: readonly Proceso[]) {
  const q = usePorProceso<Pagina<Carga>, { total: number; primera?: { proceso: string; carga: string } }>(
    procesos,
    (id) => ['procesos', id, 'cargas', 'por-corregir'],
    (id) => `/procesos/${id}/cargas`,
    (ds, ps) => {
      const pendientes = ds.map((d) => sinCorregir(d.elementos));
      const i = pendientes.findIndex((l) => l.length > 0);
      return {
        total: pendientes.reduce((n, l) => n + l.length, 0),
        primera: i < 0 ? undefined : { proceso: ps[i].id, carga: pendientes[i][0].id },
      };
    },
    // Las 200 más recientes de cada proceso bastan para ver si una carga ya tiene su corrección.
    { pagina: 1, tamano: 200 },
  );
  return { datos: q.datos?.total, primera: q.datos?.primera, isPending: q.isPending, error: q.error, refetch: q.refetch };
}

export interface Pendiente {
  tipo: 'oferta' | 'padron' | 'reapertura';
  proceso: Proceso;
  detalle: string;
}

/** Lo que espera la aprobación DIGEP: ofertas en borrador, padrones y reaperturas pendientes. */
export function usePorAprobar(procesos: readonly Proceso[]) {
  const ofertas = usePorProceso<OfertaVersion[], Pendiente[]>(
    procesos,
    (id) => ['procesos', id, 'oferta', 'versiones'],
    (id) => `/procesos/${id}/oferta/versiones`,
    (ds, ps) => ps.flatMap((p, i) => ds[i].filter((v) => v.estado === 'BORRADOR').map(() => ({ tipo: 'oferta' as const, proceso: p, detalle: 'Oferta de plazas' }))),
  );
  const padrones = usePorProceso<PadronVersion[], Pendiente[]>(
    procesos,
    (id) => ['procesos', id, 'padron', 'versiones'],
    (id) => `/procesos/${id}/padron/versiones`,
    (ds, ps) => ps.flatMap((p, i) => ds[i].filter((v) => v.estado === 'PENDIENTE_APROBACION').map(() => ({ tipo: 'padron' as const, proceso: p, detalle: 'Padrón de postulantes' }))),
  );
  const reaperturas = usePorProceso<Reapertura[], Pendiente[]>(
    procesos,
    (id) => ['procesos', id, 'reaperturas'],
    (id) => `/procesos/${id}/reaperturas`,
    (ds, ps) =>
      ps.flatMap((p, i) =>
        ds[i].filter((r) => r.estado === 'SOLICITADA').map((r) => ({ tipo: 'reapertura' as const, proceso: p, detalle: `Reapertura por la resolución ${r.resolucion_numero ?? ''}`.trim() })),
      ),
  );
  const partes = [ofertas, padrones, reaperturas];
  return {
    datos: partes.every((x) => x.datos) ? partes.flatMap((x) => x.datos!) : undefined,
    isPending: partes.some((x) => x.isPending),
    error: partes.find((x) => x.error)?.error ?? null,
    refetch: () => Promise.all(partes.map((x) => x.refetch())),
  };
}

/** Avance de la oferta de la institución en cada proceso (el servidor filtra su institución). */
export function useOfertaInstitucion(procesos: readonly Proceso[]) {
  return usePorProceso<AvanceInstitucion[], { proceso: Proceso; avance?: AvanceInstitucion }[]>(
    procesos,
    (id) => ['procesos', id, 'oferta', 'instituciones'],
    (id) => `/procesos/${id}/oferta/instituciones`,
    (ds, ps) => ps.map((p, i) => ({ proceso: p, avance: ds[i][0] })),
  );
}
