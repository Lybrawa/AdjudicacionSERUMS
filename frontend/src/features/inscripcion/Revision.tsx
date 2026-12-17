import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useParams } from 'react-router';
import { peticion, urlDescarga } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import { Aviso, Boton, BotonEnlace, Campo, Estado, MensajeProblema, Selector, Tarjeta } from '../../diseno';
import type { ArchivoInscripcion } from './DocumentosInscripcion';

type Entrada = { expedienteId: string; estado: string; recibidoEn: string; version: string; revisorId?: string };
type Bandeja = { items: Entrada[]; siguiente?: string };
type Observacion = { documentoId: string; decision: 'CONFORME' | 'OBSERVADO'; causal?: string; explicacion?: string };
type Expediente = {
  expedienteId: string;
  profesion: string;
  estado: string;
  archivos: ArchivoInscripcion[];
  revisiones: Observacion[];
  observaciones: Observacion[];
  pendientes: string[];
  impedimentoConfirmado?: boolean;
  causal?: string;
  ppp?: string;
};
type Dictamen = { resultado: 'APTO'; ppp: string } | { resultado: 'NO_APTO'; causal: string; fundamento: string };

const CAUSAS = [
  ['ILEGIBLE', 'Ilegible'],
  ['INCOMPLETO', 'Incompleto'],
  ['DATOS_NO_COINCIDEN', 'Los datos no coinciden'],
  ['DOCUMENTO_INCORRECTO', 'Documento incorrecto'],
] as const;

const estados: Record<string, string> = {
  INSCRITO: 'Pendiente de revisión',
  OBSERVADO: 'Devuelto con observaciones',
  PENDIENTE_ASIGNACION: 'Sin revisor asignado',
  SUBSANADO: 'Subsanado',
  APTO: 'Apto',
  NO_APTO: 'No apto',
};
const tituloPDF = (tipo: ArchivoInscripcion['tipo']) => tipo === 'PPP' ? 'Constancia de PPP' : 'Constancia de colegiatura';
const claveBandeja = (p: string) => ['revision-inscripcion', p] as const;

export function ElegirProcesoRevision({ admin = false, postulante = false }: { admin?: boolean; postulante?: boolean }) {
  const ruta = postulante ? '/inscripcion/mis-procesos' : '/inscripcion/revision/mis-procesos';
  const q = useConsulta<{ id: string; nombre: string }[]>([ruta], admin ? null : ruta);
  if (admin) return <BotonEnlace a="/procesos">Ver procesos</BotonEnlace>;
  if (q.isPending) return <Estado tipo="cargando" mensaje="Consultando sus procesos…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  return (
    <Tarjeta titulo={postulante ? 'Mis inscripciones' : 'Revisión documental'} vidrio>
      <div className="pila">
        {q.data.length === 0 && <Estado tipo="vacio" mensaje={postulante ? 'Aún no tiene procesos disponibles para inscribirse.' : 'Aún no tiene expedientes asignados.'} />}
        {q.data.map((p) => (
          <div key={p.id} className="fila-s">
            <BotonEnlace a={(postulante ? '/inscripcion/' : '/revision-inscripcion/') + p.id}>{postulante ? 'Ver inscripción' : 'Revisar'} SERUMS {p.nombre}</BotonEnlace>
            {postulante && (
              <BotonEnlace variante="secundario" a={`/procesos/${p.id}/merito`}>
                Ver orden de mérito y sala
              </BotonEnlace>
            )}
          </div>
        ))}
        <div><Boton variante="secundario" disabled={q.isFetching} onClick={() => { void q.refetch(); }}>Actualizar procesos</Boton></div>
      </div>
    </Tarjeta>
  );
}

export function Revision({ admin = false }: { admin?: boolean }) {
  const { procesoId = '' } = useParams();
  return <BandejaProceso key={procesoId} procesoId={procesoId} admin={admin} />;
}

