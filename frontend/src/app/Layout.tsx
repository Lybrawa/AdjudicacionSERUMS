import { NavLink, Outlet } from 'react-router';
import { peticion } from '../api/cliente';
import { clienteConsultas, tieneRol, type Usuario } from '../api/consultas';
import { BandejaAvisos } from '../features/integridad/BandejaAvisos';
import { useAvisarActividad } from './actividad';

const nombresRol: Record<string, string> = {
  administrador_funcional: 'Administrador funcional',
  aprobador_digep: 'Aprobador DIGEP',
  institucion_ofertante: 'Institución ofertante',
  auditor: 'Auditor (solo lectura)',
};

async function cerrarSesion() {
  try {
    await peticion('/auth/logout', { metodo: 'POST' });
  } finally {
    clienteConsultas.clear();
    window.location.assign('/');
  }
}

export default function Layout({ usuario }: { usuario: Usuario }) {
  useAvisarActividad();
  const supervision = tieneRol(usuario, 'aprobador_digep', 'auditor');
  return (
    <>
      <a className="saltar" href="#contenido">
        Saltar al contenido
      </a>
      <header className="cabecera">
        <p className="marca">Proceso SERUMS</p>
        <nav aria-label="Principal">
          <ul>
            <li>
              <NavLink to="/procesos">Procesos</NavLink>
            </li>
            {supervision && (
              <li>
                <NavLink to="/avisos">Avisos</NavLink>
              </li>
            )}
          </ul>
        </nav>
        <div className="usuario">
          <span>
            {usuario.usuario} · {usuario.roles.map((r) => nombresRol[r] ?? r).join(', ')}
            {usuario.institucion_id ? ` · ${usuario.institucion_id}` : ''}
          </span>
          <button type="button" className="boton" onClick={() => void cerrarSesion()}>
            Cerrar sesión
          </button>
        </div>
      </header>
      <main id="contenido" tabIndex={-1}>
        {supervision && <BandejaAvisos />}
        <Outlet />
      </main>
    </>
  );
}
