import { useEffect, useSyncExternalStore } from 'react';

/**
 * Preferencias de visualización por dispositivo (RI-007, contracts/preferencias.md). Se guardan en
 * localStorage con las claves del prototipo aprobado; si el navegador no deja guardar, viven en
 * memoria durante la visita y no se muestra ningún error.
 */

export type Tema = 'claro' | 'oscuro' | 'alto';
export type Densidad = 'comoda' | 'compacta';
export type Barra = 'desplegada' | 'contraida';
/** Filas por página de las tablas (FR-021a). */
export type PorPagina = 25 | 50 | 100;
export const TAMANOS_PAGINA: readonly PorPagina[] = [25, 50, 100];

export const CLAVES = {
  tema: 'serums.tema',
  densidad: 'serums.densidad',
  barra: 'serums.barra',
  pausaFondo: 'serums.fondo-pausa',
  porPagina: 'serums.por-pagina',
} as const;

const TEMAS: readonly Tema[] = ['claro', 'oscuro', 'alto'];
const DENSIDADES: readonly Densidad[] = ['comoda', 'compacta'];
const BARRAS: readonly Barra[] = ['desplegada', 'contraida'];

const memoria = new Map<string, string>();

/** Acceso a localStorage que nunca lanza: si falla, usa la memoria de la visita. */
export const almacen = {
  leer(clave: string): string | null {
    try {
      const v = localStorage.getItem(clave);
      if (v !== null) return v;
    } catch {
      /* modo privado estricto o almacenamiento bloqueado */
    }
    return memoria.get(clave) ?? null;
  },
  escribir(clave: string, valor: string | null) {
    if (valor === null) memoria.delete(clave);
    else memoria.set(clave, valor);
    try {
      if (valor === null) localStorage.removeItem(clave);
      else localStorage.setItem(clave, valor);
    } catch {
      /* queda solo en memoria */
    }
  },
};

/** Celular, también en horizontal (US4-2): menos de 768 px de ancho o pantalla baja. */
export const CONSULTA_MOVIL = '(max-width: 767.98px), (max-height: 500px)';
/** Tableta y escritorio chico: la barra empieza contraída. */
export const CONSULTA_TABLETA = '(max-width: 1279.98px)';

function consulta(q: string): boolean {
  try {
    return typeof window.matchMedia === 'function' && window.matchMedia(q).matches;
  } catch {
    return false;
  }
}

/** Tema que pide el dispositivo: alto contraste, luego oscuro; si no, claro. */
export function temaDelDispositivo(): Tema {
  if (consulta('(prefers-contrast: more)') || consulta('(forced-colors: active)')) return 'alto';
  if (consulta('(prefers-color-scheme: dark)')) return 'oscuro';
  return 'claro';
}

function valido<T extends string>(v: string | null, lista: readonly T[]): T | null {
  return v !== null && (lista as readonly string[]).includes(v) ? (v as T) : null;
}

export interface EstadoPreferencias {
  tema: Tema;
  temaElegido: boolean;
  densidad: Densidad;
  barra: Barra;
  pausaFondo: boolean;
  porPagina: PorPagina;
}

function leerTodo(): EstadoPreferencias {
  const elegido = valido(almacen.leer(CLAVES.tema), TEMAS);
  return {
    tema: elegido ?? temaDelDispositivo(),
    temaElegido: elegido !== null,
    densidad: valido(almacen.leer(CLAVES.densidad), DENSIDADES) ?? 'comoda',
    // En tableta (768–1 279 px) la barra empieza contraída mientras el usuario no elija (US4-5).
    barra: valido(almacen.leer(CLAVES.barra), BARRAS) ?? (consulta(CONSULTA_TABLETA) ? 'contraida' : 'desplegada'),
    pausaFondo: almacen.leer(CLAVES.pausaFondo) === '1',
    porPagina: (TAMANOS_PAGINA as readonly number[]).includes(Number(almacen.leer(CLAVES.porPagina))) ? (Number(almacen.leer(CLAVES.porPagina)) as PorPagina) : 25,
  };
}

let estado: EstadoPreferencias = leerTodo();
const oyentes = new Set<() => void>();

function aplicarAtributos() {
  const h = document.documentElement;
  h.dataset.tema = estado.tema;
  h.dataset.densidad = estado.densidad;
  if (estado.temaElegido) h.setAttribute('data-tema-elegido', '');
  else h.removeAttribute('data-tema-elegido');
}

function publicar(cambios: Partial<EstadoPreferencias>) {
  estado = { ...estado, ...cambios };
  aplicarAtributos();
  oyentes.forEach((f) => f());
}

/** Vuelve a leer todo desde el almacenamiento (para pruebas y al cambiar de cuenta). */
export function reiniciarPreferencias() {
  memoria.clear();
  estado = leerTodo();
}

function suscribir(f: () => void) {
  oyentes.add(f);
  return () => {
    oyentes.delete(f);
  };
}

const acciones = {
  /** Elige un tema; `null` vuelve a seguir al dispositivo. */
  elegirTema(tema: Tema | null) {
    almacen.escribir(CLAVES.tema, tema);
    publicar({ tema: tema ?? temaDelDispositivo(), temaElegido: tema !== null });
  },
  elegirDensidad(densidad: Densidad) {
    almacen.escribir(CLAVES.densidad, densidad);
    publicar({ densidad });
  },
  elegirBarra(barra: Barra) {
    almacen.escribir(CLAVES.barra, barra);
    publicar({ barra });
  },
  elegirPorPagina(porPagina: PorPagina) {
    almacen.escribir(CLAVES.porPagina, String(porPagina));
    publicar({ porPagina });
  },
  elegirPausaFondo(pausa: boolean) {
    almacen.escribir(CLAVES.pausaFondo, pausa ? '1' : null);
    publicar({ pausaFondo: pausa });
  },
};

const CONSULTAS_TEMA = ['(prefers-contrast: more)', '(forced-colors: active)', '(prefers-color-scheme: dark)'];

/** Estado de las preferencias y acciones para cambiarlas; comparte un solo estado en toda la web. */
export function usePreferencias() {
  const actual = useSyncExternalStore(suscribir, () => estado);

  useEffect(() => {
    aplicarAtributos();
    if (typeof window.matchMedia !== 'function') return;
    // Mientras el usuario no elija, el tema sigue al dispositivo sin recargar (caso borde del spec).
    const alCambiar = () => {
      if (!estado.temaElegido) publicar({ tema: temaDelDispositivo() });
    };
    const listas = CONSULTAS_TEMA.map((q) => window.matchMedia(q));
    listas.forEach((m) => m.addEventListener?.('change', alCambiar));
    return () => listas.forEach((m) => m.removeEventListener?.('change', alCambiar));
  }, []);

  return { ...actual, ...acciones };
}

/** `true` mientras la consulta de medios se cumple; se actualiza al girar o cambiar el tamaño. */
export function useMedio(q: string): boolean {
  return useSyncExternalStore(
    (avisar) => {
      if (typeof window.matchMedia !== 'function') return () => {};
      const m = window.matchMedia(q);
      m.addEventListener?.('change', avisar);
      return () => m.removeEventListener?.('change', avisar);
    },
    () => consulta(q),
  );
}
