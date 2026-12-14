import { Link } from 'react-router';
import { peticion } from '../../api/cliente';
import { useOperacion, type Usuario } from '../../api/consultas';
import { Boton } from '../../diseno';
import { fechaHora } from '../procesos/api';
import { Bloque, fuenteDe } from './Bloque';
import { useAvisos } from './consultas';
import estilos from './Tablero.module.css';

/** Avisos de integridad sin leer; marcar como leído es la única acción permitida al Auditor (US2-4). */
export function BloqueAvisos({ usuario }: { usuario: Usuario }) {
  const avisos = useAvisos(usuario);
  const leer = useOperacion((id: string) => peticion(`/avisos/${id}/leer`, { metodo: 'POST' }), [['avisos']]);
  return (
    <Bloque titulo="Avisos de integridad" fuente={fuenteDe(avisos)} vacio="No hay avisos sin leer." esVacio={(as) => as.length === 0}>
      {(as) => (
        <ul className={estilos.lista}>
          {as.map((a) => (
            <li key={a.id} className={estilos.elemento}>
              <div>
                <p className={estilos.principal}>{a.texto}</p>
                <p className={estilos.secundario}>
                  {fechaHora(a.creado_en)} · <Link to={`/procesos/${a.proceso_id}`}>Ver el proceso</Link>
                </p>
              </div>
              <Boton variante="secundario" icono="check" cargando={leer.isPending && leer.variables === a.id} onClick={() => leer.mutate(a.id)}>
                Marcar como leído
              </Boton>
            </li>
          ))}
        </ul>
      )}
    </Bloque>
  );
}
