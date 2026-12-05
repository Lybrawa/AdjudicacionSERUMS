import { useId, useState } from 'react';

export const TAMANO_MAXIMO = 20 * 1024 * 1024;

export function formatoTamano(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

interface Props {
  etiqueta: string;
  aceptar?: string;
  tamanoMaximo?: number;
  onCambio: (archivo: File | null) => void;
}

/** Selector de archivo que muestra nombre y tamaño y valida el máximo antes de enviar. */
export function SubirArchivo({ etiqueta, aceptar = '.xlsx,.csv', tamanoMaximo = TAMANO_MAXIMO, onCambio }: Props) {
  const id = useId();
  const [archivo, setArchivo] = useState<File | null>(null);
  const [error, setError] = useState<string | null>(null);

  return (
    <div className="campo">
      <label htmlFor={id}>{etiqueta}</label>
      <input
        id={id}
        type="file"
        accept={aceptar}
        aria-describedby={`${id}-info`}
        aria-invalid={error ? true : undefined}
        onChange={(e) => {
          const f = e.target.files?.[0] ?? null;
          if (f && f.size > tamanoMaximo) {
            setArchivo(null);
            setError(`El archivo pesa ${formatoTamano(f.size)}; el máximo es ${formatoTamano(tamanoMaximo)}.`);
            onCambio(null);
            return;
          }
          setError(null);
          setArchivo(f);
          onCambio(f);
        }}
      />
      <span id={`${id}-info`} className={error ? 'error-campo' : 'ayuda'} role={error ? 'alert' : undefined}>
        {error ??
          (archivo
            ? `${archivo.name} · ${formatoTamano(archivo.size)}`
            : `Formatos ${aceptar}; máximo ${formatoTamano(tamanoMaximo)}.`)}
      </span>
    </div>
  );
}
