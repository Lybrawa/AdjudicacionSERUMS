import { useState } from 'react';
import { useConsulta } from '../../api/consultas';
import type { components } from '../../api/schema';
import { MensajeProblema } from '../../components/MensajeProblema';
import { fechaHora } from '../procesos/api';

type Entrada = components['schemas']['EntradaAuditoria'];
const TAMANO = 50;

/** Auditoría del proceso con filtros e indicador de cadena íntegra (FR-064, RN-054). */
export function ConsultaAuditoria({ procesoId }: { procesoId: string }) {
  const [pagina, setPagina] = useState(1);
  const [accion, setAccion] = useState('');
  const [resultado, setResultado] = useState('');
  const q = useConsulta<{ total: number; cadena_integra: boolean; elementos: Entrada[] }>(
    ['procesos', procesoId, 'auditoria', pagina, accion, resultado],
    `/procesos/${procesoId}/auditoria`,
    { consulta: { pagina, tamano: TAMANO, accion: accion || undefined, resultado: resultado || undefined } },
  );
  const paginas = q.data ? Math.max(1, Math.ceil(q.data.total / TAMANO)) : 1;
  return (
    <div>
      <form className="formulario-linea" onSubmit={(e) => e.preventDefault()}>
        <fieldset>
          <legend>Filtros</legend>
          <div className="campo">
            <label htmlFor="filtro-accion">Acción</label>
            <input
              id="filtro-accion"
              value={accion}
              onChange={(e) => {
                setAccion(e.target.value.toUpperCase());
                setPagina(1);
              }}
              placeholder="p. ej. PADRON_CARGAR"
            />
          </div>
          <div className="campo">
            <label htmlFor="filtro-resultado">Resultado</label>
            <select
              id="filtro-resultado"
              value={resultado}
              onChange={(e) => {
                setResultado(e.target.value);
                setPagina(1);
              }}
            >
              <option value="">Todos</option>
              <option value="PERMITIDO">Permitido</option>
              <option value="RECHAZADO">Rechazado</option>
            </select>
          </div>
        </fieldset>
      </form>
      {q.isPending && <p role="status">Cargando auditoría…</p>}
      <MensajeProblema error={q.error} />
      {q.data && (
        <>
          <p className={q.data.cadena_integra ? 'estado estado-ok' : 'estado estado-error'}>
            {q.data.cadena_integra
              ? 'Cadena íntegra: ninguna entrada fue alterada.'
              : 'Cadena rota: alguna entrada de la auditoría fue alterada.'}
          </p>
          <table className="tabla">
            <caption>Auditoría del proceso ({q.data.total} entradas)</caption>
            <thead>
              <tr>
                {['Fecha', 'Usuario', 'Rol', 'Acción', 'Elemento', 'Resultado', 'Detalle'].map((t) => (
                  <th key={t} scope="col">
                    {t}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {q.data.elementos.map((e) => (
                <tr key={e.id}>
                  <td>{fechaHora(e.ocurrido_en)}</td>
                  <td>{e.usuario}</td>
                  <td>{e.rol}</td>
                  <td>{e.accion}</td>
                  <td>
                    {e.elemento_tipo} {e.elemento_id}
                  </td>
                  <td>{e.resultado === 'PERMITIDO' ? 'Permitido' : 'Rechazado'}</td>
                  <td>
                    <code className="detalle">{e.detalle ? JSON.stringify(e.detalle) : ''}</code>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {paginas > 1 && (
            <nav className="paginacion" aria-label="Paginación de la auditoría">
              <button type="button" className="boton" disabled={pagina === 1} onClick={() => setPagina(pagina - 1)}>
                Anterior
              </button>
              <span aria-live="polite">
                Página {pagina} de {paginas}
              </span>
              <button type="button" className="boton" disabled={pagina === paginas} onClick={() => setPagina(pagina + 1)}>
                Siguiente
              </button>
            </nav>
          )}
        </>
      )}
    </div>
  );
}
