# Evidencia T168 — Recorrido manual del quickstart, SC-001 y SC-009

> Plantilla para llenar durante las pruebas manuales. Los pasos y los resultados esperados están en
> [`../guia-pruebas-manuales.md`](../guia-pruebas-manuales.md). En **Resultado** escriba *Pasa* o
> *Falla*; si falla, describa en **Observaciones** qué se vio.

**Fecha**: ____ **Quién ejecutó el recorrido**: ____
**Entorno**: API `go run ./cmd/api`, Keycloak 26.0, ClamAV 1.4 y PostgreSQL 17 de
`deploy/docker-compose.dev.yml`; web en `http://localhost:5173`; página pública en
`https://serums-huellas-pruebas.pages.dev`. **Commit probado**: ____

## 1. Escenarios

| # | Resumen | Resultado | Observaciones |
|---|---------|-----------|---------------|
| 1 | Crear 2026-II con su configuración | | El proceso 2026-II se creó a mano. La configuración no se llenó a mano: la versión 1 se guardó vacía porque la sesión expiró mientras se escribía (defecto ya corregido con `frontend/src/app/actividad.ts`), y Claude guardó la configuración de ejemplo por la API con la sesión de admin1. Por eso el tiempo de SC-001 no incluye llenar la configuración. |
| 2 | Cambio de configuración con motivo (versión 2) | | La versión 2 tiene el motivo «Completar la configuración de ejemplo de la guía de pruebas manuales (la versión 1 quedó vacía)» y está completa (12 reglas y 26 hitos). Sirve como evidencia del cambio con motivo. Pendiente: el usuario confirma si pasa. |
| 3 | `PROCESO_DUPLICADO` | | |
| 4 | Oferta con 25 errores: nada se incorpora; reporte igual a lo esperado | | |
| 5 | Oferta válida en «Borrador» con sus totales | | |
| 6 | admin1 no aprueba su oferta (`PERMISO_DENEGADO`) | | |
| 7 | Devolución con observaciones y nueva carga | | |
| 8 | Oferta aprobada con resolución | | |
| 9 | Padrón con errores: «Con errores», no cuenta | | |
| 10 | `HASH_NO_COINCIDE` | | |
| 11 | Primera carga: «Esperando segunda carga» | | |
| 12 | `MISMA_PERSONA_DOBLE_CARGA` | | |
| 13 | Segunda copia con las 3 diferencias esperadas | | |
| 14 | `CARGAS_NO_COINCIDEN` y rechazo con motivo | | |
| 15 | Dos copias que coinciden | | |
| 16 | Padrón aprobado con sus totales | | |
| 17 | Registro de archivos completo para los tres roles | | |
| 18 | admin1 no descarga (403); auditor1 sí; ambas auditadas | | |
| 19 | auditor1: `SOLO_LECTURA` | | |
| 20 | «Listo para convocar» con tres huellas | | |
| 21 | Fila `CIERRE` en la página pública, sin datos personales | | |
| 22 | Firma verificada | | |
| 23 | `PROCESO_CONGELADO` | | |
| 24 | `RESOLUCION_REQUERIDA` | | |
| 25 | Resolución registrada y reapertura «Solicitada» | | |
| 26 | admin1 no confirma; aprobador1 confirma: «En corrección» | | |
| 27 | `ELEMENTO_NO_AUTORIZADO` | | |
| 28 | `CAMBIO_FUERA_DE_ALCANCE` con el cambio que sobra | | |
| 29 | Corrección válida: listo, huellas nuevas, fila `CORRECCION` | | |
| 30 | `RESOLUCION_YA_USADA` | | |
| 31 | `RESOLUCION_INMUTABLE` | | |
| 32 | Alteración detectada: incidente, avisos, fila `INCIDENTE` | | |
| 33 | `INTEGRIDAD_COMPROMETIDA` | | |
| 34 | Restauración desde el snapshot | | |
| 35 | Incidente resuelto: fila `INCIDENTE_RESUELTO` | | |
| 36 | `INSTITUCION_AJENA` en la fila 3 | | |
| 37 | Consolidación con las instituciones que faltan | | |
| 38 | Auditoría completa y cadena íntegra | | |
| 39 | Archivo EICAR: `ARCHIVO_INFECTADO`, sin descarga | | |
| 40 | Sesión cerrada tras 15 minutos sin uso | | |

**Total**: ___ de 40 pasan.

## 2. SC-001: preparar un proceso completo en menos de 30 minutos

| Persona | Inicio (escenario 1) | Fin (escenario 20) | Duración | ¿Menos de 30 min? |
|---------|----------------------|--------------------|----------|-------------------|
| | | | | |

Observaciones (dónde se demoró, qué no entendió):

## 3. SC-009: corregir un archivo con 10 errores usando solo el reporte

Al menos 3 personas sin formación técnica; meta: menos de 15 minutos cada una.

| Participante | Perfil (sin nombre) | Proceso | Duración | Intentos de carga | ¿Menos de 15 min? |
|--------------|---------------------|---------|----------|-------------------|-------------------|
| 1 | | 2028-I | | | |
| 2 | | 2028-II | | | |
| 3 | | 2029-I | | | |

Observaciones (qué errores costaron más, comentarios sobre el reporte):

## 4. Conclusión

- Escenarios: ___ de 40.
- SC-001: cumple / no cumple.
- SC-009: cumple / no cumple.
- Hallazgos a corregir:
