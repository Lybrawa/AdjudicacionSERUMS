import { useState } from 'react';
import { ErrorApi } from '../../api/cliente';
import { useConsulta } from '../../api/consultas';
import type { Paso } from '../../diseno';
import { clavesOferta, type OfertaVersion } from '../oferta/api';
import { clavesPadron, type PadronVersion } from '../padron/api';
import { claves, type Configuracion, type Proceso } from './api';

/** Los seis pasos de la preparación (FR-023a), en orden. */
export const TITULOS_PASOS = [
  'Configuración del proceso',
  'Oferta de plazas',
  'Aprobación de la oferta',
  'Padrón de postulantes',
  'Aprobación del padrón',
  'Huellas de integridad',
] as const;

export const rutaPaso = (procesoId: string, n: number) => `/procesos/${procesoId}/paso/${n}`;

const sinDatos = (e: unknown) => e instanceof ErrorApi && e.status === 404;

/**
 * Qué pasos están hechos, leído de lo que ya guarda 001: configuración completa, oferta cargada,
 * oferta aprobada, padrón con sus dos cargas, padrón aprobado y proceso cerrado. Los pasos solo
 * ordenan la pantalla: no cambian reglas ni permisos (los sigue aplicando el servidor).
 */
export function hechos(proceso: Proceso, config?: Configuracion | null, oferta?: OfertaVersion | null, padron?: readonly PadronVersion[]): boolean[] {
  if (proceso.estado !== 'EN_PREPARACION') return TITULOS_PASOS.map(() => true);
  const estados = new Set((padron ?? []).map((v) => v.estado));
  const padronAprobado = estados.has('APROBADO');
  return [
    !!config?.completa,
    !!oferta && oferta.estado !== 'DEVUELTA',
    oferta?.estado === 'APROBADA',
    padronAprobado || estados.has('PENDIENTE_APROBACION'),
    padronAprobado,
    false,
  ];
}

/** Pasos con su estado: los hechos antes del primero pendiente, ese en curso y los demás bloqueados. */
export function armarPasos(procesoId: string, listos: readonly boolean[]): { pasos: Paso[]; enCurso: number } {
  const primero = listos.findIndex((h) => !h);
  const enCurso = primero < 0 ? TITULOS_PASOS.length - 1 : primero;
  const pasos = TITULOS_PASOS.map((titulo, i): Paso => {
    const ruta = rutaPaso(procesoId, i + 1);
    if (primero < 0 || i < primero) return { titulo, estado: 'completo', ruta };
    if (i === primero) return { titulo, estado: 'actual', ruta };
    return { titulo, estado: 'bloqueado', motivo: `Se habilita cuando se complete «${TITULOS_PASOS[i - 1]}».`, ruta };
  });
  return { pasos, enCurso };
}

/**
 * Lee lo necesario para armar los pasos; `null` solo la primera vez, mientras carga. Al volver a
 * consultar (por ejemplo, cuando el panel del paso monta la misma consulta) conserva los últimos
 * pasos, para no desmontar el panel en un bucle. Con un error ajeno a 404 no bloquea nada.
 */
export function usePasosProceso(proceso: Proceso | undefined, interno: boolean) {
  const id = proceso?.id ?? '';
  const ruta = (r: string) => (proceso && interno && proceso.estado === 'EN_PREPARACION' ? r : null);
  const config = useConsulta<Configuracion>([...claves.proceso(id), 'configuracion'], ruta(`/procesos/${id}/configuracion`));
  const oferta = useConsulta<OfertaVersion>(clavesOferta.vigente(id), ruta(`/procesos/${id}/oferta`));
  const padron = useConsulta<PadronVersion[]>(clavesPadron.versiones(id), ruta(`/procesos/${id}/padron/versiones`));
  const [guardada, setGuardada] = useState<string | null>(null);

  let listos: boolean[] | null = null;
  if (proceso) {
    const consultas = [config, oferta, padron];
    if (!interno || proceso.estado !== 'EN_PREPARACION') listos = hechos(proceso);
    else if (consultas.some((c) => c.error && !sinDatos(c.error))) listos = TITULOS_PASOS.map(() => true);
    else if (!consultas.some((c) => c.isPending && !sinDatos(c.error))) listos = hechos(proceso, config.data ?? null, oferta.data ?? null, padron.data ?? []);
  }
  const firma = listos ? `${id}|${listos.map(Number).join('')}` : null;
  // Ajuste durante el render (patrón de React para estado derivado): guarda la última firma válida.
  if (firma !== null && firma !== guardada) setGuardada(firma);
  const usada = firma ?? (guardada?.startsWith(`${id}|`) ? guardada : null);
  if (!usada) return null;
  return armarPasos(id, [...usada.slice(id.length + 1)].map((c) => c === '1'));
}
