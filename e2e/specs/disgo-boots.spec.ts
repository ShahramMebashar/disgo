import { test, expect } from '../fixtures';

// M1 Task 8: the Ember app boots from the application layout (the preload,
// the import map, the locale bundles, the stylesheets) and renders its header
// without a console error. Runs on both sides.

test.use({ fixture: 'basic' });

const REF = 'http://localhost:9292';

test('/about boots the app and renders its header', async ({ page, request }, testInfo) => {
  // The compiled CSS links fonts at the base URL (http://localhost, port 80),
  // which neither test server listens on: serve them from the page's server.
  await page.route('http://localhost/fonts/**', async (route) => {
    const url = new URL(route.request().url());
    const res = await request.get(url.pathname + url.search);
    await route.fulfill({ response: res, headers: { ...res.headers(), 'access-control-allow-origin': '*' } });
  });
  if (testInfo.project.name === 'disgo') {
    // The about JSON is ported with M1 Task 14; until then the page reads the
    // reference's, so this spec exercises Disgo's layout and boot only.
    await page.route('**/about.json', async (route) => {
      await route.fulfill({ response: await request.get(`${REF}/about.json`) });
    });
  }
  const errors: string[] = [];
  page.on('console', (msg) => {
    if (msg.type() === 'error') errors.push(msg.text());
  });
  page.on('pageerror', (err) => errors.push(err.message));

  await page.goto('/about');
  await expect(page.locator('.d-header #site-logo')).toBeVisible();
  await expect(page.locator('.d-header .login-button')).toBeVisible();
  // The MessageBus long poll keeps a request open, so networkidle never
  // comes; give the app's boot requests time to settle instead.
  await page.waitForTimeout(3000);
  expect(errors).toEqual([]);
});
