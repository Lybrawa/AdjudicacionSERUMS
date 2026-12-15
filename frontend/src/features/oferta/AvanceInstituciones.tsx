import { useState } from 'react';
import { peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import type { paths } from '../../api/schema';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Aviso, Boton, cifra, Estado, Insignia, Tabla } from '../../diseno';
import estilos from './Oferta.module.css';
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
  if (q.isPending) return <Estado tipo="cargando" mensaje="Cargando avance por institución…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  const conCarga = q.data.filter((f) => f.cargo).length;
  return (
    <div className={estilos.pila}>
      <p className={estilos.secundario}>
        {conCarga} de {q.data.length} instituciones cargaron plazas.
      </p>
      <Tabla
        titulo="Avance de carga por institución"
        parametro="pagina-instituciones"
        filas={q.data}
        clave={(f) => f.institucion_id}
        columnas={[
          { titulo: 'Institución', celda: (f) => f.nombre, ordenable: (f) => f.nombre },
          { titulo: 'Código', celda: (f) => f.institucion_id },
          { titulo: 'Cargó', celda: (f) => (f.cargo ? <Insignia texto="Sí" tono="exito" /> : <Insignia texto="No" tono="neutro" />) },
          { titulo: 'Plazas', celda: (f) => cifra(f.total_plazas ?? 0), numerica: true, ordenable: (f) => f.total_plazas ?? 0 },
        ]}
      />
      {editable && (
        <>
          <p className={estilos.texto}>
            Consolidar junta la carga vigente de cada institución en una nueva oferta nacional en borrador, que
            luego revisa el Aprobador.
          </p>
          <div className={estilos.acciones}>
            <Boton
              cargando={consolidar.isPending}
              disabled={conCarga === 0}
              onClick={() => {
                setResultado(null);
                consolidar.mutate(undefined, { onSuccess: setResultado });
              }}
            >
              Consolidar oferta nacional
            </Boton>
          </div>
        </>
      )}
      <MensajeProblema error={consolidar.error} />
      {resultado && (
        <div role="status">
          <Aviso tono="exito">
            <span>
              Se creó la versión {resultado.numero} de la oferta nacional con {resultado.totales.total} plazas.
            </span>
            {resultado.instituciones_sin_carga.length > 0 && (
              <>
                {' '}
                <span>Sin carga: {resultado.instituciones_sin_carga.join(', ')}.</span>
              </>
            )}
          </Aviso>
        </div>
      )}
    </div>
  );
}
