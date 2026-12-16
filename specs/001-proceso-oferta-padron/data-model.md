# Data Model: Proceso, oferta de plazas y padrón de postulantes

Modelo lógico de la funcionalidad 001. Los nombres son los de las tablas; los tipos son los de
PostgreSQL 17. Ninguna tabla admite borrado de filas (RN-015): las correcciones son versiones
nuevas. Las columnas marcadas "cifrada (R-24)" guardan el valor con AES-256-GCM; su SHA-256 y su
huella se calculan sobre el texto en claro.

## Vista general

```text
proceso ─┬─< configuracion_version ─< regla_proceso
         │                          └─< hito_cronograma
         ├─< oferta_version ─< plaza >─ establecimiento >─ institucion
         ├─< padron_version ─< comparacion_diferencia
         │        └── carga A, carga B ─< postulante_habilitado
         ├─< carga ─< carga_error
         ├─< huella
         ├─< resolucion ─< resolucion_cambio
         │        └─< reapertura ─< informe_cambio
         ├─< incidente
         └─< publicacion ── publicacion_envio

auditoria (todas las acciones)   aviso   sesion (BFF)   idempotencia
catálogos: institucion, establecimiento, ubigeo, profesion, grado_dificultad, clave_regla, hito_catalogo
```

---

## Roles y permisos

| Acción | Administrador funcional | Aprobador DIGEP | Institución ofertante | Auditor |
|---|---|---|---|---|
| Crear proceso, configurar, cargar oferta nacional y padrón, consolidar, marcar listo | Sí | No | No | No |
| Cargar plazas propias | No | No | Sí (solo su institución) | No |
| Aprobar o devolver la oferta; aprobar o rechazar el padrón | No (y nunca lo que cargó) | Sí, si no es autor | No | No |
| Registrar resolución y solicitar reapertura | Sí | No | No | No |
| Confirmar o rechazar reapertura | No | Sí, si no la solicitó | No | No |
| Restaurar tras un incidente; registrar resolución del incidente | No | Sí | No | No |
| Consultar auditoría, registro de archivos, resoluciones, reaperturas, informes e incidentes | Sí | Sí | No | Sí |
| Consultar el registro de sus propias cargas de oferta (para descargarlas, RN-039) | — | — | Sí (solo las suyas, filtradas en la consulta) | — |
| Ver el avance de carga por institución | Sí | No | No | No |
| Descargar archivo de oferta | Sí | Sí | Solo los suyos | Sí |
| Descargar archivo de padrón | No | Sí | No | Sí |
| Descargar documento de resolución | Sí | Sí | No | Sí |
| Recibir avisos de incidentes | Sí (los del auditor, desde 002) | Sí | No | Sí |

El rol `auditor` no puede ejecutar ningún método distinto de `GET`, salvo verificar las huellas, que
no cambia datos: si detecta una alteración, el incidente y el cambio de estado los registra el
usuario `sistema` (R-11, R-22). Cada descarga se audita (RN-041).

---

## Catálogos

Se cargan con `cmd/seed` y no se editan desde la aplicación en esta funcionalidad.

| Tabla | Campos | Notas |
|---|---|---|
| `institucion` | `id` (texto, p. ej. `MINSA`, `ESSALUD`, `DIRESA-AYACUCHO`), `nombre`, `nombre_normalizado`, `tipo` | Reconocida = existe aquí (RN-019) |
| `ubigeo` | `codigo` (6 dígitos), `departamento`, `provincia`, `distrito` y sus formas normalizadas | Coherencia de la ubicación (RN-019) |
| `establecimiento` | `codigo_renipress` (PK), `nombre`, `ubigeo`, `institucion_id` | Se identifica por código, no por nombre |
| `profesion` | `codigo`, `nombre`, `nombre_normalizado` | Lista general; el proceso elige cuáles admite (RN-006) |
| `grado_dificultad` | `codigo` (`GD-1` … `GD-5`) | |
| `clave_regla` | `clave`, `tipo_valor`, `obligatoria`, `descripcion` | Qué reglas puede y debe tener un proceso (R-04) |
| `hito_catalogo` | `codigo`, `nombre`, `etapa`, `orden`, `obligatorio` | Qué hitos puede y debe tener el cronograma (RN-048, R-04) |

