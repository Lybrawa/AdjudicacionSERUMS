import { useState, type FormEvent } from 'react';
import { useNavigate } from 'react-router';
import { peticion } from '../../api/cliente';
import { useOperacion } from '../../api/consultas';
import { CampoTexto } from '../../components/CampoTexto';
import { MensajeProblema } from '../../components/MensajeProblema';
import { claves, type Proceso } from './api';

type Periodo = 'I' | 'II';

/** Alta de un proceso SERUMS (FR-001). Un año y periodo repetidos se rechazan (RN-001). */
export function CrearProceso() {
  const navegar = useNavigate();
  const [anio, setAnio] = useState(String(new Date().getFullYear()));
  const [periodo, setPeriodo] = useState<Periodo>('I');
  const crear = useOperacion(
    (e: { anio: number; periodo: Periodo }) => peticion<Proceso>('/procesos', { metodo: 'POST', cuerpo: e }),
    [claves.procesos],
  );

  function enviar(ev: FormEvent) {
    ev.preventDefault();
    crear.mutate({ anio: Number(anio), periodo }, { onSuccess: (p) => void navegar(`/procesos/${p.id}`) });
  }

  return (
    <form onSubmit={enviar} className="formulario-linea">
      <fieldset disabled={crear.isPending}>
        <legend>Nuevo proceso</legend>
        <CampoTexto
          etiqueta="Año"
          type="number"
          min={2020}
          max={2100}
          required
          value={anio}
          onChange={(e) => setAnio(e.target.value)}
        />
        <div className="campo">
          <label htmlFor="periodo-proceso">Periodo</label>
          <select id="periodo-proceso" value={periodo} onChange={(e) => setPeriodo(e.target.value as Periodo)}>
            <option value="I">I</option>
            <option value="II">II</option>
          </select>
        </div>
        <button type="submit" className="boton boton-primario">
          {crear.isPending ? 'Creando…' : 'Crear proceso'}
        </button>
      </fieldset>
      <MensajeProblema error={crear.error} />
    </form>
  );
}
