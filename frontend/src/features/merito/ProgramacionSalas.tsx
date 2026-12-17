import { useEffect, useState } from 'react';
import type { Usuario } from '../../api/consultas';
import {
  aprobarSalas,
  guardarSalas,
  listarConductores,
  obtenerProgramaSalas,
  publicarSalas,
  type ConductorHabilitado,
  type FaseMerito,
  type ProgramaAdjudicacion,
  type SalaProgramada,
} from '../../api/merito';
import {
  Aviso,
  Boton,
  Campo,
  EncabezadoPagina,
  Huella,
  Insignia,
  Selector,
  TablaLigera,
  Tarjeta,
  anunciar,
  type ColumnaLigera,
} from '../../diseno';

const OPCIONES_FASE = [
  ['REMUNERADA', 'Remunerada'],
  ['EQUIVALENTE', 'Equivalente'],
] as const;

const COLUMNAS_SALAS: ColumnaLigera<SalaProgramada>[] = [
  { titulo: 'Profesión', celda: (s) => s.profesion },
  { titulo: 'Sala', celda: (s) => s.nombre, principal: true },
  { titulo: 'Puestos', celda: (s) => `${s.puestoDesde} – ${s.puestoHasta}` },
  { titulo: 'Horario (Lima)', celda: (s) => `${s.inicio} → ${s.fin}` },
  { titulo: 'Conductor', celda: (s) => s.conductorUsuario },
];

