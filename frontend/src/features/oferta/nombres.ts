/**
 * Nombres legibles de los códigos de la oferta, como en el prototipo v9: «Químico farmacéutico» en
 * lugar de QUIMICO_FARMACEUTICO, «Tumbes» en lugar de TUMBES. Los datos no cambian, solo cómo se ven.
 */
const PROFESIONES: Record<string, string> = {
  MEDICINA: 'Medicina',
  ENFERMERIA: 'Enfermería',
  OBSTETRICIA: 'Obstetricia',
  ODONTOLOGIA: 'Odontología',
  NUTRICION: 'Nutrición',
  PSICOLOGIA: 'Psicología',
  BIOLOGIA: 'Biología',
  QUIMICO_FARMACEUTICO: 'Químico farmacéutico',
  MEDICINA_VETERINARIA: 'Medicina veterinaria',
  TECNOLOGIA_MEDICA: 'Tecnología médica',
  TRABAJO_SOCIAL: 'Trabajo social',
  INGENIERIA_SANITARIA: 'Ingeniería sanitaria',
};

const MENORES = new Set(['de', 'del', 'la', 'las', 'los', 'y', 'el']);

/** Siglas de las sanidades de las fuerzas armadas y policial. */
const SIGLAS = new Set(['EP', 'FAP', 'PNP', 'MGP']);

/** «SAN VICENTE DE CAÑETE» → «San Vicente de Cañete». Las siglas con punto («C.S.») quedan igual. */
export function nombrePropio(texto: string): string {
  return texto
    .split(/(\s+|\/|-)/)
    .map((p, i) => {
      if (p.includes('.')) return p;
      const m = p.toLocaleLowerCase('es');
      return i > 0 && MENORES.has(m) ? m : m.charAt(0).toLocaleUpperCase('es') + m.slice(1);
    })
    .join('');
}

/** Profesión, modalidad u otro código: nombre conocido o el código en minúsculas, sin guiones bajos. */
export function nombreCodigo(codigo: string): string {
  if (PROFESIONES[codigo]) return PROFESIONES[codigo];
  const t = codigo.replaceAll('_', ' ').toLocaleLowerCase('es');
  return t.charAt(0).toLocaleUpperCase('es') + t.slice(1);
}

/** Institución: «DIRESA-LA-LIBERTAD» → «DIRESA La Libertad»; siglas conocidas quedan en mayúsculas. */
export function nombreInstitucion(id: string): string {
  const [sigla, ...resto] = id.split('-');
  if (resto.length === 0) return sigla === 'ESSALUD' ? 'EsSalud' : sigla;
  const lugar = resto.join(' ');
  // «SANIDAD-EP» → «Sanidad EP»: las siglas quedan en mayúsculas.
  return `${sigla === 'SANIDAD' ? 'Sanidad' : sigla} ${SIGLAS.has(lugar) ? lugar : nombrePropio(lugar)}`;
}
