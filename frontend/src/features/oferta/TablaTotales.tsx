import { useState } from 'react';
import { cifra, Pestanas, TablaLigera } from '../../diseno';
import type { Totales } from './api';
import { nombreCodigo, nombreInstitucion } from './nombres';
import estilos from './Oferta.module.css';

const GRUPOS = [
  { id: 'profesion', titulo: 'Por profesión', clave: 'por_profesion', columna: 'Profesión', nombre: nombreCodigo },
  { id: 'modalidad', titulo: 'Por modalidad', clave: 'por_modalidad', columna: 'Modalidad', nombre: nombreCodigo },
  { id: 'institucion', titulo: 'Por institución', clave: 'por_institucion', columna: 'Institución', nombre: nombreInstitucion },
] as const;

/**
 * Totales por profesión, modalidad e institución (FR-013). Cada grupo es una tabla aparte en su
 * pestaña: lado a lado, con distinto número de filas, parecían una sola tabla.
 */
export function TablaTotales({ totales }: { totales: Totales }) {
  const grupos = GRUPOS.filter((g) => totales[g.clave]);
  const [activa, setActiva] = useState<string>(grupos[0]?.id ?? '');
  const g = grupos.find((x) => x.id === activa) ?? grupos[0];
  const tabla = g && (
    <TablaLigera
      titulo={`Plazas ${g.titulo.toLowerCase()}`}
      filas={Object.entries(totales[g.clave]!).sort(([a], [b]) => g.nombre(a).localeCompare(g.nombre(b), 'es'))}
      clave={([k]) => k}
      columnas={[
        { titulo: g.columna, celda: ([k]) => g.nombre(k) },
        { titulo: 'Plazas', celda: ([, n]) => cifra(n), numerica: true },
      ]}
    />
  );
  return (
    <div className={estilos.totales}>
      <p className={estilos.cifra}>Total de plazas: {cifra(totales.total ?? 0)}</p>
      {grupos.length > 1 ? (
        <Pestanas etiqueta="Totales de plazas" pestanas={grupos.map(({ id, titulo }) => ({ id, titulo }))} activa={g.id} alCambiar={setActiva}>
          {tabla}
        </Pestanas>
      ) : (
        tabla
      )}
    </div>
  );
}
