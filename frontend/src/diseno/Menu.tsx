import { useEffect, useId, useRef, useState, type KeyboardEvent, type ReactNode } from 'react';
import { Icono, type NombreIcono } from './Icono';
import estilos from './Menu.module.css';

export interface ElementoMenu {
  texto: string;
  alElegir: () => void;
  icono?: NombreIcono;
  /** Si algún elemento lo indica, el menú es de opción única (menuitemradio). */
  marcado?: boolean;
}

interface Props {
  /** Nombre del menú. */
  etiqueta: string;
  /** Contenido del botón que lo abre. */
  disparador: ReactNode;
  /** Nombre accesible del botón si el disparador es solo un ícono. */
  etiquetaDisparador?: string;
  elementos: ElementoMenu[];
  alinear?: 'inicio' | 'fin';
  className?: string;
}

/** Botón de menú con el patrón de APG: Enter, Espacio o flechas abren; Esc cierra y devuelve el foco. */
export function Menu({ etiqueta, disparador, etiquetaDisparador, elementos, alinear = 'fin', className }: Props) {
  const id = useId();
  const [abierto, setAbierto] = useState(false);
  const [foco, setFoco] = useState(0);
  const boton = useRef<HTMLButtonElement>(null);
  const items = useRef<(HTMLButtonElement | null)[]>([]);
  const raiz = useRef<HTMLDivElement>(null);
  const radio = elementos.some((e) => e.marcado !== undefined);

  useEffect(() => {
    if (abierto) items.current[foco]?.focus();
  }, [abierto, foco]);

  useEffect(() => {
    if (!abierto) return;
    const fuera = (e: PointerEvent) => {
      if (!raiz.current?.contains(e.target as Node)) setAbierto(false);
    };
    document.addEventListener('pointerdown', fuera);
    return () => document.removeEventListener('pointerdown', fuera);
  }, [abierto]);

  const abrir = (en: number) => {
    setFoco(en);
    setAbierto(true);
  };
  const cerrar = () => {
    setAbierto(false);
    boton.current?.focus();
  };
  const ultimo = elementos.length - 1;

  const alTeclearBoton = (e: KeyboardEvent) => {
    if (['Enter', ' ', 'ArrowDown'].includes(e.key)) {
      e.preventDefault();
      abrir(0);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      abrir(ultimo);
    }
  };
  const alTeclearMenu = (e: KeyboardEvent) => {
    const mover: Record<string, number> = {
      ArrowDown: foco === ultimo ? 0 : foco + 1,
      ArrowUp: foco === 0 ? ultimo : foco - 1,
      Home: 0,
      End: ultimo,
    };
    if (e.key in mover) {
      e.preventDefault();
      setFoco(mover[e.key]);
    } else if (e.key === 'Escape') {
      e.preventDefault();
      cerrar();
    } else if (e.key === 'Tab') {
      setAbierto(false);
    }
  };

  return (
    <div className={[estilos.menu, className].filter(Boolean).join(' ')} ref={raiz}>
      <button
        ref={boton}
        type="button"
        id={`${id}-boton`}
        className={estilos.disparador}
        aria-haspopup="menu"
        aria-expanded={abierto}
        aria-controls={abierto ? `${id}-menu` : undefined}
        aria-label={etiquetaDisparador}
        title={etiquetaDisparador}
        onClick={() => (abierto ? setAbierto(false) : abrir(0))}
        onKeyDown={alTeclearBoton}
      >
        {disparador}
      </button>
      {abierto && (
        <div role="menu" id={`${id}-menu`} aria-label={etiqueta} className={estilos.lista} data-alinear={alinear} onKeyDown={alTeclearMenu}>
          {elementos.map((el, n) => (
            <button
              key={el.texto}
              ref={(b) => {
                items.current[n] = b;
              }}
              type="button"
              role={radio ? 'menuitemradio' : 'menuitem'}
              aria-checked={radio ? !!el.marcado : undefined}
              tabIndex={-1}
              className={estilos.elemento}
              onClick={() => {
                el.alElegir();
                cerrar();
              }}
            >
              {el.icono && <Icono nombre={el.icono} decorativo />}
              <span>{el.texto}</span>
              {el.marcado && <Icono nombre="check" decorativo className={estilos.marca} />}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
