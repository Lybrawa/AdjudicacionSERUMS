export const ID_REGION_VIVA = 'region-viva';
export const ID_REGION_ALERTA = 'region-alerta';

/**
 * Regiones `aria-live` comunes del armazón (T064, FR-016). Existen desde que carga la página, así
 * los lectores de pantalla anuncian los cambios de texto (los avisos nuevos, ordenar o filtrar).
 */
export function RegionViva() {
  return (
    <>
      <div id={ID_REGION_VIVA} role="status" aria-live="polite" className="solo-lector" />
      <div id={ID_REGION_ALERTA} role="alert" aria-live="assertive" className="solo-lector" />
    </>
  );
}

/**
 * Anuncia un texto por la región común: `urgente` para errores. Devuelve `false` si no hay región
 * (fuera del armazón), para que el componente use la suya.
 */
export function anunciar(texto: string, urgente = false): boolean {
  const region = document.getElementById(urgente ? ID_REGION_ALERTA : ID_REGION_VIVA);
  if (!region) return false;
  // Vaciar y volver a escribir hace que un texto repetido se anuncie de nuevo.
  region.textContent = '';
  window.setTimeout(() => {
    region.textContent = texto;
  }, 50);
  return true;
}