Claves de regla iniciales:

| Clave | Tipo | Obligatoria | Valor 2026-II |
|---|---|---|---|
| `peso_evaluacion` | decimal 0–1 | Sí | 0,70 |
| `peso_promedio_ponderado` | decimal 0–1 | Sí | 0,30 |
| `decimales_puntaje` | entero | Sí | 4 |
| `bonificaciones` | lista | Sí (puede ser vacía) | vacía |
| `criterio_desempate` | lista ordenada | Sí | fecha y hora de inscripción |
| `numero_llamados` | entero ≥ 1 | Sí | 2 |
| `intentos_por_turno` | entero ≥ 1 | Sí | 3 |
| `tiempo_turno_segundos` | entero ≥ 10 | Sí | 30 |
| `fases` | lista ordenada de modalidades | Sí | remunerada, equivalente |
| `nota_minima`, `nota_maxima` | decimal | Sí | 0 y 20 |

Validación cruzada: `peso_evaluacion + peso_promedio_ponderado = 1`; `nota_minima < nota_maxima`.

---

## Proceso

| Campo | Tipo | Regla |
|---|---|---|
| `id` | uuid | |
| `anio` | smallint | |
| `periodo` | texto (`I`, `II`) | Único junto con `anio` (RN-001) |
| `estado` | enum | Ver transiciones |
| `estado_previo` | enum, nulo | Solo en `INTEGRIDAD_COMPROMETIDA`: a qué estado se vuelve |
| `version` | entero | Aumenta con cada cambio; control de concurrencia (R-09) |
| `creado_por`, `creado_en` | | |

**Transiciones** (esta funcionalidad, R-23):

```text
EN_PREPARACION ──marcar listo (RN-016)──▶ LISTO_PARA_CONVOCAR
LISTO_PARA_CONVOCAR ──reapertura confirmada (RN-030, RN-031)──▶ EN_CORRECCION
EN_CORRECCION ──marcar listo con cambios = alcance (RN-037)──▶ LISTO_PARA_CONVOCAR
EN_CORRECCION ──cancelar corrección (RN-051)──▶ LISTO_PARA_CONVOCAR
LISTO_PARA_CONVOCAR | EN_CORRECCION | (estados de 003–005) ──huella no coincide (RN-045)──▶ INTEGRIDAD_COMPROMETIDA
INTEGRIDAD_COMPROMETIDA ──restauración (RN-046) o resolución (RN-047)──▶ estado_previo
```

- En `LISTO_PARA_CONVOCAR` se rechaza toda carga o cambio y el intento se audita (RN-017).
- En `EN_CORRECCION` solo se aceptan cambios de los elementos del alcance (RN-032).
- En `INTEGRIDAD_COMPROMETIDA` se rechaza toda operación que cambie el proceso, salvo restaurar o
  registrar la resolución del incidente.
- Desde los estados que añadan 003 a 005 no hay transición a `EN_CORRECCION` (RN-033).

## Configuración

`configuracion_version`: `id`, `proceso_id`, `numero` (1, 2, …; único por proceso), `motivo`
(obligatorio desde la versión 2), `origen` (`NORMAL`, `CORRECCION`, `RESTAURACION`),
`reapertura_id` (nulo salvo en corrección), `creado_por`, `creado_en`. La vigente es la de número
mayor.

`regla_proceso`: `configuracion_version_id`, `clave` (→ `clave_regla`), `valor` (jsonb validado
según `tipo_valor`), `norma` (texto obligatorio, RN-003).

`hito_cronograma`: `configuracion_version_id`, `hito` (→ `hito_catalogo`), `inicio`, `fin`
(`inicio < fin`). Un hito aparece una sola vez por versión.

