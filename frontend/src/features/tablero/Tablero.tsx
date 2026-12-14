import type { Usuario } from '../../api/consultas';
import { Estado } from '../../diseno';
import { rolPrincipal } from '../../app/secciones';
import { TableroAdministrador } from './TableroAdministrador';
import { TableroAprobador } from './TableroAprobador';
import { TableroAuditor } from './TableroAuditor';
import { TableroInstitucion } from './TableroInstitucion';

/** Tablero de inicio (T058): el del primer rol en el orden Aprobador, Administrador, Institución, Auditor. */
export function Tablero({ usuario }: { usuario: Usuario }) {
  switch (rolPrincipal(usuario)) {
    case 'aprobador_digep':
      return <TableroAprobador usuario={usuario} />;
    case 'administrador_funcional':
      return <TableroAdministrador usuario={usuario} />;
    case 'institucion_ofertante':
      return <TableroInstitucion usuario={usuario} />;
    case 'auditor':
      return <TableroAuditor usuario={usuario} />;
    default:
      return <Estado tipo="vacio" mensaje="Su cuenta no tiene un rol con tablero. Pida el acceso al administrador funcional." />;
  }
}
