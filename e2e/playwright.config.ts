import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: './specs',
  globalSetup: './global-setup.ts',
  workers: 1,
  fullyParallel: false,
  timeout: 120_000,
  expect: { timeout: 60_000 },
  // oracle/bin/e2e stamps the JSON report into e2e-results.json for parity gate.
  reporter: [
    ['list'],
    ['json', { outputFile: 'playwright-results.json' }],
    ...(process.env.CI ? [['html', { open: 'never' }] as const] : []),
  ],
  // Both apps answer on localhost (research §0.7): at 127.0.0.1 fonts fail on
  // CORS and the page-view beacon is refused as cross-origin.
  projects: [
    { name: 'ref', use: { baseURL: 'http://localhost:9292' } },
    { name: 'disgo', testIgnore: /smoke-ref/, use: { baseURL: 'http://localhost:8000' } },
  ],
});
