import type { Usuario } from '../../api/consultas';
import { BotonEnlace } from '../../diseno';
import { Bloque } from './Bloque';
import { BloqueAvisos } from './BloqueAvisos';
import { activos, usePorAprobar, useProcesos, type Pendiente } from './consultas';
import { fechaLarga, nombreCorto, saludo } from './configuracion';
import estilos from './Tablero.module.css';

const ANCLA: Record<Pendiente['tipo'], string> = { oferta: 'titulo-oferta', padron: 'titulo-padron', reapertura: 'titulo-correccion' };

/** Tablero del Aprobador DIGEP (T055): «Por aprobar» primero y los avisos de integridad. */
export function TableroAprobador({ usuario }: { usuario: Usuario }) {
  const procesos = useProcesos();
  const pendientes = usePorAprobar(activos(procesos.data));
  // Mientras llegan los procesos el bloque se muestra cargando; si fallan, con su error.
  const fuente = procesos.error ? { ...pendientes, error: procesos.error, refetch: procesos.refetch } : procesos.isPending ? { ...pendientes, datos: undefined } : pendientes;
  return (
    <div className="pila-l">
      <div className="pila-s">
        <h1>
          {saludo()}, {nombreCorto(usuario)}.
        </h1>
        <p>{fechaLarga()}</p>
      </div>
      <Bloque titulo="Por aprobar" fuente={fuente} vacio="No hay nada esperando su aprobación." esVacio={(ps) => ps.length === 0}>
        {(ps) => (
          <ul className={estilos.lista}>
            {ps.map((p, i) => (
              <li key={`${p.tipo}-${p.proceso.id}-${i}`} className={estilos.elemento}>
                <div>
                  <p className={estilos.principal}>{p.detalle}</p>
                  <p className={estilos.secundario}>Proceso {p.proceso.nombre}</p>
                </div>
                <BotonEnlace a={`/procesos/${p.proceso.id}#${ANCLA[p.tipo]}`} variante="secundario">
                  Revisar{' '}<span className="solo-lector">{p.detalle.toLowerCase()} del proceso {p.proceso.nombre}</span>
                </BotonEnlace>
              </li>
            ))}
          </ul>
        )}
      </Bloque>
      <BloqueAvisos usuario={usuario} />
    </div>
  );
}
