import { memo, useCallback, useEffect, useMemo, useRef, useState, type CSSProperties, type ReactNode } from 'react';
import { useInRouterContext, useSearchParams } from 'react-router';
import { Estado } from './Estado';
import { Icono } from './Icono';
import { Paginacion } from './Paginacion';
import { anunciar } from './RegionViva';
import { cifra } from './formato';
import { usePreferencias, type Densidad, type PorPagina } from './preferencias';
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
  /** Fija las filas por página; sin él se usa la preferencia `serums.por-pagina` y se puede elegir. */
  porPagina?: PorPagina;
  /** Parámetro de la dirección con la página; distinto si hay dos tablas paginadas en la pantalla. */
  parametro?: string;
  /** Sin él, la tabla trae su selector de densidad; con `false` va fuera (por ejemplo en el encabezado). */
  controlDensidad?: boolean;
  /** El título queda solo para lectores de pantalla cuando el encabezado de la página ya lo dice. */
  tituloOculto?: boolean;
}

/** Desde cuántas filas la tabla se divide en páginas (FR-021a). */
export const UMBRAL_PAGINAS = 25;

const DENSIDADES: [Densidad, string][] = [
  ['comoda', 'Cómoda'],
  ['compacta', 'Compacta'],
];

/** Selector «Cómoda / Compacta» en píldora, como el del prototipo v9; vale para todas las tablas. */
export function ControlDensidad() {
  const { densidad, elegirDensidad } = usePreferencias();
  return (
    <div role="group" aria-label="Densidad de la tabla" className={estilos.densidad}>
      {DENSIDADES.map(([d, texto]) => (
        <button key={d} type="button" aria-pressed={densidad === d} onClick={() => elegirDensidad(d)}>
          {texto}
        </button>
      ))}
    </div>
  );
}

type Orden = { columna: number; sentido: 'ascending' | 'descending' } | null;
type IrA = (pagina: number, reemplazar?: boolean) => void;

// Un solo Collator: ordenar 40 000 filas con localeCompare tarda varias veces más (FR-022).
const colador = new Intl.Collator('es', { numeric: true });
const comparar = (a: string | number, b: string | number) =>
  typeof a === 'number' && typeof b === 'number' ? a - b : colador.compare(String(a), String(b));

/**
 * Tabla del sistema (US6): `<caption>`, `scope="col"`, `aria-sort`, cabecera fija, columnas de
 * ancho fijo y densidad elegible. Con más de 25 filas se divide en páginas de 25, 50 o 100; la
 * página va en la dirección (`?pagina=`) para que «Atrás» y la recarga vuelvan al mismo lugar.
 */
export function Tabla<T>(props: Props<T>) {
  return useInRouterContext() ? <TablaEnDireccion {...props} /> : <TablaSuelta {...props} />;
}

function TablaEnDireccion<T>(props: Props<T>) {
  const parametro = props.parametro ?? 'pagina';
  const [busqueda, setBusqueda] = useSearchParams();
  const pagina = Math.max(1, Math.floor(Number(busqueda.get(parametro))) || 1);
  const irA = useCallback<IrA>(
    (n, reemplazar = false) =>
      setBusqueda(
        (antes) => {
          const nueva = new URLSearchParams(antes);
          if (n <= 1) nueva.delete(parametro);
          else nueva.set(parametro, String(n));
          return nueva;
        },
        { replace: reemplazar, preventScrollReset: true },
      ),
    [parametro, setBusqueda],
  );
  return <Cuerpo {...props} pagina={pagina} irA={irA} />;
}

/** Fuera de un enrutador (pruebas, vistas sueltas) la página vive en el estado del componente. */
function TablaSuelta<T>(props: Props<T>) {
  const [pagina, setPagina] = useState(1);
  return <Cuerpo {...props} pagina={pagina} irA={setPagina} />;
}

