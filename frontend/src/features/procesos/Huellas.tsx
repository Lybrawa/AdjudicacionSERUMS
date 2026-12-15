import { peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import type { components } from '../../api/schema';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Aviso, Boton, Estado, Tabla } from '../../diseno';
import estilos from './Huellas.module.css';
import { claves, fechaHora } from './api';

type Huella = components['schemas']['Huella'];
interface Resultado {
  elemento: string;
  guardada: string;
  recalculada: string;
  publicada?: string | null;
  coincide: boolean;
}

const nombres: Record<string, string> = { CONFIGURACION: 'Configuración', OFERTA: 'Oferta', PADRON: 'Padrón' };

/** Huellas de integridad de cada cierre y su verificación (FR-028, FR-029, RN-035). */
export function Huellas({ procesoId }: { procesoId: string }) {
  const q = useConsulta<Huella[]>([...claves.proceso(procesoId), 'huellas'], `/procesos/${procesoId}/huellas`);
  const verificar = useOperacion(
    () => peticion<{ resultados: Resultado[] }>(`/procesos/${procesoId}/huellas/verificar`, { metodo: 'POST' }),
    // Si no coincide, el proceso queda comprometido con un incidente y avisos nuevos (RN-044).
    [claves.proceso(procesoId), ['avisos']],
  );
  if (q.isPending) return <Estado tipo="cargando" mensaje="Cargando huellas…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  if (q.data.length === 0) return <Estado tipo="vacio" mensaje="El proceso aún no se ha cerrado: no tiene huellas." />;
  const coinciden = verificar.data?.resultados.every((r) => r.coincide);
  return (
    <div className={estilos.huellas}>
      <Tabla
        titulo="Huellas SHA-256 por cierre"
        parametro="pagina-huellas"
        filas={q.data}
        clave={(h) => `${h.cierre}-${h.elemento}`}
        columnas={[
          { titulo: 'Cierre', celda: (h) => h.cierre, numerica: true },
          { titulo: 'Elemento', celda: (h) => nombres[h.elemento] ?? h.elemento },
          { titulo: 'Huella', celda: (h) => <span className={estilos.valor}>{h.valor}</span> },
          { titulo: 'Calculada', celda: (h) => `${fechaHora(h.calculada_en)}${h.calculada_por ? ` · ${h.calculada_por}` : ''}` },
          { titulo: 'Resolución', celda: (h) => (h.reapertura_id ? 'Corrección' : 'Cierre inicial') },
        ]}
      />
      <div>
        <Boton variante="secundario" icono="huella" cargando={verificar.isPending} onClick={() => verificar.mutate(undefined)}>
          Verificar huellas
        </Boton>
      </div>
      <MensajeProblema error={verificar.error} />
      {verificar.data && (
        <div role="status">
          <Aviso tono={coinciden ? 'exito' : 'error'} titulo={coinciden ? 'Las huellas coinciden' : 'Una huella no coincide'}>
            <ul className={estilos.resultados}>
              {verificar.data.resultados.map((r) => (
                <li key={r.elemento}>
                  {nombres[r.elemento] ?? r.elemento}: {r.coincide ? 'coincide' : 'NO coincide'}
                  {!r.coincide && <span className={estilos.valor}> (guardada {r.guardada}, recalculada {r.recalculada})</span>}
                </li>
              ))}
            </ul>
          </Aviso>
        </div>
      )}
    </div>
  );
}
