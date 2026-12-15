import { useState } from 'react';
import { peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Aviso, Boton, Dialogo, Estado } from '../../diseno';
import estilos from './Preparacion.module.css';
import { claves, type EstadoPreparacion } from './api';

interface Props {
  procesoId: string;
  /** El usuario puede cerrar (Administrador funcional con el proceso en preparación). */
  puedeCerrar?: boolean;
  versionProceso?: number;
}

/** Lo que falta para marcar el proceso como listo para convocar (RN-016) y el cierre (FR-026). */
export function Preparacion({ procesoId, puedeCerrar = false, versionProceso }: Props) {
  const [confirmar, setConfirmar] = useState(false);
  const q = useConsulta<EstadoPreparacion>(
    [...claves.proceso(procesoId), 'preparacion'],
    `/procesos/${procesoId}/preparacion`,
  );
  const cerrar = useOperacion(
    () => peticion(`/procesos/${procesoId}/listo-para-convocar`, { metodo: 'POST', version: versionProceso }),
    [claves.proceso(procesoId)],
  );
  if (q.isPending) return <Estado tipo="cargando" mensaje="Comprobando qué falta…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  if (!q.data.puede_cerrarse) {
    return (
      <div className={estilos.preparacion}>
        <p className={estilos.texto}>Antes de marcar el proceso como listo para convocar falta:</p>
        <ul className={estilos.faltantes}>
          {q.data.faltantes.map((f) => (
            <li key={f}>{f}</li>
          ))}
        </ul>
      </div>
    );
  }
  return (
    <div className={estilos.preparacion}>
      <Aviso tono="exito">No falta nada: el proceso puede marcarse como listo para convocar.</Aviso>
      {puedeCerrar && (
        <>
          <div>
            <Boton icono="check" onClick={() => setConfirmar(true)}>
              Marcar listo para convocar
            </Boton>
          </div>
          <Dialogo
            abierto={confirmar}
            titulo="Marcar el proceso como listo para convocar"
            alCerrar={() => setConfirmar(false)}
            acciones={
              <>
                <Boton variante="secundario" onClick={() => setConfirmar(false)}>
                  Cancelar
                </Boton>
                <Boton cargando={cerrar.isPending} onClick={() => cerrar.mutate(undefined, { onSuccess: () => setConfirmar(false) })}>
                  Marcar listo
                </Boton>
              </>
            }
          >
            <p className={estilos.texto}>
              La configuración, la oferta y el padrón quedarán congelados con su huella de integridad. Después solo
              podrán corregirse con una resolución de la DIGEP.
            </p>
            <MensajeProblema error={cerrar.error} />
          </Dialogo>
        </>
      )}
      {!confirmar && <MensajeProblema error={cerrar.error} />}
    </div>
  );
}
