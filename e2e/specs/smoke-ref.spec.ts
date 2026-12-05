import { test, expect } from '../fixtures';

// Reference only: the disgo project ignores this spec (see playwright.config.ts).

test.use({ fixture: 'basic' });

test('reference home shows the fixture topic', async ({ page, baseURL }) => {
  await page.goto(baseURL!);
  await expect(page.getByText('Welcome to the test forum').first()).toBeVisible({ timeout: 180_000 });
});
