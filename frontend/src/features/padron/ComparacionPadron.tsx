import { useState } from 'react';
import { useConsulta } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Aviso, Estado, Paginacion, TablaLigera, usePreferencias } from '../../diseno';
import estilos from './Padron.module.css';
import { clavesPadron, type Comparacion, type DiferenciaPadron } from './api';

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
    <ul className={estilos.valores}>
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
  const { porPagina, elegirPorPagina } = usePreferencias();
  const q = useConsulta<Comparacion>(
    [...clavesPadron.comparacion(procesoId, versionId, pagina), porPagina],
    `/procesos/${procesoId}/padron/versiones/${versionId}/comparacion`,
    { consulta: { pagina, tamano: porPagina } },
  );
  if (q.isPending) return <Estado tipo="cargando" mensaje="Comparando cargas…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  const c = q.data;
  return (
    <div className={estilos.pila}>
      <Aviso tono={c.coinciden ? 'exito' : 'error'}>
        {c.coinciden
          ? 'Las dos cargas coinciden registro por registro.'
          : `Las dos cargas no coinciden: ${c.total} ${c.total === 1 ? 'registro difiere' : 'registros difieren'}.`}
      </Aviso>
      {c.elementos.length > 0 && (
        <TablaLigera
          desplazable
          titulo="Diferencias entre la carga A y la carga B"
          filas={c.elementos}
          clave={(d) => `${d.numero_documento}-${d.profesion}`}
          columnas={[
            { titulo: 'Documento', celda: (d) => d.numero_documento },
            { titulo: 'Profesión', celda: (d) => d.profesion },
            { titulo: 'Tipo', celda: (d) => tipos[d.tipo] ?? d.tipo },
            { titulo: 'Carga A', celda: (d) => <Valores d={d} lado="a" /> },
            { titulo: 'Carga B', celda: (d) => <Valores d={d} lado="b" /> },
          ]}
        />
      )}
      <Paginacion
        etiqueta="Paginación de diferencias"
        pagina={pagina}
        total={c.total}
        porPagina={porPagina}
        alCambiar={setPagina}
        alCambiarTamano={
          c.total > 0
            ? (t) => {
                elegirPorPagina(t);
                setPagina(1);
              }
            : undefined
        }
      />
    </div>
  );
}
