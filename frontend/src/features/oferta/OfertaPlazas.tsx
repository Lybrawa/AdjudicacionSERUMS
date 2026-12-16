import { useDeferredValue, useMemo, useState, type ReactNode } from 'react';
import { ErrorApi } from '../../api/cliente';
import { useConsulta } from '../../api/consultas';
import { Boton, Buscador, cifra, ControlDensidad, EncabezadoPagina, Estado, Insignia, Lista, MensajeProblema, Tabla, Tarjeta, type Columna } from '../../diseno';
import type { Proceso } from '../procesos/api';
import { nombreCodigo, nombreInstitucion, nombrePropio } from './nombres';
import { clavesOferta, type OfertaVersion, type PaginaPlazas, type Plaza } from './api';
import estilos from './Oferta.module.css';

/** Tope que acepta el servidor: toda la oferta de una vez (FR-021a, FR-022). */
export const TODA_LA_OFERTA = 50_000;

const ubicacion = (p: Plaza) => nombrePropio([p.departamento, p.provincia, p.distrito].filter(Boolean).join(' / '));
const sinTildes = (t: string) => t.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();

const COLUMNAS: Columna<Plaza>[] = [
  { titulo: 'Código', celda: (p) => p.codigo_renipress, ordenable: (p) => p.codigo_renipress },
  { titulo: 'Establecimiento', celda: (p) => nombrePropio(p.establecimiento), ordenable: (p) => p.establecimiento },
  { titulo: 'Institución', celda: (p) => nombreInstitucion(p.institucion_id), ordenable: (p) => nombreInstitucion(p.institucion_id) },
  { titulo: 'Ubicación', celda: ubicacion, ordenable: ubicacion },
  { titulo: 'Profesión', celda: (p) => nombreCodigo(p.profesion), ordenable: (p) => nombreCodigo(p.profesion) },
  { titulo: 'Modalidad', celda: (p) => nombreCodigo(p.modalidad), ordenable: (p) => p.modalidad },
  { titulo: 'Grado', celda: (p) => p.grado_dificultad, ordenable: (p) => p.grado_dificultad, numerica: true },
  { titulo: 'Plazas', celda: (p) => cifra(p.cantidad), ordenable: (p) => p.cantidad, numerica: true },
];

/** Valores distintos de un campo, ordenados por su nombre visible: [valor, nombre]. */
function opciones(plazas: readonly Plaza[], campo: (p: Plaza) => string, nombre: (v: string) => string) {
  return [...new Set(plazas.map(campo))].map((v) => [v, nombre(v)] as const).sort((a, b) => a[1].localeCompare(b[1], 'es'));
}

/**
 * Oferta de plazas de un proceso como el prototipo v9: «Oferta 2026-II» con su estado, y la tabla
 * de todas las plazas con buscador, filtros de región y profesión, densidad y orden por columna.
 */
export function OfertaPlazas({ proceso, acciones }: { proceso: Proceso; acciones?: ReactNode }) {
  const id = proceso.id;
  const v = useConsulta<OfertaVersion>(clavesOferta.vigente(id), `/procesos/${id}/oferta`);
  const titulo = `Oferta ${proceso.nombre}`;
  const encabezado = (detalle?: ReactNode) => (
    <EncabezadoPagina titulo={titulo} insignia={v.data && <Insignia estado={v.data.estado} />} detalle={detalle} acciones={acciones} />
  );
  if (v.isPending) return <div className="pila-l">{encabezado()}<Estado tipo="cargando" mensaje="Cargando oferta…" /></div>;
  if (v.error instanceof ErrorApi && v.error.status === 404)
    return (
      <div className="pila-l">
        {encabezado()}
        {/* Sin oferta, el aviso va en un recuadro de vidrio, como las demás secciones. */}
        <Tarjeta vidrio>
          <Estado tipo="vacio" mensaje="El proceso aún no tiene oferta cargada." />
        </Tarjeta>
      </div>
    );
  if (v.error) return <div className="pila-l">{encabezado()}<MensajeProblema error={v.error} /></div>;
  return <Plazas procesoId={id} versionId={v.data.id} encabezado={encabezado} />;
}

function Plazas({ procesoId, versionId, encabezado }: { procesoId: string; versionId: string; encabezado: (detalle?: ReactNode) => ReactNode }) {
  const q = useConsulta<PaginaPlazas>(
    [...clavesOferta.plazas(procesoId, versionId, 1), 'todas'],
    `/procesos/${procesoId}/oferta/versiones/${versionId}/plazas`,
    { consulta: { pagina: 1, tamano: TODA_LA_OFERTA } },
  );
  const [texto, setTexto] = useState('');
  const [region, setRegion] = useState('');
  const [profesion, setProfesion] = useState('');
  const buscado = useDeferredValue(texto);
  const todas = q.data?.elementos;

  const regiones = useMemo(() => opciones(todas ?? [], (p) => p.departamento ?? '', nombrePropio), [todas]);
  const profesiones = useMemo(() => opciones(todas ?? [], (p) => p.profesion, nombreCodigo), [todas]);
  const filas = useMemo(() => {
    const t = sinTildes(buscado.trim());
    return (todas ?? []).filter(
      (p) =>
        (!region || p.departamento === region) &&
        (!profesion || p.profesion === profesion) &&
        (!t || p.codigo_renipress.includes(t) || sinTildes(`${p.establecimiento} ${p.departamento ?? ''} ${p.provincia ?? ''} ${p.distrito ?? ''}`).includes(t)),
    );
  }, [todas, region, profesion, buscado]);

  if (q.isPending) return <div className="pila-l">{encabezado()}<Estado tipo="cargando" mensaje="Cargando plazas…" /></div>;
  if (q.error) return <div className="pila-l">{encabezado()}<MensajeProblema error={q.error} /></div>;

  const filtrado = Boolean(texto.trim() || region || profesion);
  const detalle = filtrado ? `${cifra(filas.length)} de ${cifra(q.data.total)} filas` : `${cifra(q.data.total)} filas`;
  const quitar = () => {
    setTexto('');
    setRegion('');
    setProfesion('');
  };

  return (
    <div className="pila-l">
      {encabezado(detalle)}
      <div className={estilos.filtros} role="search" aria-label="Filtrar la oferta">
        <Buscador etiqueta="Buscar código o lugar" valor={texto} alCambiar={setTexto} />
        <Lista etiqueta="Región" etiquetaOculta opciones={[['', 'Todas las regiones'], ...regiones]} valor={region} alCambiar={setRegion} activo={Boolean(region)} />
        <Lista
          etiqueta="Profesión"
          etiquetaOculta
          opciones={[['', 'Todas las profesiones'], ...profesiones]}
          valor={profesion}
          alCambiar={setProfesion}
          activo={Boolean(profesion)}
        />
        <div className={estilos.densidad}>
          <ControlDensidad />
        </div>
      </div>
      <Tabla
        titulo="Plazas de la oferta"
        tituloOculto
        controlDensidad={false}
        columnas={COLUMNAS}
        filas={filas}
        clave={(p) => `${p.codigo_renipress}-${p.profesion}-${p.modalidad}`}
        vacio="Ninguna plaza coincide con la búsqueda. Quite un filtro o cambie el texto."
        accionVacio={
          filtrado && (
            <Boton variante="secundario" onClick={quitar}>
              Quitar los filtros
            </Boton>
          )
        }
      />
    </div>
  );
}
