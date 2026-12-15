import type { ReactNode } from 'react';
import { Navigate, useLocation, useParams } from 'react-router';
import { tieneRol, useConsulta, type Usuario } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Aviso, BotonEnlace, Estado, Insignia, Pasos, Tarjeta } from '../../diseno';
import { ConsultaAuditoria } from '../auditoria/ConsultaAuditoria';
import { RegistroArchivos } from '../cargas/RegistroArchivos';
import { clavesCorreccion, type Elemento, type Reapertura } from '../correccion/api';
import { Correccion } from '../correccion/Correccion';
import { Incidentes } from '../integridad/Incidentes';
import { AvanceInstituciones } from '../oferta/AvanceInstituciones';
import { CargaInstitucion } from '../oferta/CargaInstitucion';
import { CargarOferta } from '../oferta/CargarOferta';
import { HistorialOferta } from '../oferta/HistorialOferta';
import { OfertaVigente } from '../oferta/OfertaVigente';
import { EstadoPadron } from '../padron/EstadoPadron';
import { claves, type Proceso } from './api';
import { ConfiguracionForm } from './ConfiguracionForm';
import { HistorialConfiguracion } from './HistorialConfiguracion';
import { Huellas } from './Huellas';
import { Preparacion } from './Preparacion';
import type { EstadoCreado } from './CrearProceso';
import { rutaPaso, usePasosProceso } from './pasos';
import estilos from './DetalleProceso.module.css';

/** Vistas del encabezado, fuera de los pasos (FR-023a). */
const VISTAS = { historial: 'Historial', archivos: 'Registro de archivos', correccion: 'Corrección', auditoria: 'Auditoría' } as const;
type Vista = keyof typeof VISTAS;

/**
 * Detalle de un proceso (T072, FR-023a): los seis pasos de la preparación, uno por página en
 * `/procesos/:id/paso/:n`, y el historial, los archivos, la corrección y la auditoría como enlaces
 * del encabezado. Al abrir `/procesos/:id` lleva al paso en curso. No cambia reglas ni permisos de 001.
 */
