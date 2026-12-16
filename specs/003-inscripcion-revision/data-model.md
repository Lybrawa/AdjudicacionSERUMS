# Modelo de datos — 003

Diseño propuesto para PostgreSQL 17. Las relaciones nuevas usan UUID internos, fechas timestamptz, versión creciente para edición y claves foráneas que conservan el ámbito del proceso. Los nombres siguientes corresponden a la propuesta, salvo los de la 001 identificados expresamente.

## Relaciones y restricciones

| Registro | Datos y relaciones | Invariante |
|---|---|---|
| apertura_inscripcion | proceso_id, padron_version_id, referencias a configuración y oferta congeladas, huellas, administrador, abierta_en, fin_recepcion, cierre_revision_en | Una por proceso. Solo se crea en LISTO_PARA_CONVOCAR tras verificación satisfactoria. Su existencia veta la reapertura permanentemente. |
| identidad_postulante | sujeto autenticado, persona_id, tipo y número de documento protegidos | Vínculo verificado de la identidad sintética. La clave de persona es estable incluso si cambia la sesión. Nunca se acepta la identidad enviada en el formulario. |
| expediente | apertura, persona, carga_id, número de documento, profesion_codigo, contacto cifrado, paso, estado, versión, declaración y fecha, versión de la autorización del correo e instante de aceptación, PPP verificado y referencia de su constancia | Único por proceso y persona desde el borrador. La profesión es editable antes de confirmar. Al cambiarla se desvinculan archivos y resultados previos. |
| documento_version | expediente, tipo, secuencia, versión sustituida, objeto privado, digest, bytes, clave de cifrado versionada, estado de validación, instante | Único por expediente, tipo y secuencia. El reemplazo debe pertenecer al mismo expediente y tipo. La selección de borrador es distinta del original confirmado. |
| recepcion | expediente, clase, instante oficial, datos firmados, identificador de clave, firma y referencias a documentos | Una por clase INSCRIPCION o SUBSANACION y expediente. La segunda referencia la primera. No hay edición del original ni del instante. |
| comprobacion | expediente, fuente, versión de datos consultados, estado, instante, referencia a evidencia | Resultado PENDIENTE, FAVORABLE o IMPEDIMENTO. Un fallo de transporte conserva PENDIENTE. Solo la versión vigente habilita dictamen. |
| asignacion | expediente, revisor, inicio, fin, responsable, motivo | Una sola vigente por expediente. Excluir titular. Reasignar cierra la anterior y abre la nueva de forma indivisible. |
| revision_documento | documento_version, ronda, revisor, fecha, decisión, causal, explicación | CONFORME u OBSERVADO. Para observar se exigen causal del catálogo vigente y explicación. La devolución reúne todos los documentos revisados. |
| dictamen | expediente, versión revisada, revisor, instante, resultado, causal, fundamento | Un registro final inmutable. NO_APTO requiere causal y fundamento. APTO exige verificaciones favorables y PPP acreditado. |
| trabajo_pendiente | clase, referencia, versión, intentos, próxima fecha, reserva hasta, resultado | Único por clase, referencia y versión. Las claves de operación diferencian fuente, aviso y versión documental. |
| entrega_merito y entrega_item | proceso, versión, totales, huella y fecha de cierre. Cada elemento referencia expediente, profesión, nota, PPP e instante original | Una entrega cerrada por proceso y un elemento por apto. La conciliación completa queda restringida a auditoría. |

La [001](../../backend/db/migrations/00008_padron.sql) aporta padron_version y postulante_habilitado. Fijar la carga A de la versión aprobada congelada, incluida la restaurada. Cotejar tipo y número de documento contra la identidad y usar la clave de carga, número y profesión del habilitado. Mantener la nota original numeric(6,4). Conservar PPP como decimal exacto según la constancia, sin redondeo, sin usar el promedio precargado de la maqueta y sin alterar el padrón. Las dos magnitudes se serializan como cadenas decimales.

## Calendario y estados

Usar hora oficial de la base tras adquirir los bloqueos, presentar en America/Lima y comparar intervalos [inicio, fin). La fecha programada no sustituye al acto de apertura. La recepción termina al alcanzar fin, incluso si falla el trabajo que registra su cierre. La subsanación usa exclusivamente SUBSANACION_OBSERVACIONES. La revisión inicial se rige por REVISION_INSCRIPCIONES. El intervalo previsto de revisión final de expedientes SUBSANADO comprende el tramo desde el fin de SUBSANACION_OBSERVACIONES (incluido) hasta el inicio de PUBLICACION_APTOS_NO_APTOS (excluido). Validar antes de abrir que existen ambos hitos y que el final del intervalo es posterior al inicio. Si la etapa termina con expedientes pendientes, conservarlos y bloquear la entrega a la 004. Para un expediente retenido por una consulta externa sin respuesta, mantener el cargo, avisar al Administrador funcional y continuar los reintentos. Registrar la respuesta cuando llegue y habilitar el dictamen de ese expediente demorado, aunque haya terminado el intervalo previsto. Véase [R1](research.md).

