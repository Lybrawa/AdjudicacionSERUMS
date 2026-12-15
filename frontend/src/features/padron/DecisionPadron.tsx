import { useState } from 'react';
import { peticion } from '../../api/cliente';
import { useOperacion } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Boton, Campo } from '../../diseno';
import type { PadronVersion } from './api';
import estilos from './Padron.module.css';

interface Props {
  procesoId: string;
  version: PadronVersion;
}

/** Decisión del Aprobador: aprobar solo si las cargas coinciden; rechazar con motivo (FR-041 a FR-044). */
export function DecisionPadron({ procesoId, version }: Props) {
  const [motivo, setMotivo] = useState('');
  const ruta = `/procesos/${procesoId}/padron/versiones/${version.id}`;
  const invalidar = [['procesos', procesoId]] as const;
  const aprobar = useOperacion(() => peticion<PadronVersion>(`${ruta}/aprobar`, { metodo: 'POST' }), invalidar);
  const rechazar = useOperacion(
    (m: string) => peticion<PadronVersion>(`${ruta}/rechazar`, { metodo: 'POST', cuerpo: { motivo: m } }),
    invalidar,
  );
  const ocupado = aprobar.isPending || rechazar.isPending;
  const motivoValido = motivo.trim().length >= 5;

  return (
    <div className={estilos.decision}>
      <p className={estilos.texto}>
        {version.coinciden
          ? 'Las dos cargas coinciden. Quien hizo alguna de ellas no puede aprobar.'
          : 'Las dos cargas no coinciden: el padrón no puede aprobarse; recházalo con un motivo para volver a cargarlo dos veces.'}
      </p>
      <div className={estilos.acciones}>
        <Boton icono="aprobar" cargando={aprobar.isPending} disabled={!version.coinciden || ocupado} onClick={() => aprobar.mutate(undefined)}>
          Aprobar padrón
        </Boton>
      </div>
      <Campo
        etiqueta="Motivo del rechazo"
        ayuda="Al menos 5 caracteres. Ambas cargas quedarán no aprobadas."
        multilinea
        value={motivo}
        onChange={(e) => setMotivo(e.target.value)}
      />
      <div className={estilos.acciones}>
        <Boton variante="peligro" cargando={rechazar.isPending} disabled={!motivoValido || ocupado} onClick={() => rechazar.mutate(motivo.trim())}>
          Rechazar padrón
        </Boton>
      </div>
      <MensajeProblema error={aprobar.error ?? rechazar.error} />
    </div>
  );
}
