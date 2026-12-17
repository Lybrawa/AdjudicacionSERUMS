import { useCallback, useEffect, useState } from 'react';
import type { Usuario } from '../../api/consultas';
import {
  abrirSala,
  adjudicarPlaza,
  ampliarTiempoTurno,
  cerrarSala,
  declararAusente,
  desistirTurno,
  llamarTurno,
  obtenerEstadoSala,
  pausarSala,
  reanudarSala,
  suscribirSalaSSE,
  type ConstanciaAdjudicacion,
  type SnapshotSala,
} from '../../api/adjudicacion';
import {
  Aviso,
  Boton,
  Campo,
  EncabezadoPagina,
  FranjaCifras,
  Huella,
  Insignia,
  TablaLigera,
  Tarjeta,
} from '../../diseno';
import { Saludo } from '../tablero/Saludo';
import estilos from './SalaAdjudicacion.module.css';
import { TemporizadorAccesible } from './TemporizadorAccesible';

const estados = {
  PROGRAMADA: 'Programada',
  ABIERTA: 'Abierta',
  PAUSADA: 'Pausada',
  CERRADA: 'Cerrada',
};
const turnos = {
  PENDIENTE: 'Pendiente',
  EN_CURSO: 'En curso',
  ADJUDICADO: 'Adjudicado',
  DESISTIDO: 'Desistido',
  AUSENTE: 'Ausente',
};

interface Props {
  salaId: string;
  usuario?: Usuario;
  publica?: boolean;
}

