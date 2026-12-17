# Tasks — Inscripción y revisión documental SERUMS

Implementar un recorrido con expedientes sintéticos y desplegar la prueba de concepto. El objetivo operativo solicitado es el 16 de diciembre de 2026 a las 20:00 (Bogotá). Mantener registro de la URL entregada, la versión desplegada y las verificaciones realizadas. Las dependencias del despliegue se preparan en paralelo con el recorrido.

**Entrada** [Spec](spec.md), [plan](plan.md), [modelo](data-model.md), [contrato](contracts/api.openapi.yaml) y [guía](quickstart.md).

## Fase 1 · Preparación

- [x] T001 [P] Validar las imágenes de API y web, el proxy y la configuración de despliegue en backend/Dockerfile, frontend/Dockerfile, frontend/nginx/default.conf.template y deploy/docker-compose.app.yml.

**Evidencia T001.** `docker compose -f deploy/docker-compose.app.yml config --quiet` (exit 0); builds `serums-api:t001` (`serums-api`, `serums-migrate`, `serums-seed` bajo UID `65532:65532`) y `serums-web:t001` (`tsc -b && vite build`, `nginx:1.27-alpine` con expansión `envsubst` de `SERUMS_API_ORIGIN`, `nginx -t` OK y HTTP 200 en `/` y `/inscripcion`).
- [ ] T002 [P] Provisionar las VMs en tres cuentas OCI, habilitar el canal privado entre nodos y comprobar el acceso a las redes y máquinas de prueba de deploy/.
- [ ] T003 [P] Preparar buckets privados con cuotas controladas en R2 y B2 y credenciales con alcance por bucket para el adaptador en backend/internal/inscripcion/.

## Fase 2 · Fundamentos

- [x] T004 Escribir pruebas de autorización de roles, pertenencia y ausencia de escalada hacia la 001 en backend/internal/acceso/permisos_003_test.go. Añadir postulante y revisor, permisos separados y usuarios sintéticos en backend/internal/acceso/permisos.go y deploy/keycloak/realm-dev.json.
- [x] T005 Escribir pruebas de restricciones, aislamiento por proceso e idempotencia en backend/tests/integration/inscripcion_test.go. Crear migraciones aditivas para identidad sintética, apertura, expedientes, documentos, cargos, comprobaciones, asignaciones, dictámenes, trabajos y entrega en backend/db/migrations/ (00014 a 00020).
- [x] T006 Conectar el módulo con los puertos de autenticación, auditoría, reloj y base de datos en backend/internal/composicion/composicion.go.

## Fase 3 · US1, gestionar la apertura

**Prueba independiente** Un proceso íntegro abre dentro de plazo. Una huella inválida o un cronograma sin margen impide la apertura.

- [x] T007 [US1] Cubrir límites de fecha, huellas y veto de reapertura antes de escribir el caso de uso en backend/internal/inscripcion/casosdeuso/apertura_test.go.
- [x] T008 [US1] Implementar apertura en backend/internal/inscripcion/casosdeuso/apertura.go, bloquear reapertura desde backend/internal/correccion/ y exponer la operación en backend/internal/httpapi/inscripcion.go y frontend/src/features/inscripcion/Apertura.tsx.

**Evidencia de apertura.** Pruebas de cronograma y huellas en backend/internal/inscripcion/, prueba de persistencia y veto con PostgreSQL real en backend/internal/inscripcion/postgres/apertura_test.go, y confirmación y estado persistido de la interfaz en frontend/tests/unit/inscripcion.test.tsx.

## Fase 4 · US2, inscribirse y obtener el cargo

**Prueba independiente** Un postulante del padrón adjunta dos PDF sintéticos, autoriza el correo y obtiene un solo cargo frente a reintentos.

- [x] T009 [US2] Cubrir identidad, profesión única, fechas, validaciones y doble copia con fallos y reintentos en backend/internal/inscripcion/casosdeuso/recepcion_test.go y backend/tests/integration/inscripcion_test.go.
- [ ] T010 [US2] Implementar perfil del padrón, borrador, contacto y pruebas de documentos PDF mediante antivirus, almacenamiento cifrado R2/B2 y tope de 1 MB decimal por PDF en el perfil de demostración. Usar backend/internal/inscripcion/ y backend/internal/antivirus/.
- [x] T011 [US2] Persistir consentimiento independiente, cargo inmutable con firma académica, asociación a ambas copias y trabajo de verificación en una transacción. Resolver intentos simultáneos por persona y proceso en backend/internal/inscripcion/postgres/documentos.go.
- [x] T012 [US2] Exponer perfil, borrador, adjuntos, confirmación y cargo en backend/internal/httpapi/documentos_inscripcion.go y backend/internal/httpapi/borrador_inscripcion.go y conectar el recorrido en frontend/src/features/inscripcion/ y frontend/src/app/rutas.tsx.

