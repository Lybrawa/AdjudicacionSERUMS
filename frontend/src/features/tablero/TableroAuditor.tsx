import type { Usuario } from '../../api/consultas';
import { BotonEnlace, Tarjeta } from '../../diseno';
import { BloqueAvisos } from './BloqueAvisos';
import { nombreCorto, saludo } from './configuracion';

/**
 * Tablero del Auditor (T057): avisos de integridad y acceso a la auditoría. Sin acciones que
 * cambien datos, salvo marcar avisos como leídos (permitido en 001).
 */
export function TableroAuditor({ usuario }: { usuario: Usuario }) {
  return (
    <div className="pila-l">
      <h1>
        {saludo()}, {nombreCorto(usuario)}.
      </h1>
      <BloqueAvisos usuario={usuario} />
      <Tarjeta titulo="Auditoría" vidrio>
        <div className="pila">
          <p>Consulte quién hizo cada acción y cuándo, por proceso.</p>
          <div>
            <BotonEnlace a="/auditoria" icono="auditoria">
              Ir a la auditoría
            </BotonEnlace>
          </div>
        </div>
      </Tarjeta>
    </div>
  );
}
