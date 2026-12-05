import { Link } from 'react-router';
import { tieneRol, useConsulta, type Usuario } from '../../api/consultas';
import { Estado } from '../../components/Estado';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Tabla } from '../../components/Tabla';
import { claves, fechaHora, type Proceso } from './api';
import { CrearProceso } from './CrearProceso';

/** Lista de procesos; el Administrador funcional ve además el alta. */
export function ListaProcesos({ usuario }: { usuario: Usuario }) {
  const q = useConsulta<Proceso[]>(claves.procesos, '/procesos');
  return (
    <>
      <h1>Procesos SERUMS</h1>
      {tieneRol(usuario, 'administrador_funcional') && <CrearProceso />}
      {q.isPending && <p role="status">Cargando procesos…</p>}
      <MensajeProblema error={q.error} />
      {q.data && (
        <Tabla
          titulo="Procesos registrados"
          filas={q.data}
          clave={(p) => p.id}
          vacio="Todavía no hay procesos."
          columnas={[
            { titulo: 'Proceso', celda: (p) => <Link to={`/procesos/${p.id}`}>{p.nombre}</Link> },
            { titulo: 'Estado', celda: (p) => <Estado valor={p.estado} /> },
            { titulo: 'Creado por', celda: (p) => p.creado_por ?? '' },
            { titulo: 'Creado el', celda: (p) => fechaHora(p.creado_en) },
          ]}
        />
      )}
    </>
  );
}
