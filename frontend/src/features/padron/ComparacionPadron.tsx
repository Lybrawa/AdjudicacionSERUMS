import { useState } from 'react';
import { useConsulta } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { clavesPadron, type Comparacion, type DiferenciaPadron } from './api';

const TAMANO = 50;

const tipos: Record<string, string> = {
  SOLO_EN_A: 'Solo en la carga A',
  SOLO_EN_B: 'Solo en la carga B',
  VALORES_DISTINTOS: 'Valores distintos',
};

function Valores({ d, lado }: { d: DiferenciaPadron; lado: 'a' | 'b' }) {
  const valores = lado === 'a' ? d.valores_a : d.valores_b;
  if (d.tipo === 'SOLO_EN_A') return <>{lado === 'a' ? 'Presente' : 'Ausente'}</>;
  if (d.tipo === 'SOLO_EN_B') return <>{lado === 'b' ? 'Presente' : 'Ausente'}</>;
  return (
    <ul className="lista-simple">
      {(d.campos ?? []).map((c) => (
        <li key={c}>
          {c}: {valores?.[c] ?? '—'}
        </li>
      ))}
    </ul>
  );
}

/** Registros que difieren entre las dos cargas, con el valor de cada una (FR-039, FR-040). */
export function ComparacionPadron({ procesoId, versionId }: { procesoId: string; versionId: string }) {
  const [pagina, setPagina] = useState(1);
  const q = useConsulta<Comparacion>(
    clavesPadron.comparacion(procesoId, versionId, pagina),
    `/procesos/${procesoId}/padron/versiones/${versionId}/comparacion`,
    { consulta: { pagina, tamano: TAMANO } },
  );
  if (q.isPending) return <p role="status">Comparando cargas…</p>;
  if (q.error) return <MensajeProblema error={q.error} />;
  const c = q.data;
  const paginas = Math.max(1, Math.ceil(c.total / TAMANO));
  return (
    <div>
      <p>
        {c.coinciden
          ? 'Las dos cargas coinciden registro por registro.'
          : `Las dos cargas no coinciden: ${c.total} ${c.total === 1 ? 'registro difiere' : 'registros difieren'}.`}
      </p>
      {c.elementos.length > 0 && (
        <table className="tabla">
          <caption>Diferencias entre la carga A y la carga B</caption>
          <thead>
            <tr>
              <th scope="col">Documento</th>
              <th scope="col">Profesión</th>
              <th scope="col">Tipo</th>
              <th scope="col">Carga A</th>
              <th scope="col">Carga B</th>
            </tr>
          </thead>
          <tbody>
            {c.elementos.map((d) => (
              <tr key={`${d.numero_documento}-${d.profesion}`}>
                <td>{d.numero_documento}</td>
                <td>{d.profesion}</td>
                <td>{tipos[d.tipo] ?? d.tipo}</td>
                <td>
                  <Valores d={d} lado="a" />
                </td>
                <td>
                  <Valores d={d} lado="b" />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {paginas > 1 && (
        <nav className="paginacion" aria-label="Paginación de diferencias">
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
    </div>
  );
}
