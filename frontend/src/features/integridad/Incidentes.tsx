import { useState } from 'react';
import { useConsulta } from '../../api/consultas';
import { Estado } from '../../components/Estado';
import { MensajeProblema } from '../../components/MensajeProblema';
import { fechaHora } from '../procesos/api';
import { DetalleIncidente } from './DetalleIncidente';
import { clavesIntegridad, nombresElemento, type Incidente } from './api';

interface Props {
  procesoId: string;
  /** Aprobador DIGEP: puede restaurar y registrar la resolución. */
  puedeDecidir?: boolean;
}

/** Incidentes de integridad del proceso (FR-073 a FR-077). */
export function Incidentes({ procesoId, puedeDecidir = false }: Props) {
  const [abierto, setAbierto] = useState<string | null>(null);
  const q = useConsulta<Incidente[]>(clavesIntegridad.incidentes(procesoId), `/procesos/${procesoId}/incidentes`);
  if (q.isPending) return <p role="status">Cargando incidentes…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  if (q.data.length === 0) return <p>No se ha detectado ninguna alteración.</p>;
  return (
    <div>
      <table className="tabla">
        <caption>Incidentes de integridad</caption>
        <thead>
          <tr>
            {['Detectado', 'Origen', 'Elementos', 'Estado', 'Resolución', ''].map((t, i) => (
              <th key={i} scope="col">
                {t}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {q.data.map((i) => (
            <tr key={i.id}>
              <td>{fechaHora(i.detectado_en)}</td>
              <td>{i.origen}</td>
              <td>{i.elementos.map((e) => nombresElemento[e] ?? e).join(', ')}</td>
              <td>
                <Estado valor={i.estado} />
              </td>
              <td>{i.resolucion_numero ?? '—'}</td>
              <td>
                <button type="button" className="boton" onClick={() => setAbierto(abierto === i.id ? null : i.id)} aria-expanded={abierto === i.id}>
                  {abierto === i.id ? 'Ocultar detalle' : 'Ver detalle'}
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      {abierto && <DetalleIncidente incidenteId={abierto} procesoId={procesoId} puedeDecidir={puedeDecidir} />}
    </div>
  );
}
