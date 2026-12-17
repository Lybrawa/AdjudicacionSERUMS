import type { ReactNode } from 'react';
import { Route } from 'react-router';
import type { Usuario } from '../api/consultas';
import { DetalleCarga } from '../features/cargas/DetalleCarga';
import { BandejaAvisos } from '../features/integridad/BandejaAvisos';
import { DetalleProceso } from '../features/procesos/DetalleProceso';
import { ListaProcesos } from '../features/procesos/ListaProcesos';
import { Tablero } from '../features/tablero/Tablero';
import { BorradorInscripcion } from '../features/inscripcion/BorradorInscripcion';
import { ElegirProcesoRevision, Revision } from '../features/inscripcion/Revision';
import { SECCIONES } from './secciones';
import { SeccionPorProceso } from './SeccionPorProceso';

/** Cada funcionalidad agrega aquí sus rutas; `/tablero` es el inicio del personal (FR-012). */
export function rutasDeFuncionalidades(usuario: Usuario): ReactNode[] {
  const postulante = usuario.roles.some((rol) => String(rol) === 'postulante');
  const revisor = usuario.roles.some((rol) => String(rol) === 'revisor');
  const administrador = usuario.roles.includes('administrador_funcional');
  return [
    ...(revisor || administrador ? [
      <Route key="elegir-proceso-revision" path="revision-inscripcion" element={<ElegirProcesoRevision admin={administrador && !revisor} />} />,
      <Route key="revision-inscripcion" path="revision-inscripcion/:procesoId" element={<Revision admin={administrador && !revisor} />} />,
    ] : []),
    ...(postulante
      ? [<Route key="borrador-inscripcion" path="inscripcion/:procesoId" element={<BorradorInscripcion />} />]
      : []),
    <Route key="tablero" path="tablero" element={revisor && !administrador ? <ElegirProcesoRevision /> : postulante && !administrador ? <ElegirProcesoRevision postulante /> : <Tablero usuario={usuario} />} />,
    <Route key="procesos" path="procesos" element={<ListaProcesos usuario={usuario} />} />,
    <Route key="proceso" path="procesos/:procesoId" element={<DetalleProceso usuario={usuario} />} />,
    <Route key="proceso-paso" path="procesos/:procesoId/paso/:n" element={<DetalleProceso usuario={usuario} />} />,
    <Route key="proceso-vista" path="procesos/:procesoId/:vista" element={<DetalleProceso usuario={usuario} />} />,
    <Route
      key="avisos"
      path="avisos"
      element={
        // En un contenedor, como las demás páginas: así el título entra con la animación.
        <div className="pila-l">
          <h1>Avisos de integridad</h1>
          <BandejaAvisos todos />
        </div>
      }
    />,
    <Route key="carga" path="cargas/:cargaId" element={<DetalleCarga />} />,
    ...SECCIONES.filter((s) => s.ancla).map((s) => <Route key={s.clave} path={s.ruta.slice(1)} element={<SeccionPorProceso seccion={s} usuario={usuario} />} />),
  ];
}
