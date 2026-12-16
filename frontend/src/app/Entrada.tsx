import { useState, type ReactNode } from 'react';
import { peticion } from '../api/cliente';
import { ErrorApi } from '../api/cliente';
import { clienteConsultas, motivoCierreSesion, useUsuario, type Usuario } from '../api/consultas';
import { Aviso, AvisoPrototipo, Boton, BotonEnlace, Dialogo, Logo, Tarjeta } from '../diseno';
import estilos from './Entrada.module.css';

export const TEXTO_SESION_EXPIRADA = 'Su sesión se cerró tras 15 minutos sin actividad.';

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
              {TEXTO_SESION_EXPIRADA} Inicie sesión de nuevo para continuar.
            </Aviso>
          )}
          {sinServicio ? (
            <Aviso tono="error" vivo>
              {TEXTO_IDP_NO_DISPONIBLE}
            </Aviso>
          ) : (
            <>
              <p>Para continuar, inicie sesión con su cuenta institucional.</p>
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
 * La sesión se cerró mientras la persona usaba la página (RNF-22, T077): en vez de cambiar de
 * pantalla, se avisa en un diálogo sobre la página, que sigue montada con lo que había escrito.
 * Cerrar el diálogo deja copiarlo; un nuevo cierre de sesión lo vuelve a abrir.
 */
function SesionCerrada({ expirada, desde }: { expirada: boolean; desde: number }) {
  const [vistoEn, setVistoEn] = useState(0);
  return (
    <Dialogo
      abierto={desde > vistoEn}
      titulo="Su sesión se cerró"
      alCerrar={() => setVistoEn(desde)}
      acciones={
        <>
          <Boton variante="secundario" onClick={() => setVistoEn(desde)}>
            Seguir en esta página
          </Boton>
          <BotonEnlace href="/api/v1/auth/login">Iniciar sesión de nuevo</BotonEnlace>
        </>
      }
    >
      <p className={estilos.texto}>{expirada ? TEXTO_SESION_EXPIRADA : 'Su sesión ya no es válida.'}</p>
      <p className={estilos.texto}>
        Lo que escribió sigue en la página: si lo necesita, cópielo antes de iniciar sesión de nuevo.
      </p>
    </Dialogo>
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
  const e = usuario.error;
  const noAutenticado = e instanceof ErrorApi && e.status === 401;
  const expirada = noAutenticado && (e.codigo === 'SESION_EXPIRADA' || motivoCierreSesion() === 'SESION_EXPIRADA');
  // Sin datos previos (recién se abre la web): pantalla de acceso. Con datos, la sesión se cerró en uso.
  if (e && !usuario.data) return <PantallaAcceso expirada={expirada} sinServicio={!noAutenticado} />;
  return (
    <div className={estilos.armazon}>
      {children(usuario.data!, () => void cerrarSesion())}
      {noAutenticado && <SesionCerrada expirada={expirada} desde={usuario.errorUpdatedAt} />}
    </div>
  );
}
