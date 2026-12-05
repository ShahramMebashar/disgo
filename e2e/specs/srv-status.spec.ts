import { test, expect } from '../fixtures';

test.use({ fixture: 'snapshot' });

test('/srv/status reports ok', async ({ page }) => {
  await page.goto('/srv/status');
  await expect(page.locator('body')).toHaveText('ok');
});
