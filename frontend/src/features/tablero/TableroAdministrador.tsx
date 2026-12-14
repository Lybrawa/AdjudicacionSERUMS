import type { Usuario } from '../../api/consultas';
import { BotonEnlace, EnlaceCirculo, FranjaCifras, Insignia, TablaLigera, TarjetaFoto, type ColumnaLigera } from '../../diseno';
import type { Proceso } from '../procesos/api';
import { Bloque, fuenteDe } from './Bloque';
import { activos, useCargasConErrores, usePorAprobar, usePreparacion, useProcesos } from './consultas';
import { PASOS_PREPARACION, nombreCorto, pasoActual, saludo } from './configuracion';
import { Saludo } from './Saludo';
import estilos from './Tablero.module.css';

const COLUMNAS: ColumnaLigera<Proceso>[] = [
  { titulo: 'Proceso', celda: (p) => nombre(p), principal: true },
  { titulo: 'Estado', celda: (p) => <Insignia estado={p.estado} /> },
  { titulo: 'Abrir', tituloOculto: true, numerica: true, celda: (p) => <EnlaceCirculo a={`/procesos/${p.id}`} etiqueta={`Abrir SERUMS ${nombre(p)}`} /> },
];

const nombre = (p: Proceso) => p.nombre ?? `${p.anio}-${p.periodo}`;

const plural = (n: number, uno: string, varios: string) => `${n} ${n === 1 ? uno : varios}`;

/** Tablero del Administrador funcional (T054, T111): saludo, franja de cifras, proceso con foto y mis procesos. */
export function TableroAdministrador({ usuario }: { usuario: Usuario }) {
  const procesos = useProcesos();
  const enCurso = activos(procesos.data);
  const cargas = useCargasConErrores(enCurso);
  const porAprobar = usePorAprobar(enCurso);
  const destacado = enCurso[0];
  const preparacion = usePreparacion(destacado ? [destacado] : []);

  const valor = <T,>(error: unknown, dato: T | undefined) => (procesos.error || error ? null : dato);
  const enPreparacion = valor(null, procesos.data ? enCurso.length : undefined);
  const conErrores = valor(cargas.error, cargas.datos);
  const esperan = valor(porAprobar.error, porAprobar.datos?.length);
  const cifras = [enPreparacion, conErrores, esperan];
  const listas = cifras.every((v) => typeof v === 'number');
  const tareas = cifras.reduce<number>((s, v) => s + (typeof v === 'number' ? v : 0), 0);
  const faltantes = destacado ? preparacion.datos?.get(destacado.id)?.faltantes : undefined;
  const paso = faltantes ? pasoActual(faltantes.length) : undefined;

  return (
    <>
      <Saludo
        titulo={`${saludo()}, ${nombreCorto(usuario)}.`}
        intro={
          listas ? (
            <>
              Tiene <strong>{plural(tareas, 'tarea pendiente', 'tareas pendientes')}</strong> en {plural(enCurso.length, 'proceso', 'procesos')}.
            </>
          ) : undefined
        }
        accion={
          <BotonEnlace a="/procesos" icono="mas">
            Nuevo proceso
          </BotonEnlace>
        }
      />
      <FranjaCifras
        celdas={[
          { titulo: 'Procesos en preparación', valor: enPreparacion, enlace: '/procesos', textoEnlace: 'Ver procesos' },
          { titulo: 'Cargas con errores', valor: conErrores, tono: 'error', enlace: '/cargas', textoEnlace: 'Revisar errores' },
          { titulo: 'Esperan aprobación DIGEP', valor: esperan, tono: 'acento', enlace: '/oferta', textoEnlace: 'Ver pendientes' },
        ]}
      />
      <div className={destacado ? estilos.par : undefined}>
        {destacado && (
          <TarjetaFoto
            chip={preparacion.error ? 'Avance no disponible' : paso ? `Paso ${paso} de ${PASOS_PREPARACION}` : undefined}
            titulo={nombre(destacado)}
            tituloOculto="SERUMS "
            avance={paso ? { actual: paso, total: PASOS_PREPARACION, etiqueta: `Avance de SERUMS ${nombre(destacado)}` } : undefined}
            enlace={{ a: `/procesos/${destacado.id}`, texto: `Continuar con ${nombre(destacado)}` }}
          />
        )}
        <Bloque titulo="Mis procesos" fuente={fuenteDe(procesos)} vacio="Aún no hay procesos. Cree el primero desde Procesos." esVacio={(ps) => ps.length === 0}>
          {(ps) => <TablaLigera titulo="Procesos que administra" columnas={COLUMNAS} filas={ps} clave={(p) => p.id} />}
        </Bloque>
      </div>
    </>
  );
}
