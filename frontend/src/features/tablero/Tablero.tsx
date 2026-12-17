import type { Usuario } from '../../api/consultas';
import { BotonEnlace, EncabezadoPagina, Estado, Tarjeta } from '../../diseno';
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
    default: {
      const roles = usuario.roles.map(String);
      const esOperativo005 = roles.some((r) =>
        ['conductor_sala', 'registrador', 'comite_central', 'coordinador_regional', 'veedor'].includes(r),
      );
      if (!esOperativo005) {
        return <Estado tipo="vacio" mensaje="Su cuenta no tiene un rol con tablero. Pida el acceso al administrador funcional." />;
      }
      return (
        <div className="pila-l">
          <EncabezadoPagina
            titulo={`Bienvenido, ${usuario.nombre ?? usuario.usuario}`}
            detalle="Accesos directos según su rol en la etapa de mérito, adjudicación en vivo y control posterior"
          />
          <Tarjeta titulo="Módulos habilitados" vidrio>
            <div className="fila-s">
              {(roles.includes('comite_central') || roles.includes('veedor')) && (
                <BotonEnlace a="/procesos">Ver procesos y mérito</BotonEnlace>
              )}
              {(roles.includes('comite_central') || roles.includes('coordinador_regional')) && (
                <BotonEnlace a="/control-posterior">Control posterior</BotonEnlace>
              )}
              {(roles.includes('conductor_sala') || roles.includes('registrador')) && (
                <BotonEnlace a="/salas/b26c215e-891e-4a30-86f4-c9f4729cb00b">Ingresar a la sala activa</BotonEnlace>
              )}
            </div>
          </Tarjeta>
        </div>
      );
    }
  }
}
