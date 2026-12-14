import type { Usuario } from '../../api/consultas';
import { EnlaceCirculo, FranjaCifras, Insignia, TablaLigera, type ColumnaLigera } from '../../diseno';
import type { Proceso } from '../procesos/api';
import { Bloque } from './Bloque';
import { activos, useOfertaInstitucion, useProcesos, type AvanceInstitucion } from './consultas';
import { nombreCorto, saludo } from './configuracion';
import { Saludo } from './Saludo';

type Fila = { proceso: Proceso; avance?: AvanceInstitucion };

const COLUMNAS: ColumnaLigera<Fila>[] = [
  { titulo: 'Proceso', celda: (f) => f.proceso.nombre, principal: true },
  { titulo: 'Plazas', celda: (f) => f.avance?.total_plazas ?? 0, numerica: true },
  { titulo: 'Estado', celda: (f) => (f.avance?.cargo ? <Insignia texto="Oferta cargada" tono="exito" /> : <Insignia texto="Falta cargar" tono="info" />) },
  {
    titulo: 'Abrir',
    tituloOculto: true,
    numerica: true,
    celda: (f) => <EnlaceCirculo a={`/procesos/${f.proceso.id}#titulo-oferta`} etiqueta={`Ir a la oferta del proceso ${f.proceso.nombre}`} />,
  },
];

/** Tablero de la Institución ofertante (T056, T111): franja de su oferta y «Su oferta en cada proceso». */
export function TableroInstitucion({ usuario }: { usuario: Usuario }) {
  const procesos = useProcesos();
  const oferta = useOfertaInstitucion(activos(procesos.data));
  const fuente = procesos.error ? { ...oferta, error: procesos.error, refetch: procesos.refetch } : procesos.isPending ? { ...oferta, datos: undefined } : oferta;
  const fs = fuente.error ? null : fuente.datos;
  const medir = (f: (fs: Fila[]) => number) => (fs === null ? null : fs && f(fs));
  const plazas = medir((x) => x.reduce((s, f) => s + (f.avance?.total_plazas ?? 0), 0));
  const cargadas = medir((x) => x.filter((f) => f.avance?.cargo).length);
  const faltan = medir((x) => x.filter((f) => !f.avance?.cargo).length);
  return (
    <>
      <Saludo
        titulo={`${saludo()}, ${nombreCorto(usuario)}.`}
        intro={
          typeof faltan === 'number' ? (
            faltan === 0 ? (
              'Su oferta está cargada en todos los procesos abiertos.'
            ) : (
              <>
                Tiene <strong>{faltan === 1 ? '1 proceso' : `${faltan} procesos`}</strong> con la oferta por cargar.
              </>
            )
          ) : undefined
        }
      />
      <FranjaCifras
        celdas={[
          { titulo: 'Plazas cargadas', valor: plazas, enlace: '/oferta', textoEnlace: 'Ver su oferta' },
          { titulo: 'Procesos con oferta', valor: cargadas, tono: 'acento' },
          { titulo: 'Procesos por cargar', valor: faltan, tono: faltan ? 'peligro' : 'neutro', enlace: '/cargas', textoEnlace: 'Ir a cargas' },
        ]}
      />
      <Bloque titulo="Su oferta en cada proceso" fuente={fuente} vacio="No hay procesos abiertos para cargar la oferta." esVacio={(x) => x.length === 0}>
        {(x) => <TablaLigera titulo="Oferta de su institución por proceso" columnas={COLUMNAS} filas={x} clave={(f) => f.proceso.id} />}
      </Bloque>
    </>
  );
}
