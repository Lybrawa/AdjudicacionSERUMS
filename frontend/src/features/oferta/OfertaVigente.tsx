import { useState } from 'react';
import { ErrorApi } from '../../api/cliente';
import { useConsulta } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Aviso, cifra, Estado, Insignia, Paginacion, TablaLigera, usePreferencias } from '../../diseno';
import { fechaHora } from '../procesos/api';
import { RevisarOferta } from './RevisarOferta';
import { TablaTotales } from './TablaTotales';
import { clavesOferta, type OfertaVersion, type PaginaPlazas } from './api';
import estilos from './Oferta.module.css';

/** Plazas de una versión, paginadas en el servidor (FR-013, FR-021a). */
function Plazas({ procesoId, versionId }: { procesoId: string; versionId: string }) {
  const [pagina, setPagina] = useState(1);
  const { porPagina, elegirPorPagina } = usePreferencias();
  const q = useConsulta<PaginaPlazas>(
    [...clavesOferta.plazas(procesoId, versionId, pagina), porPagina],
    `/procesos/${procesoId}/oferta/versiones/${versionId}/plazas`,
    { consulta: { pagina, tamano: porPagina } },
  );
  if (q.isPending) return <Estado tipo="cargando" mensaje="Cargando plazas…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  return (
    <div className={estilos.pila}>
      <TablaLigera
        desplazable
        titulo={`Plazas de la oferta (${q.data.total} filas)`}
        filas={q.data.elementos}
        clave={(p) => `${p.codigo_renipress}-${p.profesion}-${p.modalidad}`}
        columnas={[
          { titulo: 'Institución', celda: (p) => p.institucion_id },
          { titulo: 'RENIPRESS', celda: (p) => p.codigo_renipress },
          { titulo: 'Establecimiento', celda: (p) => p.establecimiento },
          { titulo: 'Ubicación', celda: (p) => [p.departamento, p.provincia, p.distrito].filter(Boolean).join(' / ') },
          { titulo: 'Profesión', celda: (p) => p.profesion },
          { titulo: 'Modalidad', celda: (p) => p.modalidad },
          { titulo: 'Grado', celda: (p) => p.grado_dificultad },
          { titulo: 'Cantidad', celda: (p) => cifra(p.cantidad), numerica: true },
        ]}
      />
      <Paginacion
        etiqueta="Paginación de plazas"
        pagina={pagina}
        total={q.data.total}
        porPagina={porPagina}
        alCambiar={setPagina}
        alCambiarTamano={(t) => {
          elegirPorPagina(t);
          setPagina(1);
        }}
      />
    </div>
  );
}

/** Oferta nacional vigente: estado, totales y plazas paginadas (FR-013). Con `revisor` (un Aprobador
 *  con el proceso modificable) muestra además la decisión sobre la oferta en borrador. */
export function OfertaVigente({
  procesoId,
  revisor,
  vacio = 'El proceso aún no tiene oferta cargada.',
}: {
  procesoId: string;
  revisor?: string;
  /** Texto cuando aún no hay oferta (404). */
  vacio?: string;
}) {
  const q = useConsulta<OfertaVersion>(clavesOferta.vigente(procesoId), `/procesos/${procesoId}/oferta`);
  if (q.isPending) return <Estado tipo="cargando" mensaje="Cargando oferta…" />;
  if (q.error instanceof ErrorApi && q.error.status === 404) return <Estado tipo="vacio" mensaje={vacio} />;
  if (q.error) return <MensajeProblema error={q.error} />;
  const v = q.data;
  return (
    <div className={estilos.pila}>
      <p className={estilos.secundario}>
        Versión {v.numero} · <Insignia estado={v.estado} /> · cargada por {v.creado_por} el {fechaHora(v.creado_en)}
        {v.resolucion ? ` · resolución ${v.resolucion}` : ''}
      </p>
      {v.observaciones && <Aviso tono="info">Observaciones del aprobador: {v.observaciones}</Aviso>}
      <TablaTotales totales={v.totales} />
      <Plazas procesoId={procesoId} versionId={v.id} />
      {revisor && v.estado === 'BORRADOR' && <RevisarOferta procesoId={procesoId} version={v} usuario={revisor} />}
    </div>
  );
}
