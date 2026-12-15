import { cifra, TablaLigera } from '../../diseno';
import type { Totales } from './api';
import estilos from './Oferta.module.css';

function Grupo({ titulo, valores }: { titulo: string; valores?: Record<string, number> }) {
  if (!valores) return null;
  const filas = Object.entries(valores).sort(([a], [b]) => a.localeCompare(b));
  return (
    <TablaLigera
      titulo={titulo}
      filas={filas}
      clave={([k]) => k}
      columnas={[
        { titulo: titulo.replace('Plazas por ', ''), celda: ([k]) => k },
        { titulo: 'Plazas', celda: ([, n]) => cifra(n), numerica: true },
      ]}
    />
  );
}

/** Totales por profesión, modalidad e institución (FR-013). */
export function TablaTotales({ totales }: { totales: Totales }) {
  return (
    <div className={estilos.totales}>
      <p className={estilos.cifra}>Total de plazas: {cifra(totales.total ?? 0)}</p>
      <div className={estilos.grupos}>
        <Grupo titulo="Plazas por profesión" valores={totales.por_profesion} />
        <Grupo titulo="Plazas por modalidad" valores={totales.por_modalidad} />
        <Grupo titulo="Plazas por institución" valores={totales.por_institucion} />
      </div>
    </div>
  );
}
