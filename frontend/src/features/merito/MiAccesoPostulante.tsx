import { useEffect, useState } from 'react';
import type { Usuario } from '../../api/consultas';
import { peticion } from '../../api/cliente';
import { obtenerMiMerito } from '../../api/merito';
import { Aviso, EncabezadoPagina, Estado } from '../../diseno';
import { SalaAdjudicacion } from '../adjudicacion/SalaAdjudicacion';
import { MiMerito } from './MiMerito';

interface ProcesoBreve {
  id: string;
  nombre: string;
}

const SALA_ACTIVA_DEMO = 'b26c215e-891e-4a30-86f4-c9f4729cb00b';

/**
 * Muestra directamente el orden de mérito del proceso más reciente del postulante
 * al hacer clic en «Orden de mérito» en el menú lateral.
 */
export function MiMeritoDirecto() {
  const [procesoId, setProcesoId] = useState<string | null>(null);
  const [cargando, setCargando] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    let activo = true;
    peticion<ProcesoBreve[]>('/inscripcion/mis-procesos')
      .then((lista) => {
        if (!activo) return;
        setProcesoId(lista[0]?.id ?? null);
        setCargando(false);
      })
      .catch((e: unknown) => {
        if (!activo) return;
        setError(e instanceof Error ? e.message : 'No se pudieron consultar sus procesos.');
        setCargando(false);
      });
    return () => {
      activo = false;
    };
  }, []);

  if (cargando) return <Estado tipo="cargando" mensaje="Consultando su orden de mérito…" />;
  if (error) return <Aviso tono="error">{error}</Aviso>;
  if (!procesoId) {
    return (
      <div className="pila-l">
        <EncabezadoPagina titulo="Mi orden de mérito" detalle="Consulta de puntaje y turno asignado" />
        <Aviso tono="info">Aún no cuenta con un proceso SERUMS habilitado para consultar mérito.</Aviso>
      </div>
    );
  }
  return <MiMerito procesoId={procesoId} />;
}

/**
 * Abre directamente la sala de adjudicación asignada al postulante (o la sala activa para Conductor/Registrador).
 */
export function MiSalaDirecta({ usuario }: { usuario: Usuario }) {
  const roles = usuario.roles.map(String);
  const esOperador = roles.includes('conductor_sala') || roles.includes('registrador');

  const [salaId, setSalaId] = useState<string | null>(esOperador ? SALA_ACTIVA_DEMO : null);
  const [cargando, setCargando] = useState(!esOperador);
  const [error, setError] = useState('');

  useEffect(() => {
    if (esOperador) return;
    let activo = true;
    peticion<ProcesoBreve[]>('/inscripcion/mis-procesos')
      .then(async (lista) => {
        if (!activo) return;
        const pid = lista[0]?.id;
        if (!pid) {
          setCargando(false);
          return;
        }
        const mi = await obtenerMiMerito(pid, 'REMUNERADA');
        if (!activo) return;
        setSalaId(mi.turno?.salaId ?? null);
        setCargando(false);
      })
      .catch((e: unknown) => {
        if (!activo) return;
        setError(e instanceof Error ? e.message : 'No se pudo consultar su sala asignada.');
        setCargando(false);
      });
    return () => {
      activo = false;
    };
  }, [esOperador]);

  if (cargando) return <Estado tipo="cargando" mensaje="Buscando su sala de adjudicación…" />;
  if (error) return <Aviso tono="error">{error}</Aviso>;
  if (!salaId) {
    return (
      <div className="pila-l">
        <EncabezadoPagina titulo="Sala de adjudicación" detalle="Turno en tiempo real" />
        <Aviso tono="info">Aún no tiene una sala de adjudicación publicada para su turno.</Aviso>
      </div>
    );
  }
  return <SalaAdjudicacion salaId={salaId} usuario={usuario} />;
}
