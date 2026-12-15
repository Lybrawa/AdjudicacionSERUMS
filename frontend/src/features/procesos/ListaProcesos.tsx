import { Link } from 'react-router';
import { tieneRol, useConsulta, type Usuario } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Estado, Insignia, Tabla, Tarjeta } from '../../diseno';
import { claves, fechaHora, type Proceso } from './api';
import { CrearProceso } from './CrearProceso';
import estilos from './ListaProcesos.module.css';

/** Lista de procesos (FR-001), como en el prototipo v9; el Administrador funcional ve además el alta. */
export function ListaProcesos({ usuario }: { usuario: Usuario }) {
  const q = useConsulta<Proceso[]>(claves.procesos, '/procesos');
  return (
    <div className="pila-l">
      <div className={estilos.encabezado}>
        <h1 className={estilos.titulo}>Procesos SERUMS</h1>
        {tieneRol(usuario, 'administrador_funcional') && <CrearProceso />}
      </div>
      <Tarjeta vidrio>
        {q.isPending && <Estado tipo="cargando" mensaje="Cargando procesos…" />}
        <MensajeProblema error={q.error} />
        {q.data && (
          <Tabla
            titulo="Procesos registrados"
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
      </Tarjeta>
    </div>
  );
}
