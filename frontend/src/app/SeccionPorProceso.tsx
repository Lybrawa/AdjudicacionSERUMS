import { BotonEnlace, Insignia, Tabla } from '../diseno';
import { useProcesos } from '../features/tablero/consultas';
import { Bloque, fuenteDe } from '../features/tablero/Bloque';
import type { Proceso } from '../features/procesos/api';
import type { Seccion } from './secciones';

/**
 * Sección que vive dentro de cada proceso (oferta, padrón, cargas, correcciones, auditoría): pide
 * elegir el proceso y lleva a su parte de la página del proceso. US5 la reemplaza por su pantalla.
 */
export function SeccionPorProceso({ seccion }: { seccion: Seccion }) {
  const procesos = useProcesos();
  const columnas = [
    { titulo: 'Proceso', celda: (p: Proceso) => p.nombre },
    { titulo: 'Estado', celda: (p: Proceso) => <Insignia estado={p.estado} /> },
    {
      titulo: 'Acción',
      celda: (p: Proceso) => (
        <BotonEnlace a={`/procesos/${p.id}#${seccion.ancla}`} variante="fantasma">
          Abrir{' '}<span className="solo-lector">{seccion.nombre.toLowerCase()} del proceso {p.nombre}</span>
        </BotonEnlace>
      ),
    },
  ];
  return (
    <div className="pila-l">
      <h1>{seccion.nombre}</h1>
      <Bloque titulo="Elija el proceso" fuente={fuenteDe(procesos)} vacio="Aún no hay procesos." esVacio={(ps) => ps.length === 0}>
        {(ps) => <Tabla titulo={`Procesos con ${seccion.nombre.toLowerCase()}`} columnas={columnas} filas={ps} clave={(p) => p.id} controlDensidad={false} />}
      </Bloque>
    </div>
  );
}
