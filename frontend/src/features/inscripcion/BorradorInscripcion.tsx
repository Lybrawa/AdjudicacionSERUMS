import { useEffect, useState, type FormEvent } from 'react';
import { useParams } from 'react-router';
import { ErrorApi, peticion } from '../../api/cliente';
import { useConsulta, useOperacion } from '../../api/consultas';
import { Aviso, Boton, Campo, Estado, MensajeProblema, Tarjeta } from '../../diseno';

import { CargoDisponible, DocumentosInscripcion, type ArchivoInscripcion, type CargoInscripcion } from './DocumentosInscripcion';

type Perfil = {
  nombre: string;
  documentoEnmascarado: string;
  profesiones: string[];
  avisoPrivacidad: string;
};
type Datos = { profesion: string; correo?: string; celular?: string; paso: number };
type Expediente = { expedienteId: string; contacto: Datos; archivos: ArchivoInscripcion[]; recepciones: CargoInscripcion[] };
type Versionado = { expediente: Expediente; version: number };

async function versionado(ruta: string, datos?: Datos, version?: number): Promise<Versionado> {
  let recibida: number | undefined;
  const expediente = await peticion<Expediente>(ruta, {
    metodo: datos ? 'PUT' : 'GET',
    cuerpo: datos,
    version,
    soloCrear: datos !== undefined && version === undefined,
    recibirVersion: (v) => { recibida = v; },
  });
  if (recibida === undefined) throw new Error('La API no devolvió la versión del borrador.');
  return { expediente, version: recibida };
}

export function BorradorInscripcion() {
  const { procesoId = '' } = useParams();
  const raiz = `/procesos/${procesoId}`;
  const perfil = useConsulta<Perfil>(['perfil-inscripcion', procesoId], `${raiz}/inscripcion/perfil`);
  if (perfil.isPending) return <Estado tipo="cargando" mensaje="Consultando el padrón…" />;
  if (perfil.error) return <MensajeProblema error={perfil.error} />;
  return <Ficha key={procesoId} perfil={perfil.data} ruta={`${raiz}/mi-expediente`} />;
}

function Ficha({ perfil, ruta }: { perfil: Perfil; ruta: string }) {
  const [inicio, fijarInicio] = useState<Versionado | null>();
  const [error, fijarError] = useState<Error>();
  useEffect(() => {
    let vigente = true;
    void versionado(ruta).then(
      (actual) => { if (vigente) fijarInicio(actual); },
      (e: Error) => {
        if (!vigente) return;
        if (e instanceof ErrorApi && e.codigo === 'BORRADOR_NO_ENCONTRADO') fijarInicio(null);
        else fijarError(e);
      },
    );
    return () => { vigente = false; };
  }, [ruta]);
  if (error) return <MensajeProblema error={error} />;
  if (inicio === undefined) return <Estado tipo="cargando" mensaje="Buscando su borrador…" />;
  return <Formulario perfil={perfil} ruta={ruta} inicio={inicio} />;
}

function Formulario({ perfil, ruta, inicio }: { perfil: Perfil; ruta: string; inicio: Versionado | null }) {
  const [version, fijarVersion] = useState(inicio?.version);
  const [profesion, fijarProfesion] = useState(inicio?.expediente.contacto.profesion ?? perfil.profesiones[0] ?? '');
  const [correo, fijarCorreo] = useState(inicio?.expediente.contacto.correo ?? '');
  const [celular, fijarCelular] = useState(inicio?.expediente.contacto.celular ?? '');
  const [expediente, fijarExpediente] = useState(inicio?.expediente);
  const [cargo, fijarCargo] = useState(inicio?.expediente.recepciones?.[0]);
  const rutaDocumental = expediente?.expedienteId
    ? ruta.replace('/mi-expediente', '/expedientes/' + expediente.expedienteId)
    : '';
  const paso = inicio?.expediente.contacto.paso ?? 1;
  const guardar = useOperacion((datos: Datos) => versionado(ruta, datos, version));
  function enviar(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    guardar.mutate({ profesion, correo, celular, paso }, { onSuccess: (resultado) => {
      fijarVersion(resultado.version);
      fijarExpediente((previo) => ({
        ...resultado.expediente,
        archivos: previo?.contacto.profesion === resultado.expediente.contacto.profesion
          ? previo.archivos ?? [] : [],
      }));
    } });
  }
  if (cargo && rutaDocumental) return <CargoDisponible ruta={rutaDocumental} cargo={cargo} />;
  const datosGuardados = expediente?.contacto.profesion === profesion &&
    (expediente.contacto.correo ?? '') === correo && (expediente.contacto.celular ?? '') === celular;
  return (
    <div className="pila">
    <Tarjeta titulo="Sus datos de inscripción" vidrio>
      <form onSubmit={enviar} className="pila">
        <p>{perfil.avisoPrivacidad}</p>
        <p><strong>{perfil.nombre}</strong> · Documento {perfil.documentoEnmascarado}</p>
        <fieldset disabled={guardar.isPending}>
          <legend>Profesión habilitada</legend>
          <div className="pila">
            {perfil.profesiones.map((p) => (
              <div key={p}>
                <Boton
                  type="button"
                  variante={profesion === p ? 'primario' : 'secundario'}
                  aria-pressed={profesion === p}
                  onClick={() => fijarProfesion(p)}
                >{p}</Boton>
              </div>
            ))}
          </div>
        </fieldset>
        <Campo etiqueta="Correo electrónico" type="email" autoComplete="email" value={correo} onChange={(e) => fijarCorreo(e.target.value)} />
        <Campo etiqueta="Celular" type="tel" inputMode="numeric" pattern="[0-9]{9}" value={celular} onChange={(e) => fijarCelular(e.target.value)} />
        <div><Boton type="submit" cargando={guardar.isPending}>Guardar borrador</Boton></div>
        {guardar.isSuccess && <Aviso tono="exito" vivo>Borrador guardado.</Aviso>}
        <MensajeProblema error={guardar.error} />
      </form>
    </Tarjeta>
    {rutaDocumental && expediente && datosGuardados && version !== undefined && (
      <DocumentosInscripcion ruta={rutaDocumental} version={version} correo={correo} archivos={expediente.archivos ?? []}
        alAdjuntar={(archivo, nuevaVersion) => {
          fijarVersion(nuevaVersion);
          fijarExpediente({ ...expediente, archivos: [...(expediente.archivos ?? []).filter((a) => a.tipo !== archivo.tipo), archivo] });
        }}
        alConfirmar={fijarCargo}
      />
    )}
    </div>
  );
}
