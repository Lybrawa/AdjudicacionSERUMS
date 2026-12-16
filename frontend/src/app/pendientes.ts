import { tieneRol, type Usuario } from '../api/consultas';
import type { Proceso } from '../features/procesos/api';
import { rutaPaso } from '../features/procesos/pasos';
import {
  activos,
  useAvisos,
  useCargasConErrores,
  usePorProceso,
  useProcesos,
  type OfertaVersion,
  type PadronVersion,
  type Reapertura,
} from '../features/tablero/consultas';
import type { ClaveSeccion } from './secciones';

/** Cuántas cosas esperan al usuario y adónde lleva el número de cada sección del menú. */
export interface PendientesMenu {
  cuentas: Partial<Record<ClaveSeccion, number>>;
  destinos: Partial<Record<ClaveSeccion, string | undefined>>;
}

/** Cuenta los procesos que cumplen `espera` y lleva al primero. */
function resumir(ps: readonly Proceso[], espera: (i: number) => boolean, ruta: (p: Proceso) => string) {
  const lista = ps.filter((_, i) => espera(i));
  return { n: lista.length, destino: lista[0] && ruta(lista[0]) };
}

/**
 * Pendientes del menú (002): lo que espera una acción de este usuario en cada módulo.
 * - Procesos: los inconclusos (en preparación o en corrección), al paso en curso.
 * - Oferta: administrador, sin oferta aprobada ni en revisión (paso 2); aprobador, en borrador (paso 3).
 * - Padrón: administrador, con oferta aprobada y padrón por cargar o con la segunda copia de otra
 *   persona (paso 4); aprobador, pendiente de aprobación (paso 5).
 * - Correcciones: administrador, reaperturas confirmadas; aprobador, reaperturas solicitadas.
 * - Cargas y avisos: cargas por corregir y avisos sin leer.
 */
export function usePendientesMenu(usuario: Usuario): PendientesMenu {
  const admin = tieneRol(usuario, 'administrador_funcional');
  const aprobador = tieneRol(usuario, 'aprobador_digep');
  const procesos = useProcesos(admin || aprobador);
  const enCurso = activos(procesos.data);
  const avisos = useAvisos(usuario);
  const cargas = useCargasConErrores(admin ? enCurso : []);
  const ofertas = usePorProceso<OfertaVersion[], OfertaVersion[][]>(
    enCurso,
    (id) => ['procesos', id, 'oferta', 'versiones'],
    (id) => `/procesos/${id}/oferta/versiones`,
    (ds) => ds,
  );
  const padrones = usePorProceso<PadronVersion[], PadronVersion[][]>(
    enCurso,
    (id) => ['procesos', id, 'padron', 'versiones'],
    (id) => `/procesos/${id}/padron/versiones`,
    (ds) => ds,
  );
  const reaperturas = usePorProceso<Reapertura[], Reapertura[][]>(
    enCurso,
    (id) => ['procesos', id, 'reaperturas'],
    (id) => `/procesos/${id}/reaperturas`,
    (ds) => ds,
  );

  const of = ofertas.datos ?? [];
  const pa = padrones.datos ?? [];
  const re = reaperturas.datos ?? [];
  const tiene = <T extends { estado: string }>(l: T[] | undefined, ...estados: string[]) => (l ?? []).some((v) => estados.includes(v.estado));
  const preparando = (i: number) => enCurso[i].estado === 'EN_PREPARACION';

  const oferta = admin
    ? resumir(enCurso, (i) => preparando(i) && !!ofertas.datos && !tiene(of[i], 'APROBADA', 'BORRADOR'), (p) => rutaPaso(p.id, 2))
    : resumir(enCurso, (i) => tiene(of[i], 'BORRADOR'), (p) => rutaPaso(p.id, 3));
  const padron = admin
    ? resumir(
        enCurso,
        (i) =>
          preparando(i) &&
          !!padrones.datos &&
          tiene(of[i], 'APROBADA') &&
          !tiene(pa[i], 'APROBADO', 'PENDIENTE_APROBACION') &&
          // La segunda copia la sube otra persona (RN-025): la propia no cuenta.
          !(pa[i] ?? []).some((v) => v.estado === 'ESPERANDO_SEGUNDA_CARGA' && v.carga_a.subido_por === usuario.usuario),
        (p) => rutaPaso(p.id, 4),
      )
    : resumir(enCurso, (i) => tiene(pa[i], 'PENDIENTE_APROBACION'), (p) => rutaPaso(p.id, 5));
  const correccion = resumir(enCurso, (i) => tiene(re[i], admin ? 'CONFIRMADA' : 'SOLICITADA'), (p) => `/correcciones?proceso=${p.id}`);
  const inconclusos = admin ? resumir(enCurso, () => true, (p) => `/procesos/${p.id}`) : { n: 0, destino: undefined };

  return {
    cuentas: {
      procesos: inconclusos.n,
      oferta: admin || aprobador ? oferta.n : 0,
      padron: admin || aprobador ? padron.n : 0,
      correcciones: admin || aprobador ? correccion.n : 0,
      cargas: cargas.datos,
      avisos: avisos.data?.filter((a) => !a.leido).length,
    },
    destinos: {
      procesos: inconclusos.destino,
      oferta: oferta.destino,
      padron: padron.destino,
      correcciones: correccion.destino,
      cargas: cargas.primera && `/cargas/${cargas.primera.carga}?proceso=${cargas.primera.proceso}`,
      avisos: '/avisos',
    },
  };
}
