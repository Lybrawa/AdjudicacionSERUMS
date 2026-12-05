import { useConsulta } from '../../api/consultas';
import { Estado } from '../../components/Estado';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Tabla } from '../../components/Tabla';
import { fechaHora } from '../procesos/api';
import { clavesOferta, type OfertaVersion } from './api';

/** Versiones de la oferta nacional con su estado, autor y total (FR-017). */
export function HistorialOferta({ procesoId }: { procesoId: string }) {
  const q = useConsulta<OfertaVersion[]>(clavesOferta.versiones(procesoId), `/procesos/${procesoId}/oferta/versiones`);
  if (q.isPending) return <p role="status">Cargando historial de la oferta…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  return (
    <Tabla
      titulo="Versiones de la oferta"
      filas={q.data}
      clave={(v) => v.id}
      vacio="Aún no hay versiones de la oferta."
      columnas={[
        { titulo: 'Versión', celda: (v) => v.numero },
        { titulo: 'Estado', celda: (v) => <Estado valor={v.estado} /> },
        { titulo: 'Cargada por', celda: (v) => v.creado_por },
        { titulo: 'Fecha', celda: (v) => fechaHora(v.creado_en) },
        { titulo: 'Plazas', celda: (v) => v.totales.total ?? 0 },
        { titulo: 'Resolución u observaciones', celda: (v) => v.resolucion ?? v.observaciones ?? '—' },
      ]}
    />
  );
}
