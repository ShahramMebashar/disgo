import { defineConfig } from '@playwright/test';

// Used only by specs/fixture-required.spec.ts to run a spec that declares no fixture.
export default defineConfig({
  testDir: './specs',
  reporter: [['list']],
  projects: [{ name: 'ref' }],
});
