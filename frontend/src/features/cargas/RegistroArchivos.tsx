import { useState } from 'react';
import { Link } from 'react-router';
import { urlDescarga } from '../../api/cliente';
import { useConsulta } from '../../api/consultas';
import type { components } from '../../api/schema';
import {
  cifra,
  Estado,
  formatoTamano,
  Insignia,
  Paginacion,
  TablaLigera,
  TAMANOS_PAGINA,
  usePreferencias,
} from '../../diseno';
import { MensajeProblema } from '../../diseno';
import { fechaHora } from '../procesos/api';
import estilos from './RegistroArchivos.module.css';

type Carga = components['schemas']['Carga'];

function Descarga({ c }: { c: Carga }) {
  if (!c.puede_descargar || !c.sha256_archivo) return <>—</>;
  if (c.analisis_antivirus === 'INFECTADO')
    return <>Bloqueado: el antivirus encontró software malicioso</>;
  if (c.analisis_antivirus !== 'LIMPIO') return <>Pendiente de análisis antivirus</>;
  return (
    <a href={urlDescarga(`/cargas/${c.id}/archivo`)} download>
      Descargar <span className="solo-lector">{c.nombre_archivo}</span>
    </a>
  );
}

/** Registro de todos los archivos subidos con su estado (FR-045 a FR-047, RN-029, RN-039). */
export function RegistroArchivos({ procesoId }: { procesoId: string }) {
  const [pagina, setPagina] = useState(1);
  const { porPagina, elegirPorPagina } = usePreferencias();
  const q = useConsulta<{ total: number; elementos: Carga[] }>(
    ['procesos', procesoId, 'cargas', pagina, porPagina],
    `/procesos/${procesoId}/cargas`,
    { consulta: { pagina, tamano: porPagina } },
  );
  if (q.isPending) return <Estado tipo="cargando" mensaje="Cargando registro de archivos…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  if (q.data.total === 0)
    return <Estado tipo="vacio" mensaje="Aún no se ha subido ningún archivo." />;
  return (
    <div className={estilos.registro}>
      <TablaLigera
        desplazable
        titulo={`Archivos subidos (${q.data.total})`}
        filas={q.data.elementos}
        clave={(c) => c.id}
        columnas={[
          { titulo: 'Tipo', celda: (c) => (c.tipo === 'PADRON' ? 'Padrón' : 'Oferta') },
          {
            titulo: 'Archivo',
            celda: (c) => (
              <>
                {/* 002: el nombre abre el detalle de la carga, con sus cifras y errores. */}
                <Link to={`/cargas/${c.id}?proceso=${procesoId}`}>{c.nombre_archivo}</Link>
                {c.tamano_bytes != null && (
                  <span className={estilos.secundario}> · {formatoTamano(c.tamano_bytes)}</span>
                )}
              </>
            ),
          },
          { titulo: 'Subido por', celda: (c) => c.subido_por },
          { titulo: 'Fecha', celda: (c) => fechaHora(c.subido_en) },
          {
            titulo: 'Estado',
            celda: (c) => (
              <>
                <Insignia estado={c.estado} />
                {c.motivo_estado && <span className={estilos.secundario}> {c.motivo_estado}</span>}
              </>
            ),
          },
          {
            titulo: 'Filas',
            numerica: true,
            celda: (c) =>
              `${cifra(c.filas_totales ?? 0)}${c.filas_con_error ? ` (${c.filas_con_error} con error)` : ''}`,
          },
          {
            titulo: 'Huella SHA-256',
            celda: (c) => (
              <code className={estilos.huella}>
                {c.sha256_archivo ? `${c.sha256_archivo.slice(0, 12)}…` : '—'}
              </code>
            ),
          },
          { titulo: 'Archivo original', celda: (c) => <Descarga c={c} /> },
        ]}
      />
      {q.data.total > TAMANOS_PAGINA[0] && (
        <Paginacion
          etiqueta="Paginación del registro de archivos"
          pagina={pagina}
          total={q.data.total}
          porPagina={porPagina}
          alCambiar={setPagina}
          alCambiarTamano={(t) => {
            elegirPorPagina(t);
            setPagina(1);
          }}
        />
      )}
    </div>
  );
}
