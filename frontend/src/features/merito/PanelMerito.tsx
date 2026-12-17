import { useCallback, useEffect, useMemo, useState } from 'react';
import type { Usuario } from '../../api/consultas';
import {
  aprobarMerito,
  calcularMerito,
  obtenerMerito,
  publicarMerito,
  type DetalleCalculoMerito,
  type FaseMerito,
  type PosicionMerito,
} from '../../api/merito';
import {
  Aviso,
  Boton,
  Campo,
  EncabezadoPagina,
  FranjaCifras,
  Huella,
  Insignia,
  Selector,
  TablaLigera,
  Tarjeta,
  anunciar,
  type ColumnaLigera,
} from '../../diseno';
import { SorteoVerificable, type GrupoEmpatado } from './SorteoVerificable';

const OPCIONES_FASE = [
  ['REMUNERADA', 'Remunerada'],
  ['EQUIVALENTE', 'Equivalente'],
] as const;

const COLUMNAS: ColumnaLigera<PosicionMerito>[] = [
  { titulo: 'Puesto', celda: (p) => String(p.puesto), numerica: true },
  { titulo: 'Profesión', celda: (p) => p.profesion },
  { titulo: 'Documento', celda: (p) => p.documentoEnmascarado },
  { titulo: 'Postulante', celda: (p) => p.nombreCompleto, principal: true },
  { titulo: 'Nota', celda: (p) => p.notaEvaluacion, numerica: true },
  { titulo: 'PPP', celda: (p) => p.pppVerificado, numerica: true },
  { titulo: 'Puntaje final', celda: (p) => <strong>{p.puntajeFinal}</strong>, numerica: true },
  {
    titulo: 'Desempate',
    celda: (p) =>
      p.empatePendiente ? (
        <Insignia texto="Empate pendiente" tono="error" />
      ) : p.sorteoActaId ? (
        <Insignia texto="Sorteo verificado" tono="info" />
      ) : (
        <Insignia texto="Orden estricto" tono="exito" />
      ),
  },
];

