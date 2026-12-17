import { useEffect, useState } from 'react';
import { obtenerMiMerito, type FaseMerito, type MiMerito as DatosMiMerito } from '../../api/merito';
import { Aviso, BotonEnlace, EncabezadoPagina, FranjaCifras, Insignia, Selector, Tarjeta } from '../../diseno';

const OPCIONES_FASE = [
  ['REMUNERADA', 'Remunerada'],
  ['EQUIVALENTE', 'Equivalente'],
] as const;

export function MiMerito({ procesoId }: { procesoId: string }) {
  const [fase, setFase] = useState<FaseMerito>('REMUNERADA');
  const [datos, setDatos] = useState<DatosMiMerito | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let activo = true;
    obtenerMiMerito(procesoId, fase)
      .then((res) => {
        if (activo) {
          setError(null);
          setDatos(res);
        }
      })
      .catch((e) => {
        if (activo) setError(e instanceof Error ? e.message : 'No se pudo consultar tu orden de mérito.');
      });
    return () => {
      activo = false;
    };
  }, [procesoId, fase]);

  return (
    <div className="pila-l">
      <EncabezadoPagina
        titulo="Mi orden de mérito y turno"
        detalle="Consulta tu puntaje desglosado, tu puesto en tu profesión y el horario asignado de adjudicación"
        acciones={
          <Selector etiqueta="Fase" valor={fase} opciones={OPCIONES_FASE} alCambiar={(v) => setFase(v as FaseMerito)} />
        }
      />

      {error && (
        <Aviso tono="error" titulo="Consulta no disponible" vivo>
          {error}
        </Aviso>
      )}

      {datos?.condicion === 'PENDIENTE' && (
        <Aviso tono="info" titulo="Orden de mérito pendiente de publicación">
          Cuando el Comité Central publique el orden de mérito oficial de la fase {fase}, verás aquí tu puesto, puntaje desglosado y turno.
        </Aviso>
      )}

      {datos?.condicion === 'NO_APTO' && (
        <Tarjeta titulo="Resultado oficial" vidrio>
          <div className="pila-s">
            <div>
              Condición: <Insignia texto="NO APTO" tono="error" />
            </div>
            <p>
              <strong>Profesión:</strong> {datos.profesion}
            </p>
            <p>
              <strong>Causal registrada:</strong> {datos.causalNoApto}
            </p>
            <Aviso tono="info" titulo="Sin turno asignado">
              Al figurar como No Apto, no se asigna turno de adjudicación en esta fase.
            </Aviso>
          </div>
        </Tarjeta>
      )}

      {datos?.condicion === 'APTO' && (
        <>
          <FranjaCifras
            celdas={[
              { titulo: 'Condición', valor: 'APTO', tono: 'acento' },
              { titulo: 'Puesto', valor: `#${datos.puesto ?? '—'}`, tono: 'acento' },
              { titulo: 'Puntaje final', valor: datos.puntajeFinal ?? '—' },
              { titulo: 'Profesión', valor: datos.profesion ?? '—' },
            ]}
          />

          <Tarjeta titulo="Desglose del puntaje" vidrio>
            <div className="pila-s">
              <p>
                <strong>Nota de evaluación:</strong> {datos.notaEvaluacion}
              </p>
              <p>
                <strong>PPP verificado:</strong> {datos.pppVerificado}
              </p>
              <p>
                <strong>Fórmula aplicada:</strong> {datos.formulaAplicada}
              </p>
              {datos.inscritoEn && (
                <p>
                  <strong>Instante oficial de inscripción (desempate):</strong> {datos.inscritoEn}
                </p>
              )}
              {datos.sorteoActaId && (
                <Aviso tono="info" titulo="Desempate por sorteo verificable">
                  Tu posición se determinó con el acta de sorteo <code>{datos.sorteoActaId}</code>.
                </Aviso>
              )}
            </div>
          </Tarjeta>

          <Tarjeta titulo="Sala y turno de adjudicación" vidrio>
            {datos.turno ? (
              <div className="pila-s">
                <p>
                  <strong>Sala asignada:</strong> {datos.turno.salaNombre}
                </p>
                <p>
                  <strong>Número de turno:</strong> #{datos.turno.numeroTurno}
                </p>
                <p>
                  <strong>Horario (hora de Lima):</strong> {datos.turno.inicio} → {datos.turno.fin}
                </p>
                {datos.turno.salaId && (
                  <div>
                    <BotonEnlace a={`/salas/${datos.turno.salaId}`}>Ingresar a la sala de adjudicación</BotonEnlace>
                  </div>
                )}
              </div>
            ) : (
              <Aviso tono="info" titulo="Turno en programación">
                Tu orden de mérito ya fue publicado. El horario de sala y turno aparecerá aquí en cuanto el Comité Central publique el programa de adjudicación.
              </Aviso>
            )}
          </Tarjeta>
        </>
      )}
    </div>
  );
}
