import { useState } from 'react';
import { peticion, urlDescarga } from '../../api/cliente';
import { tieneRol, useConsulta, useOperacion, type Usuario } from '../../api/consultas';
import { Aviso, Boton, BotonEnlace, Campo, Dialogo, Estado, Huella, Insignia, MensajeProblema, SubirArchivo, TablaLigera, Tarjeta } from '../../diseno';
import estilos from './Correccion.module.css';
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
  const q = useConsulta<Resolucion>(
    ['resoluciones', x.resolucion_id],
    `/resoluciones/${x.resolucion_id}`,
  );
  const invalidar = [
    claves.proceso(procesoId),
    clavesCorreccion.reaperturas(procesoId),
    clavesCorreccion.resoluciones(procesoId),
  ];
  const confirmar = useOperacion(
    () =>
      peticion<Reapertura>(`/reaperturas/${x.id}/confirmar`, {
        metodo: 'POST',
        version: versionProceso,
      }),
    invalidar,
  );
  const rechazar = useOperacion(
    (motivo: string) =>
      peticion<Reapertura>(`/reaperturas/${x.id}/rechazar`, { metodo: 'POST', cuerpo: { motivo } }),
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

  const motivoCancelacionValido = motivoCancelacion.trim().length >= 5 && documento !== null;

  return (
    <Tarjeta
      titulo={`Reapertura con la ${x.resolucion_numero}`}
      nivel={3}
      vidrio
      insignia={<Insignia estado={x.estado} />}
    >
      <section aria-label="Reapertura en curso" className={estilos.decision}>
        {x.estado === 'SOLICITADA' && (
          <Aviso tono="info">
            Hay una reapertura solicitada: espera la decisión de un Aprobador de la DIGEP.
          </Aviso>
        )}
        <p className={estilos.secundario}>
          Solicitada por {x.solicitada_por} el {fechaHora(x.solicitada_en)}
          {x.decidida_por && (
            <>
              <br />
              Confirmada por {x.decidida_por} el {fechaHora(x.decidida_en ?? undefined)}
            </>
          )}
        </p>
        {x.estado === 'CONFIRMADA' && (
          <Aviso tono="info">
            Elementos desbloqueados:{' '}
            {(x.elementos_desbloqueados ?? []).map((e) => nombresElemento[e] ?? e).join(', ')}. El
            resto del proceso sigue congelado.
          </Aviso>
        )}
        {q.isPending && <Estado tipo="cargando" mensaje="Cargando resolución…" />}
        <MensajeProblema error={q.error} />
        {q.data && (
          <>
            <p className={estilos.texto}>{q.data.motivo}</p>
            <div className={estilos.acciones}>
              <BotonEnlace
                variante="secundario"
                icono="descargar"
                href={urlDescarga(`/resoluciones/${q.data.id}/documento`)}
                download
              >
                Descargar el documento ({q.data.documento_nombre ?? 'PDF'})
              </BotonEnlace>
            </div>
            <Huella etiqueta="Huella SHA-256 del documento" valor={q.data.documento_sha256} />
            <TablaLigera
              titulo="Alcance de la resolución"
              filas={q.data.alcance}
              clave={(c) => `${c.elemento}-${c.clave}`}
              columnas={[
                { titulo: 'Elemento', celda: (c) => nombresElemento[c.elemento] ?? c.elemento },
                { titulo: 'Registro', celda: (c) => c.clave },
                { titulo: 'Cambio', celda: (c) => accionesCambio[c.accion] ?? c.accion },
              ]}
            />
          </>
        )}

        {x.estado === 'SOLICITADA' && esAprobador && esSolicitante && (
          <Aviso tono="info">
            Usted solicitó esta reapertura: otro Aprobador debe confirmarla o rechazarla (RN-031).
          </Aviso>
        )}
        {x.estado === 'SOLICITADA' && esAprobador && !esSolicitante && (
          <div className={estilos.pila}>
            <div className={estilos.acciones}>
              <Boton
                icono="aprobar"
                cargando={confirmar.isPending}
                disabled={ocupado}
                onClick={() => confirmar.mutate(undefined)}
              >
                Confirmar reapertura
              </Boton>
            </div>
            <Campo
              etiqueta="Motivo del rechazo"
              multilinea
              value={motivoRechazo}
              onChange={(e) => setMotivoRechazo(e.target.value)}
            />
            <div className={estilos.acciones}>
              <Boton
                variante="peligro"
                cargando={rechazar.isPending}
                disabled={motivoRechazo.trim().length < 5 || ocupado}
                onClick={() => rechazar.mutate(motivoRechazo.trim())}
              >
                Rechazar solicitud
              </Boton>
            </div>
          </div>
        )}
        {x.estado === 'CONFIRMADA' && esAprobador && (
          <div className={estilos.acciones}>
            <Boton variante="secundario" disabled={ocupado} onClick={() => setCancelando(true)}>
              Cancelar la corrección
            </Boton>
          </div>
        )}
        <Dialogo
          abierto={cancelando}
          titulo="Cancelar la corrección"
          alCerrar={() => setCancelando(false)}
          acciones={
            <>
              <Boton variante="secundario" onClick={() => setCancelando(false)}>
                Cancelar
              </Boton>
              <Boton
                variante="peligro"
                cargando={cancelar.isPending}
                disabled={!motivoCancelacionValido}
                onClick={() => {
                  if (!motivoCancelacionValido || !documento) return;
                  cancelar.mutate(
                    { motivo: motivoCancelacion.trim(), documento },
                    { onSuccess: () => setCancelando(false) },
                  );
                }}
              >
                Sí, cancelar la corrección
              </Boton>
            </>
          }
        >
          <div className={estilos.pila}>
            <p className={estilos.texto}>
              Se descartan los cambios hechos en la corrección y el proceso vuelve a estar listo
              para convocar con sus huellas vigentes. La resolución queda usada y no podrá volver a
              presentarse.
            </p>
            <Campo
              etiqueta="Motivo de la cancelación"
              multilinea
              value={motivoCancelacion}
              onChange={(e) => setMotivoCancelacion(e.target.value)}
            />
            <SubirArchivo
              etiqueta="Documento que sustenta la cancelación (PDF)"
              aceptar=".pdf"
              tamanoMaximo={TAMANO_MAXIMO_PDF}
              alElegir={setDocumento}
            />
            <MensajeProblema error={cancelar.error} />
          </div>
        </Dialogo>
        <MensajeProblema error={confirmar.error ?? rechazar.error} />
      </section>
    </Tarjeta>
  );
}
