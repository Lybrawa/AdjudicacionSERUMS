import type { Usuario } from '../../api/consultas';
import { BotonEnlace, Insignia, Tabla, TarjetaCifra } from '../../diseno';
import type { Proceso } from '../procesos/api';
import { Bloque, fuenteDe } from './Bloque';
import { activos, useCargasConErrores, usePorAprobar, usePreparacion, useProcesos } from './consultas';
import { PASOS_PREPARACION, TABLEROS, nombreCorto, pasoActual, saludo } from './configuracion';

const COLUMNAS = [
  { titulo: 'Proceso', celda: (p: Proceso) => p.nombre ?? `${p.anio}-${p.periodo}` },
  { titulo: 'Estado', celda: (p: Proceso) => <Insignia estado={p.estado} /> },
  {
    titulo: 'Acción',
    celda: (p: Proceso) => (
      <BotonEnlace a={`/procesos/${p.id}`} variante="fantasma">
        Abrir{' '}<span className="solo-lector">el proceso {p.nombre}</span>
      </BotonEnlace>
    ),
  },
];

/** Tablero del Administrador funcional (T054): saludo, 3 cifras, proceso destacado y mis procesos. */
export function TableroAdministrador({ usuario }: { usuario: Usuario }) {
  const procesos = useProcesos();
  const enCurso = activos(procesos.data);
  const cargas = useCargasConErrores(enCurso);
  const porAprobar = usePorAprobar(enCurso);
  const preparacion = usePreparacion(enCurso.slice(0, 1));
  const [c1, c2, c3] = TABLEROS.administrador_funcional.cifras;

  const valores = [procesos.data ? enCurso.length : null, cargas.datos ?? null, porAprobar.datos?.length ?? null];
  const listos = valores.every((v) => v !== null);
  const tareas = valores.reduce<number>((s, v) => s + (v ?? 0), 0);
  const destacado = enCurso[0];

  return (
    <div className="pila-l">
      <div className="pila-s">
        <h1>
          {saludo()}, {nombreCorto(usuario)}.
        </h1>
        {listos && (
          <p>
            Tiene {tareas} {tareas === 1 ? 'tarea pendiente' : 'tareas pendientes'} en {enCurso.length} {enCurso.length === 1 ? 'proceso' : 'procesos'}.
          </p>
        )}
      </div>
      <div className="rejilla">
        {[c1, c2, c3].map((c, i) => (
          <TarjetaCifra key={c.titulo} titulo={c.titulo} valor={valores[i]} tono={c.tono} enlace={c.enlace} />
        ))}
      </div>
      {destacado && (
        <Bloque titulo="Proceso destacado" fuente={preparacion} vacio="Sin datos de preparación.">
          {(m) => {
            const faltantes = m.get(destacado.id)?.faltantes ?? [];
            return (
              <div className="pila">
                <p>
                  <b>{destacado.nombre}</b> · Paso {pasoActual(faltantes.length)} de {PASOS_PREPARACION}
                </p>
                {faltantes.length > 0 && <p>Falta: {faltantes.join(', ')}.</p>}
                <div>
                  <BotonEnlace a={`/procesos/${destacado.id}`} icono="siguiente">
                    Continuar con {destacado.nombre}
                  </BotonEnlace>
                </div>
              </div>
            );
          }}
        </Bloque>
      )}
      <Bloque titulo="Mis procesos" fuente={fuenteDe(procesos)} vacio="Aún no hay procesos. Cree el primero desde Procesos." esVacio={(ps) => ps.length === 0}>
        {(ps) => <Tabla titulo="Procesos y su estado" columnas={COLUMNAS} filas={ps} clave={(p) => p.id} controlDensidad={false} />}
      </Bloque>
    </div>
  );
}
