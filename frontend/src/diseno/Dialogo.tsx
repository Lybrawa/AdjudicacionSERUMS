import { useEffect, useId, useRef, type ReactNode } from 'react';
import { Boton } from './Boton';
import estilos from './Dialogo.module.css';

interface Props {
  titulo: string;
  abierto: boolean;
  alCerrar: () => void;
  acciones?: ReactNode;
  children?: ReactNode;
}

/**
 * Diálogo modal nativo: `showModal()` atrapa el foco y Esc lo cierra; al cerrarse, el foco vuelve
 * al elemento que lo abrió. Se monta solo mientras está abierto.
 */
export function Dialogo({ titulo, abierto, alCerrar, acciones, children }: Props) {
  if (!abierto) return null;
  return (
    <DialogoAbierto titulo={titulo} alCerrar={alCerrar} acciones={acciones}>
      {children}
    </DialogoAbierto>
  );
}

function DialogoAbierto({ titulo, alCerrar, acciones, children }: Omit<Props, 'abierto'>) {
  const ref = useRef<HTMLDialogElement>(null);
  const idTitulo = useId();

  useEffect(() => {
    const d = ref.current!;
    const previo = document.activeElement as HTMLElement | null;
    if (typeof d.showModal === 'function') d.showModal();
    else d.setAttribute('open', '');
    return () => {
      if (typeof d.close === 'function' && d.open) d.close();
      previo?.focus?.();
    };
  }, []);

  return (
    <dialog
      ref={ref}
      className={estilos.dialogo}
      aria-labelledby={idTitulo}
      onCancel={(e) => {
        e.preventDefault();
        alCerrar();
      }}
    >
      <div className={estilos.cabecera}>
        <h2 id={idTitulo} className={estilos.titulo}>
          {titulo}
        </h2>
        <Boton variante="fantasma" icono="cerrar" etiqueta="Cerrar" onClick={alCerrar} />
      </div>
      <div className={estilos.cuerpo}>{children}</div>
      {acciones && <div className={estilos.acciones}>{acciones}</div>}
    </dialog>
  );
}
