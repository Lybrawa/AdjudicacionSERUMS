import { useState } from 'react';
import type { Usuario } from '../../api/consultas';
import {
  anularAdjudicacion,
  registrarIncidenciaAdjudicacion,
  type ControlPosteriorResultado,
} from '../../api/adjudicacion';
import { Aviso, Boton, Campo, EncabezadoPagina, Insignia, Selector, Tarjeta } from '../../diseno';

interface Props {
  usuario: Usuario;
}

export function ControlPosterior({ usuario }: Props) {
  const roles = usuario.roles.map(String);
  const esComite = roles.includes('comite_central');
  const esCoordinador = roles.includes('coordinador_regional');

  const [adjudicacionId, setAdjudicacionId] = useState('');
  const [tipoIncidencia, setTipoIncidencia] = useState<'ABANDONO' | 'RENUNCIA_INJUSTIFICADA'>('ABANDONO');
  const [resolucion, setResolucion] = useState('');
  const [motivo, setMotivo] = useState('');
  const [resultado, setResultado] = useState<ControlPosteriorResultado | null>(null);
  const [error, setError] = useState('');
  const [cargando, setCargando] = useState(false);

  async function enviar(modo: 'nulidad' | 'incidencia') {
    setCargando(true);
    setError('');
    setResultado(null);
    try {
      const res =
        modo === 'nulidad'
          ? await anularAdjudicacion(adjudicacionId.trim(), resolucion.trim(), motivo.trim())
          : await registrarIncidenciaAdjudicacion(
              adjudicacionId.trim(),
              tipoIncidencia,
              resolucion.trim(),
              motivo.trim(),
            );
      setResultado(res);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'No se pudo registrar el acto de control posterior.');
    } finally {
      setCargando(false);
    }
  }

  return (
    <div className="pila-l">
      <EncabezadoPagina
        titulo="Control posterior de adjudicaciones"
        detalle="Nulidad (Comité Central) y registro de abandono o renuncia injustificada (Coordinador regional)"
      />

      {error && <Aviso tono="error">{error}</Aviso>}
      {resultado && (
        <Aviso tono="exito">
          {`Acto registrado: ${resultado.tipo} · Estado ${resultado.estadoAdjudicacion}${
            resultado.procesosInhabilitacion > 0
              ? ` · Inhabilitación por ${resultado.procesosInhabilitacion} procesos SERUMS`
              : ''
          }`}
        </Aviso>
      )}

      <Tarjeta titulo="Registrar acto motivado">
        <div className="pila-m">
          <Campo
            etiqueta="ID de adjudicación"
            value={adjudicacionId}
            onChange={(e) => setAdjudicacionId(e.target.value)}
            placeholder="UUID de la adjudicación"
          />
          <Campo
            etiqueta="Resolución u oficio"
            value={resolucion}
            onChange={(e) => setResolucion(e.target.value)}
            placeholder="Ej. RD-NUL-2026-015 u OF-DIRESA-004"
          />
          <Campo
            etiqueta="Motivo sustentado"
            value={motivo}
            onChange={(e) => setMotivo(e.target.value)}
            placeholder="Detalle normativo del control posterior"
          />

          {esCoordinador && (
            <Selector
              etiqueta="Causal de incidencia"
              valor={tipoIncidencia}
              opciones={[
                ['ABANDONO', 'Abandono (inhabilitación por 3 procesos)'],
                ['RENUNCIA_INJUSTIFICADA', 'Renuncia injustificada (inhabilitación por 2 procesos)'],
              ]}
              alCambiar={(v) => setTipoIncidencia(v as 'ABANDONO' | 'RENUNCIA_INJUSTIFICADA')}
            />
          )}

          <div className="fila-s">
            {esComite && (
              <Boton cargando={cargando} onClick={() => enviar('nulidad')}>
                Declarar nulidad de adjudicación
              </Boton>
            )}
            {esCoordinador && (
              <Boton cargando={cargando} onClick={() => enviar('incidencia')}>
                Registrar abandono / renuncia
              </Boton>
            )}
            {!esComite && !esCoordinador && (
              <Insignia texto="Solo Comité Central o Coordinador regional" tono="neutro" />
            )}
          </div>
        </div>
      </Tarjeta>
    </div>
  );
}
