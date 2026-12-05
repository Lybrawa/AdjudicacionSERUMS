import { defineConfig } from '@playwright/test';
import path from 'node:path';

// Datos sintéticos que genera el servidor de pruebas al arrancar (backend/testdata/generados está
// fuera de Git).
export const DATOS_E2E = path.resolve(import.meta.dirname, '../backend/testdata/generados/e2e');

// Las pruebas comparten un único servidor con PostgreSQL real: van en serie y en orden.
export default defineConfig({
  testDir: './tests/e2e',
  fullyParallel: false,
  workers: 1,
  timeout: 60_000,
  expect: { timeout: 10_000 },
  reporter: [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL: process.env.WEB_URL ?? 'http://localhost:5173',
    locale: 'es-PE',
    timezoneId: 'America/Lima',
    trace: 'retain-on-failure',
  },
  webServer: process.env.WEB_URL
    ? undefined
    : [
        {
          // API real sobre PostgreSQL en testcontainers; reemplaza solo Keycloak (backend/tests/e2e).
          command: 'go test ./tests/e2e -run TestServidorE2E -count=1 -timeout 0 -v',
          cwd: path.resolve(import.meta.dirname, '../backend'),
          env: { E2E_SERVIDOR: '1', E2E_DATOS: DATOS_E2E },
          url: 'http://127.0.0.1:8080/api/v1/me',
          timeout: 240_000,
          reuseExistingServer: !process.env.CI,
          stdout: process.env.E2E_REGISTRO ? 'pipe' : 'ignore',
        },
        {
          command: 'npm run dev -- --strictPort',
          url: 'http://localhost:5173',
          timeout: 60_000,
          reuseExistingServer: !process.env.CI,
        },
      ],
});
