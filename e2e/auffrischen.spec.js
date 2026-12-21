// A page fetched again changes only what changed (owner 2026-12-19: „Das
// einmal die Sekunde neu laden ist ein kontinuierlicher Reset der Seite und
// alles springt.“), on the Hauskarte, in a browser on a phone: a room's
// sheet stays open while things change elsewhere, the scroll stays, the
// plan is the same element (never drawn again), a switch changed elsewhere
// turns in place; a change of a
// thing not on the page fetches nothing, a page fetched again that is the
// same touches nothing. A picture of the sheet after the changes.
const { test, expect } = require('@playwright/test');

let errors;
test.beforeEach(async ({ page, request }) => {
  errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
  await request.get('/demo/fehler?status=0');
  await request.get('/demo/setze?id=switch.kaffee&state=off&name=Kaffeemaschine');
});
test.afterEach(async ({ request }) => {
  await request.get('/demo/setze?id=switch.kaffee&state=off&name=Kaffeemaschine');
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
    document.querySelector('svg.plan').homesMarke = 1;
    document.querySelectorAll('.blatt').forEach((b) => { b.homesMarke = 1; });
    window.homesAenderungen = 0;
    new MutationObserver((l) => { window.homesAenderungen += l.length; }).observe(document.body, { subtree: true, childList: true, attributes: true, characterData: true });
  });
}
const gleich = (page) => page.evaluate(() => ({
  bleibt: window.homesBleibt === 1,
  karte: document.querySelector('svg.plan').homesMarke === 1,
  blaetter: [...document.querySelectorAll('.blatt')].every((b) => b.homesMarke === 1),
}));
const offen = (page, id) => page.evaluate((id) => document.getElementById(id).matches(':popover-open'), id);

test('pushes: the sheet stays open, the scroll stays, the plan is not drawn again, a switch turns in place', async ({ page, request }, info) => {
  const geholt = [];
  page.on('request', (r) => { if (r.method() === 'GET' && new URL(r.url()).pathname === '/hauskarte' && r.headers()['x-homes-skript']) geholt.push(Date.now()); });
  await page.goto('/hauskarte');
  await expect(page.locator('svg.plan')).toBeVisible();
  await page.evaluate(() => scrollTo(0, 120));
  const y = await page.evaluate(() => scrollY);
  const kueche = page.locator('svg.plan a[data-blatt="raum-kueche"] path'); // its lower left corner, where no dot lies
  await kueche.click({ position: { x: 8, y: (await kueche.boundingBox()).height - 8 } });
  const blatt = page.locator('#raum-kueche');
  await expect(blatt).toBeVisible();
  await marken(page);
  const kaffee = blatt.getByRole('switch', { name: 'Kaffeemaschine' });
  await expect(kaffee).toHaveAttribute('aria-checked', 'false');

  // a thing not on the page: nothing fetched, nothing touched
  await request.get('/demo/setze?id=light.nirgends&state=on&name=Nirgends');
  await page.waitForTimeout(1500);
  expect(geholt, 'a change elsewhere fetches nothing').toEqual([]);
  expect(await page.evaluate(() => window.homesAenderungen), 'nothing touched').toBe(0);

  // a thing on the page, changed elsewhere, several times: it turns in place
  for (const state of ['on', 'off', 'on']) {
    await request.get(`/demo/setze?id=switch.kaffee&state=${state}&name=Kaffeemaschine`);
    await expect(kaffee).toHaveAttribute('aria-checked', state === 'on' ? 'true' : 'false');
  }
  expect(geholt.length, 'fetched again by push').toBeGreaterThan(0);
  expect(await offen(page, 'raum-kueche'), 'the sheet stays open').toBe(true);
  expect(await gleich(page)).toEqual({ bleibt: true, karte: true, blaetter: true });
  expect(await page.evaluate(() => scrollY), 'the scroll stays').toBe(y);
  await bild(page, info, 'auffrischen-blatt.png');

  // the same page fetched again (the same push twice): nothing touched
  await page.waitForTimeout(700);
  const vorher = geholt.length;
  await page.evaluate(() => { window.homesAenderungen = 0; });
  await request.get('/demo/setze?id=switch.kaffee&state=on&name=Kaffeemaschine');
  await expect.poll(() => geholt.length).toBeGreaterThan(vorher);
  await page.waitForTimeout(700);
  expect(await page.evaluate(() => window.homesAenderungen), 'a page the same as before touches nothing').toBe(0);
  expect(await offen(page, 'raum-kueche')).toBe(true);
});
