import { useState } from 'react';
import { peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import { Dialogo } from '../../components/Dialogo';
import { MensajeProblema } from '../../components/MensajeProblema';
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
  if (q.isPending) return <p role="status">Comprobando qué falta…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  if (!q.data.puede_cerrarse) {
    return (
      <>
        <p>Antes de marcar el proceso como listo para convocar falta:</p>
        <ul>
          {q.data.faltantes.map((f) => (
            <li key={f}>{f}</li>
          ))}
        </ul>
      </>
    );
  }
  return (
    <>
      <p>No falta nada: el proceso puede marcarse como listo para convocar.</p>
      {puedeCerrar && (
        <>
          <button type="button" className="boton boton-primario" onClick={() => setConfirmar(true)}>
            Marcar listo para convocar
          </button>
          <Dialogo
            abierto={confirmar}
            titulo="Marcar el proceso como listo para convocar"
            textoConfirmar="Marcar listo"
            ocupado={cerrar.isPending}
            onCancelar={() => setConfirmar(false)}
            onConfirmar={() => cerrar.mutate(undefined, { onSuccess: () => setConfirmar(false) })}
          >
            <p>
              La configuración, la oferta y el padrón quedarán congelados con su huella de integridad. Después solo
              podrán corregirse con una resolución de la DIGEP.
            </p>
            <MensajeProblema error={cerrar.error} />
          </Dialogo>
        </>
      )}
      {!confirmar && <MensajeProblema error={cerrar.error} />}
    </>
  );
}
