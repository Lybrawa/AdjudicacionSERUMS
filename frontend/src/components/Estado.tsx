const textos: Record<string, [string, 'ok' | 'error' | 'aviso' | 'neutro']> = {
  EN_PREPARACION: ['En preparación', 'neutro'],
  LISTO_PARA_CONVOCAR: ['Listo para convocar', 'ok'],
  EN_CORRECCION: ['En corrección', 'aviso'],
  INTEGRIDAD_COMPROMETIDA: ['Integridad comprometida', 'error'],
  BORRADOR: ['Borrador', 'neutro'],
  APROBADA: ['Aprobada', 'ok'],
  APROBADO: ['Aprobado', 'ok'],
  DEVUELTA: ['Devuelta', 'aviso'],
  REEMPLAZADA: ['Reemplazada', 'neutro'],
  REEMPLAZADO: ['Reemplazado', 'neutro'],
  ESPERANDO_SEGUNDA_CARGA: ['Esperando segunda carga', 'aviso'],
  PENDIENTE_APROBACION: ['Pendiente de aprobación', 'aviso'],
  NO_APROBADO: ['No aprobado', 'error'],
  NO_APROBADA: ['No aprobada', 'error'],
  RECHAZADA: ['Rechazada', 'error'],
  CON_ERRORES: ['Con errores', 'error'],
  ACEPTADA: ['Aceptada', 'ok'],
  SOLICITADA: ['Solicitada', 'aviso'],
  CONFIRMADA: ['Confirmada', 'ok'],
  CERRADA: ['Cerrada', 'neutro'],
  ABIERTO: ['Abierto', 'error'],
  RESTAURADO: ['Restaurado', 'aviso'],
  ESPERANDO_RESOLUCION: ['Esperando resolución', 'aviso'],
  RESUELTO: ['Resuelto', 'ok'],
};

/** Etiqueta de estado: siempre con texto, el color solo acompaña. */
export function Estado({ valor }: { valor: string }) {
  const [texto, tipo] = textos[valor] ?? [valor, 'neutro'];
  return <span className={`estado estado-${tipo}`}>{texto}</span>;
}

export function textoEstado(valor: string): string {
  return textos[valor]?.[0] ?? valor;
}
