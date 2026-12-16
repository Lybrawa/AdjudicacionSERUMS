import { useConsulta } from '../../api/consultas';
import { Estado, Insignia, MensajeProblema, Tabla } from '../../diseno';
import { clavesPadron, type PadronVersion } from './api';

/** Tabla de versiones del padrón con sus dos cargas y la decisión (historia 3). */
export function TablaVersionesPadron({ versiones }: { versiones: PadronVersion[] }) {
  return (
    <Tabla
      titulo="Versiones del padrón"
      tituloOculto
      controlDensidad={false}
      filas={versiones}
      clave={(v) => v.id}
      vacio="Aún no hay cargas del padrón."
      columnas={[
        { titulo: 'Versión', celda: (v) => v.numero },
        { titulo: 'Estado', celda: (v) => <Insignia estado={v.estado} /> },
        { titulo: 'Carga A', celda: (v) => v.carga_a.subido_por },
        { titulo: 'Carga B', celda: (v) => v.carga_b?.subido_por ?? '—' },
        { titulo: 'Coinciden', celda: (v) => (v.coinciden == null ? '—' : v.coinciden ? 'Sí' : 'No') },
        {
          titulo: 'Decisión',
          celda: (v) => (v.decidido_por ? `${v.decidido_por}${v.motivo_rechazo ? `: ${v.motivo_rechazo}` : ''}` : '—'),
        },
      ]}
    />
  );
}

/** Historial del padrón de un proceso, para la vista «Historial». */
export function HistorialPadron({ procesoId }: { procesoId: string }) {
  const q = useConsulta<PadronVersion[]>(clavesPadron.versiones(procesoId), `/procesos/${procesoId}/padron/versiones`);
  if (q.isPending) return <Estado tipo="cargando" mensaje="Cargando historial del padrón…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  return <TablaVersionesPadron versiones={q.data} />;
}
