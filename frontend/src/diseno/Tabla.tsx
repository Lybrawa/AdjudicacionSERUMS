import { memo, useLayoutEffect, useMemo, useRef, useState, type CSSProperties, type FocusEvent, type ReactNode } from 'react';
import { useVirtualizer } from '@tanstack/react-virtual';
import { Estado } from './Estado';
import { Icono } from './Icono';
import { Paginacion } from './Paginacion';
import { anunciar } from './RegionViva';
import { usePreferencias, type Densidad } from './preferencias';
import estilos from './Tabla.module.css';

export interface Columna<T> {
  titulo: string;
  celda: (fila: T) => ReactNode;
  /** Cifras: alineadas a la derecha y con `tabular-nums`. */
  numerica?: boolean;
  /** Ancho fijo de la columna (`table-layout: fixed`), por ejemplo `'20%'` o `'12ch'`. */
  ancho?: string;
  /** Valor con que se ordena la columna; sin él la columna no se ordena. */
  ordenable?: (fila: T) => string | number;
}

interface Props<T> {
  titulo: string;
  columnas: Columna<T>[];
  filas: readonly T[];
  clave: (fila: T, i: number) => string;
  /** Texto cuando no hay filas; con filtros, diga qué no coincide. */
  vacio?: string;
  /** Acción del estado vacío, por ejemplo «Quitar filtro» (US6-4). */
  accionVacio?: ReactNode;
  /** Fuerza o evita el modo virtual; por defecto, desde 200 filas (R-07). */
  virtual?: boolean;
  tamanoPagina?: number;
  controlDensidad?: boolean;
}

export const UMBRAL_VIRTUAL = 200;
/** Alto de fila en píxeles por densidad; debe coincidir con --fila y --fila-compacta. */
const ALTO_FILA: Record<Densidad, number> = { comoda: 48, compacta: 36 };
const DENSIDADES: [Densidad, string][] = [
  ['comoda', 'Cómoda'],
  ['compacta', 'Compacta'],
];

type Orden = { columna: number; sentido: 'ascending' | 'descending' } | null;

const comparar = (a: string | number, b: string | number) =>
  typeof a === 'number' && typeof b === 'number' ? a - b : String(a).localeCompare(String(b), 'es', { numeric: true });

/**
 * Tabla del sistema (US6): `<caption>`, `scope="col"`, `aria-sort`, cabecera fija, columnas de
 * ancho fijo y densidad elegible. Bajo 200 filas pagina como 001; desde 200 es virtual.
 */
