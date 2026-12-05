import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: './specs',
  globalSetup: './global-setup.ts',
  workers: 1,
  fullyParallel: false,
  timeout: 120_000,
  expect: { timeout: 60_000 },
  reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : [['list']],
  projects: [
    { name: 'ref', use: { baseURL: 'http://127.0.0.1:9292' } },
    { name: 'disgo', testIgnore: /smoke-ref/, use: { baseURL: 'http://127.0.0.1:8000' } },
  ],
});
