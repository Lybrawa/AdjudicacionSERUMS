/// <reference types="vitest/config" />
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

const carpetas = [
  'api',
  'app',
  'components',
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
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./tests/unit/setup.ts'],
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
        ...Object.fromEntries(
          carpetas.map((c) => [`src/${c}/**`, { statements: 90, lines: 90 }]),
        ),
      },
    },
  },
});
