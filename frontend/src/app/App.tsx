import { lazy, Suspense } from 'react';
import { Navigate, Route, Routes, useLocation, useParams } from 'react-router';
import { Estado } from '../diseno';
import { SalaAdjudicacion } from '../features/adjudicacion/SalaAdjudicacion';
import { PortalMeritoPublico } from '../features/merito/PortalMeritoPublico';
import Armazon from './Armazon';
import { Entrada } from './Entrada';
import { rutasDeFuncionalidades } from './rutas';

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
  const { pathname } = useLocation();

  if (PaginaDiseno && pathname === '/diseno') {
    return (
      <Suspense fallback={<p role="status">Cargando…</p>}>
        <PaginaDiseno />
      </Suspense>
    );
  }

  // Portales públicos (004/005): accesibles sin sesión, con DNI enmascarado y noindex.
  if (pathname.startsWith('/publico/')) {
    return (
      <main id="contenido" className="pila-l" style={{ maxWidth: '1200px', margin: '0 auto', padding: '1.5rem' }}>
        <Routes>
          <Route path="/publico/salas/:salaId" element={<SalaPublicaSinSesion />} />
          <Route path="/publico/procesos/:procesoId/merito" element={<MeritoPublicoSinSesion />} />
          <Route path="*" element={<Estado tipo="vacio" mensaje="La página pública no existe." />} />
        </Routes>
      </main>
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
