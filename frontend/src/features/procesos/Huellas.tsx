import { peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import type { components } from '../../api/schema';
import { MensajeProblema } from '../../components/MensajeProblema';
import { claves, fechaHora } from './api';

type Huella = components['schemas']['Huella'];
interface Resultado {
  elemento: string;
  guardada: string;
  recalculada: string;
  publicada?: string | null;
  coincide: boolean;
}

const nombres: Record<string, string> = { CONFIGURACION: 'Configuración', OFERTA: 'Oferta', PADRON: 'Padrón' };

/** Huellas de integridad de cada cierre y su verificación (FR-028, FR-029, RN-035). */
export function Huellas({ procesoId }: { procesoId: string }) {
  const q = useConsulta<Huella[]>([...claves.proceso(procesoId), 'huellas'], `/procesos/${procesoId}/huellas`);
  const verificar = useOperacion(
    () => peticion<{ resultados: Resultado[] }>(`/procesos/${procesoId}/huellas/verificar`, { metodo: 'POST' }),
    // Si no coincide, el proceso queda comprometido con un incidente y avisos nuevos (RN-044).
    [claves.proceso(procesoId), ['avisos']],
  );
  if (q.isPending) return <p role="status">Cargando huellas…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  if (q.data.length === 0) return <p>El proceso aún no se ha cerrado: no tiene huellas.</p>;
  return (
    <div>
      <table className="tabla">
        <caption>Huellas SHA-256 por cierre</caption>
        <thead>
          <tr>
            {['Cierre', 'Elemento', 'Huella', 'Calculada', 'Resolución'].map((t) => (
              <th key={t} scope="col">
                {t}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {q.data.map((h) => (
            <tr key={`${h.cierre}-${h.elemento}`}>
              <td>{h.cierre}</td>
              <td>{nombres[h.elemento] ?? h.elemento}</td>
              <td className="huella">{h.valor}</td>
              <td>
                {fechaHora(h.calculada_en)}
                {h.calculada_por ? ` · ${h.calculada_por}` : ''}
              </td>
              <td>{h.reapertura_id ? 'Corrección' : 'Cierre inicial'}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <div className="acciones">
        <button type="button" className="boton" disabled={verificar.isPending} onClick={() => verificar.mutate(undefined)}>
          {verificar.isPending ? 'Verificando…' : 'Verificar huellas'}
        </button>
      </div>
      <MensajeProblema error={verificar.error} />
      {verificar.data && (
        <div role="status">
          <ul>
            {verificar.data.resultados.map((r) => (
              <li key={r.elemento}>
                {nombres[r.elemento] ?? r.elemento}: {r.coincide ? 'coincide' : 'NO coincide'}
                {!r.coincide && <span className="huella"> (guardada {r.guardada}, recalculada {r.recalculada})</span>}
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}
