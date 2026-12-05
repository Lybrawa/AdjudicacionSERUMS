import { useConsulta } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { accionesCambio, nombresElemento } from '../integridad/api';
import { clavesCorreccion, type InformeCambios } from './api';

type Valores = Record<string, string> | null | undefined;

function detalle(campos: string[] | undefined, antes: Valores, despues: Valores): string {
  if (!campos || campos.length === 0) return '';
  return campos.map((c) => `${c}: ${antes?.[c] ?? '—'} → ${despues?.[c] ?? '—'}`).join('; ');
}

/**
 * Cambios entre lo congelado y lo corregido frente al alcance de la resolución (FR-060, FR-062):
 * vista previa antes de cerrar la corrección e informe guardado después.
 */
export function VistaPreviaCambios({ reaperturaId }: { reaperturaId: string }) {
  const q = useConsulta<InformeCambios>(clavesCorreccion.informe(reaperturaId), `/reaperturas/${reaperturaId}/informe-cambios`);
  if (q.isPending) return <p role="status">Comparando lo congelado con lo corregido…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  const inf = q.data;
  return (
    <div>
      {inf.coincide_con_alcance ? (
        <p className="aviso-ok">Los cambios coinciden con el alcance de la resolución: se puede cerrar la corrección.</p>
      ) : (
        <p className="aviso">
          Los cambios no coinciden con el alcance: corrija lo que sobra o complete lo que falta antes de cerrar.
        </p>
      )}
      {inf.cambios.length > 0 ? (
        <table className="tabla">
          <caption>Cambios hechos en la corrección</caption>
          <thead>
            <tr>
              <th scope="col">Elemento</th>
              <th scope="col">Registro</th>
              <th scope="col">Cambio</th>
              <th scope="col">Detalle</th>
              <th scope="col">Según la resolución</th>
            </tr>
          </thead>
          <tbody>
            {inf.cambios.map((c) => (
              <tr key={`${c.elemento}-${c.clave}`}>
                <td>{nombresElemento[c.elemento] ?? c.elemento}</td>
                <td>{c.clave}</td>
                <td>{accionesCambio[c.accion] ?? c.accion}</td>
                <td>{detalle(c.campos, c.valor_anterior, c.valor_nuevo)}</td>
                <td>{c.en_alcance ? 'Autorizado' : 'Fuera del alcance'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : (
        <p>Aún no hay cambios respecto de lo congelado.</p>
      )}
      {inf.faltantes.length > 0 && (
        <>
          <h4>Cambios declarados que faltan</h4>
          <ul>
            {inf.faltantes.map((c) => (
              <li key={`${c.elemento}-${c.clave}`}>
                {nombresElemento[c.elemento] ?? c.elemento} {c.clave}: {accionesCambio[c.accion] ?? c.accion}
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  );
}
