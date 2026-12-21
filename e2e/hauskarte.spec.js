// The Hauskarte (owner 2026-12-16; redrawn 2026-12-19: „Die Karte ist die
// Bedienung“), in a browser on a phone: live, the kitchen lamp glows and a
// tap switches it in place, a refusal is said; a tap on a room's name
// opens its sheet with its devices, switched there, and „Nur hier
// saugen“; Robert's dot opens his. Under the map „Im Haus ansehen“ for
// everyone and „Einrichten“ for an admin, both into the Rundgang.
// Pictures of the live map, a room's sheet and the page as an admin and
// as a family member.
const { test, expect } = require('@playwright/test');

let errors;
test.beforeEach(async ({ page, request }) => {
  errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
  await request.get('/demo/fehler?status=0');
  await request.get('/demo/rundgang?zustand=da');
});
test.afterEach(() => expect(errors, 'script errors').toEqual([]));

async function bild(target, info, name, opts = {}) {
  await target.screenshot({ path: info.outputPath(name), ...opts }).catch((e) => info.attach(`${name}: kein Bild`, { body: String(e), contentType: 'text/plain' }));
}

const punkt = (page, id) => page.locator(`.platz[data-seite="/raeume/${id}"]`);

test('live: the lamp glows, a tap switches it in place, a refusal is said', async ({ page, request }, info) => {
  await page.goto('/hauskarte');
  await page.evaluate(() => { window.homesBleibt = 1; });
  const karte = page.locator('figure.hauskarte img');
  await expect.poll(() => karte.evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  await expect(punkt(page, 'light.kueche')).toHaveClass(/schaltbar an/);
  await expect(punkt(page, 'cover.wohnzimmer')).toHaveClass(/rollo offen/);
  await expect(punkt(page, 'binary_sensor.bad_fenster')).toHaveClass(/fenster offen/);
  await bild(page.locator('figure.hauskarte'), info, 'hauskarte-live.png');
  await punkt(page, 'light.kueche').locator('button.punkt').click();
  await expect(punkt(page, 'light.kueche')).toHaveClass(/schaltbar aus/);
  expect(await page.evaluate(() => window.homesBleibt === 1), 'no reload').toBe(true);
  await request.get('/demo/fehler?status=503');
  await punkt(page, 'light.kueche').locator('button.punkt').click();
  await expect(page.getByText('Das hat nicht geklappt: Licht und Geräte antworten gerade nicht.')).toBeVisible();
  await expect(punkt(page, 'light.kueche')).toHaveClass(/schaltbar aus/);
  await request.get('/demo/fehler?status=0');
  await punkt(page, 'light.kueche').locator('button.punkt').click(); // back on, as the demo had it
  await expect(punkt(page, 'light.kueche')).toHaveClass(/schaltbar an/);
});

// A room's sheet: opened by its name on the map, its lamp switched in it
// (pressed, then the new state; a refusal said, the sheet open), closed by
// its × and the address without it; Robert's sheet from his dot.
test('sheets: a room sheet opens from the map, switches, closes; Robert from his dot', async ({ page, request }, info) => {
  await page.goto('/hauskarte');
  await page.evaluate(() => { window.homesBleibt = 1; });
  await page.locator('.raum-marke', { hasText: 'Küche' }).click();
  const blatt = page.locator('#raum-kueche');
  await expect(blatt).toBeVisible();
  await expect(blatt.locator('h2')).toHaveText('Küche');
  await expect(blatt.getByRole('button', { name: 'Nur hier saugen' })).toBeVisible();
  await expect(blatt.getByRole('link', { name: 'Im Haus einrichten' })).toHaveAttribute('href', 'https://apps.demo.invalid/rundgang/?einrichten=raeume&raum=kueche');
  await expect(blatt.getByText('Foto machen')).toHaveCount(0);
  await bild(page, info, 'hauskarte-raum.png');
  const licht = blatt.getByRole('switch', { name: 'Küchenlicht' });
  const vorher = await licht.getAttribute('aria-checked');
  await licht.click();
  await expect(blatt.getByRole('switch', { name: 'Küchenlicht' })).not.toHaveAttribute('aria-checked', vorher);
  await expect(blatt).toBeVisible();
  expect(await page.evaluate(() => window.homesBleibt === 1), 'no reload').toBe(true);
  await request.get('/demo/fehler?status=503');
  await blatt.getByRole('switch', { name: 'Küchenlicht' }).click();
  await expect(page.getByText('Das hat nicht geklappt: Licht und Geräte antworten gerade nicht.')).toBeVisible();
  await expect(blatt).toBeVisible();
  await request.get('/demo/fehler?status=0');
  await blatt.getByRole('switch', { name: 'Küchenlicht' }).click(); // back as the demo had it
  await expect(blatt.getByRole('switch', { name: 'Küchenlicht' })).toHaveAttribute('aria-checked', vorher);
  await blatt.getByRole('button', { name: 'Schließen' }).click();
  await expect(blatt).toBeHidden();
  await expect(page).not.toHaveURL(/raum=/);
  await page.locator('.platz.sauger button.punkt').click();
  const robert = page.locator('.blatt[id^="blatt-"]');
  await expect(robert).toBeVisible();
  await expect(robert.getByRole('button', { name: 'Saugen', exact: true })).toBeVisible();
  await expect(robert.getByRole('button', { name: 'Nur Küche saugen' })).toBeVisible();
  await expect(robert.getByRole('button', { name: 'Gewechselt' }).first()).toBeVisible();
  await expect(robert.getByRole('button', { name: 'Karte löschen …' })).toHaveCount(0);
  await bild(page, info, 'hauskarte-robert.png');
  await page.keyboard.press('Escape');
  await expect(robert).toBeHidden();
});

// The floors (owner 2026-12-16: „zu den Hauskarten gehört natürlich auch
// die Etage“): pills on top, the floor of Robert's loaded map first, live;
// the Keller has no map in the Rundgang, says so and lists its rooms and
// Robert; back on the Erdgeschoss, the map again.
test('floors: a chip per floor, a floor without a map says so', async ({ page }, info) => {
  await page.goto('/hauskarte');
  const etagen = page.locator('nav.etagen');
  await expect(etagen.locator('a')).toHaveText(['Keller', 'Erdgeschoss', 'Obergeschoss']);
  await expect(etagen.locator('a[aria-current=page]')).toHaveText('Erdgeschoss');
  await expect(page.locator('figure.hauskarte:not(.bewahrt)')).toBeVisible();
  await etagen.getByText('Keller').click();
  await expect(page.getByText('Für diese Etage gibt es noch keine Karte. Lass Robert dort einmal saugen.')).toBeVisible();
  await expect(page.locator('figure.hauskarte')).toHaveCount(0);
  await page.locator('.raum-liste').getByRole('button', { name: 'Robert' }).click();
  await expect(page.locator('.blatt[id^="blatt-"]')).toBeVisible();
  await page.keyboard.press('Escape');
  await bild(page, info, 'hauskarte-etage.png', { fullPage: true });
  await page.locator('nav.etagen').getByText('Erdgeschoss').click();
  await expect(page.locator('figure.hauskarte')).toBeVisible();
});

// The Wi-Fi Robert measured (owner 2026-12-16): its segment on the map
// lays the levels over it, on the map's own frame, with their legend; it
// stays on while the page refreshes itself; Bumper without a map or
// failing is said under the map, the map stays; the segment again takes
// it off.
test('wlan: the segment lays the coverage on the map, states said', async ({ page, request }, info) => {
  await request.get('/demo/wlan?zustand=da');
  await page.goto('/hauskarte');
  const chip = page.locator('.ebenen-wahl button', { hasText: 'WLAN' });
  await expect(chip).toHaveAttribute('aria-pressed', 'false');
  await expect(page.locator('.ebene.wlan')).toBeHidden();
  await chip.click();
  await expect(page).toHaveURL(/wlan=1/);
  await expect(chip).toHaveAttribute('aria-pressed', 'true');
  const ebene = page.locator('.ebene.wlan svg');
  await expect(ebene).toBeVisible();
  await expect(ebene.locator('g.gut rect')).toHaveCount(1);
  await expect(page.locator('ul.wlan-legende li')).toHaveText(['gut', 'mittel', 'schwach']);
  const [img, svg] = await Promise.all([page.locator('figure.hauskarte img').boundingBox(), ebene.boundingBox()]);
  expect(Math.abs(img.x - svg.x) + Math.abs(img.width - svg.width) + Math.abs(img.height - svg.height), 'the layer covers the picture').toBeLessThan(2);
  await bild(page.locator('figure.hauskarte'), info, 'hauskarte-wlan.png');
  // upstairs, Robert's kept map of the Büro: its own measurement, not the
  // Erdgeschoss' (bumper-wlan keeps one per map, laib-apps#63)
  await page.locator('nav.etagen').getByText('Obergeschoss').click();
  await expect(page).toHaveURL(/etage=og/);
  await chip.click();
  await expect(page).toHaveURL(/wlan=1/);
  await expect(ebene).toBeVisible();
  await expect(ebene).toHaveAttribute('viewBox', '0 0 60 40');
  await expect(ebene.locator('g.gut rect')).toHaveCount(1);
  await expect(ebene.locator('g.schwach rect')).toHaveCount(1);
  await expect(page.getByText('So gut war das WLAN, als Robert am 15.12.', { exact: false })).toBeVisible();
  await bild(page.locator('figure.hauskarte'), info, 'hauskarte-wlan-oben.png');
  await page.locator('nav.etagen').getByText('Erdgeschoss').click();
  await expect(page).toHaveURL(/etage=eg/);
  await chip.click();
  await expect(ebene).toHaveAttribute('viewBox', '0 0 120 80');
  await request.get('/demo/wlan?zustand=leer');
  await page.reload();
  await expect(page.getByText('Noch keine WLAN-Karte: Robert misst beim nächsten Saugen.')).toBeVisible();
  await request.get('/demo/wlan?zustand=fehler');
  await page.reload();
  await expect(page.getByText('Die WLAN-Karte ist gerade nicht zu bekommen', { exact: false })).toBeVisible();
  await expect(page.locator('figure.hauskarte img')).toBeVisible();
  await request.get('/demo/wlan?zustand=da');
  await chip.click();
  await expect(page).not.toHaveURL(/wlan=1/);
  await expect(page.locator('.ebene.wlan')).toBeHidden();
});

// The Rundgang's map (owner 2026-12-21, ADR 0008): upstairs, whose map
// Robert has not loaded, the picture the Rundgang keeps, through Homes,
// its age said, the office lamp on it switched in place; with the Büro's
// map loaded it is live upstairs and the Erdgeschoss is the kept one.
test('maps: the Rundgang’s kept map upstairs switches a lamp; loaded, it is live', async ({ page, request }, info) => {
  await page.goto('/hauskarte?etage=og');
  await page.evaluate(() => { window.homesBleibt = 1; });
  await expect(page.getByText(/^Stand vom 20\.12\., Robert hat gerade eine andere Karte geladen\.$/)).toBeVisible();
  const alt = page.locator('figure.hauskarte.bewahrt img');
  await expect(alt).toHaveAttribute('src', /^\/hauskarte\/karte\/vacuum\.[a-z_]+\/31303539303434343536\?s=\d+$/);
  await expect.poll(() => alt.evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  await expect(punkt(page, 'light.buero')).toHaveClass(/schaltbar aus/);
  await bild(page, info, 'hauskarte-rundgang.png', { fullPage: true });
  await punkt(page, 'light.buero').locator('button.punkt').click();
  await expect(punkt(page, 'light.buero')).toHaveClass(/schaltbar an/);
  expect(await page.evaluate(() => window.homesBleibt === 1), 'no reload').toBe(true);
  await punkt(page, 'light.buero').locator('button.punkt').click(); // back off, as the demo had it
  await expect(punkt(page, 'light.buero')).toHaveClass(/schaltbar aus/);
  await request.get('/demo/karte?id=1059044456');
  await page.goto('/hauskarte');
  await expect(page.locator('nav.etagen a[aria-current=page]')).toHaveText('Obergeschoss');
  await expect(page.locator('figure.hauskarte:not(.bewahrt) img')).toHaveAttribute('src', /\/karte\?v=/);
  await page.locator('nav.etagen').getByText('Erdgeschoss').click();
  await expect(page.locator('figure.hauskarte.bewahrt img')).toBeVisible();
  await expect(punkt(page, 'light.kueche')).toBeVisible();
  await request.get('/demo/karte?id=422199614'); // as the demo had it
});

// The Rundgang down (owner 2026-12-21, AGENTS.md: no raw error, no
// endless spinner): one sentence where the map would be, the floor's rooms
// with their devices, the kitchen lamp switched in the list; too slow, the
// sentence that it did not answer in time, within seconds; back, the map.
test('the Rundgang down or slow: a sentence, the devices in a list', async ({ page, request }, info) => {
  await request.get('/demo/rundgang?zustand=weg');
  await page.goto('/hauskarte?etage=eg');
  await expect(page.getByText('Die Karte fehlt gerade, weil der Rundgang, der sie zeichnet, nicht antwortet.', { exact: false })).toBeVisible();
  await expect(page.locator('figure.hauskarte')).toHaveCount(0);
  const licht = page.locator('#karte-kueche').locator('..').getByRole('switch', { name: 'Küchenlicht' });
  await expect(licht).toBeVisible();
  await bild(page, info, 'hauskarte-rundgang-weg.png', { fullPage: true });
  const vorher = await licht.getAttribute('aria-checked');
  await licht.click();
  await expect(page.locator('#karte-kueche').locator('..').getByRole('switch', { name: 'Küchenlicht' })).not.toHaveAttribute('aria-checked', vorher);
  await page.locator('#karte-kueche').locator('..').getByRole('switch', { name: 'Küchenlicht' }).click(); // back as the demo had it
  await expect(page.locator('#karte-kueche').locator('..').getByRole('switch', { name: 'Küchenlicht' })).toHaveAttribute('aria-checked', vorher);
  await request.get('/demo/rundgang?zustand=langsam');
  const began = Date.now();
  await page.goto('/hauskarte?etage=eg');
  await expect(page.getByText('Die Karte fehlt gerade, weil der Rundgang nicht rechtzeitig geantwortet hat.', { exact: false })).toBeVisible();
  expect(Date.now() - began, 'the page waits a few seconds at most').toBeLessThan(8000);
  await request.get('/demo/rundgang?zustand=da');
  await page.goto('/hauskarte?etage=eg');
  await expect(page.locator('figure.hauskarte')).toBeVisible();
});

// The ways into the Rundgang under the map (owner 2026-12-21, ADR 0008:
// the house is set up there): one row, „Im Haus ansehen“ for everyone and,
// for an admin only, „Einrichten“ at its first tab; none of the four
// buttons of before, no edit mode of Homes' own, no tray, no pencil.
const ROW_OLD = ['Durchs Haus gehen', 'Karten und Etagen im Haus einrichten', 'Geräte im Haus platzieren', 'Grundriss im Haus einrichten'];

test('under the map: an admin has „Im Haus ansehen“ and „Einrichten“', async ({ page }, info) => {
  await page.goto('/hauskarte?etage=eg');
  const reihe = page.locator('p.haus-knoepfe');
  await expect(reihe.getByRole('link')).toHaveCount(2);
  await expect(reihe.getByRole('link', { name: 'Im Haus ansehen' })).toHaveAttribute('href', 'https://apps.demo.invalid/rundgang/');
  await expect(reihe.getByRole('link', { name: 'Einrichten', exact: true })).toHaveAttribute('href', 'https://apps.demo.invalid/rundgang/?einrichten=grundriss');
  for (const name of ROW_OLD) await expect(page.getByRole('link', { name })).toHaveCount(0);
  await expect(page.locator('a.stift, #ablage, #etagen, input[type=file]')).toHaveCount(0);
  await page.goto('/hauskarte?ordnen=1');
  await expect(page.locator('figure.hauskarte.ordnen, #ablage')).toHaveCount(0);
  await page.goto('/hauskarte?etage=eg');
  await expect.poll(() => page.locator('figure.hauskarte img').evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  await bild(page, info, 'hauskarte-admin.png', { fullPage: true });
});

test('under the map: a family member has only „Im Haus ansehen“', async ({ page, context }, info) => {
  await context.addCookies([{ name: 'wer', value: 'ben', url: info.project.use.baseURL }]);
  await page.goto('/hauskarte?etage=eg');
  const reihe = page.locator('p.haus-knoepfe');
  await expect(reihe.getByRole('link')).toHaveCount(1);
  await expect(reihe.getByRole('link', { name: 'Im Haus ansehen' })).toHaveAttribute('href', 'https://apps.demo.invalid/rundgang/');
  await expect(page.getByRole('link', { name: 'Einrichten', exact: true })).toHaveCount(0);
  await expect(page.locator('a[href*="einrichten="]')).toHaveCount(0);
  for (const name of ROW_OLD) await expect(page.getByRole('link', { name })).toHaveCount(0);
  await expect.poll(() => page.locator('figure.hauskarte img').evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  await bild(page, info, 'hauskarte-familie.png', { fullPage: true });
});

// A room's sheet for another person (not an admin): its devices, no „Im
// Haus einrichten“, no photos; the old setup's addresses are gone.
test('a room sheet: another person has no „Im Haus einrichten“', async ({ page, context }, info) => {
  await context.addCookies([{ name: 'wer', value: 'ben', url: info.project.use.baseURL }]);
  await page.goto('/hauskarte?raum=kueche');
  const blatt = page.locator('#raum-kueche');
  await expect(blatt).toBeVisible();
  await expect(blatt.getByRole('button', { name: 'Nur hier saugen' })).toBeVisible();
  await expect(page.getByRole('link', { name: 'Im Haus einrichten' })).toHaveCount(0);
  await expect(page.locator('.im-haus, .raum-fotos, a.stift')).toHaveCount(0);
  await expect(page.getByRole('link', { name: 'Einrichten', exact: true })).toHaveCount(0);
  for (const p of ['/hauskarte/daten', '/hauskarte/foto/kueche/20261218-090000-abcdef.jpg']) {
    expect((await page.request.get(p)).status(), p).toBe(404);
  }
});
