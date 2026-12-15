import { tieneRol, useConsulta, type Usuario } from '../../api/consultas';
import { Estado } from '../../components/Estado';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Tabla } from '../../components/Tabla';
import { fechaHora } from '../procesos/api';
import { TablaTotales } from '../oferta/TablaTotales';
import { CargarPadron } from './CargarPadron';
import { ComparacionPadron } from './ComparacionPadron';
import { DecisionPadron } from './DecisionPadron';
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
}

/** Estado del padrón: carga en curso, comparación, decisión, vigente e historial (historia 3). */
export function EstadoPadron({ procesoId, versionProceso, usuario, editable, parte }: Props) {
  const q = useConsulta<PadronVersion[]>(
    clavesPadron.versiones(procesoId),
    `/procesos/${procesoId}/padron/versiones`,
  );
  if (q.isPending) return <p role="status">Cargando padrón…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  const versiones = q.data;
  const enCurso = versiones.find(
    (v) => v.estado === 'ESPERANDO_SEGUNDA_CARGA' || v.estado === 'PENDIENTE_APROBACION',
  );
  const vigente = versiones.find((v) => v.estado === 'APROBADO');
  const admin = tieneRol(usuario, 'administrador_funcional');
  const aprobador = tieneRol(usuario, 'aprobador_digep');

  return (
    <div>
      {parte !== 'decision' && editable && admin && enCurso?.estado !== 'PENDIENTE_APROBACION' && (
        <CargarPadron procesoId={procesoId} versionProceso={versionProceso} esSegunda={!!enCurso} />
      )}
      {enCurso && (
        <section aria-label="Padrón en curso">
          <h3>
            Padrón en curso: versión {enCurso.numero} <Estado valor={enCurso.estado} />
          </h3>
          <p>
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
      )}
      <>
        <h3>Padrón aprobado</h3>
        {vigente ? (
          <>
            <p>
              Versión {vigente.numero}, aprobada por {vigente.decidido_por} el{' '}
              {fechaHora(vigente.decidido_en ?? undefined)}
            </p>
            {vigente.totales && <TablaTotales totales={vigente.totales} />}
          </>
        ) : (
          <p>El proceso aún no tiene padrón aprobado.</p>
        )}
        <Tabla
          titulo="Versiones del padrón"
          filas={versiones}
          clave={(v) => v.id}
          vacio="Aún no hay cargas del padrón."
          columnas={[
            { titulo: 'Versión', celda: (v) => v.numero },
            { titulo: 'Estado', celda: (v) => <Estado valor={v.estado} /> },
            { titulo: 'Carga A', celda: (v) => v.carga_a.subido_por },
            { titulo: 'Carga B', celda: (v) => v.carga_b?.subido_por ?? '—' },
            {
              titulo: 'Coinciden',
              celda: (v) => (v.coinciden == null ? '—' : v.coinciden ? 'Sí' : 'No'),
            },
            {
              titulo: 'Decisión',
              celda: (v) =>
                v.decidido_por
                  ? `${v.decidido_por}${v.motivo_rechazo ? `: ${v.motivo_rechazo}` : ''}`
                  : '—',
            },
          ]}
        />
      </>
    </div>
  );
}
