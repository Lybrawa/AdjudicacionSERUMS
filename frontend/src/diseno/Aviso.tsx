import { useEffect, useRef, useState, type ReactNode } from 'react';
import { Icono } from './Icono';
import { anunciar, ID_REGION_VIVA } from './RegionViva';
import estilos from './Aviso.module.css';

export type TonoAviso = 'info' | 'exito' | 'error';

const ICONO = { info: ['info', 'Información'], exito: ['exito', 'Listo'], error: ['error', 'Error'] } as const;

interface Props {
  tono: TonoAviso;
  titulo?: string;
  /** Se anuncia al lector de pantalla: `status` para info y éxito, `alert` para error. */
  vivo?: boolean;
  children?: ReactNode;
}

/** Aviso con ícono y texto: el color nunca es la única señal (RI-012). Sin «advertencia» amarilla. */
export function Aviso({ tono, titulo, vivo, children }: Props) {
  const [icono, nombre] = ICONO[tono];
  const ref = useRef<HTMLDivElement>(null);
  // Dentro del armazón se anuncia por su región común (T064); si aún no existe, por su propio rol.
  const [comun] = useState(() => !!vivo && !!document.getElementById(ID_REGION_VIVA));
  const rol = vivo && !comun ? (tono === 'error' ? 'alert' : 'status') : undefined;
  const ultimo = useRef('');
  // Tras cada render: si el texto cambió, se anuncia una vez.
  useEffect(() => {
    const texto = ref.current?.textContent ?? '';
    if (!comun || texto === ultimo.current) return;
    ultimo.current = texto;
    anunciar(texto, tono === 'error');
  });
  return (
    <div ref={ref} className={estilos.aviso} data-tono={tono} role={rol}>
      <Icono nombre={icono} etiqueta={nombre} className={estilos.icono} />
      <div className={estilos.texto}>
        {titulo && <strong className={estilos.titulo}>{titulo}</strong>}
        {children}
      </div>
    </div>
  );
}
