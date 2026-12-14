import { useState, type ReactNode } from 'react';
import { peticion } from '../api/cliente';
import { ErrorApi } from '../api/cliente';
import { clienteConsultas, motivoCierreSesion, useUsuario, type Usuario } from '../api/consultas';
import { Aviso, AvisoPrototipo, BotonEnlace, Logo, Tarjeta } from '../diseno';
import estilos from './Entrada.module.css';

export const TEXTO_IDP_NO_DISPONIBLE = 'El servicio de inicio de sesión no está disponible. Intente de nuevo en unos minutos.';

function Pantalla({ children }: { children: ReactNode }) {
  return (
    <div className={estilos.entrada}>
      <main id="contenido" className={estilos.centro}>
        {children}
      </main>
      <AvisoPrototipo />
    </div>
  );
}

/** Logo que se dibuja mientras vuelve el inicio de sesión o se cierra la sesión (R-10). */
function Cargando({ texto }: { texto: string }) {
  return (
    <Pantalla>
      <Logo variante="carga" />
      <p className={estilos.texto}>{texto}</p>
    </Pantalla>
  );
}

function PantallaAcceso({ expirada, sinServicio }: { expirada: boolean; sinServicio: boolean }) {
  return (
    <Pantalla>
      <Tarjeta vidrio className={estilos.caja}>
        <div className="pila">
          <Logo />
          <h1>Iniciar sesión</h1>
          {expirada && (
            <Aviso tono="info" vivo>
              Tu sesión se cerró tras 15 minutos sin actividad. Inicia sesión de nuevo para continuar.
            </Aviso>
          )}
          {sinServicio ? (
            <Aviso tono="error" vivo>
              {TEXTO_IDP_NO_DISPONIBLE}
            </Aviso>
          ) : (
            <>
              <p>Para continuar, inicia sesión con tu cuenta institucional.</p>
              <BotonEnlace href="/api/v1/auth/login" tamano="grande">
                Iniciar sesión
              </BotonEnlace>
            </>
          )}
        </div>
      </Tarjeta>
    </Pantalla>
  );
}

/**
 * Entrada al sistema (T051): logo animado mientras responde `GET /me`, sin demoras fijas; acceso
 * si no hay sesión; aviso si el servicio no responde; y la salida inversa al cerrar la sesión.
 */
export function Entrada({ children }: { children: (usuario: Usuario, alCerrarSesion: () => void) => ReactNode }) {
  const usuario = useUsuario();
  const [saliendo, setSaliendo] = useState(false);

  const cerrarSesion = async () => {
    setSaliendo(true);
    try {
      await peticion('/auth/logout', { metodo: 'POST' });
    } finally {
      clienteConsultas.clear();
      window.location.assign('/');
    }
  };

  if (saliendo) return <Cargando texto="Cerrando sesión…" />;
  if (usuario.isPending) return <Cargando texto="Cargando…" />;
  if (usuario.error) {
    const e = usuario.error;
    const noAutenticado = e instanceof ErrorApi && e.status === 401;
    const expirada = noAutenticado && (e.codigo === 'SESION_EXPIRADA' || motivoCierreSesion() === 'SESION_EXPIRADA');
    return <PantallaAcceso expirada={expirada} sinServicio={!noAutenticado} />;
  }
  return <div className={estilos.armazon}>{children(usuario.data, () => void cerrarSesion())}</div>;
}
