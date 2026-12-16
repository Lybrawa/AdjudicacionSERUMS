# Guía de validación de la 003

Guía para la implementación futura. La fase de planificación solo permite comprobar los documentos y contratos. Los escenarios requieren que existan las funciones y datos de ensayo de la 003. No registrar como superada una prueba que todavía no se ejecutó.

## Preparación aislada

Usar una máquina de pruebas o un entorno propio con puertos libres 5432, 8080, 8081, 8090 y 5173, volumen de objetos y secretos exclusivos. No compartir base, claves ni volúmenes con otro worktree. Usar Go 1.26.11, Node 24, Docker Compose, Bash para regresión visual, NVDA y datos sintéticos. Seguir la [preparación de la 001](../001-proceso-oferta-padron/quickstart.md) para los archivos de entorno y la publicación local. No sobrescribir secretos existentes.

Desde la raíz del checkout, en una instalación de prueba nueva con los archivos de entorno preparados, iniciar los servicios. El proyecto de Compose separa los volúmenes, pero no evita colisiones de puertos.

```powershell
docker compose -p serums003 -f deploy/docker-compose.dev.yml up -d
go -C backend run ./cmd/migrate up
go -C backend run ./cmd/seed
go -C backend run ./cmd/gen-datos -semilla 2026 -padron 40000 -errores-padron 0 -oferta 15000 -errores-oferta 0 -salida testdata/generados
go -C backend run ./cmd/claves-publicacion -salida ../deploy/publicacion-dev
npm --prefix frontend ci
```

Configurar el adaptador de documentos, clave de cargo separada, ClamAV real y simuladores de la 003 según el entorno de pruebas de la implementación. Preparar un Administrador funcional, tres revisores, dos postulantes habilitados (uno con dos profesiones) y una identidad ausente. Preparar dos procesos de la 001 con oferta y padrón aprobados, cronograma completo y huellas publicadas. Reservar el segundo para incidentes. Usar el reloj del entorno de prueba para los límites, sin cambiar la hora del equipo.

Para recorridos manuales iniciar en dos terminales propias y abrir http://localhost:5173.

```powershell
go -C backend run ./cmd/api
```

```powershell
npm --prefix frontend run dev -- --strictPort
```

## Recorridos de aceptación

Usar [estados e invariantes](data-model.md) y [contratos](contracts/reglas.md). Registrar identificación de datos sintéticos, revisión Git, hora, resultado esperado, observado y evidencia sin secretos por escenario.

| ID | Preparación y acción | Resultado esperado |
|---|---|---|
| Q01 · FR-001, FR-002 · SC-001 | Intentar inscribir antes de abrir. Abrir el proceso íntegro y después intentar reabrirlo desde corrección. Usar la copia alterada en el segundo proceso | Sin envío prematuro. Una apertura efectiva veta la reapertura. La discrepancia genera incidente y avisos, sin abrir |
| Q02 · FR-003, FR-005 · SC-001 | Consultar perfil ausente y perfil con dos profesiones. Guardar un paso y recuperar la sesión | Ausente sin registros ajenos. El titular recupera su selección y los datos de padrón son de solo lectura |
| Q03 · FR-006, FR-007 · SC-003 | Presentar PPP al límite y un byte por encima, PDF dañado, tipo incorrecto y archivo con antivirus indisponible. Restaurar el servicio | Solo los validados son visibles. El pendiente continúa en cuarentena hasta validación y no permite confirmar |
| Q04 · FR-008, FR-015 · SC-002 | Ejecutar 100 envíos con reintentos, pérdida de respuesta y confirmaciones concurrentes de dos profesiones. Recuperar tras cerrar | Un cargo por persona y proceso, mismo instante y firma verificable. La otra profesión no obtiene otra recepción |
| Q05 · FR-004, FR-011 · SC-008 | Interrumpir cada simulador por separado durante el envío. Reiniciar el consumidor y recuperar el servicio. Comparar respuestas favorable y con impedimento | El cargo se mantiene. El reintento ocurre sin reenvío humano. Ningún Apto mientras falte respuesta. El impedimento requiere dictamen motivado |
| Q06 · FR-009, FR-014 · SC-003 | Repartir diez expedientes con tres revisores igualmente disponibles, reasignar uno y reutilizar la versión previa | Reparto 4, 3, 3. Sin motivo se deniega. Con motivo se audita, cesa el acceso anterior y se rechaza el cambio obsoleto |
| Q07 · FR-010, FR-011 · SC-001 y SC-002 | Observar ambos PDF en días distintos. Probar antes del inicio, al inicio y al fin de la ventana. Presentar un archivo y luego ambos, repetir confirmación | Una sola ventana, inicio inclusivo y fin exclusivo. Envío incompleto sin consumo. Un conjunto confirmado, constancia separada y cargo inicial intacto |
| Q08 · FR-011, FR-013 · SC-004 | Preparar conformidad, corrección insuficiente y vencimiento sin corrección. Intentar cierre con pendientes y después de dictaminar. Repetir con padrón de 40 000 registros | Pendientes bloquean la entrega. Inscritos igual a aptos más no aptos. Comparar cada apto con nota, PPP e instante originales. Misma versión tras reintento |
| Q09 · FR-012, FR-016 · SC-005 y SC-006 | Interrumpir avisos, recorrer los tres roles en ambos anchos y tres temas con teclado y NVDA. Medir inscripción y subsanación con diez participantes sin capacitación | Todos los cambios visibles en tablero, avisos recuperables y cero bloqueos o incumplimientos A o AA. Al menos nueve completan ambas etapas en diez y cinco minutos respectivamente |
| Q10 · FR-014, FR-015 · SC-007 | Intentar acceso cruzado y revisión propia. Verificar sesión única, doble factor interno e inactividad. Reconstruir 30 expedientes y contrastar con el total de acciones sensibles | Denegaciones auditadas, cierre a los 15 minutos, historial íntegro y ausencia de datos personales en registros técnicos |
| Q11 · RNF-05 a 09 y 17 | Bajo carga, ensayar 4 000 accesos en 30 minutos, pérdida de nodo y recuperación regional en entornos aislados. Comparar objetos y cargos con inventario anterior | Menos de 0,1 % de errores. Por nodo o cuenta, cero pérdidas y recuperación en 30 s. Por región, pérdida máxima de un minuto, recuperación en horas y publicaciones disponibles. Registrar espacio, tiempo y coste reales |

## Comprobaciones automatizadas

Con Docker activo, después de liberar los puertos de las terminales manuales, usar la configuración del repositorio. La prueba funcional inicia sus propios procesos. La regresión visual utiliza el contenedor de la 002.

```powershell
go -C backend test ./... -count=1 -p 1 -coverpkg=./internal/... -coverprofile=total.cover.out
go -C backend run ./scripts total.cover.out
npm --prefix frontend run verificar:diseno
npm --prefix frontend run test:cobertura
npm --prefix frontend run build
Push-Location frontend
npx playwright install chromium
npx playwright test --project=funcional
bash scripts/visual-linux.sh
Pop-Location
```

Comprobar además los recorridos por tema y ancho del [CI](../../.github/workflows/ci.yml), seguridad y contrato de la 003 con las pruebas añadidas durante la implementación. Exigir al menos 90 % de cobertura global y por paquete o carpeta, cero alertas altas o críticas y ausencia de secretos. Conservar evidencia por escenario en `specs/003-inscripcion-revision/evidencia/`. Los resultados de la 002 no sustituyen las mediciones propias.
