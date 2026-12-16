import { Link } from 'react-router';
import { peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import { Boton, Estado, MensajeProblema, Tarjeta } from '../../diseno';
import { fechaHora } from '../procesos/api';
import { clavesIntegridad, type Aviso } from './api';
import estilos from './Integridad.module.css';

/** Avisos de incidentes para el Aprobador DIGEP y el Auditor (FR-074). Sin `todos`, solo los no
 *  leídos y nada si no hay; con `todos`, el historial completo. */
export function BandejaAvisos({ todos = false }: { todos?: boolean }) {
  const q = useConsulta<Aviso[]>(clavesIntegridad.avisos(todos), '/avisos', todos ? { consulta: { no_leidos: 'false' } } : undefined);
  const leer = useOperacion((id: string) => peticion(`/avisos/${id}/leer`, { metodo: 'POST' }), [['avisos']]);
  if (q.isPending) return todos ? <Estado tipo="cargando" mensaje="Cargando avisos…" /> : null;
  if (q.error) return <MensajeProblema error={q.error} />;
  if (q.data.length === 0)
    return todos ? (
      <Tarjeta vidrio>
        <Estado tipo="vacio" mensaje="No hay avisos." />
      </Tarjeta>
    ) : null;
  const lista = (
    <div className={estilos.pila}>
      <ul className={estilos.avisos}>
        {q.data.map((a) => (
          <li key={a.id} className={estilos.aviso}>
            <p className={estilos.texto}>
              <span className={estilos.fecha}>{fechaHora(a.creado_en)}</span> · {a.texto}{' '}
              <Link to={`/procesos/${a.proceso_id}`}>Ver el proceso</Link>
            </p>
            {!a.leido && (
              <Boton variante="secundario" icono="check" disabled={leer.isPending} onClick={() => leer.mutate(a.id)}>
                Marcar como leído <span className="solo-lector">el aviso del {fechaHora(a.creado_en)}</span>
              </Boton>
            )}
          </li>
        ))}
      </ul>
      <MensajeProblema error={leer.error} />
    </div>
  );
  if (todos) return <section aria-label="Avisos">{lista}</section>;
  // La tarjeta es la región «Avisos sin leer» (section con aria-labelledby a su título).
  return <Tarjeta titulo="Avisos sin leer">{lista}</Tarjeta>;
}
