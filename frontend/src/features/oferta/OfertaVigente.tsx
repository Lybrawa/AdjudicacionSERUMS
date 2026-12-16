import { useState, type ReactNode } from 'react';
import { ErrorApi } from '../../api/cliente';
import { useConsulta } from '../../api/consultas';
import { Aviso, BotonEnlace, cifra, Estado, Insignia, MensajeProblema, Paginacion, TablaLigera, Tarjeta, usePreferencias } from '../../diseno';
import { fechaHora } from '../procesos/api';
import { nombreCodigo, nombreInstitucion, nombrePropio } from './nombres';
import { RevisarOferta } from './RevisarOferta';
import { TablaTotales } from './TablaTotales';
import { clavesOferta, type OfertaVersion, type PaginaPlazas } from './api';
import estilos from './Oferta.module.css';

/** Plazas de una versión, paginadas en el servidor (FR-013, FR-021a). */
function Plazas({ procesoId, versionId, aparte }: { procesoId: string; versionId: string; aparte?: boolean }) {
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
    <section className={aparte ? estilos.pila : estilos.bloque} aria-labelledby={`detalle-${versionId}`}>
      <h4 id={`detalle-${versionId}`} className={aparte ? 'solo-lector' : estilos.subtitulo}>
        Detalle de plazas · {cifra(q.data.total)} filas
      </h4>
      {aparte && <p className={estilos.cifra}>{cifra(q.data.total)} filas</p>}
      <p className={estilos.secundario}>Cada fila es un establecimiento con su profesión y modalidad.</p>
      <TablaLigera
        desplazable
        titulo={`Plazas de la oferta (${q.data.total} filas)`}
        filas={q.data.elementos}
        clave={(p) => `${p.codigo_renipress}-${p.profesion}-${p.modalidad}`}
        columnas={[
          { titulo: 'Institución', celda: (p) => nombreInstitucion(p.institucion_id) },
          { titulo: 'RENIPRESS', celda: (p) => p.codigo_renipress },
          { titulo: 'Establecimiento', celda: (p) => nombrePropio(p.establecimiento) },
          { titulo: 'Ubicación', celda: (p) => nombrePropio([p.departamento, p.provincia, p.distrito].filter(Boolean).join(' / ')) },
          { titulo: 'Profesión', celda: (p) => nombreCodigo(p.profesion) },
          { titulo: 'Modalidad', celda: (p) => nombreCodigo(p.modalidad) },
          { titulo: 'Grado', celda: (p) => <span className={estilos.grado}>{p.grado_dificultad}</span> },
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
    </section>
  );
}

/** Oferta nacional vigente: estado, totales y plazas paginadas (FR-013). Con `revisor` (un Aprobador
 *  con el proceso modificable) muestra además la decisión sobre la oferta en borrador. */
export function OfertaVigente({
  procesoId,
  revisor,
  vacio = 'El proceso aún no tiene oferta cargada.',
  titulo,
  resumen,
}: {
  procesoId: string;
  revisor?: string;
  /**
   * Con título, el resumen y el detalle de plazas van en dos tarjetas separadas («{titulo}» y
   * «Detalle de plazas»): en la misma tarjeta se confundían. Sin título, todo va en un bloque.
   */
  titulo?: string;
  /** Texto cuando aún no hay oferta (404). */
  vacio?: string;
  /** Solo el resumen, con «Ver la oferta completa» hacia el módulo `/oferta` de ese proceso. */
  resumen?: boolean;
}) {
  const q = useConsulta<OfertaVersion>(clavesOferta.vigente(procesoId), `/procesos/${procesoId}/oferta`);
  const enTarjeta = (contenido: ReactNode) =>
    titulo ? (
      <Tarjeta titulo={titulo} nivel={3} vidrio>
        {contenido}
      </Tarjeta>
    ) : (
      contenido
    );
  if (q.isPending) return enTarjeta(<Estado tipo="cargando" mensaje="Cargando oferta…" />);
  if (q.error instanceof ErrorApi && q.error.status === 404) return enTarjeta(<Estado tipo="vacio" mensaje={vacio} />);
  if (q.error) return enTarjeta(<MensajeProblema error={q.error} />);
  const v = q.data;
  if (resumen) {
    return enTarjeta(
      <div className={estilos.pila}>
        <Resumen v={v} procesoId={procesoId} revisor={revisor} />
        <div className={estilos.acciones}>
          {/* 002: la oferta completa vive en el módulo «Oferta de plazas», con buscador, filtros y orden. */}
          <BotonEnlace variante="secundario" a={`/oferta?proceso=${procesoId}`}>
            Ver la oferta completa
          </BotonEnlace>
        </div>
      </div>,
    );
  }
  if (titulo) {
    return (
      <>
        {enTarjeta(<Resumen v={v} procesoId={procesoId} revisor={revisor} />)}
        <Tarjeta titulo="Detalle de plazas" nivel={3} vidrio>
          <Plazas procesoId={procesoId} versionId={v.id} aparte />
        </Tarjeta>
      </>
    );
  }
  return (
    <div className={estilos.pila}>
      <Resumen v={v} procesoId={procesoId} revisor={revisor} />
      <Plazas procesoId={procesoId} versionId={v.id} />
    </div>
  );
}

/** Estado de la versión, observaciones, totales y, para el Aprobador, la decisión. */
function Resumen({ v, procesoId, revisor }: { v: OfertaVersion; procesoId: string; revisor?: string }) {
  return (
    <div className={estilos.pila}>
      <p className={estilos.secundario}>
        Versión {v.numero} · <Insignia estado={v.estado} /> · cargada por {v.creado_por} el {fechaHora(v.creado_en)}
        {v.resolucion ? ` · resolución ${v.resolucion}` : ''}
      </p>
      {v.observaciones && <Aviso tono="info">Observaciones del aprobador: {v.observaciones}</Aviso>}
      <TablaTotales totales={v.totales} />
      {revisor && v.estado === 'BORRADOR' && <RevisarOferta procesoId={procesoId} version={v} usuario={revisor} />}
    </div>
  );
}