export function PanelMerito({ procesoId, usuario }: { procesoId: string; usuario: Usuario }) {
  const [fase, setFase] = useState<FaseMerito>('REMUNERADA');
  const [profesion, setProfesion] = useState('');
  const [detalle, setDetalle] = useState<DetalleCalculoMerito | null>(null);
  const [cargando, setCargando] = useState(true);
  const [ocupado, setOcupado] = useState(false);
  const [resolucion, setResolucion] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [mensaje, setMensaje] = useState<string | null>(null);

  const roles = usuario.roles.map(String);
  const esAdmin = roles.includes('administrador_funcional');
  const esAprobador = roles.includes('aprobador_digep');
  const esComite = roles.includes('comite_central');

  const [refresco, setRefresco] = useState(0);
  const cargar = useCallback(() => setRefresco((n) => n + 1), []);

  useEffect(() => {
    let activo = true;
    obtenerMerito(procesoId, fase, profesion)
      .then((d) => {
        if (!activo) return;
        setError(null);
        setDetalle(d);
        setCargando(false);
      })
      .catch((e) => {
        if (!activo) return;
        setDetalle(null);
        if (e instanceof Error && !e.message.includes('Aún no existe')) {
          setError(e.message);
        }
        setCargando(false);
      });
    return () => {
      activo = false;
    };
  }, [procesoId, fase, profesion, refresco]);

  const gruposPendientes = useMemo<GrupoEmpatado[]>(() => {
    if (!detalle) return [];
    const mapa = new Map<string, GrupoEmpatado>();
    for (const p of detalle.posiciones) {
      if (p.empatePendiente && p.grupoEmpate) {
        const prev = mapa.get(p.grupoEmpate);
        mapa.set(p.grupoEmpate, {
          profesion: p.profesion,
          grupoClave: p.grupoEmpate,
          cantidad: (prev?.cantidad ?? 0) + 1,
        });
      }
    }
    return [...mapa.values()];
  }, [detalle]);

  async function manejarCalcular() {
    setOcupado(true);
    setError(null);
    setMensaje(null);
    try {
      await calcularMerito(procesoId, fase);
      setMensaje('Orden de mérito calculado con éxito.');
      anunciar('Orden de mérito calculado.');
      await cargar();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo calcular el orden de mérito.');
    } finally {
      setOcupado(false);
    }
  }

  async function manejarAprobar() {
    if (resolucion.trim().length < 3) {
      setError('Ingrese un número de Resolución Directoral válido.');
      return;
    }
    setOcupado(true);
    setError(null);
    setMensaje(null);
    try {
      await aprobarMerito(procesoId, fase, resolucion.trim());
      setMensaje('Orden de mérito aprobado por DIGEP.');
      anunciar('Orden de mérito aprobado.');
      await cargar();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo aprobar el orden de mérito.');
    } finally {
      setOcupado(false);
    }
  }

  async function manejarPublicar() {
    setOcupado(true);
    setError(null);
    setMensaje(null);
    try {
      await publicarMerito(procesoId, fase);
      setMensaje('Listados oficiales de aptos y no aptos publicados.');
      anunciar('Orden de mérito publicado oficialmente.');
      await cargar();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo publicar el orden de mérito.');
    } finally {
      setOcupado(false);
    }
  }

  return (
    <div className="pila-l">
      <EncabezadoPagina
        titulo="Orden de mérito"
        detalle="Cálculo exacto (truncado a 4 decimales), sorteo verificable y publicación oficial enmascarada"
        acciones={
          <div className="fila-s">
            <Selector etiqueta="Fase" valor={fase} opciones={OPCIONES_FASE} alCambiar={(v) => setFase(v as FaseMerito)} />
            {esAdmin && (
              <Boton variante="primario" cargando={ocupado} onClick={() => void manejarCalcular()}>
                Calcular orden de mérito
              </Boton>
            )}
          </div>
        }
      />

      {error && (
        <Aviso tono="error" titulo="Atención" vivo>
          {error}
        </Aviso>
      )}
      {mensaje && (
        <Aviso tono="exito" titulo="Operación completada" vivo>
          {mensaje}
        </Aviso>
      )}

      {!cargando && !detalle && (
        <Aviso tono="info" titulo="Sin cálculo disponible">
          Aún no se ha calculado el orden de mérito para la fase {fase}. El Administrador funcional puede iniciarlo tras el cierre de la revisión (Spec 003).
        </Aviso>
      )}

      {detalle && (
        <>
          <FranjaCifras
            celdas={[
              { titulo: 'Estado', valor: detalle.calculo.estado, tono: detalle.calculo.estado === 'PUBLICADO' ? 'acento' : 'neutro' },
              { titulo: 'Postulantes aptos', valor: detalle.calculo.totalAptos },
              { titulo: 'No aptos', valor: detalle.calculo.totalNoAptos },
              {
                titulo: 'Empates pendientes',
                valor: detalle.calculo.empatesPendientes,
                tono: detalle.calculo.empatesPendientes > 0 ? 'error' : 'neutro',
              },
            ]}
          />

          <Tarjeta titulo="Integridad y gobierno" vidrio>
            <div className="pila-m">
              <Huella valor={detalle.calculo.huellaCalculo} etiqueta="Huella del cálculo" />
              {detalle.calculo.huellaPublicacion && (
                <Huella valor={detalle.calculo.huellaPublicacion} etiqueta="Huella publicada" />
              )}

              {esAprobador && detalle.calculo.estado === 'BORRADOR' && (
                <div className="fila-m">
                  <Campo
                    etiqueta="Resolución Directoral DIGEP"
                    ayuda="Requerida para aprobar el orden de mérito (separación de funciones)."
                    value={resolucion}
                    onChange={(e) => setResolucion(e.target.value)}
                  />
                  <Boton
                    variante="primario"
                    cargando={ocupado}
                    disabled={detalle.calculo.empatesPendientes > 0}
                    onClick={() => void manejarAprobar()}
                  >
                    Aprobar orden de mérito
                  </Boton>
                </div>
              )}

              {esComite && detalle.calculo.estado === 'APROBADO' && (
                <div className="fila-s">
                  <Boton variante="primario" cargando={ocupado} onClick={() => void manejarPublicar()}>
                    Publicar oficialmente (Comité Central)
                  </Boton>
                </div>
              )}
            </div>
          </Tarjeta>

          <SorteoVerificable
            procesoId={procesoId}
            fase={fase}
            puedeSortear={esAdmin && detalle.calculo.estado === 'BORRADOR'}
            gruposPendientes={gruposPendientes}
            actas={detalle.actasSorteo}
            alCompletar={() => void cargar()}
          />

          <Tarjeta titulo="Posiciones calculadas (documento enmascarado)" vidrio>
            <div className="pila-m">
              <Campo
                etiqueta="Filtrar por código de profesión"
                ayuda="Ejemplo: MEDICINA, ENFERMERIA (vacío muestra todas)."
                value={profesion}
                onChange={(e) => setProfesion(e.target.value)}
              />
              {detalle.posiciones.length === 0 ? (
                <Aviso tono="info">No hay posiciones para el filtro seleccionado.</Aviso>
              ) : (
                <TablaLigera
                  titulo="Posiciones de orden de mérito"
                  columnas={COLUMNAS}
                  filas={detalle.posiciones}
                  clave={(p) => `${p.profesion}-${p.puesto}`}
                  desplazable
                />
              )}
            </div>
          </Tarjeta>
        </>
      )}
    </div>
  );
}