Hitos del catálogo (`db/seed/hitos_cronograma.csv`), tomados de las actividades del cronograma
externo del Proceso SERUMS 2026-II publicado por el Equipo Técnico Nacional SERUMS. Las fechas
las registra cada proceso; el catálogo solo fija qué hitos existen:

| Orden | Código | Etapa | Obligatorio |
|---|---|---|---|
| 1 | `CONVOCATORIA` | Convocatoria | Sí |
| 2 | `PUBLICACION_CRONOGRAMA` | Convocatoria | Sí |
| 3 | `PUBLICACION_INSTRUCTIVO` | Convocatoria | Sí |
| 4 | `PUBLICACION_OFERTA` | Convocatoria | Sí |
| 5 | `INSCRIPCION` | Inscripción | Sí |
| 6 | `REVISION_INSCRIPCIONES` | Inscripción | Sí |
| 7 | `PUBLICACION_APTOS_OBSERVADOS` | Inscripción | Sí |
| 8 | `SUBSANACION_OBSERVACIONES` | Inscripción | Sí |
| 9 | `PUBLICACION_APTOS_NO_APTOS` | Inscripción | Sí |
| 10 | `PUBLICACION_APTOS_REMUNERADA` | Adjudicación remunerada | Si `fases` incluye `REMUNERADA` |
| 11 | `PUBLICACION_PROGRAMA_REMUNERADA` | Adjudicación remunerada | Si `fases` incluye `REMUNERADA` |
| 12 | `ADJUDICACION_REMUNERADA` | Adjudicación remunerada | Si `fases` incluye `REMUNERADA` |
| 13 | `PUBLICACION_ADJUDICADOS_REMUNERADA` | Adjudicación remunerada | Si `fases` incluye `REMUNERADA` |
| 14 | `PUBLICACION_APTOS_EQUIVALENTE` | Adjudicación equivalente | Si `fases` incluye `EQUIVALENTE` |
| 15 | `PUBLICACION_PROGRAMA_EQUIVALENTE` | Adjudicación equivalente | Si `fases` incluye `EQUIVALENTE` |
| 16 | `ADJUDICACION_EQUIVALENTE` | Adjudicación equivalente | Si `fases` incluye `EQUIVALENTE` |
| 17 | `PUBLICACION_ADJUDICADOS_EQUIVALENTE` | Adjudicación equivalente | Si `fases` incluye `EQUIVALENTE` |
| 18 | `INICIO_SERUMS` | Inicio e inducción | No |
| 19 | `PRESENTACION_DOCUMENTOS` | Inicio e inducción | No |
| 20 | `INDUCCION_INSTITUCIONES` | Inicio e inducción | No |
| 21 | `INDUCCION_SECTOR_EDUCACION` | Inicio e inducción | No |
| 22 | `INDUCCION_NACIONAL` | Inicio e inducción | No |
| 23 | `INDUCCION_REGIONAL` | Inicio e inducción | No |
| 24 | `DESPLAZAMIENTO` | Inicio e inducción | No |
| 25 | `INDUCCION_REDES` | Inicio e inducción | No |
| 26 | `INICIO_ACTIVIDADES` | Inicio e inducción | No |

Las funcionalidades siguientes usan estos hitos: la 003 abre y cierra la inscripción y la
subsanación con `INSCRIPCION` y `SUBSANACION_OBSERVACIONES`, y la 004 programa las sesiones con
`ADJUDICACION_REMUNERADA` y `ADJUDICACION_EQUIVALENTE`.

`profesiones_admitidas`: regla de tipo lista con códigos de `profesion`.

**Configuración completa** = todas las claves obligatorias presentes, cada una con norma, al menos
una profesión admitida y cronograma con todos los hitos obligatorios (los de una fase de
adjudicación solo si esa fase está en `fases`).

## Oferta

`oferta_version`:

