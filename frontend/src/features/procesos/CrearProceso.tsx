import { useId, useState, type FormEvent } from 'react';
import { useNavigate } from 'react-router';
import { peticion } from '../../api/cliente';
import { useOperacion } from '../../api/consultas';
import { MensajeProblema } from '../../components/MensajeProblema';
import { Boton, Campo, Dialogo, Lista } from '../../diseno';
import { claves, type Proceso } from './api';
import { rutaPaso } from './pasos';
import estilos from './CrearProceso.module.css';

type Periodo = 'I' | 'II';
const PERIODOS = [
  ['I', 'I'],
  ['II', 'II'],
] as const;

/** Estado de navegación con que el detalle muestra «Proceso X creado» (prototipo v9). */
export interface EstadoCreado {
  creado: string;
}

/**
 * Alta de un proceso SERUMS (FR-001) en un diálogo, como en el prototipo v9. Un año y periodo
 * repetidos se rechazan (RN-001). Al crearlo abre el paso 1 con el aviso de éxito.
 */
export function CrearProceso() {
  const navegar = useNavigate();
  const idFormulario = useId();
  const [abierto, setAbierto] = useState(false);
  const [anio, setAnio] = useState(String(new Date().getFullYear()));
  const [periodo, setPeriodo] = useState<Periodo>('I');
  const crear = useOperacion(
    (e: { anio: number; periodo: Periodo }) => peticion<Proceso>('/procesos', { metodo: 'POST', cuerpo: e }),
    [claves.procesos],
  );

  function enviar(ev: FormEvent) {
    ev.preventDefault();
    crear.mutate(
      { anio: Number(anio), periodo },
      { onSuccess: (p) => void navegar(rutaPaso(p.id, 1), { state: { creado: p.nombre ?? `${p.anio}-${p.periodo}` } satisfies EstadoCreado }) },
    );
  }

  function cerrar() {
    setAbierto(false);
    crear.reset();
  }

  return (
    <>
      <Boton icono="mas" onClick={() => setAbierto(true)}>
        Nuevo proceso
      </Boton>
      <Dialogo
        titulo="Crear proceso"
        abierto={abierto}
        alCerrar={cerrar}
        acciones={
          <Boton type="submit" form={idFormulario} cargando={crear.isPending}>
            Crear proceso
          </Boton>
        }
      >
        <form id={idFormulario} onSubmit={enviar} className={estilos.formulario}>
          <div className={estilos.campos}>
            <Campo etiqueta="Año" type="number" min={2020} max={2100} required value={anio} onChange={(e) => setAnio(e.target.value)} />
            <Lista etiqueta="Periodo" opciones={PERIODOS} valor={periodo} alCambiar={(v) => setPeriodo(v as Periodo)} />
          </div>
          <p className={estilos.nota}>El proceso se crea en preparación. Después registra su configuración.</p>
          <MensajeProblema error={crear.error} />
        </form>
      </Dialogo>
    </>
  );
}
