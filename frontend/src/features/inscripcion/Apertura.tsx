import { useState } from 'react';
import { peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import { Aviso, Boton, BotonEnlace, Dialogo, Estado, MensajeProblema, Tarjeta } from '../../diseno';
import { Cierre } from './Cierre';
import { claves } from '../procesos/api';

type EstadoApertura = { abiertaEn: string | null };

const fechaLima = new Intl.DateTimeFormat('es-PE', {
  timeZone: 'America/Lima', dateStyle: 'medium', timeStyle: 'short',
});

export function Apertura({ procesoId, version }: { procesoId: string; version: number }) {
  const [confirmar, fijarConfirmar] = useState(false);
  const raiz = claves.proceso(procesoId);
  const ruta = `/procesos/${procesoId}/inscripcion/apertura`;
  const estado = useConsulta<EstadoApertura>([...raiz, 'apertura-inscripcion'], ruta);
  const abrir = useOperacion(() => peticion<EstadoApertura>(ruta, { metodo: 'POST', version }), [raiz]);
  const abiertaEn = abrir.data?.abiertaEn ?? estado.data?.abiertaEn;
  return (
    <Tarjeta titulo="Inscripción de postulantes" nivel={3} vidrio>
      {abiertaEn ? (
        <div className="pila">
          <Aviso tono="exito">Apertura registrada el {fechaLima.format(new Date(abiertaEn))} (hora de Lima).</Aviso>
          <div><BotonEnlace a={'/revision-inscripcion/' + procesoId}>Gestionar asignaciones de revisión</BotonEnlace></div>
          <Cierre procesoId={procesoId} version={version} />
        </div>
      ) : estado.isPending ? (
        <Estado tipo="cargando" mensaje="Consultando el estado de la inscripción…" />
      ) : estado.error ? (
        <MensajeProblema error={estado.error} />
      ) : (
        <div className="pila">
          <p>La apertura se registra dentro del plazo oficial, después de verificar las huellas publicadas.</p>
          <div><Boton onClick={() => fijarConfirmar(true)}>Abrir inscripción</Boton></div>
          <Dialogo
            abierto={confirmar}
            titulo="Abrir inscripción de postulantes"
            alCerrar={() => fijarConfirmar(false)}
            acciones={
              <>
                <Boton variante="secundario" onClick={() => fijarConfirmar(false)}>Cancelar</Boton>
                <Boton cargando={abrir.isPending} onClick={() => abrir.mutate(undefined, { onSuccess: () => fijarConfirmar(false) })}>
                  Confirmar apertura
                </Boton>
              </>
            }
          >
            <p>Una vez registrada la apertura, el proceso queda bloqueado para reaperturas.</p>
            <MensajeProblema error={abrir.error} />
          </Dialogo>
        </div>
      )}
    </Tarjeta>
  );
}