**Avance parcial de US2.** Perfil, borrador, carga de PDF, autorización, cargo firmado y adaptador S3 SigV4 para R2/B2 (`backend/internal/inscripcion/documental/almacen_s3.go`, cableado en `backend/cmd/api/inscripcion.go` y `backend/.env.example`) verificados con pruebas unitarias, S3 mock e integración en PostgreSQL. T010 queda abierta solo hasta validar con los buckets reales de T003. El simulador local procesa las verificaciones pendientes cuando se habilita.
## Fase 5 · US3, revisar y observar

**Prueba independiente** Los expedientes se asignan automáticamente, el Revisor registra observaciones y las cuentas sin asignación carecen de acceso.

- [x] T013 [US3] Escribir pruebas de reparto, reasignación, acceso y dictámenes con verificaciones pendientes en backend/internal/inscripcion/casosdeuso/revision_test.go.
- [x] T014 [US3] Implementar asignación, reasignación motivada, consulta de PDF y revisión documental en backend/internal/inscripcion/ y backend/internal/httpapi/inscripcion.go. Conectar la bandeja en frontend/src/features/inscripcion/Revision.tsx.

**Evidencia de revisión.** PostgreSQL verifica reparto 4–3–3, reintentos de asignación, pérdida de acceso tras reasignar, descarga desde la réplica, control de versiones y publicación de observaciones. La bandeja y la devolución tienen una prueba de interfaz. La prueba del dictamen en PostgreSQL verifica el bloqueo con consultas pendientes, el control de versión, el PPP acreditado, el impedimento confirmado y la inmutabilidad del resultado.
## Fase 6 · US4, subsanar

**Prueba independiente** Se acepta un único envío conjunto en la ventana común y se conserva el cargo inicial.

- [x] T015 [US4] Probar envíos incompletos, límites de la ventana y reintentos en backend/internal/inscripcion/casosdeuso/subsanacion_test.go.
- [x] T016 [US4] Implementar la confirmación conjunta con una copia en cada proveedor, constancia separada y revisión final en backend/internal/inscripcion/ y frontend/src/features/inscripcion/Subsanacion.tsx.

## Fase 7 · US5, cerrar y entregar

**Prueba independiente** Un pendiente impide cerrar. Tras conciliar se obtiene una entrega estable de aptos sin incluir archivos ni contacto.

- [x] T017 [US5] Probar igualdad de totales, estabilidad de versión y reserva por consulta externa pendiente en backend/internal/inscripcion/casosdeuso/cierre_test.go.
- [x] T018 [US5] Implementar cierre, conciliación y exportación interna sin cálculo de mérito en backend/internal/inscripcion/ y frontend/src/features/inscripcion/Cierre.tsx.

**Evidencia local de US4 y US5.** La prueba `TestPDFDosCopiasYCargoUnico` continúa en `backend/internal/inscripcion/postgres/subsanacion_test.go`. Comprueba la ventana de subsanación, avance parcial, confirmación repetida, constancia, revisión final, avisos simulados, bloqueo del cierre y entrega estable. Las dos copias son directorios cifrados locales. La validación con proveedores reales queda en T003 y T010.

## Fase final · Verificación y despliegue

- [ ] T019 [P] Ejecutar reglas de diseño, accesibilidad, contratos y regresiones de 001/002 desde .github/workflows/ci.yml, frontend/tests/ y backend/tests/.

**Avance T019.** `npm run verificar:diseno` (52 CSS sin amarillo/ámbar, stylelint y eslint OK), `npm run test:cobertura` (46/46 archivos, 315/315 pruebas en verde; `features/inscripcion` en 91,95 % y todas las carpetas ≥ 90 %) y `go test -count=1 -p 1 -coverpkg=./internal/... -coverprofile=total.cover.out ./...` + `go run ./scripts total.cover.out` (**42/42 paquetes ≥ 90 %**, total **94,5 %**, `cov_exit=0`). Pendiente solo Playwright (`npx playwright test`, en local `:8080` tenía otra API escuchando).
- [ ] T020 Desplegar el recorrido aprobado detrás de HTTPS, aplicar las migraciones una vez en el primario y verificar los recorridos por rol en la URL del prototipo. Conservar evidencia en specs/003-inscripcion-revision/evidencia/.
- [ ] T021 Demostrar pérdida de una cuenta OCI, promoción automática, conmutación de almacenamiento y restauración regional siguiendo specs/003-inscripcion-revision/quickstart.md. Registrar cobertura y tiempos medidos.

## Dependencias y estrategia

Preparación y permisos → US1 → US2 → US3 → US4 → US5. Las pruebas de dominio anteceden a cada implementación. El proxy, la infraestructura y los buckets se pueden preparar en paralelo. En US3, preparar la bandeja UI con el contrato al mismo tiempo que el caso de uso. En US4, desarrollar la interfaz de reemplazo mientras se verifica la transición persistente. Validar primero un caso completo de inscripción, revisión y subsanación con archivos sintéticos. Probar la misma compilación en el entorno OCI cuando esté disponible.
