import type { ReactNode } from 'react';
import { useSearchParams } from 'react-router';
import { tieneRol, type Usuario } from '../api/consultas';
import { BotonEnlace, EncabezadoPagina, Estado, Lista, MensajeProblema, Tarjeta } from '../diseno';
import { ConsultaAuditoria } from '../features/auditoria/ConsultaAuditoria';
import { RegistroArchivos } from '../features/cargas/RegistroArchivos';
import { Correccion } from '../features/correccion/Correccion';
import { CargaInstitucion } from '../features/oferta/CargaInstitucion';
import { OfertaPlazas } from '../features/oferta/OfertaPlazas';
import { OfertaVigente } from '../features/oferta/OfertaVigente';
import { EstadoPadron } from '../features/padron/EstadoPadron';
import type { Proceso } from '../features/procesos/api';
import { useProcesos } from '../features/tablero/consultas';
import type { Seccion } from './secciones';

/** La institución ofertante carga aquí su propia oferta; el personal ve la oferta completa. */
const esInstitucion = (u: Usuario) => Boolean(u.institucion_id) && !tieneRol(u, 'administrador_funcional', 'aprobador_digep');

/** Estados en que un proceso está «en curso»: se abre ese por defecto. */
const EN_CURSO = ['EN_PREPARACION', 'EN_CORRECCION'];

/** Proceso que muestra la sección: el de `?proceso=`, si no el primero en curso, si no el primero. */
export function procesoElegido(procesos: readonly Proceso[], pedido: string | null): Proceso | undefined {
  return procesos.find((p) => p.id === pedido) ?? procesos.find((p) => EN_CURSO.includes(p.estado)) ?? procesos[0];
}

/**
 * Módulo de una sección del menú (oferta, padrón, cargas, correcciones, auditoría), como el
 * prototipo v9: abre su vista con el proceso en curso ya elegido y permite cambiar de proceso.
 * Lo que se edita por pasos (cargar la oferta o el padrón) se hace en el paso, con su enlace.
 */
export function SeccionPorProceso({ seccion, usuario }: { seccion: Seccion; usuario: Usuario }) {
  const procesos = useProcesos();
  const [busqueda, setBusqueda] = useSearchParams();

  if (procesos.isPending) return <Estado tipo="cargando" mensaje="Cargando procesos…" />;
  if (procesos.error) return <MensajeProblema error={procesos.error} />;
  const lista = procesos.data ?? [];
  const p = procesoElegido(lista, busqueda.get('proceso'));

  const selector =
    lista.length > 1 && p ? (
      <Lista
        etiqueta="Proceso"
        etiquetaOculta
        opciones={lista.map((x) => [x.id, `SERUMS ${x.nombre}`] as const)}
        valor={p.id}
        alCambiar={(id) => setBusqueda({ proceso: id }, { replace: true })}
      />
    ) : null;

  const irAlProceso = p && seccion.ancla && (
    <BotonEnlace variante="secundario" icono="procesos" a={`/procesos/${p.id}/${seccion.ancla}`}>
      {seccion.ancla.startsWith('paso/') ? 'Ir al paso' : 'Abrir el proceso'}
    </BotonEnlace>
  );

  const acciones = (selector || irAlProceso) && (
    <>
      {selector}
      {irAlProceso}
    </>
  );
  // El personal ve la oferta como el prototipo: título con su estado y la tabla de plazas.
  if (p && seccion.clave === 'oferta' && !esInstitucion(usuario)) return <OfertaPlazas proceso={p} acciones={acciones} />;

  return (
    <div className="pila-l">
      <EncabezadoPagina
        titulo={seccion.nombre}
        detalle={p && `Proceso SERUMS ${p.nombre}`}
        acciones={acciones}
      />
      {p ? <Vista seccion={seccion} proceso={p} usuario={usuario} /> : <Estado tipo="vacio" mensaje="Aún no hay procesos." />}
    </div>
  );
}

function Vista({ seccion, proceso, usuario }: { seccion: Seccion; proceso: Proceso; usuario: Usuario }): ReactNode {
  const id = proceso.id;
  switch (seccion.clave) {
    case 'oferta':
      // La institución carga su oferta aquí, como antes en el proceso; el personal ve la oferta completa.
      if (esInstitucion(usuario)) {
        return (
          <Tarjeta titulo="Oferta de plazas" vidrio>
            <CargaInstitucion procesoId={id} versionProceso={proceso.version} institucion={usuario.institucion_id ?? ''} editable={proceso.estado === 'EN_PREPARACION'} />
          </Tarjeta>
        );
      }
      return <OfertaVigente procesoId={id} />;
    case 'padron':
      return (
        <>
          <EstadoPadron titulo="Cargas del padrón" conHistorial={false} procesoId={id} versionProceso={proceso.version} usuario={usuario} editable={false} parte="carga" />
          <EstadoPadron titulo="Aprobación del padrón" procesoId={id} versionProceso={proceso.version} usuario={usuario} editable={false} parte="decision" />
        </>
      );
    case 'cargas':
      return (
        <Tarjeta vidrio>
          <RegistroArchivos procesoId={id} />
        </Tarjeta>
      );
    case 'correcciones':
      return (
        <Correccion proceso={proceso} usuario={usuario} />
      );
    default:
      return (
        <Tarjeta vidrio>
          <ConsultaAuditoria procesoId={id} />
        </Tarjeta>
      );
  }
}
