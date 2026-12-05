import { useState } from 'react';
import { peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import { CampoTexto } from '../../components/CampoTexto';
import { Estado } from '../../components/Estado';
import { MensajeProblema } from '../../components/MensajeProblema';
import { fechaHora } from '../procesos/api';
import { accionesCambio, clavesIntegridad, nombresElemento, type Incidente } from './api';

interface Props {
  incidenteId: string;
  procesoId: string;
  puedeDecidir: boolean;
}

const fuentes: Record<string, string> = {
  SNAPSHOT: 'la copia congelada (snapshot)',
  ARCHIVO_ORIGINAL: 'el archivo original de la carga aprobada',
};

/** Detalle del incidente: elementos alterados, informe de impacto y respuesta (FR-075, FR-076). */
export function DetalleIncidente({ incidenteId, procesoId, puedeDecidir }: Props) {
  const [numero, setNumero] = useState('');
  const [descripcion, setDescripcion] = useState('');
  const q = useConsulta<Incidente>(clavesIntegridad.incidente(incidenteId), `/incidentes/${incidenteId}`);
  const invalidar = [['procesos', procesoId], clavesIntegridad.incidente(incidenteId)] as const;
  const restaurar = useOperacion(() => peticion<Incidente>(`/incidentes/${incidenteId}/restaurar`, { metodo: 'POST' }), invalidar);
  const resolver = useOperacion(
    (e: { resolucion_numero: string; descripcion: string }) =>
      peticion<Incidente>(`/incidentes/${incidenteId}/resolver`, { metodo: 'POST', cuerpo: e }),
    invalidar,
  );
  if (q.isPending) return <p role="status">Cargando incidente…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  const i = q.data;
  const registros = i.informe_impacto?.registros_alterados ?? [];
  const adjudicaciones = i.informe_impacto?.adjudicaciones_afectadas ?? [];
  const ocupado = restaurar.isPending || resolver.isPending;

  return (
    <section aria-label="Detalle del incidente" className="decision">
      <h3>
        Incidente del {fechaHora(i.detectado_en)} <Estado valor={i.estado} />
      </h3>
      <p>
        Elementos cuya huella no coincide con la publicada: {i.elementos.map((e) => nombresElemento[e] ?? e).join(', ')}.
        {i.fuente_restauracion && ` Se restauró desde ${fuentes[i.fuente_restauracion] ?? i.fuente_restauracion}.`}
      </p>
      {registros.length > 0 ? (
        <table className="tabla">
          <caption>Registros alterados</caption>
          <thead>
            <tr>
              <th scope="col">Elemento</th>
              <th scope="col">Registro</th>
              <th scope="col">Cambio</th>
            </tr>
          </thead>
          <tbody>
            {registros.map((r) => (
              <tr key={`${r.elemento}-${r.clave}`}>
                <td>{nombresElemento[r.elemento] ?? r.elemento}</td>
                <td>{r.clave}</td>
                <td>{accionesCambio[r.accion] ?? r.accion}</td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : (
        <p>No se pudo identificar registro por registro qué cambió; la evidencia completa queda guardada.</p>
      )}
      {i.hay_adjudicaciones && (
        <div className="aviso">
          <p>
            Ya hay adjudicaciones: el sistema no restaura. Adjudicaciones que dependen de lo alterado:{' '}
            {adjudicaciones.join(', ') || 'ninguna identificada'}. La DIGEP resuelve por resolución.
          </p>
        </div>
      )}
      {puedeDecidir && i.estado === 'ABIERTO' && (
        <div className="acciones">
          <button type="button" className="boton boton-primario" disabled={ocupado} onClick={() => restaurar.mutate(undefined)}>
            {restaurar.isPending ? 'Restaurando…' : 'Restaurar la versión publicada'}
          </button>
        </div>
      )}
      {puedeDecidir && (i.estado === 'RESTAURADO' || i.estado === 'ESPERANDO_RESOLUCION') && (
        <div>
          <CampoTexto etiqueta="Número de resolución" value={numero} onChange={(e) => setNumero(e.target.value)} />
          <CampoTexto
            etiqueta="Descripción"
            ayuda="Se publica en la página pública: sin datos personales."
            multilinea
            value={descripcion}
            onChange={(e) => setDescripcion(e.target.value)}
          />
          <div className="acciones">
            <button
              type="button"
              className="boton boton-primario"
              disabled={numero.trim().length < 3 || descripcion.trim().length < 5 || ocupado}
              onClick={() => resolver.mutate({ resolucion_numero: numero.trim(), descripcion: descripcion.trim() })}
            >
              {resolver.isPending ? 'Registrando…' : 'Registrar resolución'}
            </button>
          </div>
        </div>
      )}
      {i.estado === 'RESUELTO' && (
        <p>
          Resuelto con la resolución {i.resolucion_numero} por {i.resuelto_por} el {fechaHora(i.resuelto_en ?? undefined)}.
        </p>
      )}
      <MensajeProblema error={restaurar.error ?? resolver.error} />
    </section>
  );
}