| Campo | Tipo | Regla |
|---|---|---|
| `id` | uuid | |
| `proceso_id` | uuid | |
| `numero` | entero | Único por proceso y ámbito |
| `ambito` | texto | `NACIONAL` o el `institucion_id` de una carga parcial (historia 6) |
| `estado` | enum | Ver transiciones |
| `origen` | enum | `NORMAL`, `CORRECCION`, `RESTAURACION` |
| `reapertura_id` | uuid, nulo | Solo en corrección |
| `carga_id` | uuid | Carga que la originó (nula si es consolidación o restauración) |
| `creado_por`, `creado_en` | | Autor = quien cargó o consolidó |
| `aprobado_por`, `aprobado_en`, `resolucion` | | Obligatorios al aprobar (RN-009); `aprobado_por ≠ creado_por` (RN-010) |
| `observaciones` | texto | Obligatorio al devolver |

**Transiciones** (solo ámbito `NACIONAL`; las parciales quedan `BORRADOR` hasta consolidarse):

```text
BORRADOR ──aprobar──▶ APROBADA
BORRADOR ──devolver──▶ DEVUELTA
BORRADOR | DEVUELTA | APROBADA ──nueva carga o consolidación──▶ REEMPLAZADA
```

Solo hay una versión `NACIONAL` no reemplazada por proceso. Aprobar exige que sea esa versión
(Edge Case "aprobación de una versión reemplazada").

`plaza`:

| Campo | Regla |
|---|---|
| `oferta_version_id`, `fila_origen` | |
| `institucion_id` | → `institucion` (RN-008) |
| `codigo_renipress` | → `establecimiento`; su `ubigeo` coincide con el de la fila (RN-019) |
| `ubigeo` | |
| `profesion_codigo` | Admitida en la configuración vigente (RN-006) |
| `modalidad` | `REMUNERADA` o `EQUIVALENTE` (RN-007) |
| `grado_dificultad` | → `grado_dificultad` |
| `cantidad` | entero > 0 |

Único por versión: (`codigo_renipress`, `profesion_codigo`, `modalidad`) (RN-021). Esa terna es
también la clave de una plaza en el alcance de una resolución.

## Padrón (doble carga, R-17)

`padron_version`:

| Campo | Tipo | Regla |
|---|---|---|
| `id`, `proceso_id`, `numero` | | `numero` único por proceso |
| `estado` | enum | Ver transiciones |
| `origen`, `reapertura_id` | | Igual que en la oferta |
| `carga_a_id` | uuid | Primera carga aceptada |
| `carga_b_id` | uuid, nulo | Segunda carga aceptada; su autor ≠ autor de A (RN-025) |
| `coinciden` | boolean, nulo | Resultado de la comparación (RN-026) |
| `decidido_por`, `decidido_en` | | Aprobador; ≠ autores de A y B (RN-027). En una restauración, el Aprobador que la ordenó |
| `motivo_rechazo` | texto | Obligatorio al rechazar (RN-028) |

Restricción: una versión `APROBADO` exige `carga_b_id` no nulo y `coinciden = true`, salvo si
`origen = RESTAURACION`, en cuyo caso basta `carga_a_id` (la carga técnica de la restauración,
RN-046).

**Transiciones**:

```text
(primera carga aceptada) ──▶ ESPERANDO_SEGUNDA_CARGA
ESPERANDO_SEGUNDA_CARGA ──segunda carga aceptada de otra persona──▶ PENDIENTE_APROBACION
PENDIENTE_APROBACION ──aprobar (solo si coinciden)──▶ APROBADO
PENDIENTE_APROBACION ──rechazar con motivo──▶ NO_APROBADO
APROBADO ──nuevo padrón aprobado (en corrección o restauración)──▶ REEMPLAZADO
```

Solo puede haber una versión en `ESPERANDO_SEGUNDA_CARGA` o `PENDIENTE_APROBACION` por proceso;
mientras exista una `PENDIENTE_APROBACION` se rechazan cargas nuevas (`PADRON_EN_REVISION`). La
versión vigente es la última `APROBADO` (RN-016).

