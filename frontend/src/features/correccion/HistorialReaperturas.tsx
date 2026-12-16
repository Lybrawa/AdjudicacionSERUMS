import { useState } from 'react';
import { useConsulta } from '../../api/consultas';
import { Boton, Estado, Insignia, MensajeProblema, TablaLigera } from '../../diseno';
import estilos from './Correccion.module.css';
import { fechaHora } from '../procesos/api';
import { clavesCorreccion, type Reapertura } from './api';
import { VistaPreviaCambios } from './VistaPreviaCambios';

/** Historial de reaperturas del proceso con su resolución, decisión, huellas e informe (FR-057). */
export function HistorialReaperturas({ procesoId }: { procesoId: string }) {
  const [abierto, setAbierto] = useState<string | null>(null);
  const q = useConsulta<Reapertura[]>(clavesCorreccion.reaperturas(procesoId), `/procesos/${procesoId}/reaperturas`);
  if (q.isPending) return <Estado tipo="cargando" mensaje="Cargando reaperturas…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  if (q.data.length === 0) return <Estado tipo="vacio" mensaje="El proceso no ha tenido reaperturas." />;
  return (
    <div className={estilos.pila}>
      <TablaLigera
        desplazable
        titulo="Reaperturas"
        filas={q.data}
        clave={(x) => x.id}
        columnas={[
          { titulo: 'Resolución', celda: (x) => x.resolucion_numero },
          {
            titulo: 'Estado',
            celda: (x) => <Insignia estado={x.estado} />,
          },
          { titulo: 'Motivo', celda: (x) => x.motivo_rechazo ?? x.motivo_cancelacion ?? '—' },
          { titulo: 'Solicitada', celda: (x) => `${x.solicitada_por}, ${fechaHora(x.solicitada_en)}` },
          { titulo: 'Decidida', celda: (x) => (x.decidida_por ? `${x.decidida_por}, ${fechaHora(x.decidida_en ?? undefined)}` : '—') },
          {
            titulo: 'Huellas',
            celda: (x) =>
              x.huellas_nuevas && x.huellas_nuevas.length > 0
                ? `Cierre anterior: ${x.huellas_anteriores?.length ?? 0}; nuevas: ${x.huellas_nuevas.length}`
                : '—',
          },
          {
            titulo: 'Informe',
            celda: (x) =>
              x.estado === 'CERRADA' && (
                <Boton variante="secundario" icono="ver" aria-expanded={abierto === x.id} onClick={() => setAbierto(abierto === x.id ? null : x.id)}>
                  {abierto === x.id ? 'Ocultar informe' : 'Ver informe'}
                </Boton>
              ),
          },
        ]}
      />
      {abierto && <VistaPreviaCambios reaperturaId={abierto} />}
    </div>
  );
}
