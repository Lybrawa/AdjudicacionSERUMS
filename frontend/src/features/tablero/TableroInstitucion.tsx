import type { Usuario } from '../../api/consultas';
import { BotonEnlace, Insignia, Tabla } from '../../diseno';
import type { Proceso } from '../procesos/api';
import { Bloque } from './Bloque';
import { activos, useOfertaInstitucion, useProcesos, type AvanceInstitucion } from './consultas';
import { nombreCorto, saludo } from './configuracion';

type Fila = { proceso: Proceso; avance?: AvanceInstitucion };

const COLUMNAS = [
  { titulo: 'Proceso', celda: (f: Fila) => f.proceso.nombre },
  { titulo: 'Estado', celda: (f: Fila) => (f.avance?.cargo ? <Insignia texto="Oferta cargada" tono="exito" /> : <Insignia texto="Falta cargar" tono="info" />) },
  { titulo: 'Plazas cargadas', celda: (f: Fila) => f.avance?.total_plazas ?? 0, numerica: true },
  {
    titulo: 'Acción',
    celda: (f: Fila) => (
      <BotonEnlace a={`/procesos/${f.proceso.id}#titulo-oferta`} variante="fantasma">
        Ir a la oferta{' '}<span className="solo-lector">del proceso {f.proceso.nombre}</span>
      </BotonEnlace>
    ),
  },
];

/** Tablero de la Institución ofertante (T056): «Su oferta en cada proceso». */
export function TableroInstitucion({ usuario }: { usuario: Usuario }) {
  const procesos = useProcesos();
  const oferta = useOfertaInstitucion(activos(procesos.data));
  const fuente = procesos.error ? { ...oferta, error: procesos.error, refetch: procesos.refetch } : procesos.isPending ? { ...oferta, datos: undefined } : oferta;
  return (
    <div className="pila-l">
      <h1>
        {saludo()}, {nombreCorto(usuario)}.
      </h1>
      <Bloque titulo="Su oferta en cada proceso" fuente={fuente} vacio="No hay procesos abiertos para cargar la oferta." esVacio={(fs) => fs.length === 0}>
        {(fs) => <Tabla titulo="Oferta de su institución por proceso" columnas={COLUMNAS} filas={fs} clave={(f) => f.proceso.id} controlDensidad={false} />}
      </Bloque>
    </div>
  );
}