function BandejaProceso({ procesoId, admin }: { procesoId: string; admin: boolean }) {
  const [filtro, fijarFiltro] = useState('');
  const [cursor, fijarCursor] = useState('');
  const [elegido, elegir] = useState<string>();
  const ruta = `/procesos/${procesoId}/expedientes`;
  const consulta = useConsulta<Bandeja>([...claveBandeja(procesoId), filtro, cursor], ruta, {
    consulta: { estado: filtro || undefined, cursor: cursor || undefined },
  });
  if (consulta.isPending) return <Estado tipo="cargando" mensaje="Consultando expedientes…" />;
  if (consulta.error) return <MensajeProblema error={consulta.error} />;
  const item = consulta.data.items.find((i) => i.expedienteId === elegido);

  return (
    <div className="pila-l">
      <Tarjeta titulo={admin ? 'Asignación de expedientes' : 'Mi bandeja de revisión'} vidrio>
        <div className="pila">
          <Selector etiqueta="Estado" valor={filtro}
            opciones={[[ '', 'Todos' ], ...Object.entries(estados).filter(([k]) => admin || k !== 'PENDIENTE_ASIGNACION')]}
            alCambiar={(nuevo) => { fijarFiltro(nuevo); fijarCursor(''); elegir(undefined); }} />
          {consulta.data.items.length === 0 && <Estado tipo="vacio" mensaje="No hay expedientes para este filtro." />}
          {consulta.data.items.map((i) => (
            <div key={i.expedienteId} className="pila">
              <p><strong>{i.expedienteId}</strong> · {estados[i.estado] ?? i.estado}
                {admin && <> · {i.revisorId || 'Sin asignar'}</>}
              </p>
              <div><Boton variante="secundario" onClick={() => elegir(i.expedienteId)}>
                {admin ? 'Gestionar asignación' : 'Abrir expediente'}
              </Boton></div>
            </div>
          ))}
          <div>
            {cursor && <Boton variante="secundario" onClick={() => { fijarCursor(''); elegir(undefined); }}>Primera página</Boton>}
            {consulta.data.siguiente && <Boton variante="secundario" onClick={() => {
              fijarCursor(consulta.data.siguiente ?? ''); elegir(undefined);
            }}>Siguiente página</Boton>}
          </div>
        </div>
      </Tarjeta>
      {item && (admin
        ? <Reasignar key={item.expedienteId} ruta={`${ruta}/${item.expedienteId}`} item={item} procesoId={procesoId} />
        : <Detalle key={item.expedienteId} ruta={`${ruta}/${item.expedienteId}`} procesoId={procesoId} />)}
    </div>
  );
}

function Reasignar({ ruta, item, procesoId }: { ruta: string; item: Entrada; procesoId: string }) {
  const [revisor, fijarRevisor] = useState('');
  const [motivo, fijarMotivo] = useState('');
  const guardar = useOperacion(() => peticion(ruta + '/reasignacion', {
    metodo: 'POST', version: Number(item.version), cuerpo: { revisorId: revisor, motivo },
  }), [claveBandeja(procesoId)]);

  if (item.estado === 'APTO' || item.estado === 'NO_APTO') {
    return <Aviso tono="info">Dictamen definitivo: {estados[item.estado]}.</Aviso>;
  }
  return (
    <Tarjeta titulo="Asignar a otro revisor" vidrio>
      <form className="pila" onSubmit={(e) => {
        e.preventDefault();
        guardar.mutate(undefined, { onSuccess: () => { fijarRevisor(''); fijarMotivo(''); } });
      }}>
        <Campo etiqueta="Usuario del revisor habilitado" required value={revisor} onChange={(e) => fijarRevisor(e.target.value)} />
        <Campo etiqueta="Motivo de la asignación" multilinea required maxLength={1000} value={motivo} onChange={(e) => fijarMotivo(e.target.value)} />
        <div><Boton type="submit" cargando={guardar.isPending}>Guardar asignación</Boton></div>
        {guardar.isSuccess && <Aviso tono="exito" vivo>Asignación registrada.</Aviso>}
        <MensajeProblema error={guardar.error} />
      </form>
    </Tarjeta>
  );
}