export function DetalleProceso({ usuario }: { usuario: Usuario }) {
  const { procesoId = '', n, vista } = useParams();
  const creado = (useLocation().state as EstadoCreado | null)?.creado;
  const interno = tieneRol(usuario, 'administrador_funcional', 'aprobador_digep', 'auditor');
  const q = useConsulta<Proceso>(claves.proceso(procesoId), `/procesos/${procesoId}`);
  const p = q.data;
  const enCorreccion = p?.estado === 'EN_CORRECCION';
  const reaperturas = useConsulta<Reapertura[]>(
    clavesCorreccion.reaperturas(procesoId),
    interno && enCorreccion ? `/procesos/${procesoId}/reaperturas` : null,
  );
  const recorrido = usePasosProceso(p, interno);

  if (q.isPending) return <Estado tipo="cargando" mensaje="Cargando proceso…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  const proceso = q.data;

  // En corrección solo cambian los elementos del alcance de la reapertura confirmada (RN-032).
  const desbloqueados: Elemento[] = enCorreccion
    ? (reaperturas.data?.find((x) => x.estado === 'CONFIRMADA')?.elementos_desbloqueados ?? [])
    : [];
  const modificableEl = (e: Elemento) => proceso.estado === 'EN_PREPARACION' || desbloqueados.includes(e);
  const esAdmin = tieneRol(usuario, 'administrador_funcional');
  const esAprobador = tieneRol(usuario, 'aprobador_digep');

  // La institución ofertante solo carga su oferta: no recorre los pasos.
  if (!interno) {
    return (
      <div className="pila-l">
        <Encabezado proceso={proceso} />
        <Tarjeta titulo="Oferta de plazas" vidrio>
          {usuario.institucion_id ? (
            <CargaInstitucion procesoId={procesoId} versionProceso={proceso.version} institucion={usuario.institucion_id} editable={modificableEl('OFERTA')} />
          ) : (
            <OfertaVigente procesoId={procesoId} />
          )}
        </Tarjeta>
        {/* Lo demás que 001 mostraba a la institución, solo para leer. */}
        <Tarjeta titulo="Qué falta" vidrio>
          <Preparacion procesoId={procesoId} puedeCerrar={false} versionProceso={proceso.version} />
        </Tarjeta>
        <Tarjeta titulo="Configuración" vidrio>
          <ConfiguracionForm procesoId={procesoId} editable={false} />
        </Tarjeta>
        <Tarjeta titulo="Historial de la configuración" vidrio>
          <HistorialConfiguracion procesoId={procesoId} />
        </Tarjeta>
      </div>
    );
  }

  if (!recorrido) return <Estado tipo="cargando" mensaje="Revisando el avance del proceso…" />;
  const { pasos, enCurso } = recorrido;

  const enlaces = (
    <nav aria-label="Más del proceso" className={estilos.enlaces}>
      {(Object.keys(VISTAS) as Vista[])
        .filter((v) => v !== 'correccion' || proceso.estado !== 'EN_PREPARACION')
        .map((v) => (
          <BotonEnlace key={v} variante="secundario" a={`/procesos/${procesoId}/${v}`} aria-current={vista === v ? 'page' : undefined}>
            {VISTAS[v]}
          </BotonEnlace>
        ))}
    </nav>
  );

  if (vista) {
    if (!(vista in VISTAS)) return <Navigate to={rutaPaso(procesoId, enCurso + 1)} replace />;
    const v = vista as Vista;
    const contenido: Record<Vista, ReactNode> = {
      historial: (
        <>
          <Tarjeta titulo="Historial de la configuración" vidrio>
            <HistorialConfiguracion procesoId={procesoId} />
          </Tarjeta>
          <Tarjeta titulo="Historial de la oferta" vidrio>
            <HistorialOferta procesoId={procesoId} />
          </Tarjeta>
        </>
      ),
      archivos: <RegistroArchivos procesoId={procesoId} />,
      correccion: <Correccion proceso={proceso} usuario={usuario} />,
      auditoria: <ConsultaAuditoria procesoId={procesoId} />,
    };
    return (
      <div className="pila-l">
        <Encabezado proceso={proceso} enlaces={enlaces} />
        <section aria-labelledby="titulo-vista" className="pila">
          <h2 id="titulo-vista">{VISTAS[v]}</h2>
          {contenido[v]}
        </section>
        <div>
          <BotonEnlace variante="secundario" icono="anterior" a={rutaPaso(procesoId, enCurso + 1)}>
            Volver al paso en curso
          </BotonEnlace>
        </div>
      </div>
    );
  }

  const numero = Number(n);
  if (!n || !Number.isInteger(numero) || numero < 1 || numero > pasos.length) {
    return <Navigate to={rutaPaso(procesoId, enCurso + 1)} replace />;
  }
  const i = numero - 1;

  // Las versiones de la oferta se ven al cargarla y al aprobarla (pasos 2 y 3) y en el historial.
  const versionesOferta = (
    <Tarjeta titulo="Historial de la oferta" nivel={3} vidrio>
      <HistorialOferta procesoId={procesoId} />
    </Tarjeta>
  );

  const paneles: ReactNode[] = [
    <Tarjeta key="config" titulo="Reglas y cronograma" nivel={3} vidrio>
      <ConfiguracionForm procesoId={procesoId} editable={esAdmin && modificableEl('CONFIGURACION')} />
    </Tarjeta>,
    <div key="oferta" className="pila">
      {esAdmin && modificableEl('OFERTA') && (
        <Tarjeta titulo="Cargar la oferta" nivel={3} vidrio>
          <CargarOferta procesoId={procesoId} versionProceso={proceso.version} />
        </Tarjeta>
      )}
      {esAdmin && (
        <Tarjeta titulo="Avance de carga por institución" nivel={3} vidrio>
          <AvanceInstituciones procesoId={procesoId} versionProceso={proceso.version} editable={modificableEl('OFERTA')} />
        </Tarjeta>
      )}
      <Tarjeta titulo="Oferta vigente" nivel={3} vidrio>
        <OfertaVigente procesoId={procesoId} />
      </Tarjeta>
      {versionesOferta}
    </div>,
    <div key="aprobar-oferta" className="pila">
      <Tarjeta titulo="Oferta para aprobar" nivel={3} vidrio>
        <OfertaVigente procesoId={procesoId} revisor={modificableEl('OFERTA') && esAprobador ? usuario.usuario : undefined} />
      </Tarjeta>
      {versionesOferta}
    </div>,
    <Tarjeta key="padron" titulo="Cargas del padrón" nivel={3} vidrio>
      <EstadoPadron procesoId={procesoId} versionProceso={proceso.version} usuario={usuario} editable={modificableEl('PADRON')} parte="carga" />
    </Tarjeta>,
    <Tarjeta key="aprobar-padron" titulo="Padrón para aprobar" nivel={3} vidrio>
      <EstadoPadron procesoId={procesoId} versionProceso={proceso.version} usuario={usuario} editable={modificableEl('PADRON')} parte="decision" />
    </Tarjeta>,
    <div key="huellas" className="pila">
      <Tarjeta titulo="Qué falta" nivel={3} vidrio>
        <Preparacion procesoId={procesoId} puedeCerrar={esAdmin && (proceso.estado === 'EN_PREPARACION' || enCorreccion)} versionProceso={proceso.version} />
      </Tarjeta>
      <Tarjeta titulo="Huellas" nivel={3} vidrio>
        <Huellas procesoId={procesoId} />
      </Tarjeta>
      <Tarjeta titulo="Incidentes de integridad" nivel={3} vidrio>
        <Incidentes procesoId={procesoId} puedeDecidir={esAprobador} />
      </Tarjeta>
    </div>,
  ];

  return (
    <div className="pila-l">
      <Encabezado proceso={proceso} enlaces={enlaces} detalle={`Paso ${enCurso + 1} de ${pasos.length} en curso`} />
      {creado && (
        <Aviso tono="exito" titulo={`Proceso ${creado} creado`}>
          Empiece por la configuración. Los demás pasos se habilitan en orden.
        </Aviso>
      )}
      <Pasos pasos={pasos} actual={i}>
        {paneles[i]}
      </Pasos>
    </div>
  );
}

function Encabezado({ proceso, enlaces, detalle }: { proceso: Proceso; enlaces?: ReactNode; detalle?: string }) {
  return (
    <div className={estilos.encabezado}>
      <div className={estilos.cabeza}>
        <h1 className={estilos.titulo}>
          Proceso {proceso.nombre} <Insignia estado={proceso.estado} />
        </h1>
        {detalle && proceso.estado === 'EN_PREPARACION' && <p className={estilos.detalle}>{detalle}</p>}
      </div>
      {enlaces}
    </div>
  );
}
