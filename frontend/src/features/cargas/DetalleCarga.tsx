import { Link, useParams, useSearchParams } from 'react-router';
import { urlDescarga } from '../../api/cliente';
import { useConsulta } from '../../api/consultas';
import type { components } from '../../api/schema';
import { Aviso, BotonEnlace, cifra, ControlDensidad, EncabezadoPagina, Estado, FranjaCifras, Huella, Insignia, MensajeProblema, Tabla, Tarjeta } from '../../diseno';
import { fechaHora, type Proceso } from '../procesos/api';
import { useProcesos } from '../tablero/consultas';
import { correccionDe, SIN_ERRORES } from './correccion';
import estilos from './RegistroArchivos.module.css';

type Carga = components['schemas']['Carga'];
type ErrorCarga = components['schemas']['ErrorCarga'];

/**
 * Dónde se sube el archivo corregido: el mismo lugar donde se subió el original, para que valgan
 * las mismas reglas (paso habilitado, versión del proceso, dos copias del padrón).
 */
export function dondeCorregir(
  c: Pick<Carga, 'tipo' | 'institucion_id'>,
  procesoId: string,
): string {
  if (c.tipo === 'PADRON') return `/procesos/${procesoId}/paso/4`;
  if (c.institucion_id) return `/oferta?proceso=${procesoId}`;
  return `/procesos/${procesoId}/paso/2`;
}

function frase(c: Carga): string {
  if (SIN_ERRORES.includes(c.estado)) return 'Se guardaron todas las filas.';
  if (c.estado === 'CON_ERRORES')
    return 'No se guardó ninguna fila: corrija las filas indicadas y cargue el archivo de nuevo.';
  return c.motivo_estado ? `No se procesó: ${c.motivo_estado}` : 'No se procesó el archivo.';
}

/** Resultado de una carga como el prototipo v9: cifras, errores fila por fila y cómo corregirla. */
export function DetalleCarga() {
  const { cargaId = '' } = useParams();
  const [busqueda] = useSearchParams();
  const procesoId = busqueda.get('proceso') ?? '';
  const procesos = useProcesos();
  const q = useConsulta<{ total: number; elementos: Carga[] }>(
    ['procesos', procesoId, 'cargas', 'detalle', cargaId],
    procesoId ? `/procesos/${procesoId}/cargas` : null,
    { consulta: { carga: cargaId, pagina: 1, tamano: 1 } },
  );
  const c = q.data?.elementos[0];
  const conErrores = Boolean(c && !SIN_ERRORES.includes(c.estado));
  // Las cargas del mismo tipo, para saber si ya se subió el archivo corregido.
  const mismas = useConsulta<{ total: number; elementos: Carga[] }>(
    ['procesos', procesoId, 'cargas', 'tipo', c?.tipo],
    conErrores ? `/procesos/${procesoId}/cargas` : null,
    { consulta: { tipo: c?.tipo, pagina: 1, tamano: 200 } },
  );
  const errores = useConsulta<{ elementos: ErrorCarga[] }>(
    ['cargas', cargaId, 'errores'],
    conErrores ? `/cargas/${cargaId}/errores` : null,
  );

  if (!procesoId) return <MensajeProblema error={new Error('Falta el proceso de la carga.')} />;
  if (q.isPending) return <Estado tipo="cargando" mensaje="Cargando la carga…" />;
  if (q.error) return <MensajeProblema error={q.error} />;
  if (!c) return <Estado tipo="vacio" mensaje="La carga no existe o no puede verla." />;

  const proceso: Proceso | undefined = procesos.data?.find((p) => p.id === procesoId);
  const total = c.filas_totales ?? 0;
  const malas = c.filas_con_error ?? 0;
  const lista = errores.data?.elementos;
  const corregida = conErrores ? correccionDe(c, mismas.data?.elementos ?? []) : undefined;
  const tipo = c.tipo === 'PADRON' ? 'Padrón' : 'Oferta';
  const detalle = `${tipo}${proceso ? ` · SERUMS ${proceso.nombre}` : ''} · subido por ${c.subido_por} el ${fechaHora(c.subido_en)}. ${frase(c)}`;

  return (
    <div className="pila-l">
      <EncabezadoPagina
        titulo={c.nombre_archivo}
        insignia={<Insignia estado={c.estado} />}
        detalle={detalle}
        acciones={
          conErrores && (
            <>
              {lista && lista.length > 0 && (
                <BotonEnlace
                  variante="secundario"
                  icono="descargar"
                  href={urlDescarga(`/cargas/${c.id}/reporte`)}
                  download
                >
                  Descargar errores
                </BotonEnlace>
              )}
              {!corregida && mismas.data && (
                <BotonEnlace variante="primario" icono="cargas" a={dondeCorregir(c, procesoId)}>
                  Subir archivo corregido
                </BotonEnlace>
              )}
            </>
          )
        }
      />
      {corregida && (
        <Aviso tono="exito">
          Esta carga ya se corrigió: el archivo{' '}
          <Link to={`/cargas/${corregida.id}?proceso=${procesoId}`}>
            {corregida.nombre_archivo}
          </Link>{' '}
          se subió el {fechaHora(corregida.subido_en)} sin errores.
        </Aviso>
      )}
      <FranjaCifras
        celdas={[
          { titulo: 'Filas leídas', valor: cifra(total) },
          { titulo: 'Filas correctas', valor: cifra(Math.max(0, total - malas)) },
          {
            titulo: 'Filas con errores',
            valor: cifra(malas),
            tono: malas > 0 ? 'peligro' : 'neutro',
          },
          {
            titulo: 'Errores en total',
            valor: conErrores ? lista && cifra(lista.length) : cifra(0),
          },
        ]}
      />
      {conErrores && (
        <>
          {errores.isPending && <Estado tipo="cargando" mensaje="Cargando errores…" />}
          <MensajeProblema error={errores.error} />
          {lista && lista.length > 0 && (
            <Tarjeta titulo="Errores de la carga" nivel={3} vidrio acciones={<ControlDensidad />}>
              <Tabla
                titulo="Errores de la carga"
                tituloOculto
                controlDensidad={false}
                filas={lista}
                clave={(e, i) => `${e.fila ?? 0}-${e.columna ?? ''}-${i}`}
                columnas={[
                  {
                    titulo: 'Fila',
                    celda: (e) => (e.fila == null ? '—' : cifra(e.fila)),
                    ordenable: (e) => e.fila ?? 0,
                  },
                  {
                    titulo: 'Columna',
                    celda: (e) => (e.columna ? <code>{e.columna}</code> : '—'),
                    ordenable: (e) => e.columna ?? '',
                  },
                  {
                    titulo: 'Valor',
                    celda: (e) =>
                      e.valor ? e.valor : <span className={estilos.secundario}>(vacío)</span>,
                  },
                  { titulo: 'Problema', celda: (e) => e.motivo, ordenable: (e) => e.codigo_motivo },
                ]}
              />
            </Tarjeta>
          )}
        </>
      )}
      {c.sha256_archivo && (
        <Huella etiqueta="Huella SHA-256 del archivo" valor={c.sha256_archivo} />
      )}
    </div>
  );
}
