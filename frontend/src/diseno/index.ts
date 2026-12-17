/**
 * Sistema de diseño de SIGAP (002). Única forma de construir pantallas (RI-001, RI-009):
 * contracts/componentes.md lista cada pieza; un componente nuevo se añade aquí antes de usarse.
 */
export { Aviso, type TonoAviso } from './Aviso';
export { RegionViva, anunciar, ID_REGION_ALERTA, ID_REGION_VIVA } from './RegionViva';
export { AvisoPrototipo, TEXTO_AVISO_PROTOTIPO } from './AvisoPrototipo';
export { Boton, BotonEnlace, type VarianteBoton } from './Boton';
export { Campo } from './Campo';
export { Casilla } from './Casilla';
export { Dialogo } from './Dialogo';
export { EnlaceCirculo } from './EnlaceCirculo';
export { Estado } from './Estado';
export { FranjaCifras, type CeldaCifra, type TonoCelda } from './FranjaCifras';
export { Icono, type NombreIcono } from './Icono';
export { Insignia, textoEstado, type TonoInsignia } from './Insignia';
export { Lista } from './Lista';
export { Logo, NOMBRE_COMPLETO } from './Logo';
export { Menu, type ElementoMenu } from './Menu';
export { Migas, type Miga } from './Migas';
export { Paginacion } from './Paginacion';
export { Pasos, type Paso, type EstadoPaso } from './Pasos';
export { cifra } from './formato';
export { Pestanas } from './Pestanas';
export { SubirArchivo, TAMANO_MAXIMO, formatoTamano } from './SubirArchivo';
export { Buscador } from './Buscador';
export { Cifra } from './Cifra';
export { EncabezadoPagina } from './EncabezadoPagina';
export { ControlDensidad, Tabla, UMBRAL_PAGINAS, type Columna } from './Tabla';
export { TablaLigera, type ColumnaLigera } from './TablaLigera';
export { Tarjeta, TarjetaCifra, type TonoCifra } from './Tarjeta';
export { TarjetaFoto } from './TarjetaFoto';
export { MensajeProblema } from './MensajeProblema';
export { MENSAJES, porEstado, type Explicacion } from './mensajes';
export { CONSULTA_MOVIL, TAMANOS_PAGINA, usePreferencias, useMedio, type Barra, type Densidad, type PorPagina, type Tema } from './preferencias';
export { Huella } from './Huella';
export { FondoVideo } from './FondoVideo';
export { Ilustracion, type NombreIlustracion } from './ilustraciones';
export { Selector } from './Selector';