`postulante_habilitado`:

| Campo | Regla |
|---|---|
| `carga_id`, `fila_origen` | Cada carga guarda sus propios registros |
| `tipo_documento` | `DNI` (8 dígitos) o `CE` (9 a 12 caracteres alfanuméricos) |
| `numero_documento` | Formato según el tipo (RN-022) |
| `apellido_paterno`, `apellido_materno`, `nombres` | `nombres` y al menos un apellido obligatorios |
| `profesion_codigo` | Admitida en la configuración vigente |
| `nota` | numeric(6,4), dentro de [`nota_minima`, `nota_maxima`] |
| `nacio_en_extranjero` | boolean obligatorio (RN-013) |

Único por carga: (`numero_documento`, `profesion_codigo`) (RN-023); esa pareja es también la
clave de un postulante en el alcance de una resolución. Los registros oficiales de una versión
`APROBADO` son los de su carga A. No hay columnas de salud ni de discapacidad (RN-018), y la API no
ofrece ninguna operación para modificar `nota` (RN-012).

`comparacion_diferencia`: `padron_version_id`, `numero_documento`, `profesion_codigo`, `tipo`
(`SOLO_EN_A`, `SOLO_EN_B`, `VALORES_DISTINTOS`), `campos` (lista de campos que difieren). Solo se
llena si las huellas canónicas de A y B difieren (R-17).

## Cargas y registro de archivos (R-18)

`carga`:

| Campo | Notas |
|---|---|
| `id`, `proceso_id` | |
| `tipo` | `OFERTA` o `PADRON` |
| `origen` | `ARCHIVO` (subida de una persona) o `RESTAURACION` (carga técnica de una restauración, autor `sistema`, insertada directamente como `APROBADA`) |
| `institucion_id` | Solo en cargas parciales de una institución |
| `reapertura_id` | Si se hizo durante una corrección |
| `incidente_id` | Solo en cargas de restauración |
| `nombre_archivo`, `formato` (`XLSX`/`CSV`), `tamano_bytes` | |
| `sha256_archivo` | Calculado al recibir |
| `sha256_declarado` | Opcional; si existe y difiere, la carga se rechaza (R-14) |
| `analisis_antivirus` | `LIMPIO`, `INFECTADO` o `PENDIENTE` (R-07, FR-083); solo `LIMPIO` se descarga |
| `contenido` | bytea, archivo original (R-06), cifrada (R-24); nulo si superó el tamaño máximo o si es una carga de restauración |
| `estado` | `RECHAZADA`, `CON_ERRORES`, `ACEPTADA`, `APROBADA`, `NO_APROBADA` (RN-029) |
| `motivo_estado` | Código del rechazo o "reemplazada" |
| `filas_totales`, `filas_con_error` | |
| `subido_por`, `subido_en` | |

`estado` solo avanza de `ACEPTADA` a `APROBADA` o `NO_APROBADA`; ningún otro campo cambia
después de insertada la fila (disparador). El estado se decide antes de insertar: los controles del
proceso y del autor se hacen primero, y un rechazo se registra en una transacción propia que se
confirma aunque la operación no prospere (R-18).

`carga_error`: `carga_id`, `fila` (nula si el error es del archivo completo), `columna`, `valor`
(recortado a 200 caracteres), `codigo_motivo`, `motivo` (texto en español para el usuario).

Códigos de motivo: `FORMATO_INVALIDO`, `ARCHIVO_DEMASIADO_GRANDE`, `COLUMNAS_INCORRECTAS`,
`ARCHIVO_VACIO`, `ARCHIVO_INFECTADO`, `PROCESO_DISTINTO`, `HASH_NO_COINCIDE`, `CAMPO_VACIO`, `INSTITUCION_DESCONOCIDA`,
`INSTITUCION_AJENA`, `ESTABLECIMIENTO_INEXISTENTE`, `UBICACION_INCOHERENTE`,
`PROFESION_NO_ADMITIDA`, `MODALIDAD_INVALIDA`, `GRADO_INVALIDO`, `CANTIDAD_NO_POSITIVA`,
`DUPLICADO`, `DOCUMENTO_INVALIDO`, `NOTA_FUERA_DE_RANGO`, `VALOR_NO_BOOLEANO`.

