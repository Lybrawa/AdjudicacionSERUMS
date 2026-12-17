import { useCallback, useRef, useState } from 'react';
import { Outlet, useLocation } from 'react-router';
import { tieneRol, useConsulta, type Usuario } from '../api/consultas';
import { AvisoPrototipo, CONSULTA_MOVIL, FondoVideo, Icono, Migas, RegionViva, useMedio, type Miga } from '../diseno';
import { BandejaAvisos } from '../features/integridad/BandejaAvisos';
import { claves, type Proceso } from '../features/procesos/api';
import { usePendientesMenu } from './pendientes';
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

/** Migas «Inicio / Sección» de la ruta actual (FR-011); en un proceso, la última es su nombre. */
export function migasDe(ruta: string, nombre?: string): Miga[] {
  const s = seccionDeRuta(ruta);
  if (!s || s.clave === 'inicio') return [['Inicio', '/tablero'], ['Tablero']];
  if (ruta === s.ruta) return [['Inicio', '/tablero'], [s.nombre]];
  return [['Inicio', '/tablero'], [s.nombre, s.ruta], [nombre ?? 'Detalle']];
}

/**
 * Armazón del personal (US2, contracts/componentes.md), con la composición del prototipo v9:
 * foto de fondo, barra de vidrio flotante con «Cerrar sesión» al pie, cabecera transparente con
 * migas, tema e identidad; contenido y aviso de prototipo. El video y «Pausar fondo» van en T093.
 */
export default function Armazon({ usuario, alCerrarSesion }: Props) {
  useAvisarActividad();
  const { pathname } = useLocation();
  // En un proceso, la miga muestra su nombre; solo se consulta si el rol puede leer /procesos/:id.
  const idProceso = /^\/procesos\/([^/]+)/.exec(pathname)?.[1];
  const puedeVerProceso = usuario.roles.some((r) =>
    ['administrador_funcional', 'aprobador_digep', 'auditor', 'institucion_ofertante', 'comite_central', 'veedor'].includes(
      String(r),
    ),
  );
  const proceso = useConsulta<Proceso>(
    claves.proceso(idProceso ?? ''),
    idProceso && puedeVerProceso ? `/procesos/${idProceso}` : null,
  );
  const supervision = tieneRol(usuario, 'aprobador_digep', 'auditor');
  const pendientes = usePendientesMenu(usuario);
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
      <div className={estilos.fondo} aria-hidden="true">
        <FondoVideo escena="personal" />
      </div>
      <a className={estilos.saltar} href="#contenido">
        Saltar al contenido
      </a>
      <BarraLateral
        usuario={usuario}
        cuentas={pendientes.cuentas}
        destinos={pendientes.destinos}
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
            <Migas pares={migasDe(pathname, pathname.startsWith('/cargas/') ? 'Resultado de la carga' : proceso.data && `SERUMS ${proceso.data.nombre}`)} />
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
          {/* La clave por ruta vuelve a montar la página y repite su entrada animada (prototipo v9).
              Los pasos de un proceso comparten clave: cambiar de paso no remonta (el foco va al título). */}
          <div key={pathname.replace(/\/paso\/\d+$/, '')} className={estilos.pagina}>
            <Outlet />
          </div>
        </main>
        <AvisoPrototipo />
      </div>
      <RegionViva />
    </div>
  );
}
