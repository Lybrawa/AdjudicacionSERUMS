import { useConsulta } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Tabla } from '../../components/Tabla';
import { claves, fechaHora, type Configuracion } from './api';

function valor(v: unknown): string {
  return Array.isArray(v) ? v.join(', ') : String(v);
}

/** Versiones de la configuración con autor, fecha y motivo (FR-007, RN-015). */
export function HistorialConfiguracion({ procesoId }: { procesoId: string }) {
  const q = useConsulta<Configuracion[]>(
    [...claves.proceso(procesoId), 'configuracion', 'versiones'],
    `/procesos/${procesoId}/configuracion/versiones`,
  );
  if (q.isPending) return <p role="status">Cargando historial…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  return (
    <>
      <Tabla
        titulo="Versiones de la configuración"
        filas={q.data}
        clave={(v) => String(v.numero)}
        vacio="Aún no hay versiones."
        columnas={[
          { titulo: 'Versión', celda: (v) => v.numero },
          { titulo: 'Autor', celda: (v) => v.creado_por },
          { titulo: 'Fecha', celda: (v) => fechaHora(v.creado_en) },
          { titulo: 'Motivo', celda: (v) => v.motivo || '—' },
          { titulo: 'Completa', celda: (v) => (v.completa ? 'Sí' : 'No') },
        ]}
      />
      {q.data.map((v) => (
        <details key={v.numero}>
          <summary>Reglas de la versión {v.numero}</summary>
          <dl className="lista-reglas">
            {v.reglas.map((r) => (
              <div key={r.clave}>
                <dt>{r.clave}</dt>
                <dd>
                  {valor(r.valor)} <span className="ayuda">({r.norma})</span>
                </dd>
              </div>
            ))}
          </dl>
        </details>
      ))}
    </>
  );
}
