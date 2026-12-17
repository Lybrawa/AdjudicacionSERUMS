import { defineConfig } from '@playwright/test';
import path from 'node:path';

// Datos sintéticos que genera el servidor de pruebas al arrancar (backend/testdata/generados está
// fuera de Git).
export const DATOS_E2E = path.resolve(import.meta.dirname, '../backend/testdata/generados/e2e');

const puertoWeb = process.env.E2E_WEB_PUERTO ?? '5173';
export const API_E2E = `http://127.0.0.1:${process.env.E2E_PUERTO ?? '8080'}/api/v1`;
export const WEB = process.env.WEB_URL ?? `http://localhost:${puertoWeb}`;

/** Deja elegido el tema antes de cargar la página, como si el usuario lo hubiera elegido (R-14). */
function conTema(tema: 'claro' | 'oscuro' | 'alto') {
  return { cookies: [], origins: [{ origin: WEB, localStorage: [{ name: 'serums.tema', value: tema }] }] };
}

// Pruebas de la 002 que solo leen pantallas: corren en cada tema y en los dos anchos de referencia.
const SOLO_LECTURA = /(accesibilidad|tablero|temas|adaptable|zoom|movimiento|contraste-vidrio|tabla-grande)\.spec\.ts/;
const TEMAS = ['claro', 'oscuro', 'alto'] as const;
const ANCHOS = [
  { nombre: '1280', viewport: { width: 1280, height: 800 } },
  { nombre: '360', viewport: { width: 360, height: 780 }, isMobile: true, hasTouch: true },
] as const;

// Las pruebas comparten un único servidor con PostgreSQL real: van en serie y en orden.
export default defineConfig({
  testDir: './tests/e2e',
  fullyParallel: false,
  workers: 1,
  timeout: 60_000,
  expect: { timeout: 10_000 },
  reporter: [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL: WEB,
    locale: 'es-PE',
    timezoneId: 'America/Lima',
    trace: 'retain-on-failure',
  },
  projects: [
    // Los recorridos de 001 cambian datos en un servidor compartido: corren una vez, en serie.
    { name: 'funcional', testIgnore: [SOLO_LECTURA], use: { storageState: conTema('claro') } },
    ...TEMAS.flatMap((tema) =>
      ANCHOS.map(({ nombre, ...uso }) => ({
        name: `${tema}-${nombre}`,
        testMatch: SOLO_LECTURA,
        use: { ...uso, storageState: conTema(tema) },
      })),
    ),
    // Regresión visual (R-12): solo en Linux, dentro de la imagen oficial de Playwright.
    {
      name: 'visual',
      testDir: './tests/visual',
      snapshotPathTemplate: '{testDir}/__screenshots__/{arg}{ext}',
      use: { viewport: { width: 1280, height: 800 } },
    },
  ],
  webServer: process.env.WEB_URL
    ? undefined
    : [
        {
          // API real sobre PostgreSQL en testcontainers; reemplaza solo Keycloak (backend/tests/e2e).
          command: 'go test ./tests/e2e -run TestServidorE2E -count=1 -timeout 0 -v',
          cwd: path.resolve(import.meta.dirname, '../backend'),
          env: { E2E_SERVIDOR: '1', E2E_DATOS: DATOS_E2E },
          url: `${API_E2E}/me`,
          timeout: 240_000,
          reuseExistingServer: false,
          stdout: process.env.E2E_REGISTRO ? 'pipe' : 'ignore',
        },
        {
          command: `npm run dev -- --strictPort --port ${puertoWeb}`,
          url: WEB,
          timeout: 60_000,
          reuseExistingServer: false,
        },
      ],
});
