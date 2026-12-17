import { BASE_API, nuevaClaveIdempotencia, peticion } from './cliente';

export interface TurnoVista {
  turnoId: string;
  numeroTurno: number;
  puestoMerito: number;
  documentoEnmascarado: string;
  nombreCompleto: string;
  estado: 'PENDIENTE' | 'EN_CURSO' | 'ADJUDICADO' | 'DESISTIDO' | 'AUSENTE';
  llamados: number;
  intentos: number;
  venceEn?: string;
  esPropio?: boolean;
}

export interface PlazaVista {
  cupoId: string;
  codigoRenipress: string;
  establecimiento: string;
  institucionId: string;
  gradoDificultad: string;
  esFfaaPnp: boolean;
  total: number;
  disponibles: number;
}

export interface EventoBitacora {
  id: number;
  salaId: string;
  secuencia: number;
  tipo: string;
  actor: string;
  rol: string;
  payload: Record<string, unknown>;
  ocurridoEn: string;
  hashAnterior: string;
  hash: string;
}

export interface SnapshotSala {
  salaId: string;
  nombre: string;
  profesion: string;
  fase: string;
  estado: 'PROGRAMADA' | 'ABIERTA' | 'PAUSADA' | 'CERRADA';
  turnoActual: number;
  motivoPausa?: string;
  ahoraServidor: string;
  turnos: TurnoVista[];
  plazas: PlazaVista[];
  ultimosEventos: EventoBitacora[];
}

export interface ConstanciaAdjudicacion {
  id: string;
  salaId: string;
  turnoId: string;
  codigoRenipress: string;
  establecimiento: string;
  modo: 'AUTONOMO' | 'CONTINGENCIA';
  registradorUsuario?: string;
  estado: string;
  huellaConstancia: string;
  rotuloFirma: string;
  adjudicadoEn: string;
}

export interface ActaSalaVista {
  id: string;
  salaId: string;
  totalTurnos: number;
  adjudicados: number;
  desistidos: number;
  ausentes: number;
  hashBitacoraFinal: string;
  huellaActa: string;
  rotuloFirma: string;
  firmantes: string[];
  cerradaPor: string;
  emitidaEn: string;
  cadenaValida: boolean;
  eventos: EventoBitacora[];
}

export interface ControlPosteriorResultado {
  controlId: string;
  adjudicacionId: string;
  tipo: 'NULIDAD' | 'ABANDONO' | 'RENUNCIA_INJUSTIFICADA';
  estadoAdjudicacion: string;
  procesosInhabilitacion: number;
}

export const obtenerEstadoSala = (salaId: string, publica = false) =>
  peticion<SnapshotSala>(publica ? `/publico/salas/${salaId}/estado` : `/salas/${salaId}/estado`);

export const abrirSala = (salaId: string) =>
  peticion<SnapshotSala>(`/salas/${salaId}/abrir`, { metodo: 'POST' });

export const pausarSala = (salaId: string, motivo: string) =>
  peticion<SnapshotSala>(`/salas/${salaId}/pausar`, { metodo: 'POST', cuerpo: { motivo } });

export const reanudarSala = (salaId: string) =>
  peticion<SnapshotSala>(`/salas/${salaId}/reanudar`, { metodo: 'POST' });

export const llamarTurno = (salaId: string) =>
  peticion<SnapshotSala>(`/salas/${salaId}/llamar`, { metodo: 'POST' });

export const ampliarTiempoTurno = (salaId: string, segundos: number, motivo: string) =>
  peticion<SnapshotSala>(`/salas/${salaId}/ampliar-tiempo`, {
    metodo: 'POST',
    cuerpo: { segundos, motivo },
  });

export const declararAusente = (salaId: string) =>
  peticion<SnapshotSala>(`/salas/${salaId}/ausente`, { metodo: 'POST' });

export const adjudicarPlaza = (
  salaId: string,
  datos: { cupoId: string; motivoContingencia?: string },
  claveIdempotencia = nuevaClaveIdempotencia(),
) =>
  peticion<ConstanciaAdjudicacion>(`/salas/${salaId}/adjudicar`, {
    metodo: 'POST',
    cuerpo: datos,
    claveIdempotencia,
  });