function Cuerpo<T>({
  titulo,
  columnas,
  filas,
  clave,
  vacio = 'No hay datos para mostrar.',
  accionVacio,
  porPagina,
  controlDensidad = true,
  tituloOculto = false,
  pagina,
  irA,
}: Props<T> & { pagina: number; irA: IrA }) {
  const { densidad, porPagina: preferido, elegirPorPagina } = usePreferencias();
  const tamano = porPagina ?? preferido;
  const [orden, setOrden] = useState<Orden>(null);
  const [anuncioLocal, setAnuncioLocal] = useState('');
  const caja = useRef<HTMLDivElement>(null);

  const ordenadas = useMemo(() => {
    const valor = orden && columnas[orden.columna].ordenable;
    if (!orden || !valor) return filas;
    const signo = orden.sentido === 'ascending' ? 1 : -1;
    // Se calcula el valor una vez por fila, no en cada comparación.
    const claves = filas.map((f) => valor(f));
    const indices = filas.map((_, i) => i).sort((a, b) => signo * comparar(claves[a], claves[b]));
    return indices.map((i) => filas[i]);
  }, [filas, orden, columnas]);

  const paginada = filas.length > UMBRAL_PAGINAS;
  const totalPaginas = paginada ? Math.max(1, Math.ceil(filas.length / tamano)) : 1;
  const actual = Math.min(pagina, totalPaginas);
  const sufijo = (n: number) => (paginada ? ` Página ${n} de ${cifra(totalPaginas)}.` : '');

  // Anuncia por la región común del armazón; fuera de él, por la propia (T064).
  const decir = useCallback((texto: string) => {
    if (!anunciar(texto)) setAnuncioLocal(texto);
  }, []);

  // Filtrar cambia las filas: se vuelve a la página 1 y se anuncia (FR-021a). No al montar, para
  // que una recarga con ?pagina=3 se quede en la página 3.
  const firma = filas.length === 0 ? '0' : `${filas.length}|${clave(filas[0], 0)}|${clave(filas[filas.length - 1], filas.length - 1)}`;
  const firmaPrevia = useRef(firma);
  useEffect(() => {
    if (firmaPrevia.current === firma) return;
    firmaPrevia.current = firma;
    // Fuera del cuerpo del efecto: mover la página es otro cambio de estado (o de la dirección).
    const espera = window.setTimeout(() => {
      if (pagina !== 1) irA(1, true);
      if (paginada) decir(`${cifra(filas.length)} filas.${sufijo(1)}`);
    }, 0);
    return () => window.clearTimeout(espera);
    // Solo cuando cambian las filas.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [firma]);

  const ordenarPor = (c: number) => {
    const sentido = orden?.columna === c && orden.sentido === 'ascending' ? 'descending' : 'ascending';
    setOrden({ columna: c, sentido });
    if (pagina !== 1) irA(1, true);
    decir(`Ordenado por ${columnas[c].titulo}, ${sentido === 'ascending' ? 'de menor a mayor' : 'de mayor a menor'}.${sufijo(1)}`);
  };

  const cambiarPagina = (n: number) => {
    irA(n);
    // Si la cabecera quedó arriba, fuera de la vista, se vuelve al inicio de la tabla.
    const el = caja.current;
    if (el && el.getBoundingClientRect().top < 0) el.scrollIntoView?.({ block: 'start' });
  };

  const cambiarTamano = (t: PorPagina) => {
    elegirPorPagina(t);
    if (pagina !== 1) irA(1, true);
  };

  const densidadControl = controlDensidad && <ControlDensidad />;

  if (filas.length === 0) {
    return (
      <div className={estilos.tabla} data-densidad={densidad}>
        <Estado tipo="vacio" mensaje={vacio} accion={accionVacio} />
      </div>
    );
  }

  const desde = paginada ? (actual - 1) * tamano : 0;
  const visibles = paginada ? ordenadas.slice(desde, desde + tamano) : ordenadas;

  return (
    <div className={estilos.tabla} data-densidad={densidad}>
      {densidadControl && <div className={estilos.barra}>{densidadControl}</div>}
      {/* Caja que se desplaza sola en pantallas chicas (US4-3, FR-018): se enfoca con el teclado. */}
      <div ref={caja} className={estilos.desplazable} role="region" aria-label={`${titulo} (se desplaza)`} tabIndex={0}>
        <table className={estilos.table} style={{ '--columnas': columnas.length } as CSSProperties}>
          <caption className={tituloOculto ? 'solo-lector' : estilos.titulo}>{titulo}</caption>
          {columnas.some((c) => c.ancho) && (
            <colgroup>
              {columnas.map((c) => (
                <col key={c.titulo} style={c.ancho ? { width: c.ancho } : undefined} />
              ))}
            </colgroup>
          )}
          <thead>
            <tr>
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
          <tbody>
            {visibles.map((f, j) => {
              const k = clave(f, desde + j);
              return <Fila key={k} clave={k} fila={f} columnas={columnas} />;
            })}
          </tbody>
        </table>
      </div>
      <p className="solo-lector" aria-live="polite">
        {anuncioLocal}
      </p>
      {paginada && (
        <Paginacion
          pagina={actual}
          total={filas.length}
          porPagina={tamano}
          alCambiar={cambiarPagina}
          alCambiarTamano={porPagina ? undefined : cambiarTamano}
          etiqueta={`Paginación de ${titulo}`}
        />
      )}
    </div>
  );
}

interface PropsFila<T> {
  clave: string;
  fila: T;
  columnas: Columna<T>[];
}

/** Fila memorizada: cambiar de densidad o de anuncio no vuelve a dibujar las celdas. */
const Fila = memo(function Fila<T>({ clave, fila, columnas }: PropsFila<T>) {
  return (
    <tr data-clave={clave}>
      {columnas.map((c) => (
        <td key={c.titulo} data-numerica={c.numerica || undefined}>
          {c.celda(fila)}
        </td>
      ))}
    </tr>
  );
}) as <T>(props: PropsFila<T> & { key?: string }) => ReactNode;
