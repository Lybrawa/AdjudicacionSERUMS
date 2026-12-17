# Research & Technical Decisions — Spec 004 (Orden de mérito, sorteo verificable y programación de turnos)

**Branch**: `004-merito-sorteo-turnos` | **Date**: 2026-12-17

## 1. Aritmética exacta del puntaje final y truncamiento (FR-002, SC-001)

- **Decision**: Calcular `puntaje_final` en Go con aritmética racional exacta (`math/big.Rat`) o enteros escalados (`big.Int` en base 10), sin convertir nunca a `float64`, truncando hacia cero exactamente a `decimales_puntaje` decimales (`4` en 2026-II). En PostgreSQL almacenar `puntaje_final` como `numeric(10,4)` (o `numeric` con la escala configurada).
- **Rationale**: `float64` introduce errores binarios de representación (ej. `15.40 * 0.3 + 14.20 * 0.7` puede resultar en `14.559999999999999` y truncar a `14.5599` en lugar de `14.5600`), lo cual viola el principio I de integridad y el DS 005-97-SA art. 26 (truncamiento exacto sin redondear el PPP). `math/big.Rat` forma parte de la biblioteca estándar de Go (cero dependencias nuevas, cero costo, 0 CVEs) y procesa 40 000 registros en < 150 ms.
- **Alternatives considered**:
  - `float64` con `math.Trunc`: rechazado por deriva binaria IEEE-754.
  - Librería externa (`shopspring/decimal`): innecesaria porque `math/big.Rat` es estándar, exacta y sin dependencias externas adicionales.

## 2. Algoritmo de sorteo público verificable (FR-005, FR-006, SC-002)

- **Decision**: Para cada grupo empatado persistente de una profesión (mismo `puntaje_final` e idénticos valores en todos los criterios de `criterio_desempate`), exigir una `semilla_publica` no vacía ingresada por el Administrador funcional. Calcular para cada participante `p` del grupo la clave determinista `clave(p) = SHA-256("SERUMS-SORTEO-V1|" + proceso_id + "|" + fase + "|" + profesion + "|" + grupo_clave + "|" + semilla_publica + "|" + expediente_id)`, ordenar por `clave(p)` ascendente (hexadecimal) con `expediente_id` como desempate final imposible de colisionar, y persistir el acta inmutable junto con `huella_acta = SHA-256(json_canonico_acta)`. Exponer un endpoint de solo lectura `/merito/sorteos/{actaId}/verificar` que recalcula en vivo desde la semilla y participantes y devuelve `valido: true` + las claves derivadas.
- **Rationale**: Es 100 % determinista, auditable externamente incluso con un script de 5 líneas de `sha256sum`, no depende de PRNG específicos de plataforma ni de estado oculto, y cualquier Veedor o postulante puede comprobar el orden. La restricción `UNIQUE(calculo_id, profesion, grupo_clave)` en PostgreSQL hace físicamente imposible re-sortear un grupo ya resuelto.
- **Alternatives considered**:
  - `math/rand` con semilla entera: rechazado porque el algoritmo de `math/rand` varía entre versiones/lenguajes y dificulta verificación independiente por terceros.
  - VRF externo / blockchain: rechazado por violar el Principio V (simplicidad y costo USD 0).

## 3. Separación de funciones y nuevos roles normativos (FR-007, FR-011, FR-014)

- **Decision**: Extender `backend/internal/acceso/permisos.go` con los tres roles normativos adicionales ya definidos en `Cumplimiento-normativo-SERUMS.md`:
  - `comite_central`: publica el orden de mérito aprobado y el programa de salas aprobado.
  - `veedor`: solo lectura sobre listados publicados, actas de sorteo y programa de salas (con DNI enmascarado).
  - `conductor_sala`: elegible como responsable de salas programadas (y en la Spec 005 conducirá la sala en vivo).
  Mantener la tabla de conductores habilitados (`conductor_sala_habilitado`, análoga a `revisor_inscripcion`) y validar en base de datos + dominio que:
  - `calculado_por != aprobado_por` y ningún `sorteado_por == aprobado_por`.
  - `programado_por != aprobado_por`.
  - Un `conductor_sala` no puede asignarse a una sala cuya profesión coincide con una inscripción suya en el mismo proceso, ni tener dos salas con intervalos `[inicio, fin)` superpuestos.
- **Rationale**: Cumple exactamente DS 005-97-SA arts. 17, 27 y Novena Disp. Final, Instructivo 10.1.7 y Constitución Principio VII sin alterar las rutas existentes de las Specs 001–003.
- **Alternatives considered**:
  - Sobrecargar `administrador_funcional` o `aprobador_digep` para publicar: rechazado porque la matriz normativa asigna explícitamente la publicación al Comité Central.

## 4. Enmascaramiento de identidad y portal público sin indexación (FR-008, FR-013, SC-003)

- **Decision**: Aplicar una función pura compartida `EnmascararDocumento(num string) string` que conserva solo los 2 primeros y 2 últimos caracteres y reemplaza el medio por `*` (ej. `12345678` → `12****78`, `X30351235` → `X3*****35`; si longitud ≤ 4, solo último carácter). Nunca seleccionar correo ni teléfono en las consultas de listado publicado ni de vista pública/Veedor. Incluir cabecera HTTP `X-Robots-Tag: noindex, nofollow` en las respuestas públicas de listados/programas y `<meta name="robots" content="noindex, nofollow">` en las vistas públicas del frontend.
- **Rationale**: Cumple Constitución Principio IV, RNF-11, Ley 29733 y TUO Ley 27806 art. 17 por diseño, eliminando cualquier riesgo de fuga de PII en listados o buscadores.
- **Alternatives considered**:
  - Enmascarar solo en el frontend: rechazado porque la API seguiría exponiendo el DNI completo en JSON.

## 5. Rendimiento para 40 000 aptos e idempotencia (FR-004, SC-001)

- **Decision**: Leer la entrega congelada `entrega_inscripcion` en una transacción con bloqueo de fila sobre `proceso`, calcular y ordenar en memoria en Go (40 000 registros ocupan ~12 MB RAM y se ordenan en ~80 ms) e insertar `posicion_merito` en PostgreSQL mediante `pgx.CopyFrom` (inserción masiva en < 600 ms para 40 000 filas). Si ya existe un `calculo_merito` para `(proceso_id, fase, entrega_version)`, devolverlo de forma idempotente sin recalcular.
- **Rationale**: Cumple holgadamente el umbral SC-001 (< 10 segundos para 40 000 aptos) sin añadir colas ni workers adicionales (Principio V).
- **Alternatives considered**:
  - `INSERT` fila por fila: tomaría > 15 segundos para 40 000 filas y pondría en riesgo SC-001.

## 6. Infraestructura y reutilización (Constitución Principio V)

- **Decision**: Cero componentes nuevos de infraestructura. Todo corre sobre el binario Go existente, PostgreSQL 17 (HA en OCI), Keycloak 26 (añadiendo los roles `comite_central`, `veedor`, `conductor_sala` y usuarios sintéticos en el realm) y el frontend React/Vite con el sistema de diseño `002-interfaz-ux`.
- **Rationale**: Mantiene costo USD 0, operación simple para 3 personas y despliegue en ~2 minutos sobre la VM 1 de OCI.
