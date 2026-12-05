import type { Totales } from './api';

function Grupo({ titulo, valores }: { titulo: string; valores?: Record<string, number> }) {
  if (!valores) return null;
  const filas = Object.entries(valores).sort(([a], [b]) => a.localeCompare(b));
  return (
    <table className="tabla tabla-compacta">
      <caption>{titulo}</caption>
      <thead>
        <tr>
          <th scope="col">{titulo.replace('Plazas por ', '')}</th>
          <th scope="col">Plazas</th>
        </tr>
      </thead>
      <tbody>
        {filas.map(([k, n]) => (
          <tr key={k}>
            <td>{k}</td>
            <td>{n}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

/** Totales por profesión, modalidad e institución (FR-013). */
export function TablaTotales({ totales }: { totales: Totales }) {
  return (
    <div className="totales">
      <p>
        <strong>Total de plazas: {totales.total ?? 0}</strong>
      </p>
      <div className="grupo-totales">
        <Grupo titulo="Plazas por profesión" valores={totales.por_profesion} />
        <Grupo titulo="Plazas por modalidad" valores={totales.por_modalidad} />
        <Grupo titulo="Plazas por institución" valores={totales.por_institucion} />
      </div>
    </div>
  );
}
