import { useState, type FormEvent } from 'react';
import { ErrorApi, peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import { Aviso, Boton, Campo, Cifra, Icono, MensajeProblema, Pestanas } from '../../diseno';
import estilos from './ConfiguracionForm.module.css';
import {
  ETAPAS,
  claves,
  type ClaveRegla,
  type Configuracion,
  type ConfiguracionEntrada,
  type HitoCatalogo,
  type Regla,
} from './api';

/** Texto de ayuda de un hito: su código y si es obligatorio (RN-048). */
function ayudaHito(h: HitoCatalogo): string {
  const fase = h.etapa === 'ADJUDICACION_REMUNERADA' ? 'REMUNERADA' : h.etapa === 'ADJUDICACION_EQUIVALENTE' ? 'EQUIVALENTE' : null;
  const obligatorio = !h.obligatorio ? 'Opcional' : fase ? `Obligatorio si las fases incluyen ${fase}` : 'Obligatorio';
  return `${h.codigo} · ${obligatorio}`;
}

type Fechas = Record<string, { inicio: string; fin: string }>;

/** Valor de la API → texto del campo. */
function aTexto(valor: unknown): string {
  if (Array.isArray(valor)) return valor.join(', ');
  if (valor === null || valor === undefined) return '';
  return String(valor);
}

/** Texto del campo → valor tipado según la clave. Si no se puede convertir se envía tal cual y la API
 *  responde qué está mal. */
function aValor(texto: string, tipo: ClaveRegla['tipo_valor']): unknown {
  const t = texto.trim();
  const lista = tipo === 'lista' || tipo === 'lista_ordenada';
  // Una lista vacía es un valor válido (p. ej. sin bonificaciones, RN-005), no un valor ausente.
  if (t === '') return lista ? [] : null;
  if (lista) {
    return t
      .split(',')
      .map((x) => x.trim())
      .filter(Boolean);
  }
  const n = Number(t.replace(',', '.'));
  return Number.isFinite(n) ? n : t;
}

const dos = (n: number) => String(n).padStart(2, '0');

/** ISO → valor de <input type="datetime-local"> en la hora del navegador. */
function aLocal(iso: string): string {
  const d = new Date(iso);
  return `${d.getFullYear()}-${dos(d.getMonth() + 1)}-${dos(d.getDate())}T${dos(d.getHours())}:${dos(d.getMinutes())}`;
}

/** Secciones del paso 1 (002): las reglas y una por etapa del cronograma, en pestañas como el
 *  prototipo v9, para no mostrar más de cuarenta campos seguidos. */
const SECCIONES: readonly { id: string; titulo: string }[] = [
  { id: 'reglas', titulo: 'Reglas' },
  { id: 'CONVOCATORIA', titulo: 'Convocatoria' },
  { id: 'INSCRIPCION', titulo: 'Inscripción' },
  { id: 'ADJUDICACION_REMUNERADA', titulo: 'Adjudicación remunerada' },
  { id: 'ADJUDICACION_EQUIVALENTE', titulo: 'Adjudicación equivalente' },
  { id: 'INICIO_E_INDUCCION', titulo: 'Inicio e inducción' },
];

const ayudaTipo: Record<ClaveRegla['tipo_valor'], string> = {
  decimal: 'Número; use punto o coma decimal.',
  entero: 'Número entero.',
  lista: 'Valores separados por comas; puede quedar vacía.',
  lista_ordenada: 'Valores separados por comas, en orden.',
};

interface Props {
  procesoId: string;
  /** Solo el Administrador funcional con el proceso en preparación puede guardar. */
  editable: boolean;
}

/** Formulario de la configuración del proceso: un campo por clave con su norma, el cronograma y el
 *  motivo desde la versión 2 (FR-002 a FR-007). Guardar crea siempre una versión nueva. */
export function ConfiguracionForm({ procesoId, editable }: Props) {
  const catalogo = useConsulta<ClaveRegla[]>(claves.clavesRegla, '/claves-regla');
  const hitos = useConsulta<HitoCatalogo[]>(claves.hitosCronograma, '/hitos-cronograma');
  const config = useConsulta<Configuracion>(
    [...claves.proceso(procesoId), 'configuracion'],
    `/procesos/${procesoId}/configuracion`,
  );
  const sinConfiguracion = config.error instanceof ErrorApi && config.error.status === 404;
  const [guardada, setGuardada] = useState<number | null>(null);

  if (catalogo.isPending || hitos.isPending || (config.isPending && !sinConfiguracion))
    return <p role="status">Cargando configuración…</p>;
  if (catalogo.error) return <MensajeProblema error={catalogo.error} />;
  if (hitos.error) return <MensajeProblema error={hitos.error} />;
  if (config.error && !sinConfiguracion) return <MensajeProblema error={config.error} />;

  const vigente = sinConfiguracion ? undefined : config.data;
  // La clave reinicia el formulario con los valores de cada versión nueva.
  return (
    <Formulario
      key={vigente?.numero ?? 0}
      procesoId={procesoId}
      editable={editable}
      catalogo={catalogo.data}
      hitos={hitos.data}
      vigente={vigente}
      guardada={guardada}
      onGuardada={setGuardada}
    />
  );
}

function valoresIniciales(vigente: Configuracion | undefined) {
  const valores: Record<string, string> = {};
  const normas: Record<string, string> = {};
  const fechas: Fechas = {};
  for (const r of vigente?.reglas ?? []) {
    valores[r.clave] = aTexto(r.valor);
    normas[r.clave] = r.norma;
  }
  for (const h of vigente?.cronograma ?? []) fechas[h.hito] = { inicio: aLocal(h.inicio), fin: aLocal(h.fin) };
  return { valores, normas, fechas };
}

interface PropsFormulario extends Props {
  catalogo: ClaveRegla[];
  hitos: HitoCatalogo[];
  vigente: Configuracion | undefined;
  guardada: number | null;
  onGuardada: (numero: number | null) => void;
}

function Formulario({ procesoId, editable, catalogo, hitos, vigente, guardada, onGuardada }: PropsFormulario) {
  const [inicial] = useState(() => valoresIniciales(vigente));
  const [valores, setValores] = useState(inicial.valores);
  const [normas, setNormas] = useState(inicial.normas);
  const [fechas, setFechas] = useState(inicial.fechas);
  const [motivo, setMotivo] = useState('');
  const [seccion, setSeccion] = useState('reglas');

  const numeroVisto = vigente?.numero ?? 0;
  const guardar = useOperacion(
    (entrada: ConfiguracionEntrada) =>
      peticion<Configuracion>(`/procesos/${procesoId}/configuracion`, {
        metodo: 'PUT',
        cuerpo: entrada,
        version: numeroVisto,
      }),
    [claves.proceso(procesoId)],
  );

  function enviar(ev: FormEvent) {
    ev.preventDefault();
    onGuardada(null);
    const reglas: Regla[] = [];
    for (const k of catalogo) {
      const texto = valores[k.clave] ?? '';
      const norma = normas[k.clave] ?? '';
      if (texto.trim() === '' && norma.trim() === '') continue;
      reglas.push({ clave: k.clave, valor: aValor(texto, k.tipo_valor), norma: norma.trim() });
    }
    const cronograma = hitos
      .filter(({ codigo }) => fechas[codigo]?.inicio && fechas[codigo]?.fin)
      .map(({ codigo }) => ({
        hito: codigo,
        inicio: new Date(fechas[codigo].inicio).toISOString(),
        fin: new Date(fechas[codigo].fin).toISOString(),
      }));
    const entrada: ConfiguracionEntrada = { reglas, cronograma };
    if (numeroVisto >= 1) entrada.motivo = motivo.trim();
    guardar.mutate(entrada, {
      onSuccess: (c) => onGuardada(c.numero),
    });
  }

  const iSeccion = SECCIONES.findIndex((x) => x.id === seccion);
  // Una regla está llena si tiene valor o norma: una lista vacía con su norma es válida (RN-005).
  const conValor = catalogo.filter((k) => (valores[k.clave] ?? '').trim() !== '' || (normas[k.clave] ?? '').trim() !== '').length;
  const pestanas = SECCIONES.map((x) => ({ id: x.id, titulo: x.titulo }));

  const fecha = (hito: string, campo: 'inicio' | 'fin', valor: string) =>
    setFechas((f) => ({ ...f, [hito]: { ...{ inicio: '', fin: '' }, ...f[hito], [campo]: valor } }));

  return (
    <form onSubmit={enviar} noValidate={false} aria-describedby="estado-configuracion" className={estilos.formulario}>
      <p id="estado-configuracion" className={estilos.estado}>
        {vigente
          ? `Versión vigente: ${vigente.numero}${vigente.completa ? ' (completa)' : ' (incompleta)'}.`
          : 'El proceso aún no tiene configuración.'}
      </p>
      {vigente && !vigente.completa && vigente.faltantes && vigente.faltantes.length > 0 && (
        <Aviso tono="info" titulo="Para que la configuración esté completa falta:">
          <ul className={estilos.faltantes}>
            {vigente.faltantes.map((f) => (
              <li key={f}>{f}</li>
            ))}
          </ul>
        </Aviso>
      )}

      <Pestanas etiqueta="Secciones de la configuración" pestanas={pestanas} activa={seccion} alCambiar={setSeccion}>
        {seccion === 'reglas' ? (
          <fieldset disabled={!editable || guardar.isPending} className={estilos.bloque}>
            <legend className="solo-lector">Reglas del proceso</legend>
            <p className={estilos.estado}>
              Cada regla lleva su valor y la norma, resolución o numeral del instructivo que lo sustenta.{' '}
              <Cifra>{conValor}</Cifra> de <Cifra>{catalogo.length}</Cifra> reglas llenas.
            </p>
            {catalogo.map((k) => (
              <div key={k.clave} className={estilos.grupo}>
                <Campo
                  etiqueta={k.clave}
                  ayuda={[k.descripcion, ayudaTipo[k.tipo_valor]].filter(Boolean).join(' · ')}
                  inputMode={k.tipo_valor === 'decimal' ? 'decimal' : k.tipo_valor === 'entero' ? 'numeric' : undefined}
                  value={valores[k.clave] ?? ''}
                  onChange={(e) => setValores((v) => ({ ...v, [k.clave]: e.target.value }))}
                />
                <Campo
                  etiqueta={`Norma de ${k.clave}`}
                  value={normas[k.clave] ?? ''}
                  onChange={(e) => setNormas((n) => ({ ...n, [k.clave]: e.target.value }))}
                />
              </div>
            ))}
          </fieldset>
        ) : (
          <fieldset disabled={!editable || guardar.isPending} className={estilos.bloque}>
            <legend className="solo-lector">{ETAPAS.find(([e]) => e === seccion)?.[1]}</legend>
            <p className={estilos.estado}>Cronograma: fecha y hora de inicio y fin de cada hito, en hora de Lima.</p>
            {hitos
              .filter((h) => h.etapa === seccion)
              .map((h) => (
                <div key={h.codigo} className={estilos.grupo}>
                  <Campo
                    etiqueta={`${h.nombre}: inicio`}
                    ayuda={ayudaHito(h)}
                    type="datetime-local"
                    value={fechas[h.codigo]?.inicio ?? ''}
                    onChange={(e) => fecha(h.codigo, 'inicio', e.target.value)}
                  />
                  <Campo
                    etiqueta={`${h.nombre}: fin`}
                    type="datetime-local"
                    value={fechas[h.codigo]?.fin ?? ''}
                    onChange={(e) => fecha(h.codigo, 'fin', e.target.value)}
                  />
                </div>
              ))}
          </fieldset>
        )}
        <div className={estilos.navegar}>
          {iSeccion > 0 && (
            <Boton variante="secundario" icono="anterior" type="button" onClick={() => setSeccion(SECCIONES[iSeccion - 1].id)}>
              {SECCIONES[iSeccion - 1].titulo}
            </Boton>
          )}
          {iSeccion < SECCIONES.length - 1 && (
            <Boton variante="secundario" type="button" onClick={() => setSeccion(SECCIONES[iSeccion + 1].id)}>
              {SECCIONES[iSeccion + 1].titulo}
              <Icono nombre="siguiente" decorativo />
            </Boton>
          )}
        </div>
      </Pestanas>

      {editable && (
        <>
          {numeroVisto >= 1 && (
            <Campo
              etiqueta="Motivo del cambio"
              multilinea
              required
              value={motivo}
              onChange={(e) => setMotivo(e.target.value)}
            />
          )}
          <MensajeProblema error={guardar.error} />
          {guardada !== null && (
            <Aviso tono="exito" vivo>
              Versión {guardada} guardada.
            </Aviso>
          )}
          <div className={estilos.acciones}>
            <Boton type="submit" cargando={guardar.isPending}>
              {`Guardar versión ${numeroVisto + 1}`}
            </Boton>
          </div>
        </>
      )}
    </form>
  );
}
