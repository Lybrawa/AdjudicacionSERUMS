import { useState } from 'react';
import { peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import { Aviso, Boton, Dialogo, MensajeProblema } from '../../diseno';

type Resultado = { entregaId: string; inscritos: number; aptos: number; noAptos: number; version: number };

export function Cierre({ procesoId, version }: { procesoId: string; version: number }) {
  const [abierto, mostrar] = useState(false);
  const ruta = '/procesos/' + procesoId + '/inscripcion/cierre-revision';
  const resumen = useConsulta<Resultado & {
    inscripcionTerminada: boolean; plazoVencido: boolean; verificacionesPendientes: number;
  }>(['resumen-revision', procesoId], ruta);
  const cierre = useOperacion(() => peticion<Resultado>(ruta, {
    metodo: 'POST', version,
  }));
  const datos = cierre.data ?? resumen.data;
  if (datos?.entregaId) return (
    <Aviso tono="exito" vivo>
      Revisión cerrada con {datos.inscritos} inscritos, {datos.aptos} aptos y {datos.noAptos} no aptos.
      Entrega {datos.entregaId}, versión {datos.version}.
    </Aviso>
  );
  if (resumen.error) return <MensajeProblema error={resumen.error} />;
  const s = resumen.data;
  if (!s) return <p>Consultando el estado de la revisión…</p>;
  const pendientes = s.inscritos - s.aptos - s.noAptos;
  const bloqueado = !s.inscripcionTerminada || pendientes > 0 || s.verificacionesPendientes > 0;
  return (
    <div className="pila">
      <p>Inscritos {s.inscritos} · Aptos {s.aptos} · No aptos {s.noAptos} · Sin dictamen {pendientes}</p>
      {!s.inscripcionTerminada && <p>El cierre estará disponible cuando termine la inscripción y se resuelvan los pendientes.</p>}
      {s.verificacionesPendientes > 0 && <Aviso tono="info" vivo>
        {s.plazoVencido && 'Venció el plazo de revisión. '}
        Expedientes con verificaciones pendientes: {s.verificacionesPendientes}. El sistema seguirá reintentando las consultas.
      </Aviso>}
      <div>
        <Boton variante="secundario" disabled={resumen.isFetching} onClick={() => { void resumen.refetch(); }}>Actualizar totales</Boton>
        <Boton variante="secundario" disabled={bloqueado} onClick={() => mostrar(true)}>Cerrar revisión</Boton>
      </div>
      <Dialogo abierto={abierto} titulo="Cerrar revisión" alCerrar={() => mostrar(false)} acciones={
        <>
          <Boton variante="secundario" onClick={() => mostrar(false)}>Cancelar</Boton>
          <Boton cargando={cierre.isPending} onClick={() => cierre.mutate(undefined)}>Confirmar cierre</Boton>
        </>
      }>
        <p>Se comprobarán los dictámenes y verificaciones y se fijará la lista definitiva de aptos para mérito.</p>
        <MensajeProblema error={cierre.error} />
      </Dialogo>
    </div>
  );
}
