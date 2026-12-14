import type { AnchorHTMLAttributes, ButtonHTMLAttributes, ReactNode } from 'react';
import { Link } from 'react-router';
import { Icono, type NombreIcono } from './Icono';
import estilos from './Boton.module.css';

/** `claro`: botón blanco sobre una foto (prototipo v9, tarjeta del proceso). */
export type VarianteBoton = 'primario' | 'secundario' | 'peligro' | 'fantasma' | 'claro';

interface Comunes {
  variante?: VarianteBoton;
  icono?: NombreIcono;
  tamano?: 'normal' | 'grande';
  /** Nombre accesible cuando el botón solo muestra un ícono. */
  etiqueta?: string;
  children?: ReactNode;
}

function Contenido({ icono, etiqueta, children }: Pick<Comunes, 'icono' | 'etiqueta' | 'children'>) {
  return (
    <>
      {icono && <Icono nombre={icono} decorativo />}
      {children}
      {!children && etiqueta && <span className="solo-lector">{etiqueta}</span>}
    </>
  );
}

type PropsBoton = Comunes & Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'children'> & { cargando?: boolean };

/** Botón del sistema (FR-004): mínimo 44 × 44 px (FR-019); con `cargando` queda ocupado. */
export function Boton({ variante = 'primario', icono, tamano = 'normal', etiqueta, cargando, children, type = 'button', disabled, className, ...resto }: PropsBoton) {
  return (
    <button
      type={type}
      className={[estilos.boton, className].filter(Boolean).join(' ')}
      data-variante={variante}
      data-tamano={tamano}
      data-solo-icono={!children || undefined}
      disabled={disabled || cargando}
      aria-busy={cargando || undefined}
      title={!children ? etiqueta : undefined}
      {...resto}
    >
      {cargando ? (
        <>
          <span className={estilos.giro} aria-hidden="true" />
          {children ?? etiqueta}
          <span>Procesando…</span>
        </>
      ) : (
        <Contenido icono={icono} etiqueta={etiqueta}>
          {children}
        </Contenido>
      )}
    </button>
  );
}

type PropsEnlace = Comunes &
  Omit<AnchorHTMLAttributes<HTMLAnchorElement>, 'children' | 'href'> &
  ({ a: string; href?: never } | { href: string; a?: never });

/** Enlace con apariencia de botón, para navegar (ruta interna con `a`, o dirección con `href`). */
export function BotonEnlace({ variante = 'primario', icono, tamano = 'normal', etiqueta, children, a, href, className, ...resto }: PropsEnlace) {
  const comunes = {
    className: [estilos.boton, className].filter(Boolean).join(' '),
    'data-variante': variante,
    'data-tamano': tamano,
    ...resto,
  };
  const contenido = (
    <Contenido icono={icono} etiqueta={etiqueta}>
      {children}
    </Contenido>
  );
  return a !== undefined ? (
    <Link to={a} {...comunes}>
      {contenido}
    </Link>
  ) : (
    <a href={href} {...comunes}>
      {contenido}
    </a>
  );
}
