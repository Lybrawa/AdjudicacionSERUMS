import { tieneRol, useConsulta, type Usuario } from '../../api/consultas';
import { ControlDensidad, Estado, Insignia, MensajeProblema, Tarjeta } from '../../diseno';
import estilos from './Padron.module.css';
import { fechaHora } from '../procesos/api';
import { TablaTotales } from '../oferta/TablaTotales';
import { CargarPadron } from './CargarPadron';
import { ComparacionPadron } from './ComparacionPadron';
import { DecisionPadron } from './DecisionPadron';
import { TablaVersionesPadron } from './HistorialPadron';
import { clavesPadron, type PadronVersion } from './api';

interface Props {
  procesoId: string;
  versionProceso: number;
  usuario: Usuario;
  /** El proceso admite cambios en el padrón. */
  editable: boolean;
  /**
   * Qué parte mostrar en los pasos del proceso (FR-023a): «carga» (paso 4: sin la decisión) o
   * «decision» (paso 5: sin subir cargas). Sin ella, todo.
   */
  parte?: 'carga' | 'decision';
  /** Título del recuadro de la carga o la decisión. */
  titulo: string;
  /** Mostrar también los recuadros «Padrón aprobado» e «Historial del padrón» (por omisión, sí). */
  conHistorial?: boolean;
}

/** Estado del padrón: carga en curso, comparación, decisión, vigente e historial (historia 3). */
export function EstadoPadron({ procesoId, versionProceso, usuario, editable, parte, titulo, conHistorial = true }: Props) {
  const q = useConsulta<PadronVersion[]>(
    clavesPadron.versiones(procesoId),
    `/procesos/${procesoId}/padron/versiones`,
  );
  if (q.isPending) return <Estado tipo="cargando" mensaje="Cargando padrón…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  const versiones = q.data;
  const enCurso = versiones.find(
    (v) => v.estado === 'ESPERANDO_SEGUNDA_CARGA' || v.estado === 'PENDIENTE_APROBACION',
  );
  const vigente = versiones.find((v) => v.estado === 'APROBADO');
  const admin = tieneRol(usuario, 'administrador_funcional');
  const aprobador = tieneRol(usuario, 'aprobador_digep');

  const subir = parte !== 'decision' && editable && admin && enCurso?.estado !== 'PENDIENTE_APROBACION';

  return (
    <div className={estilos.pila}>
      <Tarjeta titulo={titulo} nivel={3} vidrio>
        <div className={estilos.pila}>
          {subir && <CargarPadron procesoId={procesoId} versionProceso={versionProceso} esSegunda={!!enCurso} />}
          {enCurso ? (
            <section aria-label="Padrón en curso" className={estilos.pila}>
              <h4 className={estilos.subtitulo}>
                Padrón en curso: versión {enCurso.numero} <Insignia estado={enCurso.estado} />
              </h4>
              <p className={estilos.secundario}>
                Carga A: {enCurso.carga_a.subido_por}, {fechaHora(enCurso.carga_a.subido_en)}
                {enCurso.carga_b
                  ? ` · Carga B: ${enCurso.carga_b.subido_por}, ${fechaHora(enCurso.carga_b.subido_en)}`
                  : ''}
              </p>
              {enCurso.estado === 'PENDIENTE_APROBACION' && (
                <>
                  <ComparacionPadron procesoId={procesoId} versionId={enCurso.id} />
                  {parte !== 'carga' && aprobador && editable && (
                    <DecisionPadron procesoId={procesoId} version={enCurso} />
                  )}
                </>
              )}
            </section>
          ) : (
            !subir && (
              <Estado
                tipo="vacio"
                mensaje={parte === 'decision' ? 'No hay padrón pendiente de aprobación.' : 'No hay una carga del padrón en curso.'}
              />
            )
          )}
        </div>
      </Tarjeta>
      {conHistorial && (
        <>
          <Tarjeta titulo="Padrón aprobado" nivel={3} vidrio>
            {vigente ? (
              <div className={estilos.pila}>
                <p className={estilos.secundario}>
                  Versión {vigente.numero} <Insignia estado={vigente.estado} /> · aprobada por {vigente.decidido_por} el{' '}
                  {fechaHora(vigente.decidido_en ?? undefined)}
                </p>
                {vigente.totales && <TablaTotales totales={vigente.totales} />}
              </div>
            ) : (
              <Estado tipo="vacio" mensaje="El proceso aún no tiene padrón aprobado." />
            )}
          </Tarjeta>
          <Tarjeta titulo="Historial del padrón" nivel={3} vidrio acciones={<ControlDensidad />}>
            <TablaVersionesPadron versiones={versiones} />
          </Tarjeta>
        </>
      )}
    </div>
  );
}
