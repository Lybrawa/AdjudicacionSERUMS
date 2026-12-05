import { useState } from 'react';
import { peticion, urlDescarga } from '../../api/cliente';
import { tieneRol, useConsulta, useOperacion, type Usuario } from '../../api/consultas';
import { CampoTexto } from '../../components/CampoTexto';
import { Dialogo } from '../../components/Dialogo';
import { Estado } from '../../components/Estado';
import { MensajeProblema } from '../../components/MensajeProblema';
import { SubirArchivo } from '../../components/SubirArchivo';
import { accionesCambio, nombresElemento } from '../integridad/api';
import { claves, fechaHora } from '../procesos/api';
import { clavesCorreccion, TAMANO_MAXIMO_PDF, type Reapertura, type Resolucion } from './api';

interface Props {
  reapertura: Reapertura;
  procesoId: string;
  versionProceso: number;
  usuario: Usuario;
}

/**
 * Reapertura en curso: la resolución con su alcance, su documento y su huella; el Aprobador la
 * confirma o la rechaza (FR-051, RN-031) y puede cancelar una corrección confirmada (RN-051).
 */
export function ConfirmarReapertura({ reapertura: x, procesoId, versionProceso, usuario }: Props) {
  const [motivoRechazo, setMotivoRechazo] = useState('');
  const [cancelando, setCancelando] = useState(false);
  const [motivoCancelacion, setMotivoCancelacion] = useState('');
  const [documento, setDocumento] = useState<File | null>(null);
  const q = useConsulta<Resolucion>(['resoluciones', x.resolucion_id], `/resoluciones/${x.resolucion_id}`);
  const invalidar = [claves.proceso(procesoId), clavesCorreccion.reaperturas(procesoId), clavesCorreccion.resoluciones(procesoId)];
  const confirmar = useOperacion(
    () => peticion<Reapertura>(`/reaperturas/${x.id}/confirmar`, { metodo: 'POST', version: versionProceso }),
    invalidar,
  );
  const rechazar = useOperacion(
    (motivo: string) => peticion<Reapertura>(`/reaperturas/${x.id}/rechazar`, { metodo: 'POST', cuerpo: { motivo } }),
    invalidar,
  );
  const cancelar = useOperacion((e: { motivo: string; documento: File }) => {
    const formulario = new FormData();
    formulario.append('motivo', e.motivo);
    formulario.append('documento', e.documento);
    return peticion<Reapertura>(`/reaperturas/${x.id}/cancelar`, { metodo: 'POST', formulario });
  }, invalidar);

  const esAprobador = tieneRol(usuario, 'aprobador_digep');
  const esSolicitante = x.solicitada_por === usuario.usuario;
  const ocupado = confirmar.isPending || rechazar.isPending || cancelar.isPending;

  return (
    <section aria-label="Reapertura en curso" className="decision">
      <h3>
        Reapertura con la {x.resolucion_numero} <Estado valor={x.estado} />
      </h3>
      <p>
        Solicitada por {x.solicitada_por} el {fechaHora(x.solicitada_en)}.
        {x.decidida_por && ` Confirmada por ${x.decidida_por} el ${fechaHora(x.decidida_en ?? undefined)}.`}
      </p>
      {x.estado === 'CONFIRMADA' && (
        <p>
          Elementos desbloqueados: {(x.elementos_desbloqueados ?? []).map((e) => nombresElemento[e] ?? e).join(', ')}. El resto
          del proceso sigue congelado.
        </p>
      )}
      {q.isPending && <p role="status">Cargando resolución…</p>}
      <MensajeProblema error={q.error} />
      {q.data && (
        <>
          <p>
            {q.data.motivo}{' '}
            <a href={urlDescarga(`/resoluciones/${q.data.id}/documento`)} download>
              Descargar el documento ({q.data.documento_nombre ?? 'PDF'})
            </a>
          </p>
          <p>
            Huella SHA-256 del documento: <code>{q.data.documento_sha256}</code>
          </p>
          <table className="tabla">
            <caption>Alcance de la resolución</caption>
            <thead>
              <tr>
                <th scope="col">Elemento</th>
                <th scope="col">Registro</th>
                <th scope="col">Cambio</th>
              </tr>
            </thead>
            <tbody>
              {q.data.alcance.map((c) => (
                <tr key={`${c.elemento}-${c.clave}`}>
                  <td>{nombresElemento[c.elemento] ?? c.elemento}</td>
                  <td>{c.clave}</td>
                  <td>{accionesCambio[c.accion] ?? c.accion}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}

      {x.estado === 'SOLICITADA' && esAprobador && esSolicitante && (
        <p>Usted solicitó esta reapertura: otro Aprobador debe confirmarla o rechazarla (RN-031).</p>
      )}
      {x.estado === 'SOLICITADA' && esAprobador && !esSolicitante && (
        <div>
          <div className="acciones">
            <button type="button" className="boton boton-primario" disabled={ocupado} onClick={() => confirmar.mutate(undefined)}>
              {confirmar.isPending ? 'Confirmando…' : 'Confirmar reapertura'}
            </button>
          </div>
          <CampoTexto etiqueta="Motivo del rechazo" multilinea value={motivoRechazo} onChange={(e) => setMotivoRechazo(e.target.value)} />
          <div className="acciones">
            <button
              type="button"
              className="boton"
              disabled={motivoRechazo.trim().length < 5 || ocupado}
              onClick={() => rechazar.mutate(motivoRechazo.trim())}
            >
              {rechazar.isPending ? 'Rechazando…' : 'Rechazar solicitud'}
            </button>
          </div>
        </div>
      )}
      {x.estado === 'CONFIRMADA' && esAprobador && (
        <div className="acciones">
          <button type="button" className="boton" disabled={ocupado} onClick={() => setCancelando(true)}>
            Cancelar la corrección
          </button>
        </div>
      )}
      <Dialogo
        abierto={cancelando}
        titulo="Cancelar la corrección"
        textoConfirmar="Sí, cancelar la corrección"
        ocupado={cancelar.isPending}
        onCancelar={() => setCancelando(false)}
        onConfirmar={() => {
          if (motivoCancelacion.trim().length < 5 || !documento) return;
          cancelar.mutate({ motivo: motivoCancelacion.trim(), documento }, { onSuccess: () => setCancelando(false) });
        }}
      >
        <p>
          Se descartan los cambios hechos en la corrección y el proceso vuelve a estar listo para convocar con sus huellas
          vigentes. La resolución queda usada y no podrá volver a presentarse.
        </p>
        <CampoTexto
          etiqueta="Motivo de la cancelación"
          multilinea
          value={motivoCancelacion}
          onChange={(e) => setMotivoCancelacion(e.target.value)}
        />
        <SubirArchivo
          etiqueta="Documento que sustenta la cancelación (PDF)"
          aceptar=".pdf"
          tamanoMaximo={TAMANO_MAXIMO_PDF}
          onCambio={setDocumento}
        />
        <MensajeProblema error={cancelar.error} />
      </Dialogo>
      <MensajeProblema error={confirmar.error ?? rechazar.error} />
    </section>
  );
}
