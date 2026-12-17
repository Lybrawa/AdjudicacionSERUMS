import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router';
import { useConsulta, type Usuario } from '../../api/consultas';
import { obtenerMiMerito } from '../../api/merito';
import { Aviso, Boton, Estado, FranjaCifras, Icono, Selector, Tarjeta, TarjetaFoto, type NombreIcono } from '../../diseno';
import { fechaLarga, nombreCorto, saludo } from './configuracion';
import { Saludo } from './Saludo';
import estilos from './Tablero.module.css';

type Proceso = { id: string; nombre: string };
const fechaSala = new Intl.DateTimeFormat('es-PE', {
  timeZone: 'America/Lima', day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit',
});

function Acceso({ icono, titulo, detalle, ruta }: { icono: NombreIcono; titulo: string; detalle: string; ruta: string }) {
  return (
    <li>
      <Link className={estilos.acceso} to={ruta}>
        <Icono nombre={icono} decorativo />
        <span className={estilos.principal}>
          {titulo}
          <span className={estilos.secundario}>{detalle}</span>
        </span>
        <Icono nombre="siguiente" decorativo />
      </Link>
    </li>
  );
}

export function TableroPostulante({ usuario }: { usuario: Usuario }) {
  const [elegido, elegir] = useState('');
  const procesos = useConsulta<Proceso[]>(['mis-procesos', usuario.usuario], '/inscripcion/mis-procesos');
  const lista = procesos.data ?? [];
  const proceso = lista.find((p) => p.id === elegido) ?? lista[0];
  const merito = useQuery({
    queryKey: ['mi-merito', usuario.usuario, proceso?.id, 'REMUNERADA'],
    queryFn: () => obtenerMiMerito(proceso!.id, 'REMUNERADA'),
    enabled: !!proceso,
  });
  const datos = merito.data;
  const turno = datos?.condicion === 'APTO' ? datos.turno : null;
  const sala = turno?.salaId ? `/salas/${turno.salaId}` : undefined;
  const inscripcion = `/inscripcion/${proceso?.id}`;
  const orden = `/procesos/${proceso?.id}/merito`;
  const pendiente = datos?.condicion === 'PENDIENTE';
  const noApto = datos?.condicion === 'NO_APTO';

  return (
    <>
      <Saludo
        fecha={fechaLarga()}
        titulo={`${saludo()}, ${nombreCorto(usuario)}.`}
        intro={proceso && <>SERUMS <strong>{proceso.nombre}</strong> · Fase remunerada</>}
        accion={
          <div className={estilos.controles}>
            {lista.length > 1 && proceso && (
              <Selector etiqueta="Proceso" valor={proceso.id} opciones={lista.map((p) => [p.id, p.nombre])} alCambiar={elegir} />
            )}
            <Boton variante="secundario" icono="reintentar" disabled={procesos.isFetching || merito.isFetching}
              onClick={() => {
                void procesos.refetch();
                if (proceso) void merito.refetch();
              }}>
              Actualizar procesos
            </Boton>
          </div>
        }
      />
      {procesos.isPending ? (
        <Estado tipo="cargando" mensaje="Consultando sus procesos…" />
      ) : !proceso ? (
        <Tarjeta titulo="Mis inscripciones" vidrio>
          {procesos.error
            ? <Estado tipo="error" mensaje="No se pudieron consultar sus procesos. Vuelva a actualizar." />
            : <Estado tipo="vacio" mensaje="Aún no tiene procesos disponibles para inscribirse." />}
        </Tarjeta>
      ) : (
        <>
          {procesos.error && <Aviso tono="error">No se pudo actualizar la lista de procesos.</Aviso>}
          {merito.error && <Aviso tono="error">No se pudo actualizar su orden de mérito. Puede volver a intentarlo con «Actualizar procesos».</Aviso>}
          {pendiente && <Aviso tono="info">El orden de mérito está pendiente de publicación.</Aviso>}
          {noApto && <Aviso tono="info">Su resultado es «No apto». Puede consultar el motivo en su orden de mérito.</Aviso>}
          {!pendiente && !noApto && !merito.error && (
            <FranjaCifras celdas={[
              { titulo: 'Puntaje final', valor: datos && (datos.puntajeFinal ?? '—'), nota: 'Sobre 20 puntos' },
              { titulo: 'Puesto de mérito', valor: datos && (datos.puesto ?? '—'), nota: datos?.profesion, tono: 'acento' },
              { titulo: 'Turno de adjudicación', valor: datos && (turno?.numeroTurno ?? '—'), nota: turno?.salaNombre ?? (datos && 'Por asignar') },
            ]} />
          )}
          <div className={estilos.panelPostulante}>
            <TarjetaFoto chip={sala ? 'Sala asignada' : 'Mi proceso'} titulo={proceso.nombre} tituloOculto="SERUMS "
              enlace={sala ? { a: sala, texto: 'Ingresar a la sala' } : { a: inscripcion, texto: 'Ver inscripción' }} />
            <Tarjeta titulo="Mi postulación" vidrio className={estilos.mis}>
              <ul className={estilos.lista}>
                <Acceso icono="archivo" titulo="Mi inscripción" detalle="Datos y documentos del expediente" ruta={inscripcion} />
                <Acceso icono="procesos" titulo="Orden de mérito" detalle={noApto ? 'Consultar el motivo del resultado' : 'Resultados y desglose del puntaje por fase'} ruta={orden} />
                {sala && turno && (
                  <Acceso icono="oferta" titulo="Sala de adjudicación" ruta={sala}
                    detalle={`${fechaSala.format(new Date(turno.inicio))} – ${fechaSala.format(new Date(turno.fin))} (Lima)`} />
                )}
              </ul>
            </Tarjeta>
          </div>
        </>
      )}
    </>
  );
}
