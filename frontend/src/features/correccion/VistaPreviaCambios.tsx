import { useConsulta } from '../../api/consultas';
import { Aviso, Estado, Insignia, MensajeProblema, TablaLigera } from '../../diseno';
import estilos from './Correccion.module.css';
import { accionesCambio, nombresElemento } from '../integridad/api';
import { clavesCorreccion, type InformeCambios } from './api';

type Valores = Record<string, string> | null | undefined;

function detalle(campos: string[] | undefined, antes: Valores, despues: Valores): string {
  if (!campos || campos.length === 0) return '';
  return campos.map((c) => `${c}: ${antes?.[c] ?? '—'} → ${despues?.[c] ?? '—'}`).join('; ');
}

/**
 * Cambios entre lo congelado y lo corregido frente al alcance de la resolución (FR-060, FR-062):
 * vista previa antes de cerrar la corrección e informe guardado después.
 */
export function VistaPreviaCambios({ reaperturaId }: { reaperturaId: string }) {
  const q = useConsulta<InformeCambios>(clavesCorreccion.informe(reaperturaId), `/reaperturas/${reaperturaId}/informe-cambios`);
  if (q.isPending) return <Estado tipo="cargando" mensaje="Comparando lo congelado con lo corregido…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  const inf = q.data;
  return (
    <div className={estilos.pila}>
      {inf.coincide_con_alcance ? (
        <Aviso tono="exito">Los cambios coinciden con el alcance de la resolución: se puede cerrar la corrección.</Aviso>
      ) : (
        <Aviso tono="error">Los cambios no coinciden con el alcance: corrija lo que sobra o complete lo que falta antes de cerrar.</Aviso>
      )}
      {inf.cambios.length > 0 ? (
        <TablaLigera
          desplazable
          titulo="Cambios hechos en la corrección"
          filas={inf.cambios}
          clave={(c) => `${c.elemento}-${c.clave}`}
          columnas={[
            { titulo: 'Elemento', celda: (c) => nombresElemento[c.elemento] ?? c.elemento },
            { titulo: 'Registro', celda: (c) => c.clave },
            { titulo: 'Cambio', celda: (c) => accionesCambio[c.accion] ?? c.accion },
            { titulo: 'Detalle', celda: (c) => detalle(c.campos, c.valor_anterior, c.valor_nuevo) },
            {
              titulo: 'Según la resolución',
              celda: (c) => (c.en_alcance ? <Insignia texto="Autorizado" tono="exito" /> : <Insignia texto="Fuera del alcance" tono="error" />),
            },
          ]}
        />
      ) : (
        <Estado tipo="vacio" mensaje="Aún no hay cambios respecto de lo congelado." />
      )}
      {inf.faltantes.length > 0 && (
        <>
          <h4 className={estilos.subtitulo}>Cambios declarados que faltan</h4>
          <ul className={estilos.lista}>
            {inf.faltantes.map((c) => (
              <li key={`${c.elemento}-${c.clave}`}>
                {nombresElemento[c.elemento] ?? c.elemento} {c.clave}: {accionesCambio[c.accion] ?? c.accion}
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  );
}
