import { useState, type FormEvent } from 'react';
import { ErrorApi, peticion, urlDescarga } from '../../api/cliente';
import { useOperacion } from '../../api/consultas';
import { CampoTexto } from '../../components/CampoTexto';
import { MensajeProblema } from '../../components/MensajeProblema';
import { SubirArchivo } from '../../components/SubirArchivo';
import { textoEstado } from '../../components/Estado';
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
    <div>
      <p>
        {esSegunda
          ? 'Ya hay una primera carga. Esta es la segunda carga: debe hacerla otro Administrador funcional con su propia copia del archivo de la entidad evaluadora.'
          : 'Esta será la primera de las dos cargas. Después, otro Administrador funcional debe subir su propia copia.'}{' '}
        <a href={urlDescarga('/plantillas/padron')} download>
          Plantilla .xlsx
        </a>{' '}
        ·{' '}
        <a href={urlDescarga('/plantillas/padron?formato=csv')} download>
          Plantilla .csv
        </a>
      </p>
      <form onSubmit={enviar}>
        <fieldset disabled={cargar.isPending}>
          <legend>Cargar padrón de postulantes habilitados</legend>
          <SubirArchivo etiqueta="Archivo de padrón" onCambio={setArchivo} />
          <CampoTexto
            etiqueta="SHA-256 declarado (opcional)"
            ayuda="El que entregó la entidad evaluadora junto con el archivo; si no coincide, la carga se rechaza."
            error={errorSha}
            value={sha}
            onChange={(e) => setSha(e.target.value)}
            spellCheck={false}
            autoComplete="off"
          />
          <button type="submit" className="boton boton-primario" disabled={!archivo}>
            {cargar.isPending ? 'Validando…' : 'Cargar padrón'}
          </button>
        </fieldset>
      </form>
      <MensajeProblema error={cargar.error} />
      {resultado && resultado.estado === 'ACEPTADA' && version && (
        <p role="status">
          Carga aceptada con {resultado.filas_totales} registros. Padrón: {textoEstado(version.estado)}
          {version.coinciden === false ? '; las dos cargas no coinciden.' : '.'}
        </p>
      )}
      {resultado && resultado.estado !== 'ACEPTADA' && <ResultadoCarga resultado={resultado} />}
    </div>
  );
}
