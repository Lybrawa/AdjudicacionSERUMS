import { useState } from 'react';
import { useConsulta } from '../../api/consultas';
import { Boton, Estado, Insignia, MensajeProblema, TablaLigera } from '../../diseno';
import { fechaHora } from '../procesos/api';
import { DetalleIncidente } from './DetalleIncidente';
import { clavesIntegridad, nombresElemento, type Incidente } from './api';
import estilos from './Integridad.module.css';

interface Props {
  procesoId: string;
  /** Aprobador DIGEP: puede restaurar y registrar la resolución. */
  puedeDecidir?: boolean;
}

/** Incidentes de integridad del proceso (FR-073 a FR-077). */
export function Incidentes({ procesoId, puedeDecidir = false }: Props) {
  const [abierto, setAbierto] = useState<string | null>(null);
  const q = useConsulta<Incidente[]>(clavesIntegridad.incidentes(procesoId), `/procesos/${procesoId}/incidentes`);
  if (q.isPending) return <Estado tipo="cargando" mensaje="Cargando incidentes…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  if (q.data.length === 0) return <Estado tipo="vacio" mensaje="No se ha detectado ninguna alteración." />;
  return (
    <div className={estilos.pila}>
      <TablaLigera
        desplazable
        titulo="Incidentes de integridad"
        filas={q.data}
        clave={(i) => i.id}
        columnas={[
          { titulo: 'Detectado', celda: (i) => fechaHora(i.detectado_en) },
          { titulo: 'Origen', celda: (i) => i.origen },
          { titulo: 'Elementos', celda: (i) => i.elementos.map((e) => nombresElemento[e] ?? e).join(', ') },
          { titulo: 'Estado', celda: (i) => <Insignia estado={i.estado} /> },
          { titulo: 'Resolución', celda: (i) => i.resolucion_numero ?? '—' },
          {
            titulo: 'Detalle',
            tituloOculto: true,
            celda: (i) => (
              <Boton variante="secundario" icono="ver" aria-expanded={abierto === i.id} onClick={() => setAbierto(abierto === i.id ? null : i.id)}>
                {abierto === i.id ? 'Ocultar detalle' : 'Ver detalle'}
              </Boton>
            ),
          },
        ]}
      />
      {abierto && <DetalleIncidente incidenteId={abierto} procesoId={procesoId} puedeDecidir={puedeDecidir} />}
    </div>
  );
}
