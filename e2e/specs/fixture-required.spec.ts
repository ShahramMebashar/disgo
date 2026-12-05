import { test, expect } from '@playwright/test';
import { spawnSync } from 'node:child_process';
import path from 'node:path';
import { requireFixture, MISSING_FIXTURE } from '../fixtures';

test('requireFixture rejects an undeclared fixture', () => {
  expect(MISSING_FIXTURE).toBe('every spec must declare a fixture');
  expect(() => requireFixture(undefined)).toThrow(MISSING_FIXTURE);
  expect(requireFixture('basic')).toBe('basic');
});

// Runs a real nested Playwright process on a spec with no `fixture`, so the auto-fixture path is
// proven to fail with exactly this message (unlike test.fail(), which accepts any failure).
test('a spec without a declared fixture fails with the mandatory message', () => {
  const root = path.resolve(__dirname, '..');
  const r = spawnSync('npx', ['playwright', 'test', '-c', 'nested/playwright.config.ts'], {
    cwd: root,
    encoding: 'utf8',
  });
  const out = `${r.stdout}\n${r.stderr}`;
  expect(r.status).not.toBe(0);
  expect(out).toContain('Error: every spec must declare a fixture');
  expect(out).toContain('1 failed');
});
