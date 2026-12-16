import { useDeferredValue, useState } from 'react';
import { useConsulta } from '../../api/consultas';
import type { components } from '../../api/schema';
import {
  Aviso,
  Buscador,
  Estado,
  Insignia,
  Lista,
  Paginacion,
  TablaLigera,
  TAMANOS_PAGINA,
  usePreferencias,
} from '../../diseno';
import { MensajeProblema } from '../../diseno';
import { fechaHora } from '../procesos/api';
import estilos from './Auditoria.module.css';

type Entrada = components['schemas']['EntradaAuditoria'];

const RESULTADOS = [
  ['', 'Todos los resultados'],
  ['PERMITIDO', 'Permitido'],
  ['RECHAZADO', 'Rechazado'],
] as const;

/** Auditoría del proceso con filtros e indicador de cadena íntegra (FR-064, RN-054). */
export function ConsultaAuditoria({ procesoId }: { procesoId: string }) {
  const [pagina, setPagina] = useState(1);
  const [accion, setAccion] = useState('');
  const [resultado, setResultado] = useState('');
  const [usuario, setUsuario] = useState('');
  const buscado = useDeferredValue(usuario.trim());
  const { porPagina, elegirPorPagina } = usePreferencias();
  const q = useConsulta<{ total: number; cadena_integra: boolean; acciones?: string[]; elementos: Entrada[] }>(
    ['procesos', procesoId, 'auditoria', pagina, porPagina, accion, resultado, buscado],
    `/procesos/${procesoId}/auditoria`,
    {
      consulta: {
        pagina,
        tamano: porPagina,
        accion: accion || undefined,
        resultado: resultado || undefined,
        usuario: buscado || undefined,
      },
    },
  );
  // Las acciones vienen del servidor; se recuerdan para que la lista no se vacíe al filtrar.
  const [acciones, setAcciones] = useState<string[]>([]);
  const llegadas = q.data?.acciones;
  if (llegadas && llegadas.join() !== acciones.join() && llegadas.length >= acciones.length) setAcciones(llegadas);

  return (
    <div className={estilos.pila}>
      {/* Filtros como el prototipo v9: sin recuadro; buscador por usuario y listas desplegables. */}
      <div className={estilos.filtros} role="search" aria-label="Filtrar la auditoría">
        <Buscador
          etiqueta="Buscar usuario"
          valor={usuario}
          alCambiar={(v) => {
            setUsuario(v);
            setPagina(1);
          }}
        />
        <Lista
          etiqueta="Acción"
          etiquetaOculta
          opciones={[['', 'Todas las acciones'], ...acciones.map((a) => [a, a] as const)]}
          valor={accion}
          activo={Boolean(accion)}
          alCambiar={(v) => {
            setAccion(v);
            setPagina(1);
          }}
        />
        <Lista
          etiqueta="Resultado"
          etiquetaOculta
          opciones={RESULTADOS}
          valor={resultado}
          activo={Boolean(resultado)}
          alCambiar={(v) => {
            setResultado(v);
            setPagina(1);
          }}
        />
      </div>
      {q.isPending && <Estado tipo="cargando" mensaje="Cargando auditoría…" />}
      <MensajeProblema error={q.error} />
      {q.data && (
        <>
          {q.data.cadena_integra ? (
            <Aviso tono="exito">Cadena íntegra: ninguna entrada fue alterada.</Aviso>
          ) : (
            <Aviso tono="error">Cadena rota: alguna entrada de la auditoría fue alterada.</Aviso>
          )}
          <TablaLigera
            desplazable
            titulo={`Auditoría del proceso (${q.data.total} entradas)`}
            filas={q.data.elementos}
            clave={(e) => String(e.id)}
            columnas={[
              { titulo: 'Fecha', celda: (e) => fechaHora(e.ocurrido_en) },
              { titulo: 'Usuario', celda: (e) => e.usuario },
              { titulo: 'Rol', celda: (e) => e.rol },
              { titulo: 'Acción', celda: (e) => e.accion },
              { titulo: 'Elemento', celda: (e) => `${e.elemento_tipo} ${e.elemento_id}` },
              {
                titulo: 'Resultado',
                celda: (e) =>
                  e.resultado === 'PERMITIDO' ? (
                    <Insignia texto="Permitido" tono="exito" />
                  ) : (
                    <Insignia texto="Rechazado" tono="error" />
                  ),
              },
              {
                titulo: 'Detalle',
                celda: (e) => (
                  <code className={estilos.detalle}>
                    {e.detalle ? JSON.stringify(e.detalle) : ''}
                  </code>
                ),
              },
            ]}
          />
          {q.data.total > TAMANOS_PAGINA[0] && (
            <Paginacion
              etiqueta="Paginación de la auditoría"
              pagina={pagina}
              total={q.data.total}
              porPagina={porPagina}
              alCambiar={setPagina}
              alCambiarTamano={(t) => {
                elegirPorPagina(t);
                setPagina(1);
              }}
            />
          )}
        </>
      )}
    </div>
  );
}
