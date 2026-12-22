// A page fetched again changes only what changed (owner 2026-12-19: „Das
// einmal die Sekunde neu laden ist ein kontinuierlicher Reset der Seite und
// alles springt.“), on Räume, in a browser on a phone: the scroll stays,
// the rooms' cards are the same elements (never drawn again), a switch
// changed elsewhere turns in place; a change of a thing not on the page
// fetches nothing, a page fetched again that is the same touches nothing.
// A picture of the Flur's card after the changes. (Until 2026-12-22 on
// the Hauskarte, which is the Rundgang's now, ADR 0008.)
const { test, expect } = require('@playwright/test');

let errors;
test.beforeEach(async ({ page, request }) => {
  errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
  await request.get('/demo/fehler?status=0');
  await request.get('/demo/setze?id=light.flur&state=off&name=Flurlicht');
});
test.afterEach(async ({ request }) => {
  await request.get('/demo/setze?id=light.flur&state=off&name=Flurlicht');
  expect(errors, 'script errors').toEqual([]);
});

async function bild(target, info, name, opts = {}) {
  await target.screenshot({ path: info.outputPath(name), ...opts }).catch((e) => info.attach(`${name}: kein Bild`, { body: String(e), contentType: 'text/plain' }));
}

// marken tags the nodes that must stay and starts counting what the page's
// script changes in the body; gleich says whether they are still the same.
async function marken(page) {
  await page.evaluate(() => {
    window.homesBleibt = 1;
    window.homesKarten = [...document.querySelectorAll('section.karte')];
    window.homesAenderungen = 0;
    new MutationObserver((l) => { window.homesAenderungen += l.length; }).observe(document.body, { subtree: true, childList: true, attributes: true, characterData: true });
  });
}
const gleich = (page) => page.evaluate(() => ({
  bleibt: window.homesBleibt === 1,
  // each card there before is the same element still (a card that is new, as „Ohne Raum“ for a thing added elsewhere, may come)
  karten: window.homesKarten.filter((k) => !k.isConnected).map((k) => k.getAttribute('aria-label') || k.getAttribute('aria-labelledby')),
}));

test('pushes: the scroll stays, the cards are not drawn again, a switch turns in place', async ({ page, request }, info) => {
  const geholt = [];
  page.on('request', (r) => { if (r.method() === 'GET' && new URL(r.url()).pathname === '/raeume' && r.headers()['x-homes-skript']) geholt.push(Date.now()); });
  await page.goto('/raeume');
  const flur = page.locator('section.karte[aria-labelledby=karte-flur]');
  await expect(flur).toBeVisible();
  await flur.scrollIntoViewIfNeeded();
  const y = await page.evaluate(() => scrollY);
  await marken(page);
  const licht = flur.getByRole('switch', { name: 'Flurlicht' });
  await expect(licht).toHaveAttribute('aria-checked', 'false');

  // a thing not on the page: nothing fetched, nothing touched
  await request.get('/demo/setze?id=light.nirgends&state=on&name=Nirgends');
  await page.waitForTimeout(1500);
  expect(geholt, 'a change elsewhere fetches nothing').toEqual([]);
  expect(await page.evaluate(() => window.homesAenderungen), 'nothing touched').toBe(0);

  // a thing on the page, changed elsewhere, several times: it turns in place
  for (const state of ['on', 'off', 'on']) {
    await request.get(`/demo/setze?id=light.flur&state=${state}&name=Flurlicht`);
    await expect(licht).toHaveAttribute('aria-checked', state === 'on' ? 'true' : 'false');
  }
  expect(geholt.length, 'fetched again by push').toBeGreaterThan(0);
  expect(await gleich(page)).toEqual({ bleibt: true, karten: [] });
  expect(await page.evaluate(() => scrollY), 'the scroll stays').toBe(y);
  await bild(flur, info, 'auffrischen-karte.png');

  // the same page fetched again (the same push twice): nothing touched
  await page.waitForTimeout(700);
  const vorher = geholt.length;
  await page.evaluate(() => { window.homesAenderungen = 0; });
  await request.get('/demo/setze?id=light.flur&state=on&name=Flurlicht');
  await expect.poll(() => geholt.length).toBeGreaterThan(vorher);
  await page.waitForTimeout(700);
  expect(await page.evaluate(() => window.homesAenderungen), 'a page the same as before touches nothing').toBe(0);
});
