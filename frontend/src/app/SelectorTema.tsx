import { flushSync } from 'react-dom';
import { Icono, usePreferencias, type Tema } from '../diseno';
import estilos from './SelectorTema.module.css';

/**
 * Cambia el tema como el prototipo v9: el tema nuevo se revela en un círculo que nace en el
 * botón y cubre la pantalla. Sin View Transitions o con menos movimiento, cambia de golpe.
 */
function revelar(boton: HTMLElement, aplicar: () => void) {
  const doc = document as Document & {
    startViewTransition?: (f: () => void) => { ready: Promise<void> };
  };
  if (!doc.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) {
    aplicar();
    return;
  }
  const r = boton.getBoundingClientRect();
  const x = r.left + r.width / 2;
  const y = r.top + r.height / 2;
  const radio = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
  const t = doc.startViewTransition(() => flushSync(aplicar));
  void t.ready.then(() =>
    document.documentElement.animate(
      { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radio}px at ${x}px ${y}px)`] },
      {
        duration: 1100,
        easing: 'cubic-bezier(.45,0,.2,1)',
        pseudoElement: '::view-transition-new(root)',
      },
    ),
  );
}

/**
 * Botones de la cabecera (US3, FR-015, FR-003a): pausar el fondo animado, día/noche con sol y
 * luna como el prototipo, y un botón aparte para el alto contraste. Los tres temas cambian con el
 * mismo revelado circular. Cambiar de tema no cierra diálogos ni detiene cargas.
 */
export function SelectorTema() {
  const { tema, pausaFondo, elegirTema, elegirPausaFondo } = usePreferencias();
  const oscuro = tema === 'oscuro';
  const alto = tema === 'alto';
  const cambiar = (boton: HTMLElement, nuevo: Tema) => revelar(boton, () => elegirTema(nuevo));
  const diaNoche = oscuro ? 'Cambiar a tema claro' : 'Cambiar a tema oscuro';
  const contraste = alto ? 'Quitar el alto contraste' : 'Activar el alto contraste';
  const pausa = pausaFondo ? 'Reproducir la animación del fondo' : 'Pausar la animación del fondo';
  return (
    <div className={estilos.grupo}>
      {!alto && (
        <button
          type="button"
          className={estilos.boton}
          aria-pressed={pausaFondo}
          aria-label={pausa}
          title={pausa}
          onClick={() => elegirPausaFondo(!pausaFondo)}
        >
          <Icono nombre={pausaFondo ? 'reproducir' : 'pausa'} decorativo />
        </button>
      )}
      <button
        type="button"
        className={`${estilos.boton} ${estilos.diaNoche}`}
        data-oscuro={oscuro || undefined}
        aria-label={diaNoche}
        title={diaNoche}
        onClick={(e) => cambiar(e.currentTarget, oscuro ? 'claro' : 'oscuro')}
      >
        <Icono nombre="luna" decorativo />
        <Icono nombre="sol" decorativo />
      </button>
      <button
        type="button"
        className={estilos.boton}
        aria-pressed={alto}
        aria-label={contraste}
        title={contraste}
        onClick={(e) => cambiar(e.currentTarget, alto ? 'claro' : 'alto')}
      >
        <Icono nombre="contraste" decorativo />
      </button>
    </div>
  );
}