## Huella de integridad

`huella`: `proceso_id`, `cierre` (1 = cierre inicial, 2… = cierres tras corrección o
restauración), `elemento` (`CONFIGURACION`, `OFERTA`, `PADRON`), `version_id`, `algoritmo`
(`SHA-256`), `valor` (hex), `snapshot` (bytea, forma canónica comprimida con gzip, cifrada; R-12,
R-24), `reapertura_id` (nulo en el cierre inicial; RN-035), `incidente_id` (solo en el cierre que
registra una restauración, RN-046), `calculada_en`, `calculada_por`. Solo inserción; las de cierres
anteriores se conservan. La verificación compara siempre contra el último cierre.

**Forma canónica** (R-12): una línea por registro con los campos en el orden de la tabla,
separados por `|`, texto en NFC, decimales con punto y sin ceros sobrantes, booleanos `true`/`false`;
líneas ordenadas por su clave única y terminadas en `\n`; la huella es el SHA-256 del texto UTF-8
completo.

| Elemento | Campos y orden | Orden de líneas |
|---|---|---|
| Configuración | `clave`, `valor` (JSON canónico), `norma`; luego `hito`, `inicio`, `fin` | por `clave`, luego por `hito` |
| Oferta | `institucion_id`, `codigo_renipress`, `ubigeo`, `profesion_codigo`, `modalidad`, `grado_dificultad`, `cantidad` | por `codigo_renipress`, `profesion_codigo`, `modalidad` |
| Padrón | `tipo_documento`, `numero_documento`, `apellido_paterno`, `apellido_materno`, `nombres`, `profesion_codigo`, `nota`, `nacio_en_extranjero` | por `numero_documento`, `profesion_codigo` |

La misma forma canónica sirve para comparar las dos cargas del padrón (R-17).

## Corrección por resolución (R-19)

`resolucion`:

| Campo | Regla |
|---|---|
| `id`, `proceso_id` | |
| `numero` | Único en el sistema, p. ej. `RD N.º 045-2026-DIGEP/MINSA` |
| `fecha`, `tipo` (`RECTIFICACION`, `MODIFICACION`), `motivo` | Obligatorios (RN-030) |
| `documento`, `documento_nombre`, `documento_sha256` | PDF ≤ 10 MB, `documento` cifrada (R-24); la huella se calcula al registrar sobre el PDF en claro (RN-038) |
| `registrada_por`, `registrada_en` | Administrador funcional |

`resolucion_cambio` (el alcance, RN-036): `resolucion_id`, `elemento` (`CONFIGURACION`, `OFERTA`,
`PADRON`), `clave` (texto; ver claves por elemento abajo), `accion` (`AGREGAR`, `MODIFICAR`,
`RETIRAR`). Único (`resolucion_id`, `elemento`, `clave`). Al menos un cambio por resolución.

| Elemento | Clave |
|---|---|
| Configuración | `regla:<clave>` o `hito:<hito>` |
| Oferta | `<codigo_renipress>\|<profesion_codigo>\|<modalidad>` |
| Padrón | `<numero_documento>\|<profesion_codigo>` |

Un disparador impide modificar `resolucion` y `resolucion_cambio` una vez que la resolución tiene
una reapertura `CONFIRMADA` o `CERRADA` (RN-038).

`reapertura`:

| Campo | Regla |
|---|---|
| `id`, `proceso_id`, `resolucion_id` | Único parcial: una sola reapertura no `RECHAZADA` por resolución (RN-034) |
| `estado` | `SOLICITADA`, `CONFIRMADA`, `RECHAZADA`, `CERRADA` |
| `solicitada_por`, `solicitada_en` | Administrador funcional |
| `decidida_por`, `decidida_en` | Aprobador DIGEP; ≠ `solicitada_por` (RN-031) |
| `motivo_rechazo` | Obligatorio al rechazar |
| `cerrada_en` | Al volver a `LISTO_PARA_CONVOCAR` |

