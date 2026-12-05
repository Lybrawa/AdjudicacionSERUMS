import { Navigate, Route, Routes } from 'react-router';
import { motivoCierreSesion, useUsuario } from '../api/consultas';
import { ErrorApi } from '../api/cliente';
import Layout from './Layout';
import { rutasDeFuncionalidades } from './rutas';

function IniciarSesion({ expirada }: { expirada: boolean }) {
  return (
    <main id="contenido" className="pagina-centrada">
      <h1>Proceso SERUMS</h1>
      {expirada && (
        <p role="status">Tu sesión se cerró tras 15 minutos sin actividad. Inicia sesión de nuevo para continuar.</p>
      )}
      <p>Para continuar, inicia sesión con tu cuenta institucional.</p>
      <a className="boton boton-primario" href="/api/v1/auth/login">
        Iniciar sesión
      </a>
    </main>
  );
}

export default function App() {
  const usuario = useUsuario();

  if (usuario.isPending) {
    return (
      <p role="status" className="pagina-centrada">
        Cargando…
      </p>
    );
  }
  if (usuario.error) {
    if (usuario.error instanceof ErrorApi && usuario.error.status === 401) {
      const expirada = usuario.error.codigo === 'SESION_EXPIRADA' || motivoCierreSesion() === 'SESION_EXPIRADA';
      return <IniciarSesion expirada={expirada} />;
    }
    return (
      <p role="alert" className="pagina-centrada">
        No se pudo conectar con el sistema: {usuario.error.message}
      </p>
    );
  }

  return (
    <Routes>
      <Route element={<Layout usuario={usuario.data} />}>
        <Route index element={<Navigate to="/procesos" replace />} />
        {rutasDeFuncionalidades(usuario.data)}
        <Route path="*" element={<p>La página no existe.</p>} />
      </Route>
    </Routes>
  );
}
