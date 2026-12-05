import { test as base, expect } from '@playwright/test';
import { execFileSync } from 'node:child_process';
import path from 'node:path';

export const MISSING_FIXTURE = 'every spec must declare a fixture';

export function requireFixture(fixture: string | undefined): string {
  if (!fixture) {
    throw new Error(MISSING_FIXTURE);
  }
  return fixture;
}

const sides: Record<string, { db: string; resetPath: string }> = {
  ref: { db: 'disgo_ref', resetPath: '/disgo-oracle/reset' },
  disgo: { db: 'disgo_app', resetPath: '/__test/reset' },
};

type Options = { fixture: string | undefined };

export const test = base.extend<Options & { resetFixture: void }>({
  fixture: [undefined, { option: true }],
  resetFixture: [
    async ({ fixture, request }, use, testInfo) => {
      const name = requireFixture(fixture);
      const side = sides[testInfo.project.name];
      if (!side) {
        throw new Error(`unknown project ${testInfo.project.name}`);
      }
      const args = ['reset', '-fixture', name, '-db', side.db];
      const bin = process.env.DISGO_FIXTURE_BIN;
      const [cmd, argv] = bin ? [bin, args] : ['go', ['run', './cmd/fixture', ...args]];
      execFileSync(cmd, argv, { cwd: path.resolve(__dirname, '..'), stdio: 'inherit' });
      const res = await request.post(side.resetPath);
      expect(res.ok(), `${side.resetPath} -> ${res.status()}`).toBeTruthy();
      await use();
    },
    { auto: true },
  ],
});

export { expect };
