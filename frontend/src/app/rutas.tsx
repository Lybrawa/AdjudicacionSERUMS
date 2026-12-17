import type { ReactNode } from 'react';
import { Route, useParams } from 'react-router';
import type { Usuario } from '../api/consultas';
import { DetalleCarga } from '../features/cargas/DetalleCarga';
import { ActaSala } from '../features/adjudicacion/ActaSala';
import { ControlPosterior } from '../features/adjudicacion/ControlPosterior';
import { SalaAdjudicacion } from '../features/adjudicacion/SalaAdjudicacion';
import { BandejaAvisos } from '../features/integridad/BandejaAvisos';
import { MiMerito } from '../features/merito/MiMerito';
import { MiMeritoDirecto, MiSalaDirecta } from '../features/merito/MiAccesoPostulante';
import { PanelMerito } from '../features/merito/PanelMerito';
import { PortalMeritoPublico } from '../features/merito/PortalMeritoPublico';
import { ProgramacionSalas } from '../features/merito/ProgramacionSalas';
import { DetalleProceso } from '../features/procesos/DetalleProceso';
import { ListaProcesos } from '../features/procesos/ListaProcesos';
import { Tablero } from '../features/tablero/Tablero';
import { TableroPostulante } from '../features/tablero/TableroPostulante';
import { BorradorInscripcion } from '../features/inscripcion/BorradorInscripcion';
import { ElegirProcesoRevision, Revision } from '../features/inscripcion/Revision';
import { SECCIONES } from './secciones';
import { SeccionPorProceso } from './SeccionPorProceso';

function VistaMeritoProceso({ usuario }: { usuario: Usuario }) {
  const { procesoId = '' } = useParams();
  const esPostulante = usuario.roles.some((r) => String(r) === 'postulante') && !usuario.roles.includes('administrador_funcional');
  if (esPostulante) return <MiMerito procesoId={procesoId} />;
  return <PanelMerito procesoId={procesoId} usuario={usuario} />;
}

function VistaSalasProceso({ usuario }: { usuario: Usuario }) {
  const { procesoId = '' } = useParams();
  return <ProgramacionSalas procesoId={procesoId} usuario={usuario} />;
}

function VistaMeritoPublico() {
  const { procesoId = '' } = useParams();
  return <PortalMeritoPublico procesoId={procesoId} />;
}

function VistaSalaViva({ usuario, publica = false }: { usuario?: Usuario; publica?: boolean }) {
  const { salaId = '' } = useParams();
  return <SalaAdjudicacion salaId={salaId} usuario={usuario} publica={publica} />;
}

function VistaActaSala() {
  const { salaId = '' } = useParams();
  return <ActaSala salaId={salaId} />;
}

/** Cada funcionalidad agrega aquí sus rutas; `/tablero` es el inicio del personal (FR-012). */
export function rutasDeFuncionalidades(usuario: Usuario): ReactNode[] {
  const postulante = usuario.roles.some((rol) => String(rol) === 'postulante');
  const revisor = usuario.roles.some((rol) => String(rol) === 'revisor');
  const administrador = usuario.roles.includes('administrador_funcional');
  return [
    <Route key="merito-proceso" path="procesos/:procesoId/merito" element={<VistaMeritoProceso usuario={usuario} />} />,
    <Route key="salas-proceso" path="procesos/:procesoId/salas" element={<VistaSalasProceso usuario={usuario} />} />,
    <Route key="merito-publico" path="publico/procesos/:procesoId/merito" element={<VistaMeritoPublico />} />,
    <Route key="sala-viva" path="salas/:salaId" element={<VistaSalaViva usuario={usuario} />} />,
    <Route key="sala-acta" path="salas/:salaId/acta" element={<VistaActaSala />} />,
    <Route key="sala-publica" path="publico/salas/:salaId" element={<VistaSalaViva publica />} />,
    <Route key="control-posterior" path="control-posterior" element={<ControlPosterior usuario={usuario} />} />,
    <Route
      key="merito-raiz"
      path="merito"
      element={postulante && !administrador ? <MiMeritoDirecto /> : <ListaProcesos usuario={usuario} />}
    />,
    <Route key="mi-sala" path="mi-sala" element={<MiSalaDirecta usuario={usuario} />} />,
    ...(revisor || administrador ? [
      <Route key="elegir-proceso-revision" path="revision-inscripcion" element={<ElegirProcesoRevision admin={administrador && !revisor} />} />,
      <Route key="revision-inscripcion" path="revision-inscripcion/:procesoId" element={<Revision admin={administrador && !revisor} />} />,
    ] : []),
    ...(postulante
      ? [<Route key="borrador-inscripcion" path="inscripcion/:procesoId" element={<BorradorInscripcion />} />]
      : []),
    <Route key="tablero" path="tablero" element={revisor && !administrador ? <ElegirProcesoRevision /> : postulante && !administrador ? <TableroPostulante usuario={usuario} /> : <Tablero usuario={usuario} />} />,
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
