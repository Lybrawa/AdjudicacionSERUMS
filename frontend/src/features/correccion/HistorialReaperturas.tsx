import { useState } from 'react';
import { useConsulta } from '../../api/consultas';
import { Estado } from '../../components/Estado';
import { MensajeProblema } from '../../components/MensajeProblema';
import { fechaHora } from '../procesos/api';
import { clavesCorreccion, type Reapertura } from './api';
import { VistaPreviaCambios } from './VistaPreviaCambios';

/** Historial de reaperturas del proceso con su resolución, decisión, huellas e informe (FR-057). */
export function HistorialReaperturas({ procesoId }: { procesoId: string }) {
  const [abierto, setAbierto] = useState<string | null>(null);
  const q = useConsulta<Reapertura[]>(clavesCorreccion.reaperturas(procesoId), `/procesos/${procesoId}/reaperturas`);
  if (q.isPending) return <p role="status">Cargando reaperturas…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  if (q.data.length === 0) return <p>El proceso no ha tenido reaperturas.</p>;
  return (
    <>
      <table className="tabla">
        <caption>Reaperturas</caption>
        <thead>
          <tr>
            <th scope="col">Resolución</th>
            <th scope="col">Estado</th>
            <th scope="col">Solicitada</th>
            <th scope="col">Decidida</th>
            <th scope="col">Huellas</th>
            <th scope="col">Informe</th>
          </tr>
        </thead>
        <tbody>
          {q.data.map((x) => (
            <tr key={x.id}>
              <td>{x.resolucion_numero}</td>
              <td>
                <Estado valor={x.estado} />
                {x.motivo_rechazo && ` ${x.motivo_rechazo}`}
                {x.motivo_cancelacion && ` ${x.motivo_cancelacion}`}
              </td>
              <td>
                {x.solicitada_por}, {fechaHora(x.solicitada_en)}
              </td>
              <td>{x.decidida_por ? `${x.decidida_por}, ${fechaHora(x.decidida_en ?? undefined)}` : '—'}</td>
              <td>
                {x.huellas_nuevas && x.huellas_nuevas.length > 0
                  ? `Cierre anterior: ${x.huellas_anteriores?.length ?? 0}; nuevas: ${x.huellas_nuevas.length}`
                  : '—'}
              </td>
              <td>
                {x.estado === 'CERRADA' && (
                  <button type="button" className="boton" onClick={() => setAbierto(abierto === x.id ? null : x.id)}>
                    {abierto === x.id ? 'Ocultar informe' : 'Ver informe'}
                  </button>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      {abierto && <VistaPreviaCambios reaperturaId={abierto} />}
    </>
  );
}
