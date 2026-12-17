import { lazy, Suspense } from 'react';
import { Navigate, Route, Routes, useLocation, useParams } from 'react-router';
import { AvisoPrototipo, Estado, FondoVideo, Logo } from '../diseno';
import { SalaAdjudicacion } from '../features/adjudicacion/SalaAdjudicacion';
import { PortalMeritoPublico } from '../features/merito/PortalMeritoPublico';
import Armazon from './Armazon';
import estilos from './Armazon.module.css';
import { Entrada } from './Entrada';
import { rutasDeFuncionalidades } from './rutas';
import { SelectorTema } from './SelectorTema';
import { enlacesDemo } from './demo2026II';

// Página del sistema de diseño: solo en desarrollo y sin pedir sesión (T038).
const PaginaDiseno = import.meta.env.DEV ? lazy(() => import('./PaginaDiseno')) : null;

function SalaPublicaSinSesion() {
  const { salaId = '' } = useParams();
  return <SalaAdjudicacion salaId={salaId} publica />;
}

function MeritoPublicoSinSesion() {
  const { procesoId = '' } = useParams();
  return <PortalMeritoPublico procesoId={procesoId} />;
}

export default function App() {
  const { pathname, search, hash } = useLocation();

  if (PaginaDiseno && pathname === '/diseno') {
    return (
      <Suspense fallback={<p role="status">Cargando…</p>}>
        <PaginaDiseno />
      </Suspense>
    );
  }

  // Portales públicos (004/005): accesibles sin sesión, con fondo animado, selector de tema y noindex.
  if (pathname.startsWith('/publico/')) {
    return (
      <div className={estilos.armazon}>
        <div className={estilos.fondo} aria-hidden="true">
          <FondoVideo escena="personal" />
        </div>
        <div className={estilos.principal} style={{ marginInlineStart: 0 }}>
          <header className={estilos.cabecera}>
            <Logo />
            <SelectorTema />
          </header>
          <main id="contenido" className={estilos.contenido}>
            <Routes>
              {enlacesDemo.map(([origen, destino]) => (
                <Route key={origen} path={origen} element={<Navigate replace to={{ pathname: destino, search, hash }} />} />
              ))}
              <Route path="/publico/salas/:salaId" element={<SalaPublicaSinSesion />} />
              <Route path="/publico/procesos/:procesoId/merito" element={<MeritoPublicoSinSesion />} />
              <Route path="*" element={<Estado tipo="vacio" mensaje="La página pública no existe." />} />
            </Routes>
          </main>
          <AvisoPrototipo />
        </div>
      </div>
    );
  }

  return (
    <Entrada>
      {(usuario, alCerrarSesion) => (
        <Routes>
          <Route element={<Armazon usuario={usuario} alCerrarSesion={alCerrarSesion} />}>
            <Route index element={<Navigate to="/tablero" replace />} />
            {rutasDeFuncionalidades(usuario)}
            <Route path="*" element={<Estado tipo="vacio" mensaje="La página no existe." />} />
          </Route>
        </Routes>
      )}
    </Entrada>
  );
}
