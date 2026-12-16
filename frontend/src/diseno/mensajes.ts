/**
 * Textos de los errores de la API para las personas (FR-024, RI-006): qué pasó y qué hacer, en trato
 * de «usted», frases cortas y sin términos técnicos. El código queda al final solo como referencia
 * para soporte. Lo que no está aquí se explica por el estado HTTP.
 */
export interface Explicacion {
  /** Qué pasó, en una frase corta. */
  que: string;
  /** Qué puede hacer la persona. */
  hacer: string;
}

export const MENSAJES: Record<string, Explicacion> = {
  PERMISO_DENEGADO: { que: 'Su rol no permite esta acción.', hacer: 'Si cree que debería poder hacerla, consulte con el administrador funcional.' },
  INSTITUCION_AJENA: { que: 'Ese registro es de otra institución.', hacer: 'Trabaje solo con los datos de su institución.' },
  VERSION_DESACTUALIZADA: { que: 'Otra persona cambió estos datos mientras usted los veía.', hacer: 'Recargue la página, revise los cambios y vuelva a intentarlo.' },
  ESTADO_NO_PERMITIDO: { que: 'El proceso ya no está en el paso que permite esta acción.', hacer: 'Recargue la página para ver en qué paso está.' },
  PROCESO_CONGELADO: { que: 'El proceso está congelado y no admite cambios.', hacer: 'Para corregirlo, registre una resolución y solicite la reapertura.' },
  ELEMENTO_CONGELADO: { que: 'Ese elemento está congelado.', hacer: 'Solo se cambian los elementos que desbloquea la reapertura.' },
  PROCESO_DUPLICADO: { que: 'Ya existe un proceso para ese año y periodo.', hacer: 'Abra el proceso que ya existe o elija otro periodo.' },
  PROCESO_INCOMPLETO: { que: 'Al proceso le faltan pasos.', hacer: 'Complete lo que se indica abajo y vuelva a intentarlo.' },
  CONFIGURACION_INCOMPLETA: { que: 'La configuración del proceso está incompleta.', hacer: 'Complete los campos que faltan en el paso 1.' },
  DATOS_INVALIDOS: { que: 'Algunos datos no son válidos.', hacer: 'Revise los campos marcados y vuelva a intentarlo.' },
  AUTOR_NO_PUEDE_APROBAR: { que: 'Quien preparó los datos no puede aprobarlos.', hacer: 'Pida a otra persona con el rol de aprobador que lo revise.' },
  SOLICITANTE_NO_PUEDE_CONFIRMAR: { que: 'Quien solicitó la reapertura no puede confirmarla.', hacer: 'Pida a otro aprobador de la DIGEP que la confirme.' },
  MISMA_PERSONA_DOBLE_CARGA: { que: 'La segunda carga del padrón debe hacerla otra persona.', hacer: 'Pida a otro administrador funcional que suba la segunda carga.' },
  CARGAS_NO_COINCIDEN: { que: 'Las dos cargas del padrón no coinciden.', hacer: 'Revise las diferencias y vuelva a subir el archivo correcto.' },
  ARCHIVO_INFECTADO: { que: 'El antivirus encontró software malicioso en el archivo.', hacer: 'No lo use. Pida una copia limpia a quien se lo envió.' },
  ARCHIVO_DEMASIADO_GRANDE: { que: 'El archivo es demasiado grande.', hacer: 'Use un archivo de 20 MB o menos.' },
  CUERPO_DEMASIADO_GRANDE: { que: 'El archivo es demasiado grande.', hacer: 'Use un archivo de 20 MB o menos.' },
  ARCHIVO_VACIO: { que: 'El archivo está vacío.', hacer: 'Revise que eligió el archivo correcto.' },
  FORMATO_INVALIDO: { que: 'El archivo no tiene el formato esperado.', hacer: 'Use la plantilla del sistema (Excel o CSV) y vuelva a subirlo.' },
  COLUMNAS_INCORRECTAS: { que: 'Las columnas del archivo no son las de la plantilla.', hacer: 'Descargue la plantilla y copie sus datos en ella.' },
  DOCUMENTO_INVALIDO: { que: 'El documento no es un PDF válido.', hacer: 'Suba el documento en PDF.' },
  SIN_CARGAS_INSTITUCION: { que: 'Ninguna institución ha cargado su oferta.', hacer: 'Espere a que al menos una institución cargue sus plazas.' },
  RESOLUCION_DUPLICADA: { que: 'Ya hay una resolución con ese número.', hacer: 'Revise el número de la resolución.' },
  RESOLUCION_YA_USADA: { que: 'Esa resolución ya se usó en una reapertura.', hacer: 'Registre una resolución nueva.' },
  CAMBIO_FUERA_DE_ALCANCE: { que: 'Hay cambios que la resolución no autoriza.', hacer: 'Deshaga esos cambios o registre una resolución que los incluya.' },
  CAMBIO_DECLARADO_FALTANTE: { que: 'Faltan cambios que la resolución declara.', hacer: 'Haga los cambios que faltan antes de cerrar la corrección.' },
  HAY_ADJUDICACIONES: { que: 'Ya hay adjudicaciones y el sistema no puede restaurar.', hacer: 'La DIGEP debe resolverlo con una resolución.' },
  LIMITE_CARGAS_POR_MINUTO: { que: 'Subió demasiados archivos en poco tiempo.', hacer: 'Espere un minuto y vuelva a intentarlo.' },
  CSRF_INVALIDO: { que: 'No se pudo comprobar que la petición venía de esta página.', hacer: 'Recargue la página y vuelva a intentarlo.' },
  NO_ENCONTRADO: { que: 'No se encontró lo que busca.', hacer: 'Vuelva a la lista y ábralo de nuevo.' },
};

/** Qué hacer según el estado HTTP, cuando el código no tiene texto propio. */
export function porEstado(status: number | undefined): Explicacion {
  if (status === 403) return { que: 'No tiene permiso para esta acción.', hacer: 'Si cree que debería poder hacerla, consulte con el administrador funcional.' };
  if (status === 404) return MENSAJES.NO_ENCONTRADO;
  if (status === 409 || status === 412) return { que: 'La acción no se puede hacer ahora.', hacer: 'Recargue la página para ver el estado actual y vuelva a intentarlo.' };
  if (status === 400 || status === 422) return { que: 'Algunos datos no son válidos.', hacer: 'Revise lo que escribió y vuelva a intentarlo.' };
  if (status === 413) return MENSAJES.ARCHIVO_DEMASIADO_GRANDE;
  if (status === 429) return { que: 'Hizo demasiadas peticiones seguidas.', hacer: 'Espere unos segundos y vuelva a intentarlo.' };
  return { que: 'No se pudo completar la acción.', hacer: 'Intente de nuevo en unos minutos. Si sigue fallando, avise al equipo de soporte.' };
}
