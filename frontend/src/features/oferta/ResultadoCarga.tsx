import { Estado } from '../../components/Estado';
import { Tabla } from '../../components/Tabla';
import { TablaTotales } from './TablaTotales';
import type { ResultadoCarga as Resultado } from './api';

/** Resultado de una carga: filas válidas o, si hubo errores, cada error con su fila y motivo
 *  (FR-011, FR-012). La respuesta trae los primeros 100; el reporte CSV los trae todos. */
export function ResultadoCarga({ resultado }: { resultado: Resultado }) {
  const aceptada = resultado.estado === 'ACEPTADA';
  const errores = resultado.errores ?? [];
  return (
    <section aria-label="Resultado de la carga" className="resultado-carga">
      {aceptada ? (
        <p role="status">
          Carga aceptada: {resultado.filas_totales} filas incorporadas en una versión nueva en borrador.
        </p>
      ) : (
        <div role="alert" className="problema">
          <p>
            <Estado valor={resultado.estado} /> No se incorporó ninguna fila.{' '}
            {resultado.estado === 'CON_ERRORES'
              ? `${resultado.filas_con_error} de ${resultado.filas_totales} filas tienen errores; corríjalas y vuelva a cargar el archivo completo.`
              : errores.some((e) => e.codigo_motivo === 'ARCHIVO_INFECTADO')
                ? 'El antivirus encontró software malicioso; el archivo no se procesó ni se puede descargar.'
                : 'El archivo no se pudo leer.'}
          </p>
        </div>
      )}
      {resultado.sha256_archivo && (
        <p className="ayuda">
          Huella SHA-256 del archivo: <code>{resultado.sha256_archivo}</code>
        </p>
      )}
      {aceptada && resultado.totales && <TablaTotales totales={resultado.totales} />}
      {errores.length > 0 && (
        <>
          <Tabla
            titulo={
              errores.length < resultado.filas_con_error
                ? `Primeros ${errores.length} errores`
                : 'Errores encontrados'
            }
            filas={errores}
            clave={(e, i) => `${e.fila ?? 0}-${e.columna ?? ''}-${i}`}
            columnas={[
              { titulo: 'Fila', celda: (e) => e.fila ?? '—' },
              { titulo: 'Columna', celda: (e) => e.columna ?? '—' },
              { titulo: 'Valor', celda: (e) => e.valor ?? '' },
              { titulo: 'Código', celda: (e) => e.codigo_motivo },
              { titulo: 'Motivo', celda: (e) => e.motivo },
            ]}
          />
          {resultado.url_reporte && (
            <p>
              <a href={resultado.url_reporte} download>
                Descargar el reporte de errores (CSV)
              </a>
            </p>
          )}
        </>
      )}
    </section>
  );
}
