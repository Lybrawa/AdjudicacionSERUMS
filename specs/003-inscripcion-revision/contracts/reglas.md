# Contratos funcionales de inscripción

El [contrato OpenAPI 3.1](api.openapi.yaml) define las operaciones de la 003. Estas reglas precisan autorización, condiciones de negocio y entrega interna. Heredar de la [API 001](../../001-proceso-oferta-padron/contracts/api.openapi.yaml) la sesión BFF, GET /me, el token CSRF y los problemas RFC 9457.

## Convenciones

- La raíz es `/api/v1`. Cada operación declara roles posibles mediante `x-roles`. Exigir sesión activa y verificar además proceso, titularidad o asignación vigentes en cada petición, incluidas repeticiones y descargas. El sujeto se obtiene de la sesión. No aceptar titular ni revisor actuante del cuerpo.
- Las escrituras requieren X-CSRF-Token e Idempotency-Key. Usar If-Match con el ETag del proceso para abrir y cerrar, y del expediente para las demás ediciones. El primer guardado usa If-None-Match con valor `*`. Para reasignar usar la versión del elemento de bandeja. Los adjuntos y la revisión devuelven el ETag actualizado del expediente.
- Guardar en la misma transacción clave, usuario, operación, huella del contenido y referencia al resultado. Con alcance autorizado, una repetición idéntica devuelve el resultado sin duplicar efectos incluso si cambió la versión. Una clave con contenido distinto se rechaza. Una confirmación nueva de la misma recepción devuelve el cargo solo si coincide el conjunto confirmado. Otra profesión se rechaza.
- Respuestas satisfactorias 200. Errores en application/problem+json sin datos personales. 400 para formato inválido, 401 para sesión vencida, 403 para rol o CSRF, 404 para recurso inexistente o fuera de alcance, 409 para plazo, duplicidad incompatible, integridad o pendientes, 412 para versión anterior, 413 por tamaño, 415 por tipo, 422 por causal, conjunto o clave inválidos y 429 con Retry-After por límite. Antes de confirmar una inscripción o subsanación, exigir evidencia de escritura de cada archivo validado en Cloudflare R2 y Backblaze B2. Si la custodia está incompleta por caída de un proveedor o falla la firma, devolver 503 sin emitir cargo ni constancia y conservar el avance. Un reintento nuevo sigue sujeto al plazo aplicable. Las consultas externas pendientes no generan 503 al inscribir. Si una consulta sigue pendiente al vencer la revisión final, conservar el cargo, avisar al Administrador funcional y seguir reintentando. Permitir el dictamen del expediente demorado cuando se resuelva la consulta, incluso después del intervalo previsto. La entrega continúa bloqueada mientras falte algún dictamen.
- En respuestas privadas aplicar Cache-Control no-store. Toda descarga se autoriza de nuevo, se audita y se entrega como adjunto sin ruta de almacenamiento. Los archivos solo se sirven si están validados y coinciden con su digest.

## Responsabilidades por operación

| Actor | Lectura | Escritura y límites |
|---|---|---|
| administrador_funcional | Versión del proceso por 001 y bandeja de identificadores, estados y versiones | Abrir, reasignar con motivo y cerrar revisión. Sin acceso implícito a adjuntos ni dictamen |
| postulante | Perfil y expediente propios, constancias, documentos validados y observaciones | Guardar pasos, adjuntar, confirmar y subsanar una vez. Antes del primer borrador, su ausencia se indica con 404 |
| revisor | Bandeja asignada y detalle vigente sin contacto privado | Registrar cada revisión, devolver con observaciones o dictaminar. Prohibidos el expediente propio y el acceso tras reasignación |
| auditor | Eventos autorizados por el circuito de auditoría de la 001 | Sin escritura ni acceso automático al contenido documental |
| Otros roles | Sin permisos nuevos | Denegación por defecto |

La bandeja admite estado y cursor opaco. Orden estable por recepción e identificador. La reasignación devuelve la bandeja reducida al registro afectado. Un documento OBSERVADO exige causal y explicación. La devolución necesita revisión completa y al menos una observación. APTO exige PPP decimal acreditado, todos los documentos conformes y verificaciones favorables. NO_APTO requiere causal vigente y fundamento. Confirmar inscripción exige la declaración de veracidad y la autorización del correo como dos datos independientes. Registrar correo, versión del texto y fecha oficial en la recepción. Los campos opcionales de contacto solo viajan al titular. No incluir en el resumen de bandeja nombres, documentos de identidad o resultados externos sensibles.

## Contrato de interfaz de la 002

- Integrar tablero y secciones por rol en `frontend/src/app`. Mantener tema, densidad, foco, movimiento reducido y aviso académico. Reutilizar Pasos, SubirArchivo, RegionViva, Tabla y MensajeProblema. El contenido de campos, archivos y observaciones no persiste en el almacenamiento del navegador.
- **Postulante.** Mostrar «Sus datos», «Documentos» y «Revisar y enviar». Distinguir sin registro, borrador, cuarentena, rechazo y validación. Anunciar límite y motivo junto al archivo. El resumen fija la profesión y muestra la declaración. Tras confirmar, ofrecer el cargo inicial, verificaciones pendientes y, cuando corresponda, la ventana común en hora de Lima. En subsanación, presentar solo los reemplazos exigidos y una confirmación conjunta.
- **Revisor.** Bandeja con estado vacío, espera y error recuperable. Separar conforme, observado y dictamen. Una versión obsoleta exige recargar, sin reenviar automáticamente una decisión. Tras perder asignación cerrar la vista protegida y limpiar datos en memoria.
- **Administrador.** Exponer pendientes, falta de revisor, reasignación con motivo y conciliación. Mantener el cierre bloqueado con causa visible. No mostrar el contenido de los PDF.
- **Accesibilidad.** Tres temas, 360 y 1280 px. Comprobar también reflujo a 320 px y zoom al 400 %, teclado, NVDA, estado anunciado y foco al primer error. Aplicar [RI-010 de la 002](../../002-interfaz-ux/spec.md) antes de cambiar apariencia.

## Entrega interna a mérito

Puerto de solo lectura por proceso y versión cerrada. Devuelve entregaId, procesoId, versión, instante, total de aptos, huella y colección de registros con expedienteId, referencia al habilitado congelado, profesión, nota, PPP y sello original con zona. Excluir contactos, adjuntos, no aptos y borradores. Sin entrega confirmada devolver PENDIENTE, nunca una lista parcial. La misma versión conserva identificadores, orden estable y huella. La 004 calculará el orden de mérito.