export const desistirTurno = (salaId: string, motivoContingencia = '') =>
  peticion<SnapshotSala>(`/salas/${salaId}/desistir`, {
    metodo: 'POST',
    cuerpo: { motivoContingencia },
  });

export const cerrarSala = (salaId: string) =>
  peticion<ActaSalaVista>(`/salas/${salaId}/cerrar`, { metodo: 'POST' });

export const obtenerActaSala = (salaId: string) =>
  peticion<ActaSalaVista>(`/salas/${salaId}/acta`);

export const anularAdjudicacion = (adjudicacionId: string, resolucion: string, motivo: string) =>
  peticion<ControlPosteriorResultado>(`/adjudicaciones/${adjudicacionId}/anular`, {
    metodo: 'POST',
    cuerpo: { resolucion, motivo },
  });

export const registrarIncidenciaAdjudicacion = (
  adjudicacionId: string,
  tipo: 'ABANDONO' | 'RENUNCIA_INJUSTIFICADA',
  resolucion: string,
  motivo: string,
) =>
  peticion<ControlPosteriorResultado>(`/adjudicaciones/${adjudicacionId}/incidencia`, {
    metodo: 'POST',
    cuerpo: { tipo, resolucion, motivo },
  });

const TIPOS_EVENTO_SALA = [
  'SALA_ABIERTA',
  'SALA_PAUSADA',
  'SALA_REANUDADA',
  'TURNO_LLAMADO',
  'TIEMPO_AMPLIADO',
  'PLAZA_ADJUDICADA',
  'INTENTO_AGOTADO',
  'TURNO_DESISTIDO',
  'TURNO_AUSENTE',
  'SALA_CERRADA',
] as const;

export interface OpcionesSuscripcionSSE {
  publica?: boolean;
  alEvento: (tipo: string) => void;
  alCambiarEstado?: (modo: 'sse' | 'sondeo') => void;
  intervaloSondeoMs?: number;
}

/**
 * Suscribe a los eventos SSE en tiempo real de la sala y degrada automáticamente a sondeo
 * periódico cada 5 s si EventSource no está disponible o falla la conexión (FR-008, RNF-03).
 */
export function suscribirSalaSSE(salaId: string, op: OpcionesSuscripcionSSE): () => void {
  const intervalo = op.intervaloSondeoMs ?? 5000;
  let temporizadorSondeo: ReturnType<typeof setInterval> | null = null;
  let fuente: EventSource | null = null;
  let cerrado = false;

  const iniciarSondeo = () => {
    if (cerrado || temporizadorSondeo !== null) return;
    op.alCambiarEstado?.('sondeo');
    temporizadorSondeo = setInterval(() => {
      if (!cerrado) op.alEvento('SONDEO');
    }, intervalo);
  };

  if (typeof EventSource === 'undefined') {
    iniciarSondeo();
    return () => {
      cerrado = true;
      if (temporizadorSondeo !== null) clearInterval(temporizadorSondeo);
    };
  }

  const ruta = op.publica
    ? `${BASE_API}/publico/salas/${salaId}/eventos`
    : `${BASE_API}/salas/${salaId}/eventos`;
  fuente = new EventSource(ruta, { withCredentials: !op.publica });

  fuente.onopen = () => {
    if (cerrado) return;
    op.alCambiarEstado?.('sse');
    if (temporizadorSondeo !== null) {
      clearInterval(temporizadorSondeo);
      temporizadorSondeo = null;
    }
  };

  for (const tipo of TIPOS_EVENTO_SALA) {
    fuente.addEventListener(tipo, () => {
      if (!cerrado) op.alEvento(tipo);
    });
  }

  fuente.onerror = () => {
    iniciarSondeo();
  };

  return () => {
    cerrado = true;
    fuente?.close();
    if (temporizadorSondeo !== null) clearInterval(temporizadorSondeo);
  };
}
