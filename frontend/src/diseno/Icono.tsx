import {
  IconAlertTriangle,
  IconArrowLeft,
  IconArrowRight,
  IconArrowsSort,
  IconBell,
  IconBuildingHospital,
  IconCheck,
  IconChevronDown,
  IconChevronLeft,
  IconChevronRight,
  IconCircleCheck,
  IconCircleX,
  IconClipboardCheck,
  IconContrast,
  IconDeviceDesktop,
  IconDownload,
  IconEye,
  IconFile,
  IconFilePencil,
  IconFileUpload,
  IconFilter,
  IconFingerprint,
  IconFolders,
  IconInbox,
  IconInfoCircle,
  IconLayoutDashboard,
  IconLayoutSidebarLeftCollapse,
  IconLayoutSidebarLeftExpand,
  IconLogout,
  IconMenu2,
  IconMoon,
  IconPlayerPause,
  IconPlayerPlay,
  IconPlus,
  IconRefresh,
  IconSearch,
  IconShieldCheck,
  IconSortAscending,
  IconSortDescending,
  IconSun,
  IconUpload,
  IconUser,
  IconUsers,
  IconX,
  type Icon,
} from '@tabler/icons-react';

/** Único juego de íconos de línea del sistema (Tabler, R-04). Solo se importan los usados. */
const ICONOS = {
  inicio: IconLayoutDashboard,
  procesos: IconFolders,
  oferta: IconBuildingHospital,
  padron: IconUsers,
  cargas: IconFileUpload,
  correcciones: IconFilePencil,
  avisos: IconBell,
  auditoria: IconShieldCheck,
  alerta: IconAlertTriangle,
  info: IconInfoCircle,
  exito: IconCircleCheck,
  error: IconCircleX,
  cerrar: IconX,
  menu: IconMenu2,
  contraer: IconLayoutSidebarLeftCollapse,
  desplegar: IconLayoutSidebarLeftExpand,
  sol: IconSun,
  luna: IconMoon,
  contraste: IconContrast,
  dispositivo: IconDeviceDesktop,
  pausa: IconPlayerPause,
  reproducir: IconPlayerPlay,
  subir: IconUpload,
  archivo: IconFile,
  buscar: IconSearch,
  filtro: IconFilter,
  ordenar: IconArrowsSort,
  'ordenar-asc': IconSortAscending,
  'ordenar-desc': IconSortDescending,
  derecha: IconArrowRight,
  izquierda: IconArrowLeft,
  abajo: IconChevronDown,
  siguiente: IconChevronRight,
  anterior: IconChevronLeft,
  check: IconCheck,
  salir: IconLogout,
  usuario: IconUser,
  mas: IconPlus,
  descargar: IconDownload,
  ver: IconEye,
  reintentar: IconRefresh,
  vacio: IconInbox,
  huella: IconFingerprint,
  aprobar: IconClipboardCheck,
} satisfies Record<string, Icon>;

export type NombreIcono = keyof typeof ICONOS;

type Props = { nombre: NombreIcono; tamano?: 'normal' | 'grande'; className?: string } & (
  | { etiqueta: string; decorativo?: never }
  | { decorativo: true; etiqueta?: never }
);

/** Ícono de línea: exige `etiqueta` (si informa) o `decorativo` (si acompaña un texto) (FR-005, FR-027). */
export function Icono({ nombre, tamano = 'normal', className, ...a11y }: Props) {
  const Componente = ICONOS[nombre];
  const lado = tamano === 'grande' ? 28 : 20;
  const accesible = 'etiqueta' in a11y && a11y.etiqueta
    ? { role: 'img', 'aria-label': a11y.etiqueta }
    : { 'aria-hidden': true as const, focusable: 'false' as const };
  return <Componente size={lado} stroke={1.75} className={className} {...accesible} />;
}
