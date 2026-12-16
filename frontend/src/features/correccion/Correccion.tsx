import { peticion } from '../../api/cliente';
import { tieneRol, useConsulta, useOperacion, type Usuario } from '../../api/consultas';
import { Boton, Estado, Insignia, MensajeProblema, TablaLigera, Tarjeta } from '../../diseno';
import estilos from './Correccion.module.css';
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
    <div className="pila">
      {activa && <ConfirmarReapertura reapertura={activa} procesoId={id} versionProceso={proceso.version} usuario={usuario} />}
      {activa?.estado === 'CONFIRMADA' && (
        <Tarjeta titulo="Cambios frente al alcance" nivel={3} vidrio>
          <VistaPreviaCambios reaperturaId={activa.id} />
        </Tarjeta>
      )}

      <Tarjeta titulo="Resoluciones registradas" nivel={3} vidrio>
        <div className={estilos.pila}>
          {resoluciones.isPending && <Estado tipo="cargando" mensaje="Cargando resoluciones…" />}
          <MensajeProblema error={resoluciones.error ?? reaperturas.error} />
          {resoluciones.data && resoluciones.data.length === 0 && <Estado tipo="vacio" mensaje="No hay resoluciones registradas." />}
          {resoluciones.data && resoluciones.data.length > 0 && (
            <TablaLigera
              titulo="Resoluciones de corrección"
              filas={resoluciones.data}
              clave={(r) => r.id}
              columnas={[
                { titulo: 'Número', celda: (r) => r.numero },
                { titulo: 'Fecha', celda: (r) => r.fecha },
                { titulo: 'Cambios', celda: (r) => r.alcance.length },
                {
                  titulo: 'Situación',
                  celda: (r) =>
                    usada(r) ? (
                      <Insignia texto="Usada en una reapertura" tono="info" />
                    ) : puedeSolicitar ? (
                      <Boton variante="secundario" cargando={solicitar.isPending} onClick={() => solicitar.mutate(r.id)}>
                        Solicitar reapertura con {r.numero}
                      </Boton>
                    ) : (
                      <Insignia texto="Disponible" tono="exito" />
                    ),
                },
              ]}
            />
          )}
          <MensajeProblema error={solicitar.error} />
        </div>
      </Tarjeta>

      {esAdmin && proceso.estado !== 'EN_PREPARACION' && (
        <Tarjeta titulo="Registrar resolución de corrección" nivel={3} vidrio>
          <RegistrarResolucion procesoId={id} />
        </Tarjeta>
      )}

      <Tarjeta titulo="Historial de reaperturas" nivel={3} vidrio>
        <HistorialReaperturas procesoId={id} />
      </Tarjeta>
    </div>
  );
}
