# Mapa de funcionalidades — Sistema de Adjudicación SERUMS

Cada fila es una funcionalidad que se especifica por separado con `/speckit-specify`.
El orden sigue las dependencias: cada una usa lo que deja la anterior.

| N.° | Funcionalidad | Qué cubre | Requisitos (arquitectura.docx) | Estado |
|---|---|---|---|---|
| 001 | Proceso, oferta de plazas y padrón | Configuración versionada del proceso; carga y aprobación de la oferta de plazas; carga del padrón de postulantes y de las notas | RF-01, RF-02, RF-03 | Especificada (borrador) |
| 002 | Identidad y roles | Inicio de sesión federado, doble factor, roles con separación de funciones, sesión única | RF-13 | Pendiente |
| 003 | Inscripción y documentos | Inscripción del postulante, subida y validación de PDF, cargo con sello de tiempo | RF-04 | Pendiente |
| 004 | Revisión, subsanación y orden de mérito | Revisión documental, subsanación única, puntaje final, orden de mérito, padrón de aptos congelado, publicación de listados | RF-05, RF-06 | Pendiente |
| 005 | Sala de adjudicación en tiempo real | Salas, llamados, turno, elección de plaza, contingencia con registrador, tablero público en vivo | RF-07, RF-08 | Pendiente |
| 006 | Actas, auditoría y cierre | Actas firmadas, auditoría de solo inserción, notificaciones, exportación, nulidad, renuncias y abandonos | RF-09 a RF-12, RF-14 | Pendiente |
| 007 | Plataforma de alta disponibilidad | Despliegue en tres cuentas, failover, vigilante de orígenes, backups, observabilidad, pruebas de carga y de caos | RNF-01 a RNF-09 | Pendiente |

Notas:

- La 007 es transversal: conviene planificarla en paralelo con la 005, porque la prueba de
  concepto de tiempo real y de failover es lo más riesgoso del proyecto.
- La 002 puede resolverse al inicio con un acceso mínimo y completarse antes de la 003.
