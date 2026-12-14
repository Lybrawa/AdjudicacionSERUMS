export interface Par {
  texto: string;
  fondo: string;
  sobre?: string;
  minimo: number;
  minimoAlto?: number;
}
export function aRgb(texto: string): [number, number, number, number] | null;
export function aHsl(rgb: number[]): { h: number; s: number; l: number };
export function analizarColores(css: string, archivo: string): string[];
export function contraste(a: string | number[], b: string | number[]): number;
export function leerTemas(css: string): Record<string, Record<string, string>>;
export const PARES: Par[];
export function revisarPares(temas: Record<string, Record<string, string>>, pares?: Par[]): string[];
