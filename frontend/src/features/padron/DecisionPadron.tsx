import { useState } from 'react';
import { peticion } from '../../api/cliente';
import { useOperacion } from '../../api/consultas';
import { CampoTexto } from '../../components/CampoTexto';
import { MensajeProblema } from '../../components/MensajeProblema';
import type { PadronVersion } from './api';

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
    <div className="decision">
      <p>
        {version.coinciden
          ? 'Las dos cargas coinciden. Quien hizo alguna de ellas no puede aprobar.'
          : 'Las dos cargas no coinciden: el padrón no puede aprobarse; recházalo con un motivo para volver a cargarlo dos veces.'}
      </p>
      <div className="acciones">
        <button
          type="button"
          className="boton boton-primario"
          disabled={!version.coinciden || ocupado}
          onClick={() => aprobar.mutate(undefined)}
        >
          {aprobar.isPending ? 'Aprobando…' : 'Aprobar padrón'}
        </button>
      </div>
      <CampoTexto
        etiqueta="Motivo del rechazo"
        ayuda="Al menos 5 caracteres. Ambas cargas quedarán no aprobadas."
        multilinea
        value={motivo}
        onChange={(e) => setMotivo(e.target.value)}
      />
      <div className="acciones">
        <button
          type="button"
          className="boton"
          disabled={!motivoValido || ocupado}
          onClick={() => rechazar.mutate(motivo.trim())}
        >
          {rechazar.isPending ? 'Rechazando…' : 'Rechazar padrón'}
        </button>
      </div>
      <MensajeProblema error={aprobar.error ?? rechazar.error} />
    </div>
  );
}
