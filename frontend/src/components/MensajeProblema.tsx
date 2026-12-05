import { ErrorApi } from '../api/cliente';

/** Muestra el código y el detalle de un Problema de la API, anunciado como alerta. */
export function MensajeProblema({ error }: { error: unknown }) {
  if (!error) return null;
  const e = error instanceof ErrorApi ? error : null;
  return (
    <div className="problema" role="alert">
      <p>
        <strong>{e?.codigo ? `${e.codigo}: ` : ''}</strong>
        {error instanceof Error ? error.message : String(error)}
      </p>
      {e?.problema.faltantes && e.problema.faltantes.length > 0 && (
        <ul>
          {e.problema.faltantes.map((f) => (
            <li key={f}>{f}</li>
          ))}
        </ul>
      )}
    </div>
  );
}
