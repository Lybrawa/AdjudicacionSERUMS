import { useEffect, useId, useRef, type ReactNode } from 'react';

interface Props {
  abierto: boolean;
  titulo: string;
  children: ReactNode;
  textoConfirmar?: string;
  ocupado?: boolean;
  onConfirmar: () => void;
  onCancelar: () => void;
}

/**
 * Diálogo de confirmación modal. `showModal()` atrapa el foco dentro del diálogo y Escape lo
 * cierra; al cerrarse, el foco vuelve al elemento que lo abrió.
 */
export function Dialogo({ abierto, titulo, children, textoConfirmar = 'Confirmar', ocupado, onConfirmar, onCancelar }: Props) {
  const ref = useRef<HTMLDialogElement>(null);
  const previo = useRef<Element | null>(null);
  const idTitulo = useId();

  useEffect(() => {
    const d = ref.current;
    if (!d) return;
    if (abierto && !d.open) {
      previo.current = document.activeElement;
      if (typeof d.showModal === 'function') d.showModal();
      else d.setAttribute('open', '');
    } else if (!abierto && d.open) {
      if (typeof d.close === 'function') d.close();
      else d.removeAttribute('open');
      (previo.current as HTMLElement | null)?.focus?.();
    }
  }, [abierto]);

  return (
    <dialog
      ref={ref}
      aria-labelledby={idTitulo}
      onCancel={(e) => {
        e.preventDefault();
        onCancelar();
      }}
    >
      <h2 id={idTitulo}>{titulo}</h2>
      {children}
      <div className="acciones">
        <button type="button" className="boton boton-primario" disabled={ocupado} onClick={onConfirmar}>
          {ocupado ? 'Procesando…' : textoConfirmar}
        </button>
        <button type="button" className="boton" onClick={onCancelar}>
          Cancelar
        </button>
      </div>
    </dialog>
  );
}
