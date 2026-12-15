import { useState, type FormEvent } from 'react';
import { ErrorApi, peticion, urlDescarga } from '../../api/cliente';
import { useOperacion } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Aviso, Boton, BotonEnlace, Campo, SubirArchivo, textoEstado } from '../../diseno';
import estilos from './Padron.module.css';
import { ResultadoCarga } from '../oferta/ResultadoCarga';
import type { ResultadoCarga as Resultado } from '../oferta/api';
import { SHA256, type PadronVersion } from './api';

interface Props {
  procesoId: string;
  versionProceso: number;
  /** Ya hay una primera carga esperando la segunda. */
  esSegunda: boolean;
}

/** Carga de una de las dos copias del padrón (FR-019 a FR-022, RN-025). */
export function CargarPadron({ procesoId, versionProceso, esSegunda }: Props) {
  const [archivo, setArchivo] = useState<File | null>(null);
  const [sha, setSha] = useState('');
  const [errorSha, setErrorSha] = useState<string | undefined>();
  const [resultado, setResultado] = useState<Resultado | null>(null);
  const cargar = useOperacion(
    async (e: { archivo: File; sha: string }): Promise<Resultado> => {
      const formulario = new FormData();
      if (e.sha) formulario.append('sha256_declarado', e.sha);
      formulario.append('archivo', e.archivo);
      try {
        return await peticion<Resultado>(`/procesos/${procesoId}/padron/cargas`, {
          metodo: 'POST',
          formulario,
          version: versionProceso,
        });
      } catch (err) {
        if (err instanceof ErrorApi && err.status === 422) return err.problema as unknown as Resultado;
        throw err;
      }
    },
    [['procesos', procesoId]],
  );

  function enviar(ev: FormEvent) {
    ev.preventDefault();
    if (!archivo) return;
    const limpio = sha.trim().toLowerCase();
    if (limpio && !SHA256.test(limpio)) {
      setErrorSha('El SHA-256 debe tener 64 caracteres hexadecimales.');
      return;
    }
    setErrorSha(undefined);
    setResultado(null);
    cargar.mutate({ archivo, sha: limpio }, { onSuccess: setResultado });
  }

  const version = resultado?.padron_version as PadronVersion | undefined;
  return (
    <div className={estilos.pila}>
      <p className={estilos.texto}>
        {esSegunda
          ? 'Ya hay una primera carga. Esta es la segunda carga: debe hacerla otro Administrador funcional con su propia copia del archivo de la entidad evaluadora.'
          : 'Esta será la primera de las dos cargas. Después, otro Administrador funcional debe subir su propia copia.'}
      </p>
      <div className={estilos.acciones}>
        <BotonEnlace variante="secundario" icono="descargar" href={urlDescarga('/plantillas/padron')} download>
          Plantilla .xlsx
        </BotonEnlace>
        <BotonEnlace variante="secundario" icono="descargar" href={urlDescarga('/plantillas/padron?formato=csv')} download>
          Plantilla .csv
        </BotonEnlace>
      </div>
      <form onSubmit={enviar} className={estilos.pila} aria-label="Cargar padrón de postulantes habilitados">
        <SubirArchivo etiqueta="Archivo de padrón" alElegir={setArchivo} deshabilitado={cargar.isPending} />
        <Campo
          etiqueta="SHA-256 declarado (opcional)"
          ayuda="El que entregó la entidad evaluadora junto con el archivo; si no coincide, la carga se rechaza."
          error={errorSha}
          value={sha}
          disabled={cargar.isPending}
          onChange={(e) => setSha(e.target.value)}
          spellCheck={false}
          autoComplete="off"
        />
        <div className={estilos.acciones}>
          <Boton type="submit" icono="subir" cargando={cargar.isPending} disabled={!archivo}>
            Cargar padrón
          </Boton>
        </div>
      </form>
      <MensajeProblema error={cargar.error} />
      {resultado && resultado.estado === 'ACEPTADA' && version && (
        <div role="status">
          <Aviso tono="exito">
            Carga aceptada con {resultado.filas_totales} registros. Padrón: {textoEstado(version.estado)}
            {version.coinciden === false ? '; las dos cargas no coinciden.' : '.'}
          </Aviso>
        </div>
      )}
      {resultado && resultado.estado !== 'ACEPTADA' && <ResultadoCarga resultado={resultado} />}
    </div>
  );
}
