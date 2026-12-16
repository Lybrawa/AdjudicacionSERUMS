/*
 * Copia al tema de Keycloak lo que comparte con la web (T085, contracts/tema-keycloak.md):
 * tokens.css, la fuente Inter y los videos y pósteres del acceso. Las copias no se editan a mano
 * ni van a Git; se regeneran con `npm run tokens:copiar` antes de levantar Keycloak.
 */
import { copyFileSync, mkdirSync } from 'node:fs';
import path from 'node:path';

const web = path.resolve(import.meta.dirname, '..');
const tema = path.resolve(web, '../deploy/keycloak/temas/sigap/login/resources');

const copias = [
  ['src/diseno/tokens.css', 'css/tokens.css'],
  ['node_modules/@fontsource-variable/inter/files/inter-latin-wght-normal.woff2', 'fuentes/inter-latin-wght-normal.woff2'],
  ...['acceso-dia.mp4', 'acceso-noche.mp4', 'acceso-dia-1920.webp', 'acceso-noche-1920.webp', 'acceso-dia-960.webp', 'acceso-noche-960.webp'].map((m) => [`public/medios/${m}`, `medios/${m}`]),
];

for (const [desde, hacia] of copias) {
  const destino = path.join(tema, hacia);
  mkdirSync(path.dirname(destino), { recursive: true });
  copyFileSync(path.join(web, desde), destino);
  console.log(`copiado ${hacia}`);
}
