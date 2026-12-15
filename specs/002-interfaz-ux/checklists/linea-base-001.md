# Línea base de 001 (T070)

Resultado de las pruebas de 001 **antes** de rehacer sus pantallas (fase 8). Al terminar (T079)
se vuelven a correr y deben dar lo mismo. Solo se permite cambiar selectores, nunca lo que se
comprueba (SC-003).

- Fecha: 2026-12-14, rama `002-interfaz-ux`, sobre el commit `af241d7`.
- Unitarias de 001 (`frontend/tests/unit/*.test.ts` y `*.test.tsx`): **104 de 104** pasan.
- E2e de 001 (proyecto `funcional`, API sobre PostgreSQL limpio): **36 de 36** pasan.

## Ajustes previos a la línea base

La primera corrida falló en 5 recorridos por cambios de la 002, no de 001. Se corrigieron antes de
fijar la línea base:

1. Las tablas viejas (`.tabla`) se desplazaban sin poder enfocarse (axe `scrollable-region-focusable`):
   ahora solo se desplazan en celular, hasta que T072–T076 las cambien por `Tabla`.
2. El texto rojo de estado dentro del aviso rojo sólido no tenía contraste: ahora hereda el blanco.
3. El azul de las migas en tema claro (`--az`) quedaba en 4,44:1: pasa a `#2457c2`.
4. `getByRole('alert')` encontraba también la región de alertas del armazón (T064): se filtra por
   el texto del error (cambio de selector).
5. `sinViolaciones` espera a que termine el fundido de entrada del armazón (R-10) antes de medir.
6. Las ayudas e2e usan `WEB_URL` en lugar de `localhost:5173` fijo.

## Unitarias por archivo

| Archivo | Pruebas | Pasan |
|---|---|---|
| `app.test.tsx` | 15 | 15 |
| `cierre.test.tsx` | 3 | 3 |
| `cliente.test.ts` | 6 | 6 |
| `componentes.test.tsx` | 6 | 6 |
| `correccion.test.tsx` | 16 | 16 |
| `integridad.test.tsx` | 6 | 6 |
| `oferta.test.tsx` | 5 | 5 |
| `oferta_institucion.test.tsx` | 7 | 7 |
| `padron.test.tsx` | 7 | 7 |
| `paginas.test.tsx` | 13 | 13 |
| `procesos.test.tsx` | 7 | 7 |
| `registros.test.tsx` | 9 | 9 |
| `revisar_oferta.test.tsx` | 4 | 4 |

## E2e por recorrido

| Archivo | Recorrido | Resultado |
|---|---|---|
| `correccion.spec.ts` | 24. admin1 no puede solicitar una reapertura sin resolución | pasa |
| `correccion.spec.ts` | 25. admin1 registra una resolución que autoriza modificar una nota y solicita la reapertura | pasa |
| `correccion.spec.ts` | 26. admin1 no puede confirmarla; aprobador1 la confirma viendo el alcance | pasa |
| `correccion.spec.ts` | 27. admin1 no puede subir una oferta: solo el padrón está desbloqueado | pasa |
| `correccion.spec.ts` | 28. un padrón que cambia también otra nota no puede cerrarse | pasa |
| `correccion.spec.ts` | 29. con solo la nota autorizada el proceso vuelve a cerrarse con huellas nuevas | pasa |
| `correccion.spec.ts` | 30. admin1 no puede reabrir otra vez con la misma resolución | pasa |
| `correccion.spec.ts` | 31. la resolución ya usada no se puede modificar | pasa |
| `institucion.spec.ts` | 36. inst-diresa-aya no puede subir una fila de EsSalud | pasa |
| `institucion.spec.ts` | 37. cada institución carga sus plazas y admin1 consolida la oferta nacional | pasa |
| `integridad.spec.ts` | 32. una nota alterada en la base se detecta al verificar las huellas | pasa |
| `integridad.spec.ts` | 33. admin1 no puede cambiar nada del proceso comprometido | pasa |
| `integridad.spec.ts` | 34. aprobador1 restaura desde el snapshot y la verificación vuelve a coincidir | pasa |
| `integridad.spec.ts` | 35. aprobador1 registra la resolución que cierra el incidente | pasa |
| `preparacion.spec.ts` | 1. admin1 crea el proceso 2026-II con sus reglas y su cronograma | pasa |
| `preparacion.spec.ts` | 2. admin1 cambia tiempo_turno_segundos con un motivo | pasa |
| `preparacion.spec.ts` | 3. admin1 no puede crear otra vez el proceso 2026-II | pasa |
| `preparacion.spec.ts` | 4. admin1 sube la oferta con errores: nada se incorpora y el reporte trae los errores sembrados | pasa |
| `preparacion.spec.ts` | 5. admin1 sube la oferta válida: queda en borrador con los totales esperados | pasa |
| `preparacion.spec.ts` | 6. admin1 no puede aprobar la oferta que cargó | pasa |
| `preparacion.spec.ts` | 7. aprobador1 devuelve la oferta; admin1 ve las observaciones y vuelve a cargar | pasa |
| `preparacion.spec.ts` | 8. aprobador1 aprueba la oferta vigente con su resolución | pasa |
| `preparacion.spec.ts` | 9. admin1 sube el padrón con errores: nada se incorpora y no cuenta como primera carga | pasa |
| `preparacion.spec.ts` | 10. admin1 sube el padrón válido con un SHA-256 declarado incorrecto: carga rechazada | pasa |
| `preparacion.spec.ts` | 11. admin1 sube el padrón válido: espera la segunda carga | pasa |
| `preparacion.spec.ts` | 12. admin1 no puede subir también la segunda copia | pasa |
| `preparacion.spec.ts` | 13. admin2 sube la copia con 3 diferencias: la comparación muestra exactamente esas 3 | pasa |
| `preparacion.spec.ts` | 14. aprobador1 no puede aprobar cargas distintas y las rechaza con un motivo | pasa |
| `preparacion.spec.ts` | 15. admin1 sube el padrón válido y admin2 la copia en otro orden: coinciden | pasa |
| `preparacion.spec.ts` | 16. aprobador1 aprueba el padrón con los totales esperados | pasa |
| `preparacion.spec.ts` | 17. admin1, aprobador1 y auditor1 ven todas las cargas en el registro de archivos | pasa |
| `preparacion.spec.ts` | 18. admin1 no descarga un archivo de padrón; auditor1 sí | pasa |
| `preparacion.spec.ts` | 19. auditor1 no puede aprobar, cargar ni reabrir | pasa |
| `preparacion.spec.ts` | 20. admin1 ve que no falta nada y marca el proceso como listo para convocar | pasa |
| `seguridad.spec.ts` | 39. una oferta con la cadena EICAR se rechaza y nadie puede descargarla | pasa |
| `seguridad.spec.ts` | 40. tras 15 minutos sin actividad la sesión se cierra y hay que iniciarla de nuevo | pasa |

## Escenarios manuales

Los 40 escenarios manuales de 001 se recorren en T079 y se anotan aquí.