function Detalle({ ruta, procesoId }: { ruta: string; procesoId: string }) {
  const clave = ['detalle-revision', ruta] as const;
  const [ppp, fijarPPP] = useState('');
  const [fundamento, fijarFundamento] = useState('');
  const consulta = useQuery({
    queryKey: clave,
    queryFn: async ({ signal }) => {
      let version = 0;
      const expediente = await peticion<Expediente>(ruta, { senal: signal, recibirVersion: (v) => { version = v; } });
      return { expediente, version };
    },
  });
  const revisar = useOperacion((datos: Observacion) => peticion(ruta + '/revision', {
    metodo: 'PUT', version: consulta.data?.version, cuerpo: datos,
  }), [clave, claveBandeja(procesoId)]);
  const devolver = useOperacion(() => peticion(ruta + '/devolucion', {
    metodo: 'POST', version: consulta.data?.version,
  }), [clave, claveBandeja(procesoId)]);

  const dictaminar = useOperacion((datos: Dictamen) => peticion(ruta + '/dictamen', {
    metodo: 'POST', version: consulta.data?.version, cuerpo: datos,
  }), [clave, claveBandeja(procesoId)]);

  if (consulta.isPending) return <Estado tipo="cargando" mensaje="Abriendo expediente…" />;
  if (consulta.error) return <MensajeProblema error={consulta.error} />;
  const d = consulta.data.expediente;
  const inicial = d.estado === 'INSCRITO';
  const editable = inicial || d.estado === 'SUBSANADO';
  const definitivo = d.estado === 'APTO' || d.estado === 'NO_APTO';
  const puedeAprobar = editable && !d.impedimentoConfirmado && d.pendientes.length === 0 &&
    d.revisiones.length === 2 && d.revisiones.every((v) => v.decision === 'CONFORME');
  const ocupado = revisar.isPending || devolver.isPending || dictaminar.isPending;
  const listo = d.revisiones.length === 2 && d.revisiones.some((v) => v.decision === 'OBSERVADO');
  const causal = d.impedimentoConfirmado ? 'IMPEDIMENTO_CONFIRMADO'
    : d.estado === 'OBSERVADO' ? 'SIN_SUBSANACION'
    : d.estado === 'SUBSANADO' && listo ? 'CORRECCION_INSUFICIENTE' : '';
  const motivos: Record<string, string> = {
    IMPEDIMENTO_CONFIRMADO: 'Impedimento confirmado',
    SIN_SUBSANACION: 'Vencimiento del plazo sin subsanación',
    CORRECCION_INSUFICIENTE: 'Corrección insuficiente',
  };
  return (
    <Tarjeta titulo="Revisión del expediente" vidrio>
      <div className="pila">
        <p><strong>Profesión</strong> {d.profesion}</p>
        {d.pendientes.length > 0 && (
          <>
            <Aviso tono="info">Verificaciones pendientes de respuesta: {d.pendientes.join(', ')}.</Aviso>
            <div><Boton variante="secundario" disabled={consulta.isFetching || ocupado} onClick={() => { void consulta.refetch(); }}>Actualizar verificaciones</Boton></div>
          </>
        )}
        {d.archivos.map((pdf) => (
          <RevisarPDF key={pdf.documentoId} pdf={pdf} ruta={ruta} editar={editable && !ocupado}
            previa={d.revisiones.find((v) => v.documentoId === pdf.documentoId)}
            alCambiar={(v) => revisar.mutate(v)} />
        ))}
        <MensajeProblema error={revisar.error} />
        {inicial ? (
          <div><Boton disabled={!listo || ocupado} onClick={() => devolver.mutate(undefined)}>Devolver con observaciones</Boton></div>
        ) : d.estado === 'OBSERVADO' && (
          <Aviso tono="exito" vivo>Las observaciones ya están disponibles para el postulante.</Aviso>
        )}
        <MensajeProblema error={devolver.error} />
        {definitivo && <Aviso tono="info" vivo>Dictamen definitivo: {estados[d.estado]}.{d.ppp && <> PPP acreditado: {d.ppp}.</>}{d.causal && <> {motivos[d.causal]}.</>}</Aviso>}
        {puedeAprobar && (
          <form className="pila" onSubmit={(e) => {
            e.preventDefault();
            dictaminar.mutate({ resultado: 'APTO', ppp });
          }}>
            <Campo etiqueta="PPP acreditado (0 a 20)" required inputMode="decimal" value={ppp}
              onChange={(e) => fijarPPP(e.target.value.replace(',', '.'))} />
            <div><Boton type="submit" disabled={ocupado}>Emitir dictamen Apto</Boton></div>
          </form>
        )}
        {!definitivo && causal && (
          <form className="pila" onSubmit={(e) => {
            e.preventDefault();
            dictaminar.mutate({ resultado: 'NO_APTO', causal, fundamento });
          }}>
            <Aviso tono="info">{motivos[causal]}.</Aviso>
            <Campo etiqueta="Fundamento del dictamen" multilinea required maxLength={1000}
              value={fundamento} onChange={(e) => fijarFundamento(e.target.value)} />
            <div><Boton type="submit" disabled={ocupado || !fundamento.trim()}>Emitir dictamen No apto</Boton></div>
          </form>
        )}
        <MensajeProblema error={dictaminar.error} />
      </div>
    </Tarjeta>
  );
}

function RevisarPDF({ pdf, ruta, previa, editar, alCambiar }: {
  pdf: ArchivoInscripcion; ruta: string; previa?: Observacion; editar: boolean; alCambiar: (r: Observacion) => void;
}) {
  const [causal, fijarCausal] = useState(previa?.causal ?? '');
  const [explicacion, fijarExplicacion] = useState(previa?.explicacion ?? '');
  return (
    <Tarjeta titulo={tituloPDF(pdf.tipo)} nivel={3}>
      <div className="pila">
        <div><BotonEnlace href={urlDescarga(`${ruta}/archivos/${pdf.documentoId}`)}>Descargar PDF</BotonEnlace></div>
        {previa && <p>Revisión guardada: {previa.decision === 'CONFORME' ? 'Conforme' : previa.explicacion}.</p>}
        {editar && (
          <>
            <div><Boton variante="secundario" onClick={() => alCambiar({documentoId: pdf.documentoId,decision:'CONFORME'})}>
              Marcar conforme
            </Boton></div>
            <Selector etiqueta="Causal de observación" valor={causal}
              opciones={[[ '', 'Seleccione una causal' ], ...CAUSAS]} alCambiar={fijarCausal} />
            <Campo etiqueta="Explique qué debe corregir el postulante" multilinea maxLength={1000} value={explicacion}
              onChange={(e) => fijarExplicacion(e.target.value)} />
            <div><Boton disabled={!causal || !explicacion.trim()} onClick={() => alCambiar({
              documentoId: pdf.documentoId, decision:'OBSERVADO', causal, explicacion,
            })}>Guardar observación</Boton></div>
          </>
        )}
      </div>
    </Tarjeta>
  );
}
