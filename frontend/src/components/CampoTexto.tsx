import { useId, type InputHTMLAttributes } from 'react';

interface Props extends Omit<InputHTMLAttributes<HTMLInputElement>, 'id'> {
  etiqueta: string;
  ayuda?: string;
  error?: string;
  multilinea?: boolean;
}

/** Campo con etiqueta asociada, ayuda y error anunciados por lectores de pantalla. */
export function CampoTexto({ etiqueta, ayuda, error, multilinea, ...resto }: Props) {
  const id = useId();
  const idAyuda = ayuda ? `${id}-ayuda` : undefined;
  const idError = error ? `${id}-error` : undefined;
  const descritoPor = [idAyuda, idError].filter(Boolean).join(' ') || undefined;
  return (
    <div className="campo">
      <label htmlFor={id}>
        {etiqueta}
        {resto.required ? ' (obligatorio)' : ''}
      </label>
      {multilinea ? (
        <textarea
          id={id}
          aria-describedby={descritoPor}
          aria-invalid={error ? true : undefined}
          value={resto.value as string}
          onChange={resto.onChange as never}
          required={resto.required}
          rows={3}
        />
      ) : (
        <input id={id} aria-describedby={descritoPor} aria-invalid={error ? true : undefined} {...resto} />
      )}
      {ayuda && (
        <span id={idAyuda} className="ayuda">
          {ayuda}
        </span>
      )}
      {error && (
        <span id={idError} className="error-campo">
          {error}
        </span>
      )}
    </div>
  );
}