```text
SOLICITADA ──confirmar──▶ CONFIRMADA ──cierre con cambios = alcance──▶ CERRADA
SOLICITADA ──rechazar──▶ RECHAZADA
CONFIRMADA ──cancelar (RN-051)──▶ CANCELADA
```

Solo se solicita con el proceso en `LISTO_PARA_CONVOCAR` (RN-033). **Elementos desbloqueados** =
los que tienen al menos un cambio en el alcance (RN-032).

`informe_cambio`: `reapertura_id`, `elemento`, `clave`, `accion`, `campos` (lista de campos
modificados), `valor_anterior` (jsonb), `valor_nuevo` (jsonb), `en_alcance` (boolean). Se guarda al
cerrar la corrección (FR-062). Para el padrón, la API muestra el documento enmascarado al
Administrador funcional y completo al Aprobador y al Auditor.

## Publicación de huellas (R-21)

`publicacion` (solo inserción):

| Campo | Regla |
|---|---|
| `proceso_id`, `secuencia` | Secuencia 1, 2, … por proceso; PK compuesta |
| `tipo` | `CIERRE`, `CORRECCION`, `INCIDENTE`, `INCIDENTE_RESUELTO` |
| `contenido` | jsonb: la fila pública exacta (formato en `contracts/pagina-publica-huellas.md`) |
| `contenido_txt` | La misma fila en JSON canónico, byte a byte como se publica y se firma |
| `hash_anterior`, `hash` | SHA-256 de la fila anterior del proceso y de esta |
| `firma` | Ed25519 en base64 sobre el JSON canónico |
| `creada_en` | |

`publicacion_envio`: `proceso_id`, `secuencia`, `intento`, `resultado` (`OK`, `ERROR`),
`commit_sha`, `detalle`, `ocurrido_en`. Una fila se considera publicada cuando tiene un envío `OK`.

## Incidentes de integridad (R-22)

`incidente`:

| Campo | Regla |
|---|---|
| `id`, `proceso_id` | |
| `detectado_en`, `origen` | `PERIODICA`, `PASO:<nombre del paso>`, `MANUAL` |
| `elementos` | Elementos cuya huella no coincide |
| `estado_proceso_previo` | Estado al que vuelve el proceso |
| `hay_adjudicaciones` | boolean, según la interfaz `Adjudicaciones` |
| `evidencia` | bytea, forma canónica comprimida de lo encontrado, cifrada (R-24) |
| `informe_impacto` | jsonb: registros alterados y, si las hay, adjudicaciones que dependen de ellos |
| `estado` | `ABIERTO`, `RESTAURADO`, `ESPERANDO_RESOLUCION`, `RESUELTO` |
| `fuente_restauracion` | `SNAPSHOT`, `ARCHIVO_ORIGINAL` o nulo |
| `restaurado_por`, `restaurado_en` | Aprobador que ordenó restaurar y cuándo (FR-080) |
| `resolucion_numero`, `resolucion_descripcion`, `resuelto_por`, `resuelto_en` | Al cerrar el incidente |

```text
ABIERTO ──restaurar (sin adjudicaciones, hay fuente válida)──▶ RESTAURADO
ABIERTO ──sin fuente válida o con adjudicaciones──▶ ESPERANDO_RESOLUCION
RESTAURADO | ESPERANDO_RESOLUCION ──registrar resolución──▶ RESUELTO
```

`aviso`: `id`, `rol_destino` (`aprobador_digep`, `auditor`), `proceso_id`, `incidente_id`, `texto`,
`creado_en`. `aviso_lectura`: `aviso_id`, `usuario`, `leido_en`.

## Auditoría

