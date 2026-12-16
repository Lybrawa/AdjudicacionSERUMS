import { useEffect, useId, useRef, useState, type ReactNode } from 'react';
import { Link } from 'react-router';
import { Aviso } from './Aviso';
import { BotonEnlace } from './Boton';
import { Icono, type NombreIcono } from './Icono';
import { Insignia, type TonoInsignia } from './Insignia';
import { anunciar } from './RegionViva';
import estilos from './Pasos.module.css';

export type EstadoPaso = 'completo' | 'actual' | 'bloqueado';

export interface Paso {
  titulo: string;
  estado: EstadoPaso;
  /** Por qué el paso aún no se puede hacer: «Se habilita cuando se apruebe la oferta.» */
  motivo?: string;
  ruta: string;
}

interface Props {
  pasos: readonly Paso[];
  /** Índice (desde 0) del paso que se está viendo. */
  actual: number;
  /** Contenido del paso que se ve. */
  children: ReactNode;
  etiqueta?: string;
}

const ESTADO: Record<EstadoPaso, [string, TonoInsignia, NombreIcono]> = {
  completo: ['Completo', 'exito', 'check'],
  actual: ['En curso', 'info', 'en-curso'],
  bloqueado: ['Bloqueado', 'neutro', 'bloqueado'],
};

/**
 * Recorrido en pasos (FR-023a): barra con el estado de cada paso en texto e ícono, el contenido del
 * paso visto y «Anterior» y «Siguiente» al pie. Un paso bloqueado se puede ver, pero sus controles
 * quedan deshabilitados y se dice el motivo. Al cambiar de paso el foco va a su título y se anuncia.
 */
export function Pasos({ pasos, actual, children, etiqueta = 'Pasos del proceso' }: Props) {
  const idTitulo = useId();
  const idMotivo = useId();
  const titulo = useRef<HTMLHeadingElement>(null);
  const previo = useRef(actual);
  const paso = pasos[actual];
  const bloqueado = paso.estado === 'bloqueado';
  const anterior = pasos[actual - 1];
  const siguiente = pasos[actual + 1];
  const nombre = `Paso ${actual + 1} de ${pasos.length}: ${paso.titulo}`;
  // Al cambiar de paso solo el cuerpo se desliza: desde la derecha al avanzar, desde la izquierda
  // al volver. El resto de la página no se mueve.
  const [visto, setVisto] = useState(actual);
  const [sentido, setSentido] = useState<'adelante' | 'atras' | null>(null);
  if (visto !== actual) {
    setSentido(actual > visto ? 'adelante' : 'atras');
    setVisto(actual);
  }

  // No al montar: abrir el proceso no roba el foco del encabezado de la página.
  useEffect(() => {
    if (previo.current === actual) return;
    previo.current = actual;
    titulo.current?.focus();
    anunciar(nombre);
  }, [actual, nombre]);

  return (
    <div className={estilos.pasos}>
      <nav aria-label={etiqueta} className={estilos.barra}>
        <ol>
          {pasos.map((p, i) => {
            const [texto, tono, icono] = ESTADO[p.estado];
            return (
              <li key={p.ruta}>
                <Link to={p.ruta} className={estilos.enlace} data-estado={p.estado} aria-current={i === actual ? 'step' : undefined}>
                  <span className={estilos.numero} aria-hidden="true">
                    {p.estado === 'actual' ? i + 1 : <Icono nombre={icono} decorativo />}
                  </span>
                  <span className={estilos.texto}>
                    <span className={estilos.nombre}>
                      <span className="solo-lector">{`Paso ${i + 1}: `}</span>
                      {p.titulo}
                    </span>
                    <Insignia texto={texto} tono={tono} />
                  </span>
                </Link>
              </li>
            );
          })}
        </ol>
      </nav>

      <section key={actual} aria-labelledby={idTitulo} className={estilos.cuerpo} data-sentido={sentido ?? undefined}>
        <h2 id={idTitulo} ref={titulo} tabIndex={-1} className={`solo-lector ${estilos.titulo}`}>
          {nombre}
        </h2>
        {bloqueado && (
          <div id={idMotivo}>
            <Aviso tono="info" titulo="Este paso aún no está disponible">
              <p>{paso.motivo ?? 'Se habilita cuando se complete el paso anterior.'} Puede revisarlo, pero sus acciones están bloqueadas.</p>
            </Aviso>
          </div>
        )}
        {/* Un fieldset deshabilitado deshabilita todos los controles del paso a la vez. */}
        <fieldset disabled={bloqueado} aria-describedby={bloqueado ? idMotivo : undefined} className={estilos.campos}>
          {children}
        </fieldset>
      </section>

      <div className={estilos.pie}>
        {anterior ? (
          <BotonEnlace variante="secundario" icono="anterior" a={anterior.ruta}>
            Anterior: {anterior.titulo}
          </BotonEnlace>
        ) : (
          <span />
        )}
        <span className={estilos.cuenta}>
          Paso {actual + 1} de {pasos.length}
        </span>
        {siguiente ? (
          <BotonEnlace variante="primario" a={siguiente.ruta} className={estilos.siguiente}>
            Siguiente: {siguiente.titulo}
            <Icono nombre="siguiente" decorativo />
          </BotonEnlace>
        ) : (
          <span />
        )}
      </div>
    </div>
  );
}
