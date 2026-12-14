import { useCallback, useRef, useState } from 'react';
import { Outlet, useLocation } from 'react-router';
import { tieneRol, type Usuario } from '../api/consultas';
import { AvisoPrototipo, CONSULTA_MOVIL, Icono, Migas, RegionViva, useMedio, type Miga } from '../diseno';
import { BandejaAvisos } from '../features/integridad/BandejaAvisos';
import { activos, useAvisos, useCargasConErrores, useProcesos } from '../features/tablero/consultas';
import { useAvisarActividad } from './actividad';
import { BarraLateral, ID_MENU } from './BarraLateral';
import { NOMBRES_ROL, seccionDeRuta } from './secciones';
import { SelectorTema } from './SelectorTema';
import estilos from './Armazon.module.css';

interface Props {
  usuario: Usuario;
  alCerrarSesion: () => void;
}

/** Iniciales para el avatar: del nombre si lo hay, si no del usuario. */
export function iniciales(u: Pick<Usuario, 'usuario' | 'nombre'>): string {
  const partes = (u.nombre ?? u.usuario).split(/[\s._-]+/).filter(Boolean);
  return partes
    .slice(0, 2)
    .map((p) => p[0]!.toUpperCase())
    .join('');
}

/** Migas «Inicio / Sección» de la ruta actual (FR-011). */
export function migasDe(ruta: string): Miga[] {
  const s = seccionDeRuta(ruta);
  if (!s || s.clave === 'inicio') return [['Inicio', '/tablero'], ['Tablero']];
  if (ruta === s.ruta) return [['Inicio', '/tablero'], [s.nombre]];
  return [['Inicio', '/tablero'], [s.nombre, s.ruta], ['Detalle']];
}

/**
 * Armazón del personal (US2, contracts/componentes.md), con la composición del prototipo v9:
 * foto de fondo, barra de vidrio flotante con «Cerrar sesión» al pie, cabecera transparente con
 * migas, tema e identidad; contenido y aviso de prototipo. El video y «Pausar fondo» van en T093.
 */
export default function Armazon({ usuario, alCerrarSesion }: Props) {
  useAvisarActividad();
  const { pathname } = useLocation();
  const supervision = tieneRol(usuario, 'aprobador_digep', 'auditor');
  const avisos = useAvisos(usuario);
  const procesos = useProcesos(tieneRol(usuario, 'administrador_funcional'));
  const cargas = useCargasConErrores(activos(procesos.data));
  const rol = usuario.roles.map((r) => NOMBRES_ROL[r] ?? r).join(', ');
  // Celular (FR-013): la barra es un menú; su estado no se guarda (T067).
  const movil = useMedio(CONSULTA_MOVIL);
  const [menuAbierto, setMenuAbierto] = useState(false);
  const botonMenu = useRef<HTMLButtonElement>(null);
  const cerrarMenu = useCallback(() => {
    setMenuAbierto(false);
    // El foco vuelve al botón que abrió el menú, después de que el menú se esconda.
    requestAnimationFrame(() => botonMenu.current?.focus());
  }, []);
  const abierto = movil && menuAbierto;

  return (
    <div className={estilos.armazon}>
      <div className={estilos.fondo} aria-hidden="true" />
      <a className={estilos.saltar} href="#contenido">
        Saltar al contenido
      </a>
      <BarraLateral
        usuario={usuario}
        cuentas={{ avisos: avisos.data?.filter((a) => !a.leido).length, cargas: cargas.datos }}
        alCerrarSesion={alCerrarSesion}
        movil={movil}
        abierta={abierto}
        alCerrar={cerrarMenu}
      />
      {abierto && <div className={estilos.velo} aria-hidden="true" onClick={cerrarMenu} />}
      <div className={estilos.principal}>
        <header className={estilos.cabecera}>
          <div className={estilos.inicio}>
            {movil && (
              <button
                ref={botonMenu}
                type="button"
                className={estilos.botonMenu}
                aria-expanded={abierto}
                aria-controls={ID_MENU}
                aria-label={abierto ? 'Cerrar menú' : 'Abrir menú'}
                title={abierto ? 'Cerrar menú' : 'Abrir menú'}
                onClick={() => (abierto ? cerrarMenu() : setMenuAbierto(true))}
              >
                <Icono nombre="menu" decorativo />
              </button>
            )}
            <Migas pares={migasDe(pathname)} />
          </div>
          <div className={estilos.herramientas}>
            <SelectorTema />
            <span className={estilos.avatar} aria-hidden="true">
              {iniciales(usuario)}
            </span>
            <p className={estilos.quien}>
              <b>{usuario.nombre ?? usuario.usuario}</b>
              <span>
                {rol}
                {usuario.institucion_id ? ` · ${usuario.institucion_id}` : ''}
              </span>
            </p>
          </div>
        </header>
        <main id="contenido" tabIndex={-1} className={estilos.contenido}>
          {supervision && <BandejaAvisos />}
          <Outlet />
        </main>
        <AvisoPrototipo />
      </div>
      <RegionViva />
    </div>
  );
}
