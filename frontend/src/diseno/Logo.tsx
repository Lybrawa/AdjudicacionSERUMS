import estilos from './Logo.module.css';

export const NOMBRE_COMPLETO = 'Sistema Integrado de Gestión y Adjudicación de Plazas';

interface Props {
  /** `carga`: el trazo se dibuja mientras el sistema responde (indicador de carga, R-10). */
  variante?: 'normal' | 'carga';
  /** Sin la sigla, solo el símbolo. */
  soloSimbolo?: boolean;
  /** Sobre un fondo oscuro fijo (la barra lateral): siempre blanco. */
  sobreOscuro?: boolean;
}

/** Logo propio SIGAP: cordillera y punto (RI-014). El nombre completo es su texto alternativo. */
export function Logo({ variante = 'normal', soloSimbolo, sobreOscuro }: Props) {
  const carga = variante === 'carga';
  return (
    <span
      className={estilos.logo}
      data-variante={variante}
      data-sobre-oscuro={sobreOscuro || undefined}
      role={carga ? 'status' : undefined}
      aria-busy={carga || undefined}
    >
      <svg viewBox="0 0 32 32" aria-hidden="true" className={estilos.simbolo}>
        <rect width="32" height="32" rx="9" fill="currentColor" opacity=".14" />
        <path d="M5 23 12.5 12l4 5.5 3-4L27 23z" pathLength={1} fill="none" stroke="currentColor" strokeWidth="2" strokeLinejoin="round" />
        <circle cx="22" cy="8.5" r="2.4" fill="currentColor" />
      </svg>
      <span className={soloSimbolo ? 'solo-lector' : estilos.texto}>
        <b className={estilos.sigla}>SIGAP</b>
        <span className="solo-lector"> — {NOMBRE_COMPLETO}</span>
        {carga && <span className="solo-lector">. Cargando…</span>}
      </span>
    </span>
  );
}
