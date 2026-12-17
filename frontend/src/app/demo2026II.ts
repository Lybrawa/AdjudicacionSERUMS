// Enlaces compartidos de la demostración. Al resembrar, actualizar ambos valores en la compilación.
export const SALA_ACTIVA_DEMO = import.meta.env.VITE_SALA_ACTIVA_DEMO || '11e74f9d-e2fe-4f23-ac1b-5ee39c806ad1';
const proceso = import.meta.env.VITE_PROCESO_DEMO || '9c7683ff-b72e-49bc-8314-ce5c97033722';

// Solo los enlaces de la demo reemplazada y los atajos públicos del mismo periodo.
export const enlacesDemo = [
  ['/publico/2026-ii/merito', `/publico/procesos/${proceso}/merito`],
  ['/publico/procesos/8610ad62-a9b9-4348-9cd8-0fda4885064e/merito', `/publico/procesos/${proceso}/merito`],
  ['/publico/2026-ii/sala', `/publico/salas/${SALA_ACTIVA_DEMO}`],
  ['/publico/salas/b26c215e-891e-4a30-86f4-c9f4729cb00b', `/publico/salas/${SALA_ACTIVA_DEMO}`],
] as const;
