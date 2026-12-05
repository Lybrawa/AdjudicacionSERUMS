import { Link } from 'react-router';
import { peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { fechaHora } from '../procesos/api';
import { clavesIntegridad, type Aviso } from './api';

/** Avisos de incidentes para el Aprobador DIGEP y el Auditor (FR-074). Sin `todos`, solo los no
 *  leídos y nada si no hay; con `todos`, el historial completo. */
export function BandejaAvisos({ todos = false }: { todos?: boolean }) {
  const q = useConsulta<Aviso[]>(clavesIntegridad.avisos(todos), '/avisos', todos ? { consulta: { no_leidos: 'false' } } : undefined);
  const leer = useOperacion((id: string) => peticion(`/avisos/${id}/leer`, { metodo: 'POST' }), [['avisos']]);
  if (q.isPending) return todos ? <p role="status">Cargando avisos…</p> : null;
  if (q.error) return <MensajeProblema error={q.error} />;
  if (q.data.length === 0) return todos ? <p>No hay avisos.</p> : null;
  return (
    <section aria-label={todos ? 'Avisos' : 'Avisos sin leer'} className="aviso bandeja-avisos">
      {!todos && <h2>Avisos sin leer</h2>}
      <ul>
        {q.data.map((a) => (
          <li key={a.id}>
            <p>
              <strong>{fechaHora(a.creado_en)}</strong> · {a.texto} <Link to={`/procesos/${a.proceso_id}`}>Ver el proceso</Link>
            </p>
            {!a.leido && (
              <button type="button" className="boton" disabled={leer.isPending} onClick={() => leer.mutate(a.id)}>
                Marcar como leído{' '}<span className="solo-lector">el aviso del {fechaHora(a.creado_en)}</span>
              </button>
            )}
          </li>
        ))}
      </ul>
      <MensajeProblema error={leer.error} />
    </section>
  );
}
