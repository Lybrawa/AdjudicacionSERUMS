import { useState } from 'react';
import { ErrorApi } from '../../api/cliente';
import { useConsulta } from '../../api/consultas';
import { Estado } from '../../components/Estado';
import { MensajeProblema } from '../../components/MensajeProblema';
import { fechaHora } from '../procesos/api';
import { RevisarOferta } from './RevisarOferta';
import { TablaTotales } from './TablaTotales';
import { clavesOferta, type OfertaVersion, type PaginaPlazas } from './api';

const TAMANO = 50;

function Plazas({ procesoId, versionId }: { procesoId: string; versionId: string }) {
  const [pagina, setPagina] = useState(1);
  const q = useConsulta<PaginaPlazas>(
    clavesOferta.plazas(procesoId, versionId, pagina),
    `/procesos/${procesoId}/oferta/versiones/${versionId}/plazas`,
    { consulta: { pagina, tamano: TAMANO } },
  );
  if (q.isPending) return <p role="status">Cargando plazas…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  const paginas = Math.max(1, Math.ceil(q.data.total / TAMANO));
  return (
    <div>
      <table className="tabla">
        <caption>Plazas de la oferta ({q.data.total} filas)</caption>
        <thead>
          <tr>
            {['Institución', 'RENIPRESS', 'Establecimiento', 'Ubicación', 'Profesión', 'Modalidad', 'Grado', 'Cantidad'].map(
              (t) => (
                <th key={t} scope="col">
                  {t}
                </th>
              ),
            )}
          </tr>
        </thead>
        <tbody>
          {q.data.elementos.map((p) => (
            <tr key={`${p.codigo_renipress}-${p.profesion}-${p.modalidad}`}>
              <td>{p.institucion_id}</td>
              <td>{p.codigo_renipress}</td>
              <td>{p.establecimiento}</td>
              <td>{[p.departamento, p.provincia, p.distrito].filter(Boolean).join(' / ')}</td>
              <td>{p.profesion}</td>
              <td>{p.modalidad}</td>
              <td>{p.grado_dificultad}</td>
              <td>{p.cantidad}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {paginas > 1 && (
        <nav className="paginacion" aria-label="Paginación de plazas">
          <button type="button" className="boton" disabled={pagina === 1} onClick={() => setPagina(pagina - 1)}>
            Anterior
          </button>
          <span aria-live="polite">
            Página {pagina} de {paginas}
          </span>
          <button type="button" className="boton" disabled={pagina === paginas} onClick={() => setPagina(pagina + 1)}>
            Siguiente
          </button>
        </nav>
      )}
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
  if (q.isPending) return <p role="status">Cargando oferta…</p>;
  if (q.error instanceof ErrorApi && q.error.status === 404) return <p>{vacio}</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  const v = q.data;
  return (
    <div>
      <p>
        Versión {v.numero} · <Estado valor={v.estado} /> · cargada por {v.creado_por} el {fechaHora(v.creado_en)}
        {v.resolucion ? ` · resolución ${v.resolucion}` : ''}
      </p>
      {v.observaciones && (
        <div className="aviso">
          <p>Observaciones del aprobador: {v.observaciones}</p>
        </div>
      )}
      <TablaTotales totales={v.totales} />
      <Plazas procesoId={procesoId} versionId={v.id} />
      {revisor && v.estado === 'BORRADOR' && <RevisarOferta procesoId={procesoId} version={v} usuario={revisor} />}
    </div>
  );
}
