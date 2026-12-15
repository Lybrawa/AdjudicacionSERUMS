import { useState, type FormEvent } from 'react';
import { ErrorApi, peticion, urlDescarga } from '../../api/cliente';
import { useOperacion } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Boton, BotonEnlace, SubirArchivo } from '../../diseno';
import estilos from './Oferta.module.css';
import { ResultadoCarga } from './ResultadoCarga';
import type { ResultadoCarga as Resultado } from './api';

interface Props {
  procesoId: string;
  /** Versión del proceso que el usuario está viendo (If-Match, R-09). */
  versionProceso: number;
  /** Si quien carga es una institución ofertante, solo puede subir sus propias plazas (historia 6). */
  institucion?: string;
}

/** Carga de la oferta: plantilla, subida y resultado (FR-008 a FR-012). Una institución ofertante
 *  carga solo sus plazas; el servidor rechaza las filas de otra institución (RN-008). */
export function CargarOferta({ procesoId, versionProceso, institucion }: Props) {
  const [archivo, setArchivo] = useState<File | null>(null);
  const [resultado, setResultado] = useState<Resultado | null>(null);
  const cargar = useOperacion(
    async (f: File): Promise<Resultado> => {
      const formulario = new FormData();
      formulario.append('archivo', f);
      try {
        return await peticion<Resultado>(`/procesos/${procesoId}/oferta/cargas`, {
          metodo: 'POST',
          formulario,
          version: versionProceso,
        });
      } catch (e) {
        // 422 trae el ResultadoCarga con los errores, no un Problema.
        if (e instanceof ErrorApi && e.status === 422) return e.problema as unknown as Resultado;
        throw e;
      }
    },
    [['procesos', procesoId]],
  );

  function enviar(ev: FormEvent) {
    ev.preventDefault();
    if (!archivo) return;
    setResultado(null);
    cargar.mutate(archivo, { onSuccess: setResultado });
  }

  return (
    <div className={estilos.pila}>
      <p className={estilos.texto}>
        Descargue la plantilla, complete una fila por plaza y súbala completa. Si una sola fila tiene un
        error no se incorpora nada.
        {institucion && ` Solo puede incluir plazas de ${institucion}; las filas de otra institución se rechazan.`}
      </p>
      <div className={estilos.acciones}>
        <BotonEnlace variante="secundario" icono="descargar" href={urlDescarga('/plantillas/oferta')} download>
          Plantilla .xlsx
        </BotonEnlace>
        <BotonEnlace variante="secundario" icono="descargar" href={urlDescarga('/plantillas/oferta?formato=csv')} download>
          Plantilla .csv
        </BotonEnlace>
      </div>
      <form onSubmit={enviar} className={estilos.pila} aria-label="Cargar oferta de plazas">
        <SubirArchivo etiqueta="Archivo de oferta" alElegir={setArchivo} deshabilitado={cargar.isPending} />
        <div className={estilos.acciones}>
          <Boton type="submit" icono="subir" cargando={cargar.isPending} disabled={!archivo}>
            Cargar oferta
          </Boton>
        </div>
      </form>
      <MensajeProblema error={cargar.error} />
      {resultado && <ResultadoCarga resultado={resultado} />}
    </div>
  );
}