`auditoria`: `id` (secuencia), `ocurrido_en`, `usuario`, `rol`, `ip`, `accion` (p. ej.
`OFERTA_APROBAR`, `PADRON_RECHAZAR`, `ARCHIVO_DESCARGAR`, `REAPERTURA_CONFIRMAR`,
`INCIDENTE_DETECTAR`), `elemento_tipo`, `elemento_id`, `resultado` (`PERMITIDO`/`RECHAZADO`),
`detalle` (jsonb, sin datos personales del padrón), `hash_anterior`, `hash`.

`hash` = SHA-256 de (`hash_anterior` + campos de la entrada en forma canónica). Solo inserción: sin
permisos de `UPDATE`/`DELETE` y con un disparador que los rechaza (R-10). Las acciones del
verificador periódico se registran con el usuario `sistema`.

## Soporte técnico

- `sesion`: `id` (aleatorio de 256 bits, guardado como hash), `usuario`, `roles`,
  `institucion_id`, tokens cifrados, `creada_en`, `expira_en` (R-02).
- `idempotencia`: `clave`, `usuario`, `operacion`, `respuesta`, `creada_en`; se conserva 24 h
  (R-09).

## Trazabilidad con la especificación

| Regla | Dónde se garantiza |
|---|---|
| RN-001 | Único (`anio`, `periodo`) |
| RN-002, RN-003 | `regla_proceso` con `clave_regla` y `norma` obligatoria |
| RN-048 | `hito_cronograma` con `hito_catalogo`; completitud según `obligatorio` y `fases` |
| RN-006, RN-019, RN-021 | Validación de la carga y único en `plaza` |
| RN-009, RN-010 | Transición a `APROBADA` con `resolucion` y `aprobado_por ≠ creado_por` |
| RN-011, RN-012, RN-013, RN-018 | `postulante_habilitado` sin operación de edición |
| RN-014 | Una transacción por carga (R-05) |
| RN-015 | Versiones numeradas; sin borrado |
| RN-016, RN-017 | Transición a `LISTO_PARA_CONVOCAR` (padrón `APROBADO`) y `huella` |
| RN-020 | Columnas normalizadas en catálogos (R-13) |
| RN-022, RN-023 | Validación de la carga y único en `postulante_habilitado` |
| RN-024 | Lectura segura (R-07) |
| RN-025 a RN-028 | `padron_version` con `carga_a_id`, `carga_b_id`, `coinciden` y sus transiciones (R-17) |
| RN-029 | `carga.estado` para todo intento; `contenido` conservado (R-18) |
| RN-030, RN-034 | `resolucion` obligatoria; único parcial en `reapertura.resolucion_id` |
| RN-031 | `decidida_por ≠ solicitada_por` |
| RN-032 | Elementos desbloqueados según `resolucion_cambio` |
| RN-033 | Solo desde `LISTO_PARA_CONVOCAR` (R-23) |
| RN-035 | `huella.cierre` y `huella.reapertura_id`; solo inserción |
| RN-036 | `resolucion_cambio` con clave y acción |
| RN-037 | Comparación al cerrar contra `resolucion_cambio`; `informe_cambio` |
| RN-038 | `documento_sha256` y disparador de inmutabilidad |
| RN-039, RN-040 | Matriz de permisos; `auditor` solo `GET` (R-11) |
| RN-041 | Acción `ARCHIVO_DESCARGAR` en `auditoria` |
| RN-042, RN-043 | `publicacion` encadenada y firmada; envío al repositorio público (R-21) |
| RN-044 | `integridad.VerificarAntesDe` y verificador periódico (R-22) |
| RN-045 | Transición a `INTEGRIDAD_COMPROMETIDA`, `incidente` y `aviso` |
| RN-046 | Restauración desde `huella.snapshot` o `carga.contenido` con `origen = RESTAURACION`, carga técnica y cierre nuevo de `huella` con `incidente_id` |
| RN-047 | `incidente.hay_adjudicaciones`, `informe_impacto` y `ESPERANDO_RESOLUCION` |
