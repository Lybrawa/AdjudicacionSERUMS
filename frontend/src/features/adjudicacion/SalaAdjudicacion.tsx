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
import { TemporizadorAccesible } from './TemporizadorAccesible';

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
        if (activo) setError(e instanceof Error ? e.message : 'No se pudo cargar el estado de la sala.');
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
        <EncabezadoPagina titulo="Sala de adjudicación" detalle={publica ? 'Transmisión pública en vivo' : `Sala ${salaId}`} />
        {error && <Aviso tono="error">{error}</Aviso>}
      </div>
    );
  }

  const turnoActivo = snap.turnos.find((t) => t.estado === 'EN_CURSO');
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
      <EncabezadoPagina
        titulo={snap.nombre}
        detalle={`${snap.profesion} · Fase ${snap.fase} · ${publica ? 'Vista pública (solo lectura)' : 'Sala en tiempo real'}`}
        acciones={
          <div className="fila-s">
            <Insignia
              texto={snap.estado}
              tono={snap.estado === 'ABIERTA' ? 'exito' : snap.estado === 'PAUSADA' ? 'error' : 'neutro'}
            />
            <Insignia
              texto={modoStream === 'sse' ? 'Tiempo real (SSE)' : 'Actualización automática (5 s)'}
              tono={modoStream === 'sse' ? 'info' : 'neutro'}
            />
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
          { titulo: 'Turno actual', valor: snap.turnoActual > 0 ? `#${snap.turnoActual}` : '—', tono: 'acento' },
          { titulo: 'Turnos totales', valor: String(snap.turnos.length) },
          { titulo: 'Adjudicados', valor: String(adjudicados) },
          { titulo: 'Vacantes disponibles', valor: String(disponiblesTotales) },
        ]}
      />

      <Tarjeta titulo="Turno en curso">
        <div className="pila-s">
          {turnoActivo ? (
            <>
              <div className="fila-s">
                <strong>
                  Turno #{turnoActivo.numeroTurno} — {turnoActivo.nombreCompleto} ({turnoActivo.documentoEnmascarado})
                </strong>
                <Insignia texto={`Llamado ${turnoActivo.llamados}`} tono="info" />
                <TemporizadorAccesible
                  ahoraServidor={snap.ahoraServidor}
                  venceEn={turnoActivo.venceEn}
                  activo={snap.estado === 'ABIERTA'}
                />
              </div>
              {turnoActivo.esPropio && (
                <Aviso tono="info">Es su turno. Seleccione una plaza disponible o desista explícitamente.</Aviso>
              )}
            </>
          ) : (
            <p className="texto-menor">No hay un turno activo en este momento.</p>
          )}
        </div>
      </Tarjeta>

      {constancia && (
        <Tarjeta titulo="Constancia de adjudicación">
          <div className="pila-s">
            <Aviso tono="exito">{`Plaza adjudicada: ${constancia.establecimiento} (${constancia.codigoRenipress})`}</Aviso>
            <p className="texto-menor">{constancia.rotuloFirma}</p>
            <Huella etiqueta="Huella de constancia" valor={constancia.huellaConstancia} />
          </div>
        </Tarjeta>
      )}

      {esConductor && (
        <Tarjeta titulo="Panel de conducción de sala">
          <div className="pila-m">
            <div className="fila-s">
              {snap.estado === 'PROGRAMADA' && (
                <Boton
                  cargando={cargando}
                  onClick={() => ejecutar(async () => setSnap(await abrirSala(salaId)), 'Sala abierta correctamente.')}
                >
                  Abrir sala
                </Boton>
              )}
              {snap.estado === 'ABIERTA' && (
                <>
                  <Boton
                    cargando={cargando}
                    onClick={() => ejecutar(async () => setSnap(await llamarTurno(salaId)), 'Llamado registrado.')}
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
                            async () => setSnap(await ampliarTiempoTurno(salaId, 30, motivoAmpliar)),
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
                          ejecutar(async () => setSnap(await declararAusente(salaId)), 'Turno declarado ausente.')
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
                  onClick={() => ejecutar(async () => setSnap(await reanudarSala(salaId)), 'Sala reanudada.')}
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
                      async () => setSnap(await pausarSala(salaId, motivoPausa || 'Pausa operativa')),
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
        <Tarjeta titulo={esRegistrador ? 'Registro asistido (contingencia)' : 'Acciones de su turno'}>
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
                    async () => setSnap(await desistirTurno(salaId, esRegistrador ? motivoContingencia : '')),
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

      <Tarjeta titulo="Plazas disponibles">
        <div className="pila-s">
          <Campo
            etiqueta="Filtrar plazas"
            value={filtroPlaza}
            onChange={(e) => setFiltroPlaza(e.target.value)}
            placeholder="Buscar por establecimiento, RENIPRESS o institución"
          />
          <TablaLigera
            titulo="Catálogo de vacantes en vivo"
            filas={plazasFiltradas}
            clave={(p) => p.cupoId}
            columnas={[
              { titulo: 'RENIPRESS', celda: (p) => p.codigoRenipress },
              { titulo: 'Establecimiento', celda: (p) => p.establecimiento },
              { titulo: 'Institución', celda: (p) => (p.esFfaaPnp ? `${p.institucionId} (FF.AA./PNP)` : p.institucionId) },
              { titulo: 'GD', celda: (p) => p.gradoDificultad },
              { titulo: 'Disponibles', celda: (p) => `${p.disponibles} / ${p.total}` },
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
                                motivoContingencia: esRegistrador ? motivoContingencia : undefined,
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
        </div>
      </Tarjeta>

      <TablaLigera
        titulo="Cola de turnos de la sala"
        filas={snap.turnos}
        clave={(t) => t.turnoId}
        columnas={[
          { titulo: 'Turno', celda: (t) => `#${t.numeroTurno}` },
          { titulo: 'Puesto', celda: (t) => String(t.puestoMerito) },
          { titulo: 'Documento', celda: (t) => t.documentoEnmascarado },
          { titulo: 'Postulante', celda: (t) => t.nombreCompleto },
          {
            titulo: 'Estado',
            celda: (t) => (
              <Insignia
                texto={t.estado}
                tono={t.estado === 'ADJUDICADO' ? 'exito' : t.estado === 'EN_CURSO' ? 'info' : 'neutro'}
              />
            ),
          },
        ]}
      />
    </div>
  );
}
