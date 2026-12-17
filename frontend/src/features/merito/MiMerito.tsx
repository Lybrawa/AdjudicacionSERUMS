import { useEffect, useState } from 'react';
import { obtenerMiMerito, type FaseMerito, type MiMerito as DatosMiMerito } from '../../api/merito';
import {
  Aviso,
  BotonEnlace,
  Estado,
  FranjaCifras,
  Insignia,
  Selector,
  Tarjeta,
} from '../../diseno';

import { Saludo } from '../tablero/Saludo';
import estilos from './MiMerito.module.css';

const fecha = new Intl.DateTimeFormat('es-PE', {
  timeZone: 'America/Lima',
  dateStyle: 'medium',
  timeStyle: 'short',
});

const OPCIONES_FASE = [
  ['REMUNERADA', 'Remunerada'],
  ['EQUIVALENTE', 'Equivalente'],
] as const;

export function MiMerito({ procesoId }: { procesoId: string }) {
  const [fase, setFase] = useState<FaseMerito>('REMUNERADA');
  return <Resultado key={procesoId + fase} procesoId={procesoId} fase={fase} cambiar={setFase} />;
}

function Resultado({
  procesoId,
  fase,
  cambiar,
}: {
  procesoId: string;
  fase: FaseMerito;
  cambiar: (fase: FaseMerito) => void;
}) {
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
        if (activo)
          setError(e instanceof Error ? e.message : 'No se pudo consultar tu orden de mérito.');
      });
    return () => {
      activo = false;
    };
  }, [procesoId, fase]);

  return (
    <div className="pila-l">
      <Saludo
        titulo="Mi orden de mérito"
        intro={
          datos?.profesion && (
            <>
              <strong>{datos.profesion}</strong> · Fase {fase.toLowerCase()}
            </>
          )
        }
        accion={
          <Selector
            etiqueta="Fase"
            valor={fase}
            opciones={OPCIONES_FASE}
            alCambiar={(v) => cambiar(v as FaseMerito)}
          />
        }
      />

      {!datos && !error && <Estado tipo="cargando" mensaje="Consultando su orden de mérito…" />}
      {error && (
        <Aviso tono="error" titulo="Consulta no disponible" vivo>
          {error}
        </Aviso>
      )}

      {datos?.condicion === 'PENDIENTE' && (
        <Aviso tono="info" titulo="Orden de mérito pendiente de publicación">
          Cuando el Comité Central publique el orden de mérito oficial de la fase{' '}
          {fase.toLowerCase()}, podrá consultar aquí su puesto, puntaje y turno.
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
              {
                titulo: 'Puntaje final',
                valor: datos.puntajeFinal ?? '—',
                nota: 'Sobre 20 puntos',
              },
              {
                titulo: 'Puesto de mérito',
                valor: datos.puesto ? `#${datos.puesto}` : '—',
                nota: 'En su profesión',
                tono: 'acento',
              },
              {
                titulo: 'Turno de adjudicación',
                valor: datos.turno ? `#${datos.turno.numeroTurno}` : '—',
                nota: datos.turno ? 'Turno asignado' : 'Por programar',
              },
            ]}
          />
          <div className={estilos.panel}>
            {datos.turno ? (
              <section className={estilos.sala} aria-label="Sala y turno de adjudicación">
                <span className={estilos.chip}>Sala asignada</span>
                <div className="pila-s">
                  <h2>{datos.turno.salaNombre}</h2>
                  <div>Horario de sala en Lima</div>
                  <div>
                    Desde el {fecha.format(new Date(datos.turno.inicio))}
                    <br />
                    Hasta el {fecha.format(new Date(datos.turno.fin))}
                  </div>
                </div>
                {datos.turno.salaId && (
                  <BotonEnlace
                    variante="claro"
                    icono="siguiente"
                    a={`/salas/${datos.turno.salaId}`}
                  >
                    Ingresar a la sala de adjudicación
                  </BotonEnlace>
                )}
              </section>
            ) : (
              <Tarjeta titulo="Turno en programación" vidrio>
                El Comité Central aún no ha publicado el horario de su sala y turno.
              </Tarjeta>
            )}
            <Tarjeta
              titulo="Desglose del puntaje"
              vidrio
              insignia={<Insignia texto="Apto" tono="exito" />}
            >
              <dl className={estilos.detalles}>
                <div>
                  <dt>Nota de evaluación</dt>
                  <dd>{datos.notaEvaluacion}</dd>
                </div>
                <div>
                  <dt>Promedio ponderado (PPP)</dt>
                  <dd>{datos.pppVerificado}</dd>
                </div>
                <div>
                  <dt>Fórmula aplicada</dt>
                  <dd>{datos.formulaAplicada}</dd>
                </div>
                {datos.inscritoEn && (
                  <div>
                    <dt>Inscripción para desempate (Lima)</dt>
                    <dd>{fecha.format(new Date(datos.inscritoEn))}</dd>
                  </div>
                )}
              </dl>
              {datos.sorteoActaId && (
                <Aviso tono="info" titulo="Desempate por sorteo verificable">
                  Su posición se determinó con el acta de sorteo <code>{datos.sorteoActaId}</code>.
                </Aviso>
              )}
            </Tarjeta>
          </div>
        </>
      )}
    </div>
  );
}