export function Tabla<T>({ titulo, columnas, filas, clave, vacio = 'No hay datos para mostrar.', accionVacio, virtual, tamanoPagina = 50, controlDensidad = true }: Props<T>) {
  const { densidad, elegirDensidad } = usePreferencias();
  const [orden, setOrden] = useState<Orden>(null);
  const [pagina, setPagina] = useState(1);
  const enfocada = useRef<string | null>(null);
  const caja = useRef<HTMLDivElement>(null);
  const esVirtual = virtual ?? filas.length >= UMBRAL_VIRTUAL;

  const ordenadas = useMemo(() => {
    const valor = orden && columnas[orden.columna].ordenable;
    if (!orden || !valor) return filas;
    const signo = orden.sentido === 'ascending' ? 1 : -1;
    return [...filas].sort((a, b) => signo * comparar(valor(a), valor(b)));
  }, [filas, orden, columnas]);
  const claves = useMemo(() => ordenadas.map((f, i) => clave(f, i)), [ordenadas, clave]);

  const totalPaginas = Math.max(1, Math.ceil(ordenadas.length / tamanoPagina));
  const paginaActual = Math.min(pagina, totalPaginas);

  // react-virtual devuelve funciones que cambian sin cambiar de identidad; no se memoriza este componente.
  // eslint-disable-next-line react-hooks/incompatible-library
  const virtualizador = useVirtualizer({
    count: esVirtual ? ordenadas.length : 0,
    getScrollElement: () => caja.current,
    estimateSize: () => ALTO_FILA[densidad],
    overscan: 6,
    // Sin flushSync en cada evento de desplazamiento: React agrupa los cambios (FR-022).
    useFlushSync: false,
  });

  // Al ordenar o filtrar, la última fila enfocada sigue a la vista (FR-021).
  useLayoutEffect(() => {
    const k = enfocada.current;
    if (!k) return;
    const i = claves.indexOf(k);
    if (i < 0) return;
    if (esVirtual && caja.current) {
      // Desplaza lo justo para que la fila quede entera a la vista.
      const el = caja.current;
      const alto = ALTO_FILA[densidad];
      const arriba = i * alto;
      const visible = el.clientHeight - alto; // descuenta la cabecera fija
      if (arriba < el.scrollTop) el.scrollTop = arriba;
      else if (arriba + alto > el.scrollTop + visible) el.scrollTop = arriba + alto - visible;
    } else if (!esVirtual) setPagina(Math.floor(i / tamanoPagina) + 1);
    // Solo cuando cambian las filas o su orden.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [claves]);

  useLayoutEffect(() => {
    if (esVirtual) virtualizador.measure();
  }, [densidad, esVirtual, virtualizador]);

  const alEnfocar = (e: FocusEvent) => {
    const fila = (e.target as HTMLElement).closest<HTMLElement>('tr[data-clave]');
    if (fila) enfocada.current = fila.dataset.clave!;
  };

  const [anuncioLocal, setAnuncioLocal] = useState('');
  // Ordenar se anuncia por la región común del armazón; fuera de él, por la propia (T064).
  const ordenarPor = (c: number) => {
    const sentido = orden?.columna === c && orden.sentido === 'ascending' ? 'descending' : 'ascending';
    setOrden({ columna: c, sentido });
    const texto = `Ordenado por ${columnas[c].titulo}, ${sentido === 'ascending' ? 'de menor a mayor' : 'de mayor a menor'}.`;
    if (!anunciar(texto)) setAnuncioLocal(texto);
  };

  const densidadControl = controlDensidad && (
    <div role="group" aria-label="Densidad de la tabla" className={estilos.densidad}>
      {DENSIDADES.map(([d, texto]) => (
        <button key={d} type="button" aria-pressed={densidad === d} onClick={() => elegirDensidad(d)}>
          {texto}
        </button>
      ))}
    </div>
  );

  if (filas.length === 0) {
    return (
      <div className={estilos.tabla} data-densidad={densidad}>
        <Estado tipo="vacio" mensaje={vacio} accion={accionVacio} />
      </div>
    );
  }

  const fila = (f: T, i: number, indice?: number) => <Fila key={claves[i]} clave={claves[i]} fila={f} columnas={columnas} indice={indice} />;

  let cuerpo: ReactNode;
  if (esVirtual) {
    const items = virtualizador.getVirtualItems();
    const arriba = items[0]?.start ?? 0;
    const abajo = virtualizador.getTotalSize() - (items.at(-1)?.end ?? 0);
    cuerpo = (
      <>
        {arriba > 0 && <tr aria-hidden="true" className={estilos.relleno} style={{ height: arriba }} />}
        {items.map((v) => fila(ordenadas[v.index], v.index, v.index + 2))}
        {abajo > 0 && <tr aria-hidden="true" className={estilos.relleno} style={{ height: abajo }} />}
      </>
    );
  } else {
    const desde = (paginaActual - 1) * tamanoPagina;
    cuerpo = ordenadas.slice(desde, desde + tamanoPagina).map((f, j) => fila(f, desde + j));
  }

  return (
    <div className={estilos.tabla} data-densidad={densidad} data-virtual={esVirtual}>
      {densidadControl && <div className={estilos.barra}>{densidadControl}</div>}
      {/* Caja que se desplaza sola en pantallas chicas (US4-3, FR-018): se enfoca con el teclado. */}
      <div
        ref={caja}
        className={estilos.desplazable}
        data-virtual={esVirtual || undefined}
        role="region"
        aria-label={`${titulo} (se desplaza)`}
        tabIndex={0}
      >
        <table
          className={estilos.table}
          aria-rowcount={esVirtual ? ordenadas.length + 1 : undefined}
          style={{ '--columnas': columnas.length } as CSSProperties}
        >
          <caption className={estilos.titulo}>{titulo}</caption>
          {columnas.some((c) => c.ancho) && (
            <colgroup>
              {columnas.map((c) => (
                <col key={c.titulo} style={c.ancho ? { width: c.ancho } : undefined} />
              ))}
            </colgroup>
          )}
          <thead>
            <tr aria-rowindex={esVirtual ? 1 : undefined}>
              {columnas.map((c, i) => {
                const sentido = orden?.columna === i ? orden.sentido : 'none';
                return (
                  <th key={c.titulo} scope="col" data-numerica={c.numerica || undefined} aria-sort={c.ordenable ? sentido : undefined}>
                    {c.ordenable ? (
                      <button type="button" className={estilos.ordenar} onClick={() => ordenarPor(i)}>
                        {c.titulo}
                        <Icono nombre={sentido === 'ascending' ? 'ordenar-asc' : sentido === 'descending' ? 'ordenar-desc' : 'ordenar'} decorativo />
                      </button>
                    ) : (
                      c.titulo
                    )}
                  </th>
                );
              })}
            </tr>
          </thead>
          <tbody onFocus={alEnfocar}>{cuerpo}</tbody>
        </table>
      </div>
      <p className="solo-lector" aria-live="polite">
        {anuncioLocal}
      </p>
      {!esVirtual && <Paginacion pagina={paginaActual} total={totalPaginas} alCambiar={setPagina} etiqueta={`Paginación de ${titulo}`} />}
    </div>
  );
}

interface PropsFila<T> {
  clave: string;
  fila: T;
  columnas: Columna<T>[];
  indice?: number;
}

/** Fila memorizada: al desplazar solo se montan las filas que entran a la vista. */
const Fila = memo(function Fila<T>({ clave, fila, columnas, indice }: PropsFila<T>) {
  return (
    <tr data-clave={clave} aria-rowindex={indice}>
      {columnas.map((c) => (
        <td key={c.titulo} data-numerica={c.numerica || undefined}>
          {c.celda(fila)}
        </td>
      ))}
    </tr>
  );
}) as <T>(props: PropsFila<T> & { key?: string }) => ReactNode;
