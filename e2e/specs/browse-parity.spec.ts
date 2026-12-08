import type { Page, TestInfo } from '@playwright/test';
import { test, expect } from '../fixtures';

// M1 Task 15: an anonymous visitor browses vol_small in the Ember app on
// each side: home → category → topic (scrolled to the end) → profile →
// activity → back. Each side must make the same XHR/fetch calls, the ones
// research §1b lists for this flow, and log no console error. A full-page
// screenshot of every step is attached to the report (no visual diff in M1).

test.use({ fixture: 'vol_small' });

// The 78-post topic, so the end of the stream is loaded by a later posts
// request, and its author's profile.
const topicPath = '/t/topic-elit-incididunt-labore-sit-magna-2/8';
const category = '/c/volume-3/7';
const user = 'user125';

// Research §1b, for this flow: the category list, the topic, the jump to
// its last post (the End key loads /t/<id>/<post_number>.json, the stream
// around it with the suggested topics), the profile and its summary tab,
// the activity stream, the MessageBus poll and the page-view beacon, with
// their counts: the summary is fetched again on the way back, and every one
// of the six page views sends a beacon. Numbers in paths and query values
// are normalized to <n>.
const expected = [
  'GET /c/volume-<n>/<n>/l/latest.json?filter=default',
  `GET /t/<n>.json?forceLoad=true&track_visit=true`,
  'GET /t/<n>/<n>.json',
  `GET /u/user<n>.json`,
  `GET /u/user<n>/summary.json`,
  `GET /u/user<n>/summary.json`,
  `GET /user_actions.json?filter=<n>,<n>&offset=<n>&username=user<n>`,
  'POST /message-bus/<id>/poll',
  ...Array<string>(6).fill('POST /srv/pv'),
].sort();

// normalize is "METHOD path?sorted-query" with numbers and the MessageBus
// client id normalized, and repeated keys (post_ids[]) collapsed.
function normalize(method: string, raw: string): string {
  const u = new URL(raw);
  let path = u.pathname.replace(/\d+/g, '<n>');
  path = path.replace(/^\/message-bus\/[^/]+\//, '/message-bus/<id>/');
  const keys = new Map<string, string>();
  u.searchParams.forEach((v, k) => keys.set(k, v.replace(/\d+/g, '<n>')));
  const query = [...keys.entries()].sort(([a], [b]) => a.localeCompare(b)).map(([k, v]) => `${k}=${v}`).join('&');
  return `${method} ${path}${query ? `?${query}` : ''}`;
}

async function step(page: Page, testInfo: TestInfo, name: string): Promise<void> {
  // The MessageBus long poll keeps a request open, so networkidle never
  // comes; let the step's requests settle instead.
  await page.waitForTimeout(1500);
  // Kept under test-results/ and attached to the HTML report (CI artifact).
  const path = testInfo.outputPath(`${name}.png`);
  await page.screenshot({ path, fullPage: true });
  await testInfo.attach(`${testInfo.project.name}-${name}`, { path, contentType: 'image/png' });
}

// routeTo is a click on an internal link inside the app: Discourse's click
// interceptor turns it into a client-side transition, as for any link.
// lands is the path the transition ends on (a profile opens its summary).
async function routeTo(page: Page, path: string, lands = path): Promise<void> {
  await page.evaluate((href) => {
    const a = document.createElement('a');
    a.href = href;
    a.textContent = 'go';
    document.querySelector('#main-outlet')!.appendChild(a);
    a.click();
    a.remove();
  }, path);
  await page.waitForURL((u) => u.pathname === lands);
}

test('anonymous browse flow makes the reference XHR calls without console errors', async ({ page, request }, testInfo) => {
  // The compiled CSS links fonts at the base URL (http://localhost, port 80):
  // serve them from the page's server (see disgo-boots.spec.ts).
  await page.route('http://localhost/fonts/**', async (route) => {
    const url = new URL(route.request().url());
    const res = await request.get(url.pathname + url.search);
    await route.fulfill({ response: res, headers: { ...res.headers(), 'access-control-allow-origin': '*' } });
  });
  const errors: string[] = [];
  page.on('console', (msg) => {
    if (msg.type() === 'error') errors.push(msg.text());
  });
  page.on('pageerror', (err) => errors.push(err.message));
  const calls: string[] = [];
  let documents = 0;
  page.on('request', (req) => {
    if (req.resourceType() === 'document') documents++;
    if (req.resourceType() === 'xhr' || req.resourceType() === 'fetch') calls.push(normalize(req.method(), req.url()));
  });

  await page.goto('/');
  await expect(page.locator('.topic-list-item').first()).toBeVisible();
  await step(page, testInfo, '1-home');

  await routeTo(page, category);
  await expect(page.locator('.topic-list-item').first()).toBeVisible();
  await step(page, testInfo, '2-category');

  await routeTo(page, topicPath);
  await expect(page.locator('#post_1')).toBeVisible();
  for (let i = 0; i < 30 && !(await page.locator('#post_78').isVisible()); i++) {
    await page.keyboard.press('End');
    await page.waitForTimeout(500);
  }
  await expect(page.locator('#post_78')).toBeVisible();
  await expect(page.locator('.more-topics__container, .suggested-topics').first()).toBeVisible();
  await step(page, testInfo, '3-topic-end');

  await routeTo(page, `/u/${user}`, `/u/${user}/summary`);
  await expect(page.locator('.user-main .username, .user-profile-names').first()).toBeVisible();
  await step(page, testInfo, '4-profile');

  await routeTo(page, `/u/${user}/activity`);
  await expect(page.locator('.user-stream-item, .post-list-item').first()).toBeVisible();
  await step(page, testInfo, '5-activity');

  await page.goBack();
  await page.waitForURL((u) => u.pathname === `/u/${user}/summary`);
  await step(page, testInfo, '6-back');

  expect(documents, 'one document load; every later step is a client-side transition').toBe(1);
  // Calls are compared as a multiset (with their counts). The MessageBus
  // long poll is the exception: how often it is re-issued depends on how
  // long each step takes, so it only has to be there.
  const poll = 'POST /message-bus/<id>/poll';
  expect(calls, 'the MessageBus poll').toContain(poll);
  expect(calls.filter((c) => c !== poll).sort()).toEqual(expected.filter((c) => c !== poll));
  expect(errors).toEqual([]);
});
