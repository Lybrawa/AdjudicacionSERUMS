/** Cifra entera con espacio fino entre millares, como en el prototipo: «15 000» (FR-021a). */
export function cifra(n: number): string {
  return Math.trunc(n)
    .toString()
    .replace(/\B(?=(\d{3})+(?!\d))/g, ' ');
}
