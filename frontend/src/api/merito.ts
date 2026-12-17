import { peticion } from './cliente';

export type FaseMerito = 'REMUNERADA' | 'EQUIVALENTE';

export interface CalculoMerito {
  id: string;
  procesoId: string;
  fase: FaseMerito;
  estado: 'BORRADOR' | 'APROBADO' | 'PUBLICADO';
  totalAptos: number;
  totalNoAptos: number;
  empatesPendientes: number;
  huellaCalculo: string;
  huellaPublicacion?: string;
  resolucionAprobacion?: string;
  calculadoPor: string;
  calculadoEn: string;
  aprobadoPor?: string;
  publicadoPor?: string;
}

export interface PosicionMerito {
  puesto: number;
  profesion: string;
  documentoEnmascarado: string;
  nombreCompleto: string;
  notaEvaluacion: string;
  pppVerificado: string;
  bonificacionAplicada: string;
  puntajeFinal: string;
  inscritoEn: string;
  empatePendiente: boolean;
  grupoEmpate?: string;
  sorteoActaId?: string;
}

export interface ResultadoParticipanteSorteo {
  expedienteId: string;
  documentoEnmascarado: string;
  nombreCompleto: string;
  claveHash: string;
  ordenGrupo: number;
  puestoFinal: number;
}

export interface ActaSorteo {
  id: string;
  profesion: string;
  grupoClave: string;
  semillaPublica: string;
  algoritmo: string;
  huellaActa: string;
  ejecutadoPor?: string;
  resultado: ResultadoParticipanteSorteo[];
}

export interface VerificacionSorteo {
  actaId: string;
  valido: boolean;
  huellaEsperada: string;
  huellaCalculada: string;
  algoritmo: string;
}

export interface DetalleCalculoMerito {
  calculo: CalculoMerito;
  posiciones: PosicionMerito[];
  actasSorteo: ActaSorteo[];
}

export interface SalaProgramada {
  id?: string;
  profesion: string;
  nombre: string;
  puestoDesde: number;
  puestoHasta: number;
  inicio: string;
  fin: string;
  conductorUsuario: string;
  totalTurnos?: number;
}

export interface ProgramaAdjudicacion {
  id: string;
  procesoId: string;
  fase: FaseMerito;
  estado: 'BORRADOR' | 'APROBADO' | 'PUBLICADO';
  programadoPor: string;
  aprobadoPor?: string;
  resolucionAprobacion?: string;
  publicadoPor?: string;
  huellaEntrega?: string;
  salas: SalaProgramada[];
}

export interface ConductorHabilitado {
  usuario: string;
  nombre: string;
}

export interface MiMerito {
  condicion: 'APTO' | 'NO_APTO' | 'PENDIENTE';
  profesion?: string;
  notaEvaluacion?: string;
  pppVerificado?: string;
  formulaAplicada?: string;
  puntajeFinal?: string;
  puesto?: number;
  inscritoEn?: string;
  sorteoActaId?: string;
  causalNoApto?: string;
  turno?: {
    salaId?: string;
    salaNombre: string;
    inicio: string;
    fin: string;
    numeroTurno: number;
  } | null;
}

export interface NoAptoPublico {
  profesion: string;
  documentoEnmascarado: string;
  nombreCompleto: string;
  causal: string;
}

export interface PublicacionMeritoPublica {
  procesoCodigo: string;
  fase: FaseMerito;
  huellaMerito: string;
  huellaPrograma?: string;
  aptos: PosicionMerito[];
  noAptos: NoAptoPublico[];
  actasSorteo: ActaSorteo[];
  salas: SalaProgramada[];
}

export const calcularMerito = (procesoId: string, fase: FaseMerito) =>
  peticion<CalculoMerito>(`/procesos/${procesoId}/merito/calcular`, { metodo: 'POST', cuerpo: { fase } });

export const obtenerMerito = (procesoId: string, fase: FaseMerito = 'REMUNERADA', profesion = '') =>
  peticion<DetalleCalculoMerito>(`/procesos/${procesoId}/merito`, {
    consulta: { fase, profesion: profesion || undefined },
  });

export const ejecutarSorteo = (
  procesoId: string,
  datos: { fase: FaseMerito; profesion: string; grupoClave: string; semillaPublica: string },
) => peticion<ActaSorteo>(`/procesos/${procesoId}/merito/sorteos`, { metodo: 'POST', cuerpo: datos });

export const verificarActaSorteo = (actaId: string) =>
  peticion<VerificacionSorteo>(`/merito/sorteos/${actaId}/verificar`);

export const aprobarMerito = (procesoId: string, fase: FaseMerito, resolucion: string) =>
  peticion<CalculoMerito>(`/procesos/${procesoId}/merito/aprobar`, {
    metodo: 'POST',
    cuerpo: { fase, resolucion },
  });

export const publicarMerito = (procesoId: string, fase: FaseMerito) =>
  peticion<CalculoMerito>(`/procesos/${procesoId}/merito/publicar`, {
    metodo: 'POST',
    cuerpo: { fase },
  });

export const obtenerProgramaSalas = (procesoId: string, fase: FaseMerito = 'REMUNERADA') =>
  peticion<ProgramaAdjudicacion>(`/procesos/${procesoId}/salas`, { consulta: { fase } });

export const guardarSalas = (procesoId: string, fase: FaseMerito, salas: SalaProgramada[]) =>
  peticion<ProgramaAdjudicacion>(`/procesos/${procesoId}/salas`, {
    metodo: 'PUT',
    cuerpo: { fase, salas },
  });

export const aprobarSalas = (procesoId: string, fase: FaseMerito, resolucion: string) =>
  peticion<ProgramaAdjudicacion>(`/procesos/${procesoId}/salas/aprobar`, {
    metodo: 'POST',
    cuerpo: { fase, resolucion },
  });

export const publicarSalas = (procesoId: string, fase: FaseMerito) =>
  peticion<ProgramaAdjudicacion>(`/procesos/${procesoId}/salas/publicar`, {
    metodo: 'POST',
    cuerpo: { fase },
  });

export const listarConductores = () =>
  peticion<{ conductores: ConductorHabilitado[] }>('/merito/conductores');

export const obtenerMiMerito = (procesoId: string, fase: FaseMerito = 'REMUNERADA') =>
  peticion<MiMerito>(`/procesos/${procesoId}/mi-merito`, { consulta: { fase } });

export const obtenerMeritoPublico = (procesoId: string, fase: FaseMerito = 'REMUNERADA', profesion = '') =>
  peticion<PublicacionMeritoPublica>(`/publico/procesos/${procesoId}/merito`, {
    consulta: { fase, profesion: profesion || undefined },
  });
