import { lazy, Suspense } from 'react';
import { Navigate, Route, Routes, useLocation } from 'react-router';
import { Estado } from '../diseno';
import Armazon from './Armazon';
import { Entrada } from './Entrada';
import { rutasDeFuncionalidades } from './rutas';

// Página del sistema de diseño: solo en desarrollo y sin pedir sesión (T038).
const PaginaDiseno = import.meta.env.DEV ? lazy(() => import('./PaginaDiseno')) : null;

export default function App() {
  const { pathname } = useLocation();

  if (PaginaDiseno && pathname === '/diseno') {
    return (
      <Suspense fallback={<p role="status">Cargando…</p>}>
        <PaginaDiseno />
      </Suspense>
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
