import { useState } from 'react';
import { ErrorApi, peticion } from '../../api/cliente';
import { useOperacion } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Aviso, Boton, Campo } from '../../diseno';
import type { OfertaVersion } from './api';
import estilos from './Oferta.module.css';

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
    return <Aviso tono="info">Usted cargó esta oferta: otro Aprobador DIGEP debe revisarla (RN-010).</Aviso>;
  }
  if (hecho) {
    return (
      <div role="status">
        <Aviso tono="exito">{hecho}</Aviso>
      </div>
    );
  }

  return (
    <div className={estilos.decision}>
      <p className={estilos.texto}>
        Revise los totales y el detalle de la versión {version.numero}, cargada por {version.creado_por}. Al aprobarla
        deja de ser editable.
      </p>
      <Campo
        etiqueta="Número de resolución"
        ayuda="La resolución directoral de la DIGEP que aprueba la oferta (RN-009)."
        value={resolucion}
        onChange={(e) => setResolucion(e.target.value)}
      />
      <div className={estilos.acciones}>
        <Boton
          icono="aprobar"
          cargando={aprobar.isPending}
          disabled={resolucion.trim().length < 3 || ocupado}
          onClick={() => aprobar.mutate(resolucion.trim(), { onSuccess: () => setHecho('Oferta aprobada.') })}
        >
          Aprobar oferta
        </Boton>
      </div>
      <Campo
        etiqueta="Observaciones"
        ayuda="Al menos 5 caracteres; quien cargó la oferta las verá y deberá subir una versión corregida."
        multilinea
        value={observaciones}
        onChange={(e) => setObservaciones(e.target.value)}
      />
      <div className={estilos.acciones}>
        <Boton
          variante="secundario"
          cargando={devolver.isPending}
          disabled={observaciones.trim().length < 5 || ocupado}
          onClick={() => devolver.mutate(observaciones.trim(), { onSuccess: () => setHecho('Oferta devuelta con observaciones.') })}
        >
          Devolver oferta
        </Boton>
      </div>
      {error instanceof ErrorApi && error.codigo === 'VERSION_REEMPLAZADA' ? (
        <div role="alert">
          <Aviso tono="error">
            Se cargó una oferta nueva mientras revisaba: esta versión ya no es la vigente. Revise la versión nueva.
          </Aviso>
        </div>
      ) : (
        <MensajeProblema error={error} />
      )}
    </div>
  );
}
