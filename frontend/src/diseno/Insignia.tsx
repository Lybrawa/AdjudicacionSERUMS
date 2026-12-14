import estilos from './Insignia.module.css';

export type TonoInsignia = 'info' | 'exito' | 'error' | 'neutro';

/** Estados de 001 con su texto y tono. */
const ESTADOS: Record<string, [string, TonoInsignia]> = {
  EN_PREPARACION: ['En preparación', 'info'],
  LISTO_PARA_CONVOCAR: ['Listo para convocar', 'exito'],
  EN_CORRECCION: ['En corrección', 'info'],
  INTEGRIDAD_COMPROMETIDA: ['Integridad comprometida', 'error'],
  BORRADOR: ['Borrador', 'neutro'],
  APROBADA: ['Aprobada', 'exito'],
  APROBADO: ['Aprobado', 'exito'],
  DEVUELTA: ['Devuelta', 'info'],
  REEMPLAZADA: ['Reemplazada', 'neutro'],
  REEMPLAZADO: ['Reemplazado', 'neutro'],
  ESPERANDO_SEGUNDA_CARGA: ['Esperando segunda carga', 'info'],
  PENDIENTE_APROBACION: ['Pendiente de aprobación', 'info'],
  NO_APROBADO: ['No aprobado', 'error'],
  NO_APROBADA: ['No aprobada', 'error'],
  RECHAZADA: ['Rechazada', 'error'],
  CON_ERRORES: ['Con errores', 'error'],
  ACEPTADA: ['Aceptada', 'exito'],
  SOLICITADA: ['Solicitada', 'info'],
  CONFIRMADA: ['Confirmada', 'exito'],
  CERRADA: ['Cerrada', 'neutro'],
  ABIERTO: ['Abierto', 'error'],
  RESTAURADO: ['Restaurado', 'info'],
  ESPERANDO_RESOLUCION: ['Esperando resolución', 'info'],
  RESUELTO: ['Resuelto', 'exito'],
};

/** Texto legible de un estado de 001. */
export function textoEstado(valor: string): string {
  return ESTADOS[valor]?.[0] ?? valor;
}

type Props = { estado: string; texto?: never; tono?: never } | { texto: string; tono: TonoInsignia; estado?: never };

/** Insignia de estado: píldora sólida con punto y texto siempre visible (RI-012). */
export function Insignia(props: Props) {
  const [texto, tono] = props.estado !== undefined ? (ESTADOS[props.estado] ?? [props.estado, 'neutro']) : [props.texto, props.tono];
  return (
    <span className={estilos.insignia} data-tono={tono} title={texto}>
      <span className={estilos.texto}>{texto}</span>
    </span>
  );
}
