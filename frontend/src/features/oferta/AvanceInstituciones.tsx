import { useState } from 'react';
import { peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import type { paths } from '../../api/schema';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Tabla } from '../../components/Tabla';
import type { OfertaVersion } from './api';

type Avance = paths['/procesos/{procesoId}/oferta/instituciones']['get']['responses'][200]['content']['application/json'];
type Consolidada = OfertaVersion & { instituciones_sin_carga: string[] };

interface Props {
  procesoId: string;
  versionProceso: number;
  /** Si el proceso admite consolidar (oferta modificable). */
  editable: boolean;
}

/** Avance de carga por institución y consolidación en la oferta nacional (historia 6, FR-034). */
export function AvanceInstituciones({ procesoId, versionProceso, editable }: Props) {
  const q = useConsulta<Avance>(['procesos', procesoId, 'oferta', 'instituciones'], `/procesos/${procesoId}/oferta/instituciones`);
  const [resultado, setResultado] = useState<Consolidada | null>(null);
  const consolidar = useOperacion(
    () => peticion<Consolidada>(`/procesos/${procesoId}/oferta/consolidar`, { metodo: 'POST', version: versionProceso }),
    [['procesos', procesoId]],
  );
  if (q.isPending) return <p role="status">Cargando avance por institución…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  const conCarga = q.data.filter((f) => f.cargo).length;
  return (
    <div>
      <p>
        {conCarga} de {q.data.length} instituciones cargaron plazas.
      </p>
      <Tabla
        titulo="Avance de carga por institución"
        filas={q.data}
        clave={(f) => f.institucion_id}
        columnas={[
          { titulo: 'Institución', celda: (f) => f.nombre },
          { titulo: 'Código', celda: (f) => f.institucion_id },
          { titulo: 'Cargó', celda: (f) => (f.cargo ? 'Sí' : 'No') },
          { titulo: 'Plazas', celda: (f) => f.total_plazas ?? 0 },
        ]}
      />
      {editable && (
        <>
          <p>
            Consolidar junta la carga vigente de cada institución en una nueva oferta nacional en borrador, que
            luego revisa el Aprobador.
          </p>
          <button
            type="button"
            className="boton boton-primario"
            disabled={consolidar.isPending || conCarga === 0}
            onClick={() => {
              setResultado(null);
              consolidar.mutate(undefined, { onSuccess: setResultado });
            }}
          >
            {consolidar.isPending ? 'Consolidando…' : 'Consolidar oferta nacional'}
          </button>
        </>
      )}
      <MensajeProblema error={consolidar.error} />
      {resultado && (
        <div role="status" className="aviso">
          <p>
            Se creó la versión {resultado.numero} de la oferta nacional con {resultado.totales.total} plazas.
          </p>
          {resultado.instituciones_sin_carga.length > 0 && (
            <p>Sin carga: {resultado.instituciones_sin_carga.join(', ')}.</p>
          )}
        </div>
      )}
    </div>
  );
}
