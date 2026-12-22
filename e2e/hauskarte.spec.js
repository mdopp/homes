// The house map is the Rundgang's (owner 2026-12-22: „Ich möchte an einem
// Ort alles machen können. Die Karte im Zentrum.“, ADR 0008): /hauskarte
// answers a 302 to its map, a room carried as its ?raum=, for an admin and
// another person alike. In a browser on a phone: Räume's link and Robert's
// „Zur Hauskarte“ land on the Rundgang (the demo's stand-in page at
// /demo/apps/rundgang/), and back leads to where the tap was, as a
// redirect adds no history entry.
const { test, expect } = require('@playwright/test');

const rundgang = 'http://127.0.0.1:8651/demo/apps/rundgang/';
const robert = 'vacuum.homeassistant_bumper_local';

let errors;
test.beforeEach(async ({ page }) => {
  errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
});
test.afterEach(() => expect(errors, 'script errors').toEqual([]));

test('the redirect: the same for an admin and another person, the room carried, nothing else', async ({ playwright, baseURL }) => {
  for (const wer of ['', 'ben']) {
    const request = await playwright.request.newContext({ baseURL, extraHTTPHeaders: wer ? { Cookie: `wer=${wer}` } : {} });
    for (const [ziel, want] of [
      ['/hauskarte', rundgang],
      ['/hauskarte?raum=kueche', `${rundgang}?raum=kueche`],
      ['/hauskarte?etage=eg&raum=flur', `${rundgang}?raum=flur`],
      ['/hauskarte?etage=og', rundgang],
    ]) {
      const r = await request.get(ziel, { maxRedirects: 0 });
      expect(r.status(), `${ziel} as ${wer || 'anna'}`).toBe(302);
      expect(r.headers().location, `${ziel} as ${wer || 'anna'}`).toBe(want);
    }
    await request.dispose();
  }
});

test('Räume and Robert’s page lead to the Rundgang; back is where the tap was', async ({ page }, info) => {
  await page.goto('/raeume');
  await page.getByRole('link', { name: 'Hauskarte', exact: true }).click();
  await expect(page).toHaveURL(rundgang);
  await expect(page.locator('h1')).toHaveText('Rundgang');
  await page.goBack();
  await expect(page).toHaveURL(/\/raeume$/);
  await expect(page.locator('h1')).toHaveText('Geräte');

  await page.goto(`/raeume/${robert}`);
  await page.getByRole('link', { name: 'Zur Hauskarte' }).click();
  await expect(page).toHaveURL(rundgang);
  await page.goBack();
  await expect(page).toHaveURL(new RegExp(`/raeume/${robert.replace(/\./g, '\\.')}$`));
  await page.screenshot({ path: info.outputPath('sauger-zur-hauskarte.png') });
});
