import { Estado } from '../../diseno';
import { RegistroArchivos } from '../cargas/RegistroArchivos';
import { CargarOferta } from './CargarOferta';
import { OfertaVigente } from './OfertaVigente';
import estilos from './Oferta.module.css';

interface Props {
  procesoId: string;
  versionProceso: number;
  institucion: string;
  /** Si el proceso admite todavía cargas de oferta. */
  editable: boolean;
}

/** Vista de una institución ofertante (historia 6): carga sus plazas, ve su carga parcial vigente y
 *  descarga solo sus propios archivos (FR-034, RN-039). El servidor acota cada consulta a su institución. */
export function CargaInstitucion({ procesoId, versionProceso, institucion, editable }: Props) {
  return (
    <div className={estilos.pila}>
      {editable ? (
        <CargarOferta procesoId={procesoId} versionProceso={versionProceso} institucion={institucion} />
      ) : (
        <Estado tipo="vacio" mensaje="El proceso ya no admite cargas de oferta." />
      )}
      <h3 className={estilos.subtitulo}>Su carga vigente</h3>
      <OfertaVigente procesoId={procesoId} vacio={`${institucion} aún no ha cargado plazas en este proceso.`} />
      <h3 className={estilos.subtitulo}>Sus archivos subidos</h3>
      <RegistroArchivos procesoId={procesoId} />
    </div>
  );
}
