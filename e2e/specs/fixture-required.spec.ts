import { test as plain, expect } from '@playwright/test';
import { test, requireFixture, MISSING_FIXTURE } from '../fixtures';

// Plain test: no fixture hook, so it checks the guard itself.
plain('requireFixture rejects an undeclared fixture', () => {
  expect(MISSING_FIXTURE).toBe('every spec must declare a fixture');
  expect(() => requireFixture(undefined)).toThrow(MISSING_FIXTURE);
  expect(requireFixture('basic')).toBe('basic');
});

// No test.use({ fixture }) here: the auto fixture must throw, and test.fail() expects that.
test.fail('a spec without a declared fixture fails', async ({ page }) => {
  await page.goto('about:blank');
});
