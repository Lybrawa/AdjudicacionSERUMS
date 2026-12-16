import { Link } from 'react-router';
import { tieneRol, useConsulta, type Usuario } from '../../api/consultas';
import { ControlDensidad, EncabezadoPagina, Estado, Insignia, MensajeProblema, Tabla } from '../../diseno';
import { claves, fechaHora, type Proceso } from './api';
import { CrearProceso } from './CrearProceso';

/**
 * Lista de procesos (FR-001), como en el prototipo v9: título grande, «Cómoda / Compacta» junto a
 * «Nuevo proceso» y la tabla de vidrio sin título visible. El Administrador funcional ve el alta.
 */
export function ListaProcesos({ usuario }: { usuario: Usuario }) {
  const q = useConsulta<Proceso[]>(claves.procesos, '/procesos');
  return (
    <div className="pila-l">
      <EncabezadoPagina
        titulo="Procesos SERUMS"
        detalle="Elija el proceso."
        acciones={
          <>
            <ControlDensidad />
            {tieneRol(usuario, 'administrador_funcional') && <CrearProceso />}
          </>
        }
      />
      {q.isPending && <Estado tipo="cargando" mensaje="Cargando procesos…" />}
      <MensajeProblema error={q.error} />
      {q.data && (
        <Tabla
          titulo="Procesos registrados"
          tituloOculto
          controlDensidad={false}
          filas={q.data}
          clave={(p) => p.id}
          vacio="Todavía no hay procesos."
          columnas={[
            { titulo: 'Proceso', celda: (p) => <Link to={`/procesos/${p.id}`}>{p.nombre}</Link>, ordenable: (p) => p.nombre ?? '' },
            { titulo: 'Estado', celda: (p) => <Insignia estado={p.estado} /> },
            { titulo: 'Creado por', celda: (p) => p.creado_por ?? '' },
            { titulo: 'Creado el', celda: (p) => fechaHora(p.creado_en), ordenable: (p) => p.creado_en ?? '' },
          ]}
        />
      )}
    </div>
  );
}
