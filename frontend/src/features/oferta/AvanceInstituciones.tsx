import { useState } from 'react';
import { peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import type { paths } from '../../api/schema';
import { Aviso, Boton, Cifra, cifra, Estado, Insignia, MensajeProblema, Tabla } from '../../diseno';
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
  const total = q.data.length;
  const porcentaje = total ? Math.round((conCarga / total) * 100) : 0;
  // Primero las que faltan: es lo que busca el administrador antes de consolidar.
  const filas = [...q.data].sort((a, b) => Number(a.cargo) - Number(b.cargo) || a.nombre.localeCompare(b.nombre, 'es'));
  return (
    <div className={estilos.pila}>
      <div className={estilos.avance}>
        <p className={estilos.secundario}>
          <Cifra>{conCarga}</Cifra> de <Cifra>{total}</Cifra> instituciones cargaron plazas.
        </p>
        {/* Una sola barra con el avance total: por institución solo se sabe si cargó o no. */}
        <div
          className={estilos.barra}
          role="progressbar"
          aria-label="Instituciones que cargaron plazas"
          aria-valuemin={0}
          aria-valuemax={total}
          aria-valuenow={conCarga}
          aria-valuetext={`${conCarga} de ${total} (${porcentaje} %)`}
        >
          <i style={{ inlineSize: `${porcentaje}%` }} />
        </div>
      </div>
      <Tabla
        titulo="Avance de carga por institución"
        tituloOculto
        controlDensidad={false}
        parametro="pagina-instituciones"
        filas={filas}
        clave={(f) => f.institucion_id}
        columnas={[
          { titulo: 'Institución', celda: (f) => f.nombre, ordenable: (f) => f.nombre },
          { titulo: 'Código', celda: (f) => f.institucion_id },
          {
            titulo: 'Estado',
            celda: (f) => (f.cargo ? <Insignia texto="Cargó" tono="exito" /> : <Insignia texto="Falta" tono="neutro" />),
            ordenable: (f) => Number(f.cargo),
          },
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