export function SalaAdjudicacion({ salaId, usuario, publica = false }: Props) {
  const [snap, setSnap] = useState<SnapshotSala | null>(null);
  const [modoStream, setModoStream] = useState<'sse' | 'sondeo'>('sse');
  const [filtroPlaza, setFiltroPlaza] = useState('');
  const [motivoPausa, setMotivoPausa] = useState('');
  const [motivoAmpliar, setMotivoAmpliar] = useState('Ajuste razonable de accesibilidad');
  const [motivoContingencia, setMotivoContingencia] = useState('');
  const [constancia, setConstancia] = useState<ConstanciaAdjudicacion | null>(null);
  const [mensaje, setMensaje] = useState('');
  const [error, setError] = useState('');
  const [cargando, setCargando] = useState(false);

  const roles = (usuario?.roles ?? []).map(String);
  const esConductor = !publica && roles.includes('conductor_sala');
  const esRegistrador = !publica && roles.includes('registrador');
  const esPostulante = !publica && roles.includes('postulante');

  const recargar = useCallback(() => {
    obtenerEstadoSala(salaId, publica)
      .then((res) => {
        setSnap(res);
        setError('');
      })
      .catch((e: unknown) => {
        setError(e instanceof Error ? e.message : 'No se pudo cargar el estado de la sala.');
      });
  }, [salaId, publica]);

  useEffect(() => {
    let activo = true;
    obtenerEstadoSala(salaId, publica)
      .then((res) => {
        if (activo) {
          setSnap(res);
          setError('');
        }
      })
      .catch((e: unknown) => {
        if (activo)
          setError(e instanceof Error ? e.message : 'No se pudo cargar el estado de la sala.');
      });
    const desuscribir = suscribirSalaSSE(salaId, {
      publica,
      alEvento: () => {
        if (activo) recargar();
      },
      alCambiarEstado: (m) => {
        if (activo) setModoStream(m);
      },
    });
    return () => {
      activo = false;
      desuscribir();
    };
  }, [salaId, publica, recargar]);

  async function ejecutar(accion: () => Promise<void>, okMsg: string) {
    setCargando(true);
    setError('');
    setMensaje('');
    try {
      await accion();
      setMensaje(okMsg);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'No se pudo completar la acción.');
    } finally {
      setCargando(false);
    }
  }

  if (!snap) {
    return (
      <div className="pila-l" aria-busy={!error}>
        <EncabezadoPagina
          titulo="Sala de adjudicación"
          detalle={publica ? 'Transmisión pública en vivo' : `Sala ${salaId}`}
        />
        {error && <Aviso tono="error">{error}</Aviso>}
      </div>
    );
  }

  const turnoActivo = snap.turnos.find((t) => t.estado === 'EN_CURSO');
  const propio = esPostulante ? snap.turnos.find((t) => t.esPropio) : undefined;
  const siguiente = snap.turnos.find((t) => t.estado === 'PENDIENTE');
  const programada = snap.estado === 'PROGRAMADA';
  const puedeElegir =
    snap.estado === 'ABIERTA' &&
    Boolean(turnoActivo) &&
    ((esPostulante && Boolean(turnoActivo?.esPropio)) || esRegistrador);

  const plazasFiltradas = snap.plazas.filter((p) => {
    const q = filtroPlaza.trim().toLowerCase();
    if (!q) return true;
    return (
      p.establecimiento.toLowerCase().includes(q) ||
      p.codigoRenipress.toLowerCase().includes(q) ||
      p.institucionId.toLowerCase().includes(q)
    );
  });

  const disponiblesTotales = snap.plazas.reduce((acc, p) => acc + p.disponibles, 0);
  const adjudicados = snap.turnos.filter((t) => t.estado === 'ADJUDICADO').length;

  return (
    <div className="pila-l">
      <Saludo
        fecha={publica ? 'Vista pública (solo lectura)' : 'Sala de adjudicación'}
        titulo={snap.nombre}
        intro={
          <>
            <strong>{snap.profesion}</strong> · Fase {snap.fase.toLowerCase()}
          </>
        }
        accion={
          <div className={estilos.estado}>
            <Insignia
              texto={estados[snap.estado]}
              tono={
                snap.estado === 'ABIERTA' ? 'exito' : snap.estado === 'PAUSADA' ? 'error' : 'neutro'
              }
            />
            <span>{modoStream === 'sse' ? 'En tiempo real' : 'Se actualiza cada 5 s'}</span>
            <Boton variante="secundario" icono="reintentar" onClick={recargar}>
              Actualizar
            </Boton>
          </div>
        }
      />

      {error && <Aviso tono="error">{error}</Aviso>}
      {mensaje && <Aviso tono="exito">{mensaje}</Aviso>}
      {snap.estado === 'PAUSADA' && snap.motivoPausa && (
        <Aviso tono="info">{`Sala pausada: ${snap.motivoPausa}`}</Aviso>
      )}

      <FranjaCifras
        celdas={[
          propio
            ? {
                titulo: 'Mi turno',
                valor: `#${propio.numeroTurno}`,
                nota: turnos[propio.estado],
                tono: 'acento',
              }
            : { titulo: 'Turnos totales', valor: snap.turnos.length },
          {
            titulo: 'Turno actual',
            valor: turnoActivo ? `#${turnoActivo.numeroTurno}` : '—',
            nota: adjudicados + ' de ' + snap.turnos.length + ' adjudicados',
          },
          {
            titulo: 'Vacantes disponibles',
            valor: programada ? '—' : disponiblesTotales,
            nota: programada ? 'Al abrir la sala' : 'En esta sala',
          },
        ]}
      />

      <Tarjeta
        vidrio
        titulo={
          turnoActivo
            ? 'Turno en curso'
            : snap.estado === 'ABIERTA'
              ? 'Sala abierta'
              : `Sala ${estados[snap.estado].toLowerCase()}`
        }
        insignia={
          !turnoActivo &&
          siguiente &&
          snap.estado === 'ABIERTA' && (
            <Insignia texto={`Siguiente turno #${siguiente.numeroTurno}`} tono="info" />
          )
        }
      >
        <div className="pila-s">
          {turnoActivo ? (
            <>
              <div className="fila-s">
                <strong>
                  Turno #{turnoActivo.numeroTurno} — {turnoActivo.nombreCompleto} (
                  {turnoActivo.documentoEnmascarado})
                </strong>
                <Insignia texto={`Llamado ${turnoActivo.llamados}`} tono="info" />
                <TemporizadorAccesible
                  ahoraServidor={snap.ahoraServidor}
                  venceEn={turnoActivo.venceEn}
                  activo={snap.estado === 'ABIERTA'}
                />
              </div>
              {turnoActivo.esPropio && snap.estado === 'ABIERTA' && (
                <Aviso tono="info">
                  Es su turno. Seleccione una plaza disponible o desista explícitamente.
                </Aviso>
              )}
            </>
          ) : (
            <div role="status">
              {programada
                ? 'El conductor aún no ha abierto la sala. Las plazas aparecerán al abrirse.'
                : snap.estado === 'CERRADA'
                  ? 'La adjudicación de esta sala ha terminado.'
                  : snap.estado === 'PAUSADA'
                    ? 'Espere a que el conductor reanude la sala.'
                    : !siguiente
                      ? 'No quedan turnos pendientes.'
                      : siguiente.esPropio
                        ? 'Su turno es el siguiente. Podrá elegir una plaza cuando el conductor haga el llamado.'
                        : 'En espera del siguiente llamado del conductor.'}
            </div>
          )}
        </div>
      </Tarjeta>

      {constancia && (
        <Tarjeta vidrio titulo="Constancia de adjudicación">
          <div className="pila-s">
            <Aviso tono="exito">{`Plaza adjudicada: ${constancia.establecimiento} (${constancia.codigoRenipress})`}</Aviso>
            <p className="texto-menor">{constancia.rotuloFirma}</p>
            <Huella etiqueta="Huella de constancia" valor={constancia.huellaConstancia} />
          </div>
        </Tarjeta>
      )}

      {esConductor && (
        <Tarjeta vidrio titulo="Panel de conducción de sala">
          <div className="pila-m">
            <div className="fila-s">
              {snap.estado === 'PROGRAMADA' && (
                <Boton
                  cargando={cargando}
                  onClick={() =>
                    ejecutar(
                      async () => setSnap(await abrirSala(salaId)),
                      'Sala abierta correctamente.',
                    )
                  }
                >
                  Abrir sala
                </Boton>
              )}
              {snap.estado === 'ABIERTA' && (
                <>
                  <Boton
                    cargando={cargando}
                    onClick={() =>
                      ejecutar(
                        async () => setSnap(await llamarTurno(salaId)),
                        'Llamado registrado.',
                      )
                    }
                  >
                    Llamar siguiente / reiterar
                  </Boton>
                  {turnoActivo && (
                    <>
                      <Boton
                        variante="secundario"
                        cargando={cargando}
                        onClick={() =>
                          ejecutar(
                            async () =>
                              setSnap(await ampliarTiempoTurno(salaId, 30, motivoAmpliar)),
                            'Tiempo ampliado en 30 segundos.',
                          )
                        }
                      >
                        Ampliar +30 s
                      </Boton>
                      <Boton
                        variante="secundario"
                        cargando={cargando}
                        onClick={() =>
                          ejecutar(
                            async () => setSnap(await declararAusente(salaId)),
                            'Turno declarado ausente.',
                          )
                        }
                      >
                        Declarar ausente
                      </Boton>
                    </>
                  )}
                  <Boton
                    variante="secundario"
                    cargando={cargando}
                    onClick={() =>
                      ejecutar(async () => {
                        await cerrarSala(salaId);
                        recargar();
                      }, 'Sala cerrada y acta emitida.')
                    }
                  >
                    Cerrar sala y emitir acta
                  </Boton>
                </>
              )}
              {snap.estado === 'PAUSADA' && (
                <Boton
                  cargando={cargando}
                  onClick={() =>
                    ejecutar(async () => setSnap(await reanudarSala(salaId)), 'Sala reanudada.')
                  }
                >
                  Reanudar sala
                </Boton>
              )}
            </div>

            {snap.estado === 'ABIERTA' && (
              <div className="fila-s">
                <Campo
                  etiqueta="Motivo de pausa"
                  value={motivoPausa}
                  onChange={(e) => setMotivoPausa(e.target.value)}
                  placeholder="Ej. Falla temporal de audio"
                />
                <Boton
                  variante="secundario"
                  cargando={cargando}
                  onClick={() =>
                    ejecutar(
                      async () =>
                        setSnap(await pausarSala(salaId, motivoPausa || 'Pausa operativa')),
                      'Sala pausada.',
                    )
                  }
                >
                  Pausar sala
                </Boton>
                <Campo
                  etiqueta="Motivo ampliación de tiempo"
                  value={motivoAmpliar}
                  onChange={(e) => setMotivoAmpliar(e.target.value)}
                />
              </div>
            )}
          </div>
        </Tarjeta>
      )}

      {puedeElegir && (
        <Tarjeta
          vidrio
          titulo={esRegistrador ? 'Registro asistido (contingencia)' : 'Acciones de su turno'}
        >
          <div className="pila-s">
            {esRegistrador && (
              <Campo
                etiqueta="Motivo obligatorio de contingencia"
                value={motivoContingencia}
                onChange={(e) => setMotivoContingencia(e.target.value)}
                placeholder="Ej. Corte de energía del postulante, elección confirmada por voz"
              />
            )}
            <div className="fila-s">
              <Boton
                variante="secundario"
                cargando={cargando}
                onClick={() =>
                  ejecutar(
                    async () =>
                      setSnap(await desistirTurno(salaId, esRegistrador ? motivoContingencia : '')),
                    'Desistimiento registrado.',
                  )
                }
              >
                Desistir de adjudicar
              </Boton>
            </div>
          </div>
        </Tarjeta>
      )}

      <div className={estilos.tablas} data-eleccion={puedeElegir}>
        <Tarjeta vidrio titulo="Plazas disponibles">
          <div className="pila-s">
            <Campo
              etiqueta="Filtrar plazas"
              value={filtroPlaza}
              onChange={(e) => setFiltroPlaza(e.target.value)}
              placeholder="Buscar por establecimiento, RENIPRESS o institución"
            />
            {plazasFiltradas.length === 0 ? (
              <p role="status">
                {programada
                  ? 'Catálogo pendiente de apertura.'
                  : filtroPlaza
                    ? 'No hay plazas que coincidan con la búsqueda.'
                    : 'No hay plazas registradas.'}
              </p>
            ) : (
              <TablaLigera
                desplazable
                titulo="Catálogo de vacantes en vivo"
                filas={plazasFiltradas}
                clave={(p) => p.cupoId}
                columnas={[
                  {
                    titulo: 'Establecimiento',
                    celda: (p) => (
                      <div className={estilos.fila}>
                        <strong>{p.establecimiento}</strong>
                        <span>
                          {p.institucionId}
                          {p.esFfaaPnp && ' (FF.AA./PNP)'} · {p.gradoDificultad}
                        </span>
                        <span>RENIPRESS {p.codigoRenipress}</span>
                      </div>
                    ),
                  },
                  {
                    titulo: 'Cupos',
                    numerica: true,
                    celda: (p) => `${p.disponibles} / ${p.total}`,
                  },
                  ...(puedeElegir
                    ? [
                        {
                          titulo: 'Acción',
                          celda: (p: SnapshotSala['plazas'][number]) => (
                            <Boton
                              cargando={cargando}
                              disabled={p.disponibles <= 0}
                              onClick={() =>
                                ejecutar(async () => {
                                  const c = await adjudicarPlaza(salaId, {
                                    cupoId: p.cupoId,
                                    motivoContingencia: esRegistrador
                                      ? motivoContingencia
                                      : undefined,
                                  });
                                  setConstancia(c);
                                  recargar();
                                }, `Plaza ${p.establecimiento} adjudicada.`)
                              }
                            >
                              Adjudicar
                            </Boton>
                          ),
                        },
                      ]
                    : []),
                ]}
              />
            )}
          </div>
        </Tarjeta>

        <Tarjeta vidrio titulo="Orden de turnos">
          <TablaLigera
            desplazable
            titulo="Cola de turnos de la sala"
            filas={snap.turnos}
            clave={(t) => t.turnoId}
            columnas={[
              {
                titulo: 'Turno',
                celda: (t) => (
                  <strong className={t.esPropio ? estilos.propio : undefined}>
                    #{t.numeroTurno}
                  </strong>
                ),
              },
              {
                titulo: 'Postulante',
                celda: (t) => (
                  <div className={estilos.fila}>
                    <strong>{t.nombreCompleto}</strong>
                    <span>
                      {t.esPropio && 'Mi turno · '}Puesto {t.puestoMerito} ·{' '}
                      {t.documentoEnmascarado}
                    </span>
                  </div>
                ),
              },
              {
                titulo: 'Estado',
                celda: (t) => (
                  <Insignia
                    texto={turnos[t.estado]}
                    tono={
                      t.estado === 'ADJUDICADO'
                        ? 'exito'
                        : t.estado === 'EN_CURSO'
                          ? 'info'
                          : 'neutro'
                    }
                  />
                ),
              },
            ]}
          />
        </Tarjeta>
      </div>
    </div>
  );
}
