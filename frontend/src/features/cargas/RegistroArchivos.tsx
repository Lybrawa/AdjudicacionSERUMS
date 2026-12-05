import { useState } from 'react';
import { urlDescarga } from '../../api/cliente';
import { useConsulta } from '../../api/consultas';
import type { components } from '../../api/schema';
import { Estado } from '../../components/Estado';
import { MensajeProblema } from '../../components/MensajeProblema';
import { formatoTamano } from '../../components/SubirArchivo';
import { fechaHora } from '../procesos/api';

type Carga = components['schemas']['Carga'];
const TAMANO = 50;

/** Registro de todos los archivos subidos con su estado (FR-045 a FR-047, RN-029, RN-039). */
export function RegistroArchivos({ procesoId }: { procesoId: string }) {
  const [pagina, setPagina] = useState(1);
  const q = useConsulta<{ total: number; elementos: Carga[] }>(
    ['procesos', procesoId, 'cargas', pagina],
    `/procesos/${procesoId}/cargas`,
    { consulta: { pagina, tamano: TAMANO } },
  );
  if (q.isPending) return <p role="status">Cargando registro de archivos…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  const paginas = Math.max(1, Math.ceil(q.data.total / TAMANO));
  if (q.data.total === 0) return <p>Aún no se ha subido ningún archivo.</p>;
  return (
    <div>
      <table className="tabla">
        <caption>Archivos subidos ({q.data.total})</caption>
        <thead>
          <tr>
            {['Tipo', 'Archivo', 'Subido por', 'Fecha', 'Estado', 'Filas', 'Huella SHA-256', 'Archivo original'].map((t) => (
              <th key={t} scope="col">
                {t}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {q.data.elementos.map((c) => (
            <tr key={c.id}>
              <td>{c.tipo === 'PADRON' ? 'Padrón' : 'Oferta'}</td>
              <td>
                {c.nombre_archivo}
                {c.tamano_bytes != null && <span className="ayuda"> · {formatoTamano(c.tamano_bytes)}</span>}
              </td>
              <td>{c.subido_por}</td>
              <td>{fechaHora(c.subido_en)}</td>
              <td>
                <Estado valor={c.estado} />
                {c.motivo_estado && <span className="ayuda"> {c.motivo_estado}</span>}
              </td>
              <td>
                {c.filas_totales ?? 0}
                {c.filas_con_error ? ` (${c.filas_con_error} con error)` : ''}
              </td>
              <td>
                <code className="huella">{c.sha256_archivo ? `${c.sha256_archivo.slice(0, 12)}…` : '—'}</code>
              </td>
              <td>
                {!c.puede_descargar || !c.sha256_archivo ? (
                  '—'
                ) : c.analisis_antivirus === 'INFECTADO' ? (
                  'Bloqueado: el antivirus encontró software malicioso'
                ) : c.analisis_antivirus !== 'LIMPIO' ? (
                  'Pendiente de análisis antivirus'
                ) : (
                  <a href={urlDescarga(`/cargas/${c.id}/archivo`)} download>
                    Descargar{' '}<span className="solo-lector">{c.nombre_archivo}</span>
                  </a>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      {paginas > 1 && (
        <nav className="paginacion" aria-label="Paginación del registro de archivos">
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
