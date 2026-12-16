import { ErrorApi } from '../api/cliente';
import { Aviso } from './Aviso';
import { MENSAJES, porEstado } from './mensajes';
import estilos from './MensajeProblema.module.css';

/**
 * Error de una acción, dicho para personas (FR-024): qué pasó como título, el detalle que da la API,
 * qué hacer y, al final, el código como referencia para soporte. Se anuncia como alerta.
 */
export function MensajeProblema({ error }: { error: unknown }) {
  if (!error) return null;
  const e = error instanceof ErrorApi ? error : null;
  const explicacion = (e?.codigo && MENSAJES[e.codigo]) || porEstado(e?.status);
  // El mensaje de un error del navegador (p. ej. «Failed to fetch») es técnico: no se muestra.
  const detalle = e ? e.message : typeof error === 'string' ? error : '';
  return (
    <div role="alert">
      <Aviso tono="error" titulo={explicacion.que}>
        {detalle && detalle !== explicacion.que && <p className={estilos.parrafo}>{detalle}</p>}
        {e?.problema.faltantes && e.problema.faltantes.length > 0 && (
          <ul className={estilos.lista}>
            {e.problema.faltantes.map((f) => (
              <li key={f}>{f}</li>
            ))}
          </ul>
        )}
        <p className={estilos.parrafo}>Qué hacer: {explicacion.hacer}</p>
        {e?.codigo && <p className={estilos.codigo}>Código de referencia: {e.codigo}</p>}
      </Aviso>
    </div>
  );
}
