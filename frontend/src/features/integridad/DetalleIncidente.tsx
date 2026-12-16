import { useState } from 'react';
import { peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import { Aviso, Boton, Campo, Estado, Insignia, MensajeProblema, TablaLigera } from '../../diseno';
import { fechaHora } from '../procesos/api';
import { accionesCambio, clavesIntegridad, nombresElemento, type Incidente } from './api';
import estilos from './Integridad.module.css';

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
  if (q.isPending) return <Estado tipo="cargando" mensaje="Cargando incidente…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  const i = q.data;
  const registros = i.informe_impacto?.registros_alterados ?? [];
  const adjudicaciones = i.informe_impacto?.adjudicaciones_afectadas ?? [];
  const ocupado = restaurar.isPending || resolver.isPending;

  return (
    <section aria-label="Detalle del incidente" className={estilos.decision}>
      <h3 className={estilos.subtitulo}>
        Incidente del {fechaHora(i.detectado_en)} <Insignia estado={i.estado} />
      </h3>
      <p className={estilos.texto}>
        Elementos cuya huella no coincide con la publicada: {i.elementos.map((e) => nombresElemento[e] ?? e).join(', ')}.
        {i.fuente_restauracion && ` Se restauró desde ${fuentes[i.fuente_restauracion] ?? i.fuente_restauracion}.`}
      </p>
      {registros.length > 0 ? (
        <TablaLigera
          titulo="Registros alterados"
          filas={registros}
          clave={(r) => `${r.elemento}-${r.clave}`}
          columnas={[
            { titulo: 'Elemento', celda: (r) => nombresElemento[r.elemento] ?? r.elemento },
            { titulo: 'Registro', celda: (r) => r.clave },
            { titulo: 'Cambio', celda: (r) => accionesCambio[r.accion] ?? r.accion },
          ]}
        />
      ) : (
        <Aviso tono="info">No se pudo identificar registro por registro qué cambió; la evidencia completa queda guardada.</Aviso>
      )}
      {i.hay_adjudicaciones && (
        <Aviso tono="error">
          Ya hay adjudicaciones: el sistema no restaura. Adjudicaciones que dependen de lo alterado:{' '}
          {adjudicaciones.join(', ') || 'ninguna identificada'}. La DIGEP resuelve por resolución.
        </Aviso>
      )}
      {puedeDecidir && i.estado === 'ABIERTO' && (
        <div className={estilos.acciones}>
          <Boton icono="huella" cargando={restaurar.isPending} disabled={ocupado} onClick={() => restaurar.mutate(undefined)}>
            Restaurar la versión publicada
          </Boton>
        </div>
      )}
      {puedeDecidir && (i.estado === 'RESTAURADO' || i.estado === 'ESPERANDO_RESOLUCION') && (
        <div className={estilos.pila}>
          <Campo etiqueta="Número de resolución" value={numero} onChange={(e) => setNumero(e.target.value)} />
          <Campo
            etiqueta="Descripción"
            ayuda="Se publica en la página pública: sin datos personales."
            multilinea
            value={descripcion}
            onChange={(e) => setDescripcion(e.target.value)}
          />
          <div className={estilos.acciones}>
            <Boton
              cargando={resolver.isPending}
              disabled={numero.trim().length < 3 || descripcion.trim().length < 5 || ocupado}
              onClick={() => resolver.mutate({ resolucion_numero: numero.trim(), descripcion: descripcion.trim() })}
            >
              Registrar resolución
            </Boton>
          </div>
        </div>
      )}
      {i.estado === 'RESUELTO' && (
        <Aviso tono="exito">
          Resuelto con la resolución {i.resolucion_numero} por {i.resuelto_por} el {fechaHora(i.resuelto_en ?? undefined)}.
        </Aviso>
      )}
      <MensajeProblema error={restaurar.error ?? resolver.error} />
    </section>
  );
}
