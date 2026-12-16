import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react';
import { Icono } from './Icono';
import estilos from './Lista.module.css';

interface Props {
  etiqueta: string;
  /** Cada opción es [valor, texto]. */
  opciones: readonly (readonly [string, string])[];
  valor: string;
  alCambiar: (valor: string) => void;
  /** Filtro aplicado: resaltado celeste y «(filtro activo)» en el nombre (RI-012). */
  activo?: boolean;
  deshabilitada?: boolean;
  ayuda?: string;
  /** Nombre solo para lectores de pantalla: la lista ya se explica por su valor («Todas las regiones»). */
  etiquetaOculta?: boolean;
  /** Si se indica, incluye un <select> oculto para enviar formularios. */
  nombre?: string;
}

const normalizar = (t: string) => t.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();

/**
 * Lista desplegable propia con el patrón «select-only combobox» de WAI-ARIA APG (R-08): flechas,
 * Inicio/Fin, escribir para buscar, Enter o Espacio para elegir y Esc para cerrar.
 */
export function Lista({ etiqueta, opciones, valor, alCambiar, activo, deshabilitada, ayuda, nombre, etiquetaOculta }: Props) {
  const id = useId();
  const [abierta, setAbierta] = useState(false);
  const elegido = Math.max(0, opciones.findIndex(([v]) => v === valor));
  const [actual, setActual] = useState(elegido);
  const raiz = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!abierta) return;
    const fuera = (e: PointerEvent) => {
      if (!raiz.current?.contains(e.target as Node)) setAbierta(false);
    };
    document.addEventListener('pointerdown', fuera);
    return () => document.removeEventListener('pointerdown', fuera);
  }, [abierta]);

  const abrir = (en = elegido) => {
    setActual(en);
    setAbierta(true);
  };
  const elegir = (i: number) => {
    setAbierta(false);
    if (opciones[i][0] !== valor) alCambiar(opciones[i][0]);
  };
  const ultimo = opciones.length - 1;

  const alTeclear = (e: KeyboardEvent) => {
    if (deshabilitada) return;
    const k = e.key;
    if (k.length === 1 && k !== ' ' && !e.ctrlKey && !e.metaKey && !e.altKey) {
      // Escribir busca la siguiente opción que empieza con esa letra.
      const desde = abierta ? actual : elegido;
      for (let n = 1; n <= opciones.length; n++) {
        const i = (desde + n) % opciones.length;
        if (normalizar(opciones[i][1]).startsWith(normalizar(k))) {
          abrir(i);
          break;
        }
      }
      e.preventDefault();
      return;
    }
    if (!abierta) {
      const mapa: Record<string, number> = { ArrowDown: elegido, ArrowUp: elegido, Enter: elegido, ' ': elegido, Home: 0, End: ultimo };
      if (k in mapa) {
        e.preventDefault();
        abrir(mapa[k]);
      }
      return;
    }
    const mover: Record<string, number> = {
      ArrowDown: Math.min(actual + 1, ultimo),
      ArrowUp: Math.max(actual - 1, 0),
      Home: 0,
      End: ultimo,
      PageDown: Math.min(actual + 10, ultimo),
      PageUp: Math.max(actual - 10, 0),
    };
    if (k in mover) {
      e.preventDefault();
      setActual(mover[k]);
    } else if (k === 'Enter' || k === ' ') {
      e.preventDefault();
      elegir(actual);
    } else if (k === 'Escape') {
      e.preventDefault();
      setAbierta(false);
    } else if (k === 'Tab') {
      setAbierta(false);
    }
  };

  const idOpcion = (i: number) => `${id}-op-${i}`;
  return (
    <div className={estilos.lista} ref={raiz}>
      <span id={`${id}-etiqueta`} className={etiquetaOculta ? 'solo-lector' : estilos.etiqueta}>
        {etiqueta}
      </span>
      {activo && (
        <span id={`${id}-activo`} className="solo-lector">
          (filtro activo)
        </span>
      )}
      <div
        role="combobox"
        tabIndex={deshabilitada ? -1 : 0}
        className={estilos.control}
        data-activo={activo || undefined}
        aria-labelledby={`${id}-etiqueta${activo ? ` ${id}-activo` : ''}`}
        aria-describedby={ayuda ? `${id}-ayuda` : undefined}
        aria-haspopup="listbox"
        aria-expanded={abierta}
        aria-controls={`${id}-lista`}
        aria-activedescendant={abierta ? idOpcion(actual) : undefined}
        aria-disabled={deshabilitada || undefined}
        onClick={() => !deshabilitada && (abierta ? setAbierta(false) : abrir())}
        onKeyDown={alTeclear}
        onBlur={(e) => {
          if (e.relatedTarget && !raiz.current?.contains(e.relatedTarget as Node)) setAbierta(false);
        }}
      >
        <span className={estilos.valor}>{opciones[elegido]?.[1] ?? ''}</span>
        <Icono nombre="abajo" decorativo className={estilos.flecha} />
      </div>
      <ul role="listbox" id={`${id}-lista`} aria-labelledby={`${id}-etiqueta`} className={estilos.opciones} hidden={!abierta} tabIndex={-1}>
        {opciones.map(([v, texto], i) => (
          <li
            key={v}
            id={idOpcion(i)}
            role="option"
            aria-selected={i === elegido}
            data-actual={i === actual || undefined}
            className={estilos.opcion}
            onPointerMove={() => setActual(i)}
            onClick={() => elegir(i)}
          >
            {texto}
            {i === elegido && <Icono nombre="check" decorativo />}
          </li>
        ))}
      </ul>
      {ayuda && (
        <span id={`${id}-ayuda`} className={estilos.ayuda}>
          {ayuda}
        </span>
      )}
      {nombre && (
        <select name={nombre} value={valor} onChange={() => {}} aria-hidden="true" tabIndex={-1} hidden>
          {opciones.map(([v, t]) => (
            <option key={v} value={v}>
              {t}
            </option>
          ))}
        </select>
      )}
    </div>
  );
}
