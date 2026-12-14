import type { Usuario } from '../../api/consultas';
import { BotonEnlace, FranjaCifras, Insignia, TablaLigera, type ColumnaLigera } from '../../diseno';
import { Bloque } from './Bloque';
import { BloqueAvisos } from './BloqueAvisos';
import { activos, usePorAprobar, useProcesos, type Pendiente } from './consultas';
import { fechaLarga, nombreCorto, saludo } from './configuracion';
import { Saludo } from './Saludo';

const ANCLA: Record<Pendiente['tipo'], string> = { oferta: 'titulo-oferta', padron: 'titulo-padron', reapertura: 'titulo-correccion' };
const TIPO: Record<Pendiente['tipo'], string> = { oferta: 'Oferta', padron: 'Padrón', reapertura: 'Corrección' };

type Fila = Pendiente & { n: number };

const COLUMNAS: ColumnaLigera<Fila>[] = [
  { titulo: 'Tipo', celda: (p) => <Insignia texto={TIPO[p.tipo]} tono="info" /> },
  { titulo: 'Proceso', celda: (p) => p.proceso.nombre, principal: true },
  { titulo: 'Detalle', celda: (p) => p.detalle },
  {
    titulo: 'Acción',
    tituloOculto: true,
    numerica: true,
    celda: (p) => (
      <BotonEnlace a={`/procesos/${p.proceso.id}#${ANCLA[p.tipo]}`} variante="fantasma">
        Revisar{' '}
        <span className="solo-lector">
          {p.detalle.toLowerCase()} del proceso {p.proceso.nombre}
        </span>
      </BotonEnlace>
    ),
  },
];

const contar = (ps: readonly Pendiente[] | undefined, t: Pendiente['tipo']) => ps?.filter((p) => p.tipo === t).length;

/** Tablero del Aprobador DIGEP (T055, T111): fecha, franja de pendientes, «Por aprobar» y avisos. */
export function TableroAprobador({ usuario }: { usuario: Usuario }) {
  const procesos = useProcesos();
  const pendientes = usePorAprobar(activos(procesos.data));
  // Mientras llegan los procesos el bloque se muestra cargando; si fallan, con su error.
  const fuente = procesos.error ? { ...pendientes, error: procesos.error, refetch: procesos.refetch } : procesos.isPending ? { ...pendientes, datos: undefined } : pendientes;
  const datos = fuente.error ? null : fuente.datos;
  const cuenta = (t: Pendiente['tipo']) => (datos === null ? null : contar(datos, t));
  const ofertas = cuenta('oferta');
  const padrones = cuenta('padron');
  return (
    <>
      <Saludo
        fecha={fechaLarga()}
        titulo={`${saludo()}, ${nombreCorto(usuario)}.`}
        intro={
          typeof ofertas === 'number' && typeof padrones === 'number' ? (
            ofertas + padrones === 0 ? (
              'No tiene ofertas ni padrones esperando su aprobación.'
            ) : (
              <>
                Tiene <strong>{ofertas === 1 ? '1 oferta' : `${ofertas} ofertas`}</strong> y <strong>{padrones === 1 ? '1 padrón' : `${padrones} padrones`}</strong> esperando su aprobación.
              </>
            )
          ) : undefined
        }
      />
      <FranjaCifras
        celdas={[
          { titulo: 'Ofertas por aprobar', valor: ofertas, tono: 'acento', enlace: '/oferta', textoEnlace: 'Revisar ofertas' },
          { titulo: 'Padrones por aprobar', valor: padrones, tono: 'acento', enlace: '/padron', textoEnlace: 'Revisar padrones' },
          { titulo: 'Correcciones pendientes', valor: cuenta('reapertura'), enlace: '/correcciones', textoEnlace: 'Revisar correcciones' },
        ]}
      />
      <Bloque titulo="Por aprobar" fuente={fuente} vacio="No hay nada esperando su aprobación." esVacio={(ps) => ps.length === 0}>
        {(ps) => (
          <TablaLigera
            titulo="Decisiones que esperan su aprobación"
            columnas={COLUMNAS}
            filas={ps.map((p, n) => ({ ...p, n }))}
            clave={(p) => `${p.tipo}-${p.proceso.id}-${p.n}`}
          />
        )}
      </Bloque>
      <BloqueAvisos usuario={usuario} />
    </>
  );
}
