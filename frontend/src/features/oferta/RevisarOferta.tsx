import { useState } from 'react';
import { ErrorApi, peticion } from '../../api/cliente';
import { useOperacion } from '../../api/consultas';
import { CampoTexto } from '../../components/CampoTexto';
import { MensajeProblema } from '../../components/MensajeProblema';
import type { OfertaVersion } from './api';

interface Props {
  procesoId: string;
  version: OfertaVersion;
  /** Usuario de la sesión: quien cargó la oferta no la aprueba (RN-010, RN-056). */
  usuario: string;
}

/** Decisión del Aprobador sobre la oferta en borrador (FR-014 a FR-016). Los totales y el detalle
 *  los muestra OfertaVigente junto a este panel. */
export function RevisarOferta({ procesoId, version, usuario }: Props) {
  const [resolucion, setResolucion] = useState('');
  const [observaciones, setObservaciones] = useState('');
  const [hecho, setHecho] = useState<string | null>(null);
  const ruta = `/procesos/${procesoId}/oferta/versiones/${version.id}`;
  const invalidar = [['procesos', procesoId]] as const;
  const aprobar = useOperacion(
    (r: string) => peticion<OfertaVersion>(`${ruta}/aprobar`, { metodo: 'POST', cuerpo: { resolucion: r } }),
    invalidar,
  );
  const devolver = useOperacion(
    (o: string) => peticion<OfertaVersion>(`${ruta}/devolver`, { metodo: 'POST', cuerpo: { observaciones: o } }),
    invalidar,
  );
  const ocupado = aprobar.isPending || devolver.isPending;
  const error = aprobar.error ?? devolver.error;

  if (version.creado_por === usuario) {
    return <p>Usted cargó esta oferta: otro Aprobador DIGEP debe revisarla (RN-010).</p>;
  }
  if (hecho) return <p role="status">{hecho}</p>;

  return (
    <div className="decision">
      <p>
        Revise los totales y el detalle de la versión {version.numero}, cargada por {version.creado_por}. Al aprobarla
        deja de ser editable.
      </p>
      <CampoTexto
        etiqueta="Número de resolución"
        ayuda="La resolución directoral de la DIGEP que aprueba la oferta (RN-009)."
        value={resolucion}
        onChange={(e) => setResolucion(e.target.value)}
      />
      <div className="acciones">
        <button
          type="button"
          className="boton boton-primario"
          disabled={resolucion.trim().length < 3 || ocupado}
          onClick={() => aprobar.mutate(resolucion.trim(), { onSuccess: () => setHecho('Oferta aprobada.') })}
        >
          {aprobar.isPending ? 'Aprobando…' : 'Aprobar oferta'}
        </button>
      </div>
      <CampoTexto
        etiqueta="Observaciones"
        ayuda="Al menos 5 caracteres; quien cargó la oferta las verá y deberá subir una versión corregida."
        multilinea
        value={observaciones}
        onChange={(e) => setObservaciones(e.target.value)}
      />
      <div className="acciones">
        <button
          type="button"
          className="boton"
          disabled={observaciones.trim().length < 5 || ocupado}
          onClick={() =>
            devolver.mutate(observaciones.trim(), { onSuccess: () => setHecho('Oferta devuelta con observaciones.') })
          }
        >
          {devolver.isPending ? 'Devolviendo…' : 'Devolver oferta'}
        </button>
      </div>
      {error instanceof ErrorApi && error.codigo === 'VERSION_REEMPLAZADA' ? (
        <p role="alert" className="problema">
          Se cargó una oferta nueva mientras revisaba: esta versión ya no es la vigente. Revise la versión nueva.
        </p>
      ) : (
        <MensajeProblema error={error} />
      )}
    </div>
  );
}
