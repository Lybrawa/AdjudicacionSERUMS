import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: './tests/e2e',
  use: { baseURL: process.env.WEB_URL ?? 'http://localhost:5173', locale: 'es-PE' },
  reporter: [['list'], ['html', { open: 'never' }]],
});
