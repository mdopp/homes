// A page fetched again changes only what changed (owner 2026-12-19: „Das
// einmal die Sekunde neu laden ist ein kontinuierlicher Reset der Seite und
// alles springt.“), on the Hauskarte, in a browser on a phone: a room's
// sheet stays open while things change elsewhere, the scroll stays, the
// map's picture is the same element (never loaded again) while its address
// is the same, a switch changed elsewhere turns in place; a change of a
// thing not on the page fetches nothing, a page fetched again that is the
// same touches nothing; a run of „Möbel erkennen“ changes its line only.
// Pictures of the sheet after the changes and while recognition runs.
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
    document.querySelector('figure.hauskarte img').homesMarke = 1;
    document.querySelectorAll('.blatt').forEach((b) => { b.homesMarke = 1; });
    window.homesAenderungen = 0;
    new MutationObserver((l) => { window.homesAenderungen += l.length; }).observe(document.body, { subtree: true, childList: true, attributes: true, characterData: true });
  });
}
const gleich = (page) => page.evaluate(() => ({
  bleibt: window.homesBleibt === 1,
  karte: document.querySelector('figure.hauskarte img').homesMarke === 1,
  blaetter: [...document.querySelectorAll('.blatt')].every((b) => b.homesMarke === 1),
}));
const offen = (page, id) => page.evaluate((id) => document.getElementById(id).matches(':popover-open'), id);

test('pushes: the sheet stays open, the scroll stays, the map is not drawn again, a switch turns in place', async ({ page, request }, info) => {
  const geholt = [];
  page.on('request', (r) => { if (r.method() === 'GET' && new URL(r.url()).pathname === '/hauskarte' && r.headers()['x-homes-skript']) geholt.push(Date.now()); });
  await page.goto('/hauskarte');
  const karte = page.locator('figure.hauskarte img');
  await expect.poll(() => karte.evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  await page.evaluate(() => scrollTo(0, 120));
  const y = await page.evaluate(() => scrollY);
  await page.locator('.raum-marke', { hasText: 'Küche' }).click();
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

// The map's picture: a new picture from HA (its address new) is loaded
// first and then shown in the same element, never blank in between.
test('the map: a new picture goes into the same element once loaded', async ({ page, request }) => {
  test.setTimeout(90_000);
  await page.goto('/hauskarte');
  const karte = page.locator('figure.hauskarte img');
  await expect.poll(() => karte.evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  const vorher = await karte.getAttribute('src');
  await marken(page);
  await page.evaluate(() => {
    const i = document.querySelector('figure.hauskarte img');
    window.homesLeer = 0;
    new MutationObserver(() => { if (!(i.complete && i.naturalWidth > 0)) window.homesLeer++; }).observe(i, { attributes: true });
  });
  await page.waitForTimeout(1100); // the picture's address is HA's time of it, in seconds
  await request.get('/demo/karte?id=422199614'); // the Erdgeschoss' map again: the same picture, drawn anew
  await expect(karte).not.toHaveAttribute('src', vorher, { timeout: 30_000 });
  expect(await gleich(page)).toMatchObject({ bleibt: true, karte: true });
  expect(await page.evaluate(() => window.homesLeer), 'never blank').toBe(0);
});

async function foto(page) {
  const url = await page.evaluate(() => {
    const c = document.createElement('canvas');
    c.width = 640; c.height = 480;
    const g = c.getContext('2d');
    g.fillStyle = 'white'; g.fillRect(0, 0, 640, 480); g.fillStyle = 'brown'; g.fillRect(60, 260, 300, 120);
    return c.toDataURL('image/png');
  });
  return Buffer.from(url.split(',')[1], 'base64');
}

// While „Möbel erkennen“ runs (in the Esszimmer: the other tests use the Küche and the
// Wohnzimmer) the page is fetched every few seconds; its
// line changes, the sheet stays open, the map and the photos stay.
test('recognition: its line changes, the sheet, the map and the photos stay', async ({ page }, info) => {
  await page.request.get('/demo/erkennen');
  await page.goto('/hauskarte?etage=eg&raum=esszimmer');
  const r = page.locator('#raum-esszimmer');
  await expect(r).toBeVisible();
  if (!(await r.locator('.fotos img').count())) {
    await r.locator('input[type=file]').setInputFiles({ name: 'w.png', mimeType: 'image/png', buffer: await foto(page) });
    await expect(r.getByText('Foto gespeichert.')).toBeVisible();
  }
  await r.getByRole('button', { name: 'Möbel erkennen', exact: true }).click();
  const stand = r.locator('.erkennen-stand');
  await expect(stand).toHaveText(/1 von 2/);
  await marken(page);
  await page.evaluate(() => { document.querySelectorAll('#raum-esszimmer .fotos img').forEach((i) => { i.homesMarke = 1; }); });
  await expect(stand).toHaveText(/2 von 2/, { timeout: 15_000 });
  await bild(page, info, 'auffrischen-erkennen.png');
  expect(await offen(page, 'raum-esszimmer'), 'the sheet stays open').toBe(true);
  expect(await gleich(page)).toEqual({ bleibt: true, karte: true, blaetter: true });
  expect(await page.evaluate(() => [...document.querySelectorAll('#raum-esszimmer .fotos img')].every((i) => i.homesMarke === 1)), 'the photos stay').toBe(true);
  await expect(r.getByRole('button', { name: 'Möbel erkennen', exact: true })).toBeEnabled({ timeout: 20_000 });
  page.on('dialog', (d) => d.accept()); // the photo taken away again, for the other tests
  await r.locator('.fotos').getByRole('button', { name: 'Löschen' }).click();
  await expect(r.locator('.fotos figure')).toHaveCount(0);
});