| Origen | Condición | Destino y efecto |
|---|---|---|
| Sin expediente | Apertura efectiva, dentro de plazo y coincidencia en padrón | BORRADOR recuperable solo por el titular |
| BORRADOR | Confirmación válida, documentos limpios, declaración, contacto y sin impedimento confirmado | INSCRITO, cargo, auditoría y reparto pendiente |
| BORRADOR al cierre | Sin recepción | Conserva condición de borrador sin derecho a envío. Excluido de totales |
| INSCRITO | Revisión completa con al menos una observación motivada | OBSERVADO con todas las causales y plazo común |
| OBSERVADO | Conjunto exacto de reemplazos válidos dentro de plazo | SUBSANADO con constancia y segunda revisión |
| INSCRITO o SUBSANADO | Todas las verificaciones favorables, documentación conforme y PPP acreditado | APTO por dictamen del Revisor |
| OBSERVADO vencido, SUBSANADO insuficiente o inscrito con impedimento confirmado | Causal acreditada y decisión humana | NO_APTO. Nunca se abre otra ronda |
| APTO o NO_APTO | Cualquier edición de resultado | Denegada. Solo consulta autorizada |

«En revisión» es la etiqueta para INSCRITO y SUBSANADO. La asignación, las comprobaciones y la cuarentena son dimensiones independientes. Ante consultas pendientes se conserva la decisión pendiente según la historia 3. Registrar causales conocidas sin resolver automáticamente. No inferir falta de subsanación a partir de una observación tardía sin ventana útil. Escalar el caso y mantener la entrega bloqueada hasta resolución formal.

## Fronteras de consistencia y recuperación

1. **Apertura y cierre.** Bloquear el proceso en exclusiva en el mismo orden que corrección. Revalidar versión, huellas y cronograma. En integridad comprometida, conservar lecturas autorizadas y congelar mutaciones y aplicación de respuestas externas hasta resolver el incidente. Reanudar con control de versión y sin ampliar plazos de forma implícita.
2. **Recepción.** Autorizar de nuevo, tomar bloqueo compartido del proceso y exclusivo del expediente. Buscar primero una recepción equivalente ya confirmada, incluso después del cierre. Para una operación nueva, cotejar hora, versión y requisitos. Antes de la transacción de recepción, dejar evidencia persistente de ambas copias para cada PDF validado, con referencias a R2 y B2 y digest común. Los reintentos escriben solo la copia faltante, sin mantener bloqueos mientras se consulta a los proveedores. En la transacción, comprobar esas evidencias y confirmar cargo o constancia, referencias, auditoría y trabajo pendiente. Si falla la firma o auditoría, revertir el conjunto. Nunca emitir éxito antes del commit.
3. **Documentos.** Reservar cuota, escribir objeto cifrado temporal y registrar CUARENTENA. Solo tras validación completa pasar a VALIDADO. RECHAZADO conserva motivo mínimo. Nunca servir binarios pendientes. Reconciliar huérfanos contra referencias confirmadas y reservas activas antes de limpiar temporales. Ante fallo de almacenamiento detener la confirmación sin cambiar las versiones previas. En la prueba de concepto, conservar originales y reemplazos sintéticos confirmados hasta terminar la sustentación. Limpiar los objetos temporales solo si se verifica que no pertenecen a un expediente activo. La eliminación final se limita al conjunto de prueba y a sus copias en R2 y B2.
4. **Reparto.** Consumir asignaciones en orden de recepción bajo exclusión por proceso. Si no hay revisor, conservar trabajo pendiente. Una reasignación incrementa la versión y anula permisos previos, conserva decisiones anteriores auditadas y exige al nuevo revisor ratificar la revisión incompleta. Bloquear dictámenes concurrentes.
5. **Cierre.** Con el proceso bloqueado comprobar fin de inscripción y ausencia de pendientes. Conciliar solo recepciones iniciales con dictámenes. Persistir cabecera, ítems ordenados por identificador estable para la huella y evidencia en una transacción. Si falla, no hay entrega visible. Repetir devuelve la misma versión.
6. **Despliegue.** Migraciones aditivas posteriores a 00013. Validar la compatibilidad de la 001 sin aperturas. Antes de la primera apertura desplegar el veto de reapertura en todas las instancias. Ante regresión detener nuevas escrituras y conservar el veto, las recepciones, las claves y la cola. Restaurar desde copia verificada en entorno aislado antes de cualquier recuperación destructiva.
