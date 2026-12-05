import { peticion } from '../../api/cliente';
import { tieneRol, useConsulta, useOperacion, type Usuario } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { claves, type Proceso } from '../procesos/api';
import { clavesCorreccion, type Reapertura, type Resolucion } from './api';
import { ConfirmarReapertura } from './ConfirmarReapertura';
import { HistorialReaperturas } from './HistorialReaperturas';
import { RegistrarResolucion } from './RegistrarResolucion';
import { VistaPreviaCambios } from './VistaPreviaCambios';

interface Props {
  proceso: Proceso;
  usuario: Usuario;
}

/** Corrección de un proceso congelado mediante resolución de la DIGEP (historia 7). */
export function Correccion({ proceso, usuario }: Props) {
  const id = proceso.id;
  const resoluciones = useConsulta<Resolucion[]>(clavesCorreccion.resoluciones(id), `/procesos/${id}/resoluciones`);
  const reaperturas = useConsulta<Reapertura[]>(clavesCorreccion.reaperturas(id), `/procesos/${id}/reaperturas`);
  const solicitar = useOperacion(
    (resolucionId: string) =>
      peticion<Reapertura>(`/procesos/${id}/reaperturas`, { metodo: 'POST', cuerpo: { resolucion_id: resolucionId } }),
    [claves.proceso(id), clavesCorreccion.reaperturas(id), clavesCorreccion.resoluciones(id)],
  );

  const esAdmin = tieneRol(usuario, 'administrador_funcional');
  const lista = reaperturas.data ?? [];
  const activa = lista.find((x) => x.estado === 'SOLICITADA' || x.estado === 'CONFIRMADA');
  const usada = (r: Resolucion) => lista.some((x) => x.resolucion_id === r.id && x.estado !== 'RECHAZADA');
  const puedeSolicitar = esAdmin && proceso.estado === 'LISTO_PARA_CONVOCAR' && !activa && !reaperturas.isPending;

  return (
    <>
      {activa?.estado === 'SOLICITADA' && <p>Hay una reapertura solicitada: espera la decisión de un Aprobador de la DIGEP.</p>}
      {activa && (
        <ConfirmarReapertura reapertura={activa} procesoId={id} versionProceso={proceso.version} usuario={usuario} />
      )}
      {activa?.estado === 'CONFIRMADA' && (
        <>
          <h3>Cambios frente al alcance</h3>
          <VistaPreviaCambios reaperturaId={activa.id} />
        </>
      )}

      <h3>Resoluciones registradas</h3>
      {resoluciones.isPending && <p role="status">Cargando resoluciones…</p>}
      <MensajeProblema error={resoluciones.error ?? reaperturas.error} />
      {resoluciones.data && resoluciones.data.length === 0 && <p>No hay resoluciones registradas.</p>}
      {resoluciones.data && resoluciones.data.length > 0 && (
        <table className="tabla">
          <caption>Resoluciones de corrección</caption>
          <thead>
            <tr>
              <th scope="col">Número</th>
              <th scope="col">Fecha</th>
              <th scope="col">Cambios</th>
              <th scope="col">Situación</th>
            </tr>
          </thead>
          <tbody>
            {resoluciones.data.map((r) => (
              <tr key={r.id}>
                <td>{r.numero}</td>
                <td>{r.fecha}</td>
                <td>{r.alcance.length}</td>
                <td>
                  {usada(r) ? (
                    'Usada en una reapertura'
                  ) : puedeSolicitar ? (
                    <button
                      type="button"
                      className="boton"
                      disabled={solicitar.isPending}
                      onClick={() => solicitar.mutate(r.id)}
                    >
                      Solicitar reapertura con {r.numero}
                    </button>
                  ) : (
                    'Disponible'
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <MensajeProblema error={solicitar.error} />

      {esAdmin && proceso.estado !== 'EN_PREPARACION' && <RegistrarResolucion procesoId={id} />}

      <h3>Historial de reaperturas</h3>
      <HistorialReaperturas procesoId={id} />
    </>
  );
}
