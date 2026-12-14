import type { Usuario } from '../../api/consultas';
import { FranjaCifras } from '../../diseno';
import { BloqueAvisos } from './BloqueAvisos';
import { useAvisos, useProcesos } from './consultas';
import { nombreCorto, saludo } from './configuracion';
import { Saludo } from './Saludo';

/**
 * Tablero del Auditor (T057, T111): franja de avisos y procesos, avisos de integridad y acceso a la
 * auditoría. Sin acciones que cambien datos, salvo marcar avisos como leídos (permitido en 001).
 */
export function TableroAuditor({ usuario }: { usuario: Usuario }) {
  const avisos = useAvisos(usuario);
  const procesos = useProcesos();
  const abiertos = avisos.error ? null : avisos.data?.filter((a) => !a.leido).length;
  return (
    <>
      <Saludo
        titulo={`${saludo()}, ${nombreCorto(usuario)}.`}
        intro={
          typeof abiertos === 'number' ? (
            <>
              Hay <strong>{abiertos === 1 ? '1 aviso de integridad' : `${abiertos} avisos de integridad`}</strong> sin leer. Su acceso es de solo lectura.
            </>
          ) : undefined
        }
      />
      <FranjaCifras
        celdas={[
          { titulo: 'Avisos sin leer', valor: abiertos, tono: 'acento', enlace: '/avisos', textoEnlace: 'Ver avisos' },
          { titulo: 'Procesos registrados', valor: procesos.error ? null : procesos.data?.length, enlace: '/procesos', textoEnlace: 'Ver procesos' },
          { titulo: 'Auditoría', valor: 'Por proceso', nota: 'Quién hizo cada acción y cuándo.', enlace: '/auditoria', textoEnlace: 'Ir a la auditoría' },
        ]}
      />
      <BloqueAvisos usuario={usuario} />
    </>
  );
}
