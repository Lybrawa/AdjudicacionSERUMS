import { useParams } from 'react-router';
import { tieneRol, useConsulta, type Usuario } from '../../api/consultas';
import { Estado } from '../../components/Estado';
import { MensajeProblema } from '../../components/MensajeProblema';
import { AvanceInstituciones } from '../oferta/AvanceInstituciones';
import { CargaInstitucion } from '../oferta/CargaInstitucion';
import { CargarOferta } from '../oferta/CargarOferta';
import { HistorialOferta } from '../oferta/HistorialOferta';
import { OfertaVigente } from '../oferta/OfertaVigente';
import { ConsultaAuditoria } from '../auditoria/ConsultaAuditoria';
import { clavesCorreccion, type Elemento, type Reapertura } from '../correccion/api';
import { Correccion } from '../correccion/Correccion';
import { RegistroArchivos } from '../cargas/RegistroArchivos';
import { Incidentes } from '../integridad/Incidentes';
import { EstadoPadron } from '../padron/EstadoPadron';
import { claves, type Proceso } from './api';
import { ConfiguracionForm } from './ConfiguracionForm';
import { HistorialConfiguracion } from './HistorialConfiguracion';
import { Huellas } from './Huellas';
import { Preparacion } from './Preparacion';

/** Página de un proceso: qué falta, su configuración y el historial de versiones. */
export function DetalleProceso({ usuario }: { usuario: Usuario }) {
  const { procesoId = '' } = useParams();
  const interno = tieneRol(usuario, 'administrador_funcional', 'aprobador_digep', 'auditor');
  const q = useConsulta<Proceso>(claves.proceso(procesoId), `/procesos/${procesoId}`);
  const enCorreccion = q.data?.estado === 'EN_CORRECCION';
  const reaperturas = useConsulta<Reapertura[]>(
    clavesCorreccion.reaperturas(procesoId),
    interno && enCorreccion ? `/procesos/${procesoId}/reaperturas` : null,
  );
  if (q.isPending) return <p role="status">Cargando proceso…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  const p = q.data;
  // En corrección solo cambian los elementos del alcance de la reapertura confirmada (RN-032).
  const desbloqueados: Elemento[] = enCorreccion
    ? (reaperturas.data?.find((x) => x.estado === 'CONFIRMADA')?.elementos_desbloqueados ?? [])
    : [];
  const modificableEl = (e: Elemento) => p.estado === 'EN_PREPARACION' || desbloqueados.includes(e);
  const modificable = p.estado === 'EN_PREPARACION';
  const esAdmin = tieneRol(usuario, 'administrador_funcional');
  return (
    <>
      <h1>
        Proceso {p.nombre} <Estado valor={p.estado} />
      </h1>
      <section aria-labelledby="titulo-preparacion">
        <h2 id="titulo-preparacion">Qué falta</h2>
        <Preparacion procesoId={procesoId} puedeCerrar={esAdmin && (modificable || enCorreccion)} versionProceso={p.version} />
      </section>
      <section aria-labelledby="titulo-configuracion">
        <h2 id="titulo-configuracion">Configuración</h2>
        <ConfiguracionForm procesoId={procesoId} editable={esAdmin && modificableEl('CONFIGURACION')} />
      </section>
      <section aria-labelledby="titulo-historial">
        <h2 id="titulo-historial">Historial de la configuración</h2>
        <HistorialConfiguracion procesoId={procesoId} />
      </section>
      <section aria-labelledby="titulo-oferta">
        <h2 id="titulo-oferta">Oferta de plazas</h2>
        {!interno && usuario.institucion_id ? (
          <CargaInstitucion
            procesoId={procesoId}
            versionProceso={p.version}
            institucion={usuario.institucion_id}
            editable={modificableEl('OFERTA')}
          />
        ) : (
          <>
            {esAdmin && modificableEl('OFERTA') && <CargarOferta procesoId={procesoId} versionProceso={p.version} />}
            {esAdmin && (
              <>
                <h3>Avance de carga por institución</h3>
                <AvanceInstituciones procesoId={procesoId} versionProceso={p.version} editable={modificableEl('OFERTA')} />
              </>
            )}
            <h3>Oferta vigente</h3>
            <OfertaVigente
              procesoId={procesoId}
              revisor={modificableEl('OFERTA') && tieneRol(usuario, 'aprobador_digep') ? usuario.usuario : undefined}
            />
            <h3>Historial de la oferta</h3>
            <HistorialOferta procesoId={procesoId} />
          </>
        )}
      </section>
      {interno && (
        <>
          <section aria-labelledby="titulo-padron">
            <h2 id="titulo-padron">Padrón de postulantes habilitados</h2>
            <EstadoPadron procesoId={procesoId} versionProceso={p.version} usuario={usuario} editable={modificableEl('PADRON')} />
          </section>
          {p.estado !== 'EN_PREPARACION' && (
            <section aria-labelledby="titulo-correccion">
              <h2 id="titulo-correccion">Corrección por resolución</h2>
              <Correccion proceso={p} usuario={usuario} />
            </section>
          )}
          <section aria-labelledby="titulo-huellas">
            <h2 id="titulo-huellas">Huellas de integridad</h2>
            <Huellas procesoId={procesoId} />
          </section>
          <section aria-labelledby="titulo-incidentes">
            <h2 id="titulo-incidentes">Incidentes de integridad</h2>
            <Incidentes procesoId={procesoId} puedeDecidir={tieneRol(usuario, 'aprobador_digep')} />
          </section>
          <section aria-labelledby="titulo-archivos">
            <h2 id="titulo-archivos">Registro de archivos</h2>
            <RegistroArchivos procesoId={procesoId} />
          </section>
          <section aria-labelledby="titulo-auditoria">
            <h2 id="titulo-auditoria">Auditoría</h2>
            <ConsultaAuditoria procesoId={procesoId} />
          </section>
        </>
      )}
    </>
  );
}
