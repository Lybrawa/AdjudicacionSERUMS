import { useState, type FormEvent } from 'react';
import { peticion } from '../../api/cliente';
import { useOperacion } from '../../api/consultas';
import { CampoLista } from '../../components/CampoLista';
import { CampoTexto } from '../../components/CampoTexto';
import { MensajeProblema } from '../../components/MensajeProblema';
import { SubirArchivo } from '../../components/SubirArchivo';
import { nombresElemento } from '../integridad/api';
import {
  claveValida,
  clavesCorreccion,
  guiaClave,
  TAMANO_MAXIMO_PDF,
  type CambioAlcance,
  type Resolucion,
  type ResolucionEntrada,
} from './api';

const ELEMENTOS = [
  ['PADRON', 'Padrón'],
  ['OFERTA', 'Oferta'],
  ['CONFIGURACION', 'Configuración'],
] as const;
const ACCIONES = [
  ['MODIFICAR', 'Modificar'],
  ['AGREGAR', 'Agregar'],
  ['RETIRAR', 'Retirar'],
] as const;
const TIPOS = [
  ['RECTIFICACION', 'Rectificación'],
  ['MODIFICACION', 'Modificación'],
] as const;

const cambioVacio = (): CambioAlcance => ({ elemento: 'PADRON', clave: '', accion: 'MODIFICAR' });

/** Registro de una resolución de la DIGEP: datos, documento PDF y alcance de la corrección (FR-048, FR-049, FR-058). */
export function RegistrarResolucion({ procesoId }: { procesoId: string }) {
  const [numero, setNumero] = useState('');
  const [fecha, setFecha] = useState('');
  const [tipo, setTipo] = useState<ResolucionEntrada['tipo']>('RECTIFICACION');
  const [motivo, setMotivo] = useState('');
  const [documento, setDocumento] = useState<File | null>(null);
  const [alcance, setAlcance] = useState<CambioAlcance[]>([cambioVacio()]);
  const [registrada, setRegistrada] = useState<Resolucion | null>(null);

  const registrar = useOperacion(
    (e: { datos: ResolucionEntrada; documento: File }) => {
      const formulario = new FormData();
      formulario.append('datos', JSON.stringify(e.datos));
      formulario.append('documento', e.documento);
      return peticion<Resolucion>(`/procesos/${procesoId}/resoluciones`, { metodo: 'POST', formulario });
    },
    [clavesCorreccion.resoluciones(procesoId)],
  );

  const cambiar = (i: number, c: Partial<CambioAlcance>) => setAlcance((a) => a.map((x, j) => (j === i ? { ...x, ...c } : x)));
  const alcanceValido = alcance.length > 0 && alcance.every(claveValida);
  const valido =
    numero.trim().length >= 3 && /^\d{4}-\d{2}-\d{2}$/.test(fecha) && motivo.trim().length >= 5 && documento !== null && alcanceValido;

  function enviar(ev: FormEvent) {
    ev.preventDefault();
    if (!valido || !documento) return;
    const datos: ResolucionEntrada = {
      numero: numero.trim(),
      fecha,
      tipo,
      motivo: motivo.trim(),
      alcance: alcance.map((c) => ({ ...c, clave: c.clave.trim() })),
    };
    setRegistrada(null);
    registrar.mutate({ datos, documento }, { onSuccess: setRegistrada });
  }

  return (
    <form onSubmit={enviar}>
      <fieldset disabled={registrar.isPending}>
        <legend>Registrar resolución de corrección</legend>
        <CampoTexto etiqueta="Número de resolución" value={numero} onChange={(e) => setNumero(e.target.value)} maxLength={80} />
        <CampoTexto etiqueta="Fecha" type="date" value={fecha} onChange={(e) => setFecha(e.target.value)} />
        <CampoLista etiqueta="Tipo" opciones={TIPOS} value={tipo} onChange={(e) => setTipo(e.target.value as ResolucionEntrada['tipo'])} />
        <CampoTexto etiqueta="Motivo" multilinea value={motivo} onChange={(e) => setMotivo(e.target.value)} />
        <SubirArchivo etiqueta="Documento de la resolución (PDF)" aceptar=".pdf" tamanoMaximo={TAMANO_MAXIMO_PDF} onCambio={setDocumento} />

        <fieldset>
          <legend>Alcance: registros que la resolución autoriza a cambiar</legend>
          {alcance.map((c, i) => {
            const n = i + 1;
            const error = c.clave.trim() && !claveValida(c) ? `La clave no tiene el formato de ${nombresElemento[c.elemento]}` : undefined;
            return (
              <div key={i} className="fila-alcance">
                <CampoLista
                  etiqueta={`Elemento del cambio ${n}`}
                  opciones={ELEMENTOS}
                  value={c.elemento}
                  onChange={(e) => cambiar(i, { elemento: e.target.value as CambioAlcance['elemento'] })}
                />
                <CampoTexto
                  etiqueta={`Clave del cambio ${n}`}
                  ayuda={guiaClave[c.elemento]}
                  error={error}
                  value={c.clave}
                  onChange={(e) => cambiar(i, { clave: e.target.value })}
                  spellCheck={false}
                  autoComplete="off"
                />
                <CampoLista
                  etiqueta={`Acción del cambio ${n}`}
                  opciones={ACCIONES}
                  value={c.accion}
                  onChange={(e) => cambiar(i, { accion: e.target.value as CambioAlcance['accion'] })}
                />
                {alcance.length > 1 && (
                  <button type="button" className="boton" onClick={() => setAlcance((a) => a.filter((_, j) => j !== i))}>
                    Quitar cambio {n}
                  </button>
                )}
              </div>
            );
          })}
          <button type="button" className="boton" onClick={() => setAlcance((a) => [...a, cambioVacio()])}>
            Agregar cambio
          </button>
        </fieldset>

        <button type="submit" className="boton boton-primario" disabled={!valido}>
          {registrar.isPending ? 'Registrando…' : 'Registrar resolución'}
        </button>
      </fieldset>
      <MensajeProblema error={registrar.error} />
      {registrada && (
        <p role="status">
          Resolución {registrada.numero} registrada con {registrada.alcance.length} cambio(s) en su alcance.
        </p>
      )}
    </form>
  );
}
