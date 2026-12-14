import { useId, type InputHTMLAttributes, type TextareaHTMLAttributes } from 'react';
import { Icono } from './Icono';
import estilos from './Campo.module.css';

interface Comunes {
  etiqueta: string;
  ayuda?: string;
  error?: string;
}

type PropsCampo = Comunes &
  (
    | ({ multilinea?: false } & Omit<InputHTMLAttributes<HTMLInputElement>, 'id'>)
    | ({ multilinea: true } & Omit<TextareaHTMLAttributes<HTMLTextAreaElement>, 'id'>)
  );

/**
 * Campo de texto con etiqueta, ayuda y error asociados (FR-004). Permite pegar y los gestores de
 * contraseñas (WCAG 3.3.8): no bloquea ningún evento del navegador.
 */
export function Campo(props: PropsCampo) {
  const id = useId();
  const { etiqueta, ayuda, error, ...resto } = props;
  const idAyuda = ayuda ? `${id}-ayuda` : undefined;
  const idError = error ? `${id}-error` : undefined;
  const a11y = {
    id,
    'aria-describedby': [idAyuda, idError].filter(Boolean).join(' ') || undefined,
    'aria-invalid': error ? true : undefined,
    className: estilos.control,
  };
  return (
    <div className={estilos.campo}>
      <label htmlFor={id} className={estilos.etiqueta}>
        {etiqueta}
        {resto.required ? ' (obligatorio)' : ''}
      </label>
      {resto.multilinea ? (
        <textarea {...omitir(resto as TextareaHTMLAttributes<HTMLTextAreaElement> & { multilinea?: boolean })} {...a11y} rows={resto.rows ?? 3} />
      ) : (
        <input {...omitir(resto as InputHTMLAttributes<HTMLInputElement> & { multilinea?: boolean })} {...a11y} />
      )}
      {ayuda && (
        <span id={idAyuda} className={estilos.ayuda}>
          {ayuda}
        </span>
      )}
      {error && (
        <span id={idError} className={estilos.error}>
          <Icono nombre="error" decorativo />
          {error}
        </span>
      )}
    </div>
  );
}

function omitir<T extends { multilinea?: boolean }>({ multilinea, ...r }: T) {
  void multilinea;
  return r;
}
