import { useEffect, useRef } from 'react';
import { Link, NavLink } from 'react-router';
import type { Usuario } from '../api/consultas';
import { Icono, Logo, usePreferencias } from '../diseno';
import { seccionesDe, type ClaveSeccion } from './secciones';
import estilos from './BarraLateral.module.css';

interface Props {
  usuario: Usuario;
  /** Pendientes por sección (cargas con errores, avisos sin leer…): píldora azul. */
  cuentas?: Partial<Record<ClaveSeccion, number>>;
  /** Adónde lleva el número de cada sección: lo primero que espera una acción. */
  destinos?: Partial<Record<ClaveSeccion, string | undefined>>;
  alCerrarSesion: () => void;
  /** Celular (FR-013): la barra es un menú que se abre con un botón de la cabecera. */
  movil?: boolean;
  /** En celular: si el menú está abierto. */
  abierta?: boolean;
  /** En celular: cierra el menú (al elegir una sección, con Escape o con «Cerrar menú»). */
  alCerrar?: () => void;
}

export const ID_MENU = 'menu-principal';

/**
 * Barra lateral del personal (FR-010): vidrio flotante como en el prototipo v9, con las secciones
 * del rol y «Cerrar sesión» al pie; contraída, cada enlace conserva su nombre y un tooltip.
 */
export function BarraLateral({ usuario, cuentas = {}, destinos = {}, alCerrarSesion, movil = false, abierta = false, alCerrar }: Props) {
  const { barra, elegirBarra } = usePreferencias();
  const contraida = !movil && barra === 'contraida';
  const lista = useRef<HTMLUListElement>(null);

  // Al abrir el menú de celular, el foco entra a la primera sección; Escape lo cierra.
  useEffect(() => {
    if (!movil || !abierta) return;
    lista.current?.querySelector<HTMLElement>('a')?.focus();
    const alTeclear = (e: KeyboardEvent) => {
      if (e.key === 'Escape') alCerrar?.();
    };
    document.addEventListener('keydown', alTeclear);
    return () => document.removeEventListener('keydown', alTeclear);
  }, [movil, abierta, alCerrar]);

  return (
    <aside
      id={ID_MENU}
      className={estilos.barra}
      data-contraida={contraida}
      data-movil={movil || undefined}
      hidden={movil && !abierta}
      aria-label="Menú principal"
    >
      <div className={estilos.cabecera}>
        <NavLink to="/tablero" className={estilos.logo} title="Ir al tablero" onClick={movil ? alCerrar : undefined}>
          <Logo soloSimbolo={contraida} />
        </NavLink>
        {movil ? (
          <button
            type="button"
            className={estilos.contraer}
            aria-expanded="true"
            aria-controls={ID_MENU}
            aria-label="Cerrar menú"
            title="Cerrar menú"
            onClick={alCerrar}
          >
            <Icono nombre="cerrar" decorativo />
          </button>
        ) : (
        <button
          type="button"
          className={estilos.contraer}
          aria-expanded={!contraida}
          aria-label={contraida ? 'Desplegar menú' : 'Contraer menú'}
          title={contraida ? 'Desplegar menú' : 'Contraer menú'}
          onClick={() => elegirBarra(contraida ? 'desplegada' : 'contraida')}
        >
          <Icono nombre={contraida ? 'desplegar' : 'contraer'} decorativo />
        </button>
        )}
      </div>
      <nav aria-label="Secciones">
        <ul ref={lista} className={estilos.lista}>
          {seccionesDe(usuario).map((s) => {
            const n = cuentas[s.clave] ?? 0;
            const pendientes = n > 0 ? `${n} ${n === 1 ? 'pendiente' : 'pendientes'}` : '';
            const destino = n > 0 ? destinos[s.clave] : undefined;
            return (
              <li key={s.clave} className={estilos.item}>
                <NavLink
                  to={s.ruta}
                  className={estilos.enlace}
                  data-nombre={s.nombre}
                  onClick={movil ? alCerrar : undefined}
                  aria-label={contraida ? [s.nombre, pendientes].filter(Boolean).join(', ') : undefined}
                >
                  <Icono nombre={s.icono} decorativo />
                  <span className={estilos.texto}>{s.nombre}</span>
                  {n > 0 && !destino && (
                    <span className={estilos.cuenta} aria-label={pendientes}>
                      {n}
                    </span>
                  )}
                </NavLink>
                {/* El número es su propio enlace (no puede ir dentro del de la sección): lleva a lo pendiente. */}
                {destino && (
                  <Link
                    to={destino}
                    className={`${estilos.cuenta} ${estilos.cuentaEnlace}`}
                    aria-label={`${s.nombre}: ${pendientes}, ir al primero`}
                    title={`Ir a lo pendiente en ${s.nombre}`}
                    onClick={movil ? alCerrar : undefined}
                  >
                    {n}
                  </Link>
                )}
              </li>
            );
          })}
        </ul>
      </nav>
      <div className={estilos.pie}>
        <button type="button" className={estilos.salir} data-nombre="Cerrar sesión" onClick={alCerrarSesion}>
          <Icono nombre="salir" decorativo />
          <span className={estilos.texto}>Cerrar sesión</span>
        </button>
      </div>
    </aside>
  );
}
