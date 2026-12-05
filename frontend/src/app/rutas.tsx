import type { ReactNode } from 'react';
import { Route } from 'react-router';
import type { Usuario } from '../api/consultas';
import { BandejaAvisos } from '../features/integridad/BandejaAvisos';
import { DetalleProceso } from '../features/procesos/DetalleProceso';
import { ListaProcesos } from '../features/procesos/ListaProcesos';

/** Cada funcionalidad agrega aquí sus rutas (procesos, oferta, padrón, cargas, …). */
export function rutasDeFuncionalidades(usuario: Usuario): ReactNode[] {
  return [
    <Route key="procesos" path="procesos" element={<ListaProcesos usuario={usuario} />} />,
    <Route key="proceso" path="procesos/:procesoId" element={<DetalleProceso usuario={usuario} />} />,
    <Route
      key="avisos"
      path="avisos"
      element={
        <>
          <h1>Avisos de integridad</h1>
          <BandejaAvisos todos />
        </>
      }
    />,
  ];
}
