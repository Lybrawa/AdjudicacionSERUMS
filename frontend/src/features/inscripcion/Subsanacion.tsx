import { useState } from 'react';
import { peticion } from '../../api/cliente';
import { useOperacion } from '../../api/consultas';
import { Aviso, Boton, MensajeProblema, SubirArchivo, Tarjeta } from '../../diseno';
import { TIPOS, type ArchivoInscripcion, type CargoInscripcion, type TipoPDF } from './DocumentosInscripcion';

interface Props {
  ruta: string;
  version: number;
  requeridos: TipoPDF[];
  guardados: ArchivoInscripcion[];
  alConfirmar: (recibo: CargoInscripcion) => void;
}

export function Subsanacion({ ruta, version, requeridos, guardados, alConfirmar }: Props) {
  const [actual, cambiarVersion] = useState(version);
  const [archivos, guardar] = useState(guardados);
  const [elegidos, elegir] = useState<Partial<Record<TipoPDF, File | null>>>({});
  const subir = useOperacion(({ tipo, archivo }: { tipo: TipoPDF; archivo: File }) =>
    peticion<ArchivoInscripcion>(ruta + '/documentos/' + tipo, {
      metodo: 'PUT', binario: archivo, version: actual, recibirVersion: cambiarVersion,
    }));
  const confirmar = useOperacion(() => peticion<CargoInscripcion>(ruta + '/subsanacion', {
    metodo: 'POST', version: actual, cuerpo: { documentos: archivos.map((a) => a.documentoId) },
  }));
  const ocupado = subir.isPending || confirmar.isPending;
  const completo = requeridos.length > 0 && requeridos.every((tipo) =>
    !elegidos[tipo] && archivos.some((a) => a.tipo === tipo));
  return (
    <Tarjeta titulo="Subsanar documentos" vidrio>
      <div className="pila">
        <p>Puede cambiar los PDF guardados hasta confirmar el único envío. Máximo 1 MB por archivo.</p>
        {TIPOS.filter(({ tipo }) => requeridos.includes(tipo)).map(({ tipo, nombre }) => {
          const archivo = elegidos[tipo];
          return (
            <div key={tipo} className="pila">
              <SubirArchivo etiqueta={nombre} aceptar=".pdf" tamanoMaximo={1_000_000} deshabilitado={ocupado}
                alElegir={(f) => elegir((prev) => ({ ...prev, [tipo]: f }))} />
              {archivos.some((a) => a.tipo === tipo) && <Aviso tono="exito" vivo>Reemplazo guardado.</Aviso>}
              <div><Boton disabled={!archivo || ocupado} onClick={() => {
                if (archivo) subir.mutate({ tipo, archivo }, { onSuccess: (pdf) => {
                  guardar((prev) => [...prev.filter((a) => a.tipo !== tipo), pdf]);
                  elegir((prev) => ({ ...prev, [tipo]: null }));
                } });
              }}>Guardar reemplazo de {tipo === 'PPP' ? 'PPP' : 'colegiatura'}</Boton></div>
            </div>
          );
        })}
        <MensajeProblema error={subir.error} />
        <div><Boton disabled={!completo || ocupado} onClick={() => confirmar.mutate(undefined, { onSuccess: alConfirmar })}>
          Confirmar subsanación
        </Boton></div>
        <MensajeProblema error={confirmar.error} />
      </div>
    </Tarjeta>
  );
}