export function ProgramacionSalas({ procesoId, usuario }: { procesoId: string; usuario: Usuario }) {
  const [fase, setFase] = useState<FaseMerito>('REMUNERADA');
  const [programa, setPrograma] = useState<ProgramaAdjudicacion | null>(null);
  const [salas, setSalas] = useState<SalaProgramada[]>([]);
  const [conductores, setConductores] = useState<ConductorHabilitado[]>([]);
  const [resolucion, setResolucion] = useState('');
  const [ocupado, setOcupado] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [mensaje, setMensaje] = useState<string | null>(null);

  const [prof, setProf] = useState('MEDICINA');
  const [nombre, setNombre] = useState('Medicina — Sala 1');
  const [desde, setDesde] = useState('1');
  const [hasta, setHasta] = useState('1');
  const [inicio, setInicio] = useState('2026-10-01T14:00:00Z');
  const [fin, setFin] = useState('2026-10-01T16:00:00Z');
  const [conductor, setConductor] = useState('conductor1');

  const roles = usuario.roles.map(String);
  const esAdmin = roles.includes('administrador_funcional');
  const esAprobador = roles.includes('aprobador_digep');
  const esComite = roles.includes('comite_central');

  useEffect(() => {
    let activo = true;
    Promise.allSettled([listarConductores(), obtenerProgramaSalas(procesoId, fase)]).then(([cRes, pRes]) => {
      if (!activo) return;
      setError(null);
      if (cRes.status === 'fulfilled') {
        setConductores(cRes.value.conductores);
        if (cRes.value.conductores[0]) {
          setConductor((prev) => prev || cRes.value.conductores[0].usuario);
        }
      }
      if (pRes.status === 'fulfilled') {
        setPrograma(pRes.value);
        setSalas(pRes.value.salas);
      } else {
        setPrograma(null);
      }
    });
    return () => {
      activo = false;
    };
  }, [procesoId, fase]);

  function agregarSala() {
    setSalas((prev) => [
      ...prev,
      {
        profesion: prof.trim().toUpperCase(),
        nombre: nombre.trim(),
        puestoDesde: Number(desde) || 1,
        puestoHasta: Number(hasta) || 1,
        inicio: inicio.trim(),
        fin: fin.trim(),
        conductorUsuario: conductor,
      },
    ]);
  }

  async function manejarGuardar() {
    setOcupado(true);
    setError(null);
    setMensaje(null);
    try {
      const p = await guardarSalas(procesoId, fase, salas);
      setPrograma(p);
      setSalas(p.salas);
      setMensaje('Programa de salas validado y guardado en borrador.');
      anunciar('Programa de salas guardado.');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'El programa contiene errores de cobertura o horario.');
    } finally {
      setOcupado(false);
    }
  }

  async function manejarAprobar() {
    setOcupado(true);
    setError(null);
    setMensaje(null);
    try {
      const p = await aprobarSalas(procesoId, fase, resolucion.trim());
      setPrograma(p);
      setMensaje('Programa de salas aprobado por DIGEP.');
      anunciar('Programa de salas aprobado.');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo aprobar el programa.');
    } finally {
      setOcupado(false);
    }
  }

  async function manejarPublicar() {
    setOcupado(true);
    setError(null);
    setMensaje(null);
    try {
      const p = await publicarSalas(procesoId, fase);
      setPrograma(p);
      setMensaje('Programa publicado y turnos congelados para la Spec 005.');
      anunciar('Programa de salas publicado.');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo publicar el programa.');
    } finally {
      setOcupado(false);
    }
  }

  const editable = esAdmin && (!programa || programa.estado === 'BORRADOR');
  const opcionesConductores: readonly (readonly [string, string])[] =
    conductores.length > 0
      ? conductores.map((c) => [c.usuario, c.nombre] as const)
      : ([['conductor1', 'conductor1']] as const);

  return (
    <div className="pila-l">
      <EncabezadoPagina
        titulo="Programación de salas y turnos"
        detalle="Cobertura del 100 % de aptos sin vacíos, sin choques de horario ni conflictos de interés"
        acciones={
          <Selector etiqueta="Fase" valor={fase} opciones={OPCIONES_FASE} alCambiar={(v) => setFase(v as FaseMerito)} />
        }
      />

      {error && (
        <Aviso tono="error" titulo="Validación de salas" vivo>
          {error}
        </Aviso>
      )}
      {mensaje && (
        <Aviso tono="exito" titulo="Programa actualizado" vivo>
          {mensaje}
        </Aviso>
      )}

      {programa && (
        <Tarjeta titulo="Estado del programa" vidrio>
          <div className="pila-s">
            <div>
              Estado actual:{' '}
              <Insignia texto={programa.estado} tono={programa.estado === 'PUBLICADO' ? 'exito' : 'info'} />
            </div>
            {programa.huellaEntrega && <Huella valor={programa.huellaEntrega} etiqueta="Huella de entrega a Spec 005" />}
          </div>
        </Tarjeta>
      )}

      {editable && (
        <Tarjeta titulo="Agregar sala al borrador" vidrio>
          <div className="pila-m">
            <div className="fila-m">
              <Campo etiqueta="Profesión" value={prof} onChange={(e) => setProf(e.target.value)} />
              <Campo etiqueta="Nombre de sala" value={nombre} onChange={(e) => setNombre(e.target.value)} />
              <Campo etiqueta="Puesto desde" value={desde} onChange={(e) => setDesde(e.target.value)} />
              <Campo etiqueta="Puesto hasta" value={hasta} onChange={(e) => setHasta(e.target.value)} />
            </div>
            <div className="fila-m">
              <Campo etiqueta="Inicio (ISO-8601)" value={inicio} onChange={(e) => setInicio(e.target.value)} />
              <Campo etiqueta="Fin (ISO-8601)" value={fin} onChange={(e) => setFin(e.target.value)} />
              <Selector etiqueta="Conductor de sala" valor={conductor} opciones={opcionesConductores} alCambiar={setConductor} />
            </div>
            <div className="fila-s">
              <Boton variante="secundario" onClick={agregarSala}>
                Añadir sala
              </Boton>
              <Boton variante="primario" cargando={ocupado} onClick={() => void manejarGuardar()}>
                Validar y guardar borrador
              </Boton>
            </div>
          </div>
        </Tarjeta>
      )}

      <Tarjeta titulo="Salas del programa" vidrio>
        {salas.length === 0 ? (
          <Aviso tono="info">Aún no hay salas registradas.</Aviso>
        ) : (
          <TablaLigera
            titulo="Salas programadas"
            columnas={COLUMNAS_SALAS}
            filas={salas}
            clave={(s) => s.id ?? `${s.profesion}-${s.puestoDesde}-${s.nombre}`}
            desplazable
          />
        )}
      </Tarjeta>

      {esAprobador && programa?.estado === 'BORRADOR' && (
        <Tarjeta titulo="Aprobación DIGEP" vidrio>
          <div className="fila-m">
            <Campo etiqueta="Resolución Directoral" value={resolucion} onChange={(e) => setResolucion(e.target.value)} />
            <Boton variante="primario" cargando={ocupado} onClick={() => void manejarAprobar()}>
              Aprobar programa
            </Boton>
          </div>
        </Tarjeta>
      )}

      {esComite && programa?.estado === 'APROBADO' && (
        <Tarjeta titulo="Publicación oficial (Comité Central)" vidrio>
          <Boton variante="primario" cargando={ocupado} onClick={() => void manejarPublicar()}>
            Publicar programa y congelar turnos
          </Boton>
        </Tarjeta>
      )}
    </div>
  );
}
