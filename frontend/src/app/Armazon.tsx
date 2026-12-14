import { Outlet, useLocation } from 'react-router';
import { tieneRol, type Usuario } from '../api/consultas';
import { AvisoPrototipo, Boton, Migas, RegionViva, usePreferencias, type Miga } from '../diseno';
import { BandejaAvisos } from '../features/integridad/BandejaAvisos';
import { activos, useAvisos, useCargasConErrores, useProcesos } from '../features/tablero/consultas';
import { useAvisarActividad } from './actividad';
import { BarraLateral } from './BarraLateral';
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
  if (!s || s.clave === 'inicio') return [['Inicio']];
  if (ruta === s.ruta) return [['Inicio', '/tablero'], [s.nombre]];
  return [['Inicio', '/tablero'], [s.nombre, s.ruta], ['Detalle']];
}

/**
 * Armazón del personal (US2, contracts/componentes.md): «Saltar al contenido», barra lateral,
 * cabecera con migas, tema, pausa del fondo, usuario y salida; contenido y aviso de prototipo.
 */
export default function Armazon({ usuario, alCerrarSesion }: Props) {
  useAvisarActividad();
  const { pathname } = useLocation();
  const { pausaFondo, elegirPausaFondo } = usePreferencias();
  const supervision = tieneRol(usuario, 'aprobador_digep', 'auditor');
  const avisos = useAvisos(usuario);
  const procesos = useProcesos(tieneRol(usuario, 'administrador_funcional'));
  const cargas = useCargasConErrores(activos(procesos.data));
  const rol = usuario.roles.map((r) => NOMBRES_ROL[r] ?? r).join(', ');

  return (
    <div className={estilos.armazon}>
      <a className={estilos.saltar} href="#contenido">
        Saltar al contenido
      </a>
      <BarraLateral usuario={usuario} cuentas={{ avisos: avisos.data?.filter((a) => !a.leido).length, cargas: cargas.datos }} />
      <div className={estilos.principal}>
        <header className={estilos.cabecera}>
          <Migas pares={migasDe(pathname)} />
          <div className={estilos.herramientas}>
            <SelectorTema />
            <Boton
              variante="fantasma"
              icono={pausaFondo ? 'reproducir' : 'pausa'}
              etiqueta={pausaFondo ? 'Reanudar el fondo' : 'Pausar el fondo'}
              aria-pressed={pausaFondo}
              onClick={() => elegirPausaFondo(!pausaFondo)}
            />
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
            <Boton variante="secundario" icono="salir" onClick={alCerrarSesion}>
              Cerrar sesión
            </Boton>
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
