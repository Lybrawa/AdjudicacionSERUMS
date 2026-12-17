/// <reference types="vitest/config" />
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import { readFileSync } from 'node:fs';
import type { Plugin } from 'vite';

// En las pruebas, `x.module.css?raw` entrega el texto del archivo (Vitest procesaría el módulo CSS).
const cssComoTexto: Plugin = {
  name: 'css-como-texto',
  enforce: 'pre',
  async resolveId(fuente, importador) {
    if (!fuente.endsWith('.css?raw')) return null;
    const r = await this.resolve(fuente.slice(0, -4), importador, { skipSelf: true });
    return r ? `\0css-texto:${r.id}.js` : null;
  },
  load(id) {
    if (!id.startsWith('\0css-texto:')) return null;
    return `export default ${JSON.stringify(readFileSync(id.slice('\0css-texto:'.length, -3), 'utf8'))};`;
  },
};

const carpetas = [
  'api',
  'app',
  'diseno',
  'features/tablero',
  'features/auditoria',
  'features/cargas',
  'features/correccion',
  'features/integridad',
  'features/oferta',
  'features/padron',
  'features/procesos',
];

// En desarrollo la API (BFF) corre en :8080; el proxy mantiene la cookie en el mismo origen.
export default defineConfig({
  plugins: [react(), cssComoTexto],
  server: {
    port: 5173,
    proxy: {
      '/api': `http://127.0.0.1:${process.env.E2E_PUERTO ?? '8080'}`,
    },
  },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./tests/unit/setup.ts'],
    // axe sobre el armazón completo (con video de fondo y números del menú) tarda más de 5 s en Windows.
    testTimeout: 20000,
    include: ['tests/unit/**/*.test.{ts,tsx}'],
    // Constitución VI (v1.1.0): 90 % de sentencias y líneas en el total y en cada carpeta de src/.
    coverage: {
      provider: 'v8',
      include: ['src/**/*.{ts,tsx}'],
      exclude: ['src/main.tsx', 'src/**/*.d.ts'],
      reporter: ['text', 'html'],
      thresholds: {
        statements: 90,
        lines: 90,
        ...Object.fromEntries(carpetas.map((c) => [`src/${c}/**`, { statements: 90, lines: 90 }])),
      },
    },
  },
});
