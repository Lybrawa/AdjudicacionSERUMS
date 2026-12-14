import { NavLink } from 'react-router';
import type { Usuario } from '../api/consultas';
import { Icono, Logo, usePreferencias } from '../diseno';
import { seccionesDe, type ClaveSeccion } from './secciones';
import estilos from './BarraLateral.module.css';

interface Props {
  usuario: Usuario;
  /** Pendientes por sección (cargas con errores, avisos sin leer…): píldora azul. */
  cuentas?: Partial<Record<ClaveSeccion, number>>;
  alCerrarSesion: () => void;
}

/**
 * Barra lateral del personal (FR-010): vidrio flotante como en el prototipo v9, con las secciones
 * del rol y «Cerrar sesión» al pie; contraída, cada enlace conserva su nombre y un tooltip.
 */
export function BarraLateral({ usuario, cuentas = {}, alCerrarSesion }: Props) {
  const { barra, elegirBarra } = usePreferencias();
  const contraida = barra === 'contraida';
  return (
    <aside className={estilos.barra} data-contraida={contraida} aria-label="Menú principal">
      <div className={estilos.cabecera}>
        <NavLink to="/tablero" className={estilos.logo} title="Ir al tablero">
          <Logo soloSimbolo={contraida} />
        </NavLink>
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
      </div>
      <nav aria-label="Secciones">
        <ul className={estilos.lista}>
          {seccionesDe(usuario).map((s) => {
            const n = cuentas[s.clave] ?? 0;
            const pendientes = n > 0 ? `${n} ${n === 1 ? 'pendiente' : 'pendientes'}` : '';
            return (
              <li key={s.clave}>
                <NavLink
                  to={s.ruta}
                  className={estilos.enlace}
                  data-nombre={s.nombre}
                  aria-label={contraida ? [s.nombre, pendientes].filter(Boolean).join(', ') : undefined}
                >
                  <Icono nombre={s.icono} decorativo />
                  <span className={estilos.texto}>{s.nombre}</span>
                  {n > 0 && (
                    <span className={estilos.cuenta} aria-label={pendientes}>
                      {n}
                    </span>
                  )}
                </NavLink>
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
