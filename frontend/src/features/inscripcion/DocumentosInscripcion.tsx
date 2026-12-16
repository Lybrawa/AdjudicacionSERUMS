import { useState } from 'react';
import { peticion, urlDescarga } from '../../api/cliente';
import { useOperacion } from '../../api/consultas';
import { Aviso, Boton, BotonEnlace, Casilla, Dialogo, MensajeProblema, SubirArchivo, Tarjeta } from '../../diseno';

export type TipoPDF = 'COLEGIATURA' | 'PPP';
export type ArchivoInscripcion = { documentoId: string; tipo: TipoPDF };
export type CargoInscripcion = { recepcionId: string; instante: string };

export const TIPOS: {tipo: TipoPDF; nombre: string}[] = [
  { tipo: 'COLEGIATURA', nombre: 'Constancia de colegiatura' },
  { tipo: 'PPP', nombre: 'Constancia del promedio ponderado promocional (PPP)' },
];

export function CargoDisponible({ ruta, cargo }: { ruta: string; cargo: CargoInscripcion }) {
  const fecha = new Intl.DateTimeFormat('es-PE', {
    dateStyle: 'medium', timeStyle: 'short', timeZone: 'America/Lima',
  }).format(new Date(cargo.instante));
  return (
    <Tarjeta titulo="Inscripción confirmada" vidrio>
      <div className="pila">
        <Aviso tono="exito" vivo>Cargo registrado el {fecha} (hora de Lima).</Aviso>
        <div><BotonEnlace href={urlDescarga(`${ruta}/cargos/${cargo.recepcionId}`)}>Descargar cargo en PDF</BotonEnlace></div>
      </div>
    </Tarjeta>
  );
}

interface Props {
  ruta: string;
  version: number;
  archivos: ArchivoInscripcion[];
  correo: string;
  alAdjuntar: (archivo: ArchivoInscripcion, version: number) => void;
  alConfirmar: (cargo: CargoInscripcion) => void;
}

export function DocumentosInscripcion({ ruta, version, archivos, correo, alAdjuntar, alConfirmar }: Props) {
  const [elegidos, guardarElegidos] = useState<Partial<Record<TipoPDF, File | null>>>({});
  const [declaracion, declarar] = useState(false);
  const [autoriza, autorizar] = useState(false);
  const [dialogo, mostrarDialogo] = useState(false);
  const subir = useOperacion(async ({ tipo, archivo }: { tipo: TipoPDF; archivo: File }) => {
    let siguiente = version;
    const adjunto = await peticion<ArchivoInscripcion>(`${ruta}/documentos/${tipo}`, {
      metodo: 'PUT', binario: archivo, version, recibirVersion: (n) => { siguiente = n; },
    });
    return { adjunto, siguiente };
  });
  const emitir = useOperacion(() => peticion<CargoInscripcion>(`${ruta}/confirmacion`, {
    metodo: 'POST', version,
    cuerpo: { declaracion, autorizaNotificacionCorreo: autoriza, documentos: archivos.map((d) => d.documentoId) },
  }));
  const activo = subir.isPending || emitir.isPending;
  const completo = archivos.length === 2 && !!correo && declaracion && autoriza;
  return (
    <Tarjeta titulo="Documentos y confirmación" vidrio>
      <div className="pila">
        <p>Adjunte los dos documentos en PDF. El máximo es 1 MB por archivo.</p>
        {TIPOS.map(({tipo,nombre}) => {
          const archivo = elegidos[tipo];
          const confirmado = archivos.some((d) => d.tipo === tipo);
          return (
            <div key={tipo} className="pila">
              <SubirArchivo
                etiqueta={nombre}
                aceptar=".pdf"
                tamanoMaximo={1_000_000}
                deshabilitado={activo}
                alElegir={(elegido) => guardarElegidos((prev) => ({ ...prev, [tipo]: elegido }))}
              />
              {confirmado && <Aviso tono="exito" vivo>Documento validado y con dos copias confirmadas.</Aviso>}
              <div>
                <Boton disabled={!archivo || activo} onClick={() => {
                  if (archivo) subir.mutate({ tipo, archivo }, {
                    onSuccess: ({adjunto,siguiente}) => {
                      alAdjuntar(adjunto,siguiente);
                      guardarElegidos((prev) => ({ ...prev, [tipo]: null }));
                    },
                  });
                }}>Guardar PDF de {tipo === 'PPP' ? 'PPP' : 'colegiatura'}</Boton>
              </div>
            </div>
          );
        })}
        <MensajeProblema error={subir.error} />
        {!correo && <Aviso tono="info">Guarde su correo antes de confirmar la inscripción.</Aviso>}
        <Casilla etiqueta="Declaro que los datos y documentos que presento son veraces." marcada={declaracion} alCambiar={declarar} deshabilitada={activo} />
        <Casilla etiqueta="Autorizo el uso de mi correo como medio formal de notificación del proceso SERUMS." marcada={autoriza} alCambiar={autorizar} deshabilitada={activo} />
        <div><Boton disabled={!completo || activo} onClick={() => mostrarDialogo(true)}>Revisar y confirmar</Boton></div>
        <Dialogo abierto={dialogo} titulo="Confirmar inscripción" alCerrar={() => mostrarDialogo(false)} acciones={
          <>
            <Boton variante="secundario" disabled={emitir.isPending} onClick={() => mostrarDialogo(false)}>Cancelar</Boton>
            <Boton cargando={emitir.isPending} onClick={() => emitir.mutate(undefined,{ onSuccess: alConfirmar })}>Emitir cargo</Boton>
          </>
        }>
          <p>Se registrarán los dos PDF y la autorización del correo {correo}.</p>
          <MensajeProblema error={emitir.error} />
        </Dialogo>
      </div>
    </Tarjeta>
  );
}
