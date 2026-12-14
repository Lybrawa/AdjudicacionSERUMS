import { useId, useRef, useState } from 'react';
import { Boton } from './Boton';
import { Icono } from './Icono';
import estilos from './SubirArchivo.module.css';

/** Máximo de 001 para cualquier archivo cargado. */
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
  alElegir: (archivo: File | null) => void;
  deshabilitado?: boolean;
}

/**
 * Carga de archivo: arrastrar y soltar, y siempre el botón «Elegir archivo» (WCAG 2.5.7). Anuncia el
 * archivo elegido y valida el tamaño máximo antes de enviar, como en 001.
 */
export function SubirArchivo({ etiqueta, aceptar = '.xlsx,.csv', tamanoMaximo = TAMANO_MAXIMO, alElegir, deshabilitado }: Props) {
  const id = useId();
  const entrada = useRef<HTMLInputElement>(null);
  const [archivo, setArchivo] = useState<File | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [sobre, setSobre] = useState(false);

  const tomar = (f: File | null) => {
    if (f && f.size > tamanoMaximo) {
      setArchivo(null);
      setError(`El archivo pesa ${formatoTamano(f.size)}; el máximo es ${formatoTamano(tamanoMaximo)}. Elija un archivo más pequeño.`);
      alElegir(null);
      return;
    }
    setError(null);
    setArchivo(f);
    alElegir(f);
  };

  return (
    <div className={estilos.subir}>
      <label htmlFor={id} className={estilos.etiqueta}>
        {etiqueta}
      </label>
      <div
        data-zona
        data-sobre={sobre}
        data-deshabilitado={!!deshabilitado}
        className={estilos.zona}
        onDragOver={(e) => {
          e.preventDefault();
          if (!deshabilitado) setSobre(true);
        }}
        onDragLeave={() => setSobre(false)}
        onDrop={(e) => {
          e.preventDefault();
          setSobre(false);
          if (!deshabilitado) tomar(e.dataTransfer.files?.[0] ?? null);
        }}
      >
        <Icono nombre="subir" decorativo tamano="grande" />
        <span>Arrastre el archivo aquí o</span>
        <Boton variante="secundario" icono="archivo" disabled={deshabilitado} onClick={() => entrada.current?.click()}>
          Elegir archivo
        </Boton>
        <input
          ref={entrada}
          id={id}
          type="file"
          accept={aceptar}
          disabled={deshabilitado}
          className="solo-lector"
          tabIndex={-1}
          aria-describedby={`${id}-info`}
          aria-invalid={error ? true : undefined}
          onChange={(e) => tomar(e.target.files?.[0] ?? null)}
        />
      </div>
      {error ? (
        <span id={`${id}-info`} role="alert" className={estilos.error}>
          <Icono nombre="error" decorativo />
          {error}
        </span>
      ) : (
        <span id={`${id}-info`} role={archivo ? 'status' : undefined} className={estilos.info}>
          {archivo ? `Archivo elegido: ${archivo.name} · ${formatoTamano(archivo.size)}` : `Formatos ${aceptar}; máximo ${formatoTamano(tamanoMaximo)}.`}
        </span>
      )}
    </div>
  );
}
