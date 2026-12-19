// The devices on the Hauskarte (owner 2026-12-16), in a browser on a
// phone: live, the kitchen lamp glows and a tap switches it in place, a
// refusal is said; an admin drags the hall lamp from the tray onto the
// map, taps the coffee machine and then its spot, drags one off again.
// Pictures of the live map and of the edit mode.
const { test, expect } = require('@playwright/test');

let errors;
test.beforeEach(async ({ page, request }) => {
  errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
  await request.get('/demo/fehler?status=0');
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

test('edit mode: drag from the tray, tap then spot, drag off the map', async ({ page }, info) => {
  await page.goto('/hauskarte');
  await page.getByRole('link', { name: 'Geräte platzieren' }).click();
  await expect(page.locator('figure.hauskarte.ordnen')).toBeVisible();
  const img = page.locator('figure.hauskarte img');
  await expect.poll(() => img.evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  await bild(page, info, 'hauskarte-ordnen.png', { fullPage: true });
  // drag the hall lamp onto the map's middle-left: map and tray on one screen
  const flur = page.locator('#ablage [data-platz="light.flur"]');
  await flur.scrollIntoViewIfNeeded();
  const a = await flur.boundingBox();
  const r = await img.boundingBox();
  expect(r.y, 'the map is on screen with the tray').toBeGreaterThanOrEqual(0);
  await page.mouse.move(a.x + a.width / 2, a.y + a.height / 2);
  await page.mouse.down();
  await page.mouse.move(a.x + a.width / 2 + 10, a.y - 20, { steps: 4 });
  await page.mouse.move(r.x + r.width * 0.3, r.y + r.height * 0.6, { steps: 8 });
  await page.mouse.up();
  await expect(page.locator('figure.hauskarte [data-platz="light.flur"]')).toBeVisible();
  await expect(page.locator('#ablage [data-platz="light.flur"]')).toHaveCount(0);
  // tap the coffee machine, then its spot
  await page.locator('#ablage [data-platz="switch.kaffee"]').click();
  await expect(page.locator('#platz-stand')).toHaveText('Kaffeemaschine: tipp jetzt auf seinen Platz auf der Karte.');
  const c = await img.boundingBox();
  await page.mouse.click(c.x + c.width * 0.15, c.y + c.height * 0.2);
  await expect(page.locator('figure.hauskarte [data-platz="switch.kaffee"]')).toBeVisible();
  // drag the hall lamp off the map: back in the tray
  const p = await page.locator('figure.hauskarte [data-platz="light.flur"]').boundingBox();
  await page.mouse.move(p.x + p.width / 2, p.y + p.height / 2);
  await page.mouse.down();
  await page.mouse.move(p.x + 10, p.y + 10, { steps: 3 });
  const d = await img.boundingBox();
  await page.mouse.move(d.x + d.width / 2, d.y + d.height + 60, { steps: 8 });
  await page.mouse.up();
  await expect(page.locator('#ablage [data-platz="light.flur"]')).toBeVisible();
  // done: the live map with the coffee machine on it
  await page.getByRole('link', { name: 'Fertig' }).click();
  await expect(punkt(page, 'switch.kaffee')).toBeVisible();
  expect(r.width).toBeGreaterThan(200);
});

// The floors (owner 2026-12-16: „zu den Hauskarten gehört natürlich auch
// die Etage“): chips on top, Robert's floor first with its map; upstairs
// has no map yet, says so, and lists its rooms; back down, the map again.
test('floors: a chip per floor, a floor without a map says so', async ({ page }, info) => {
  await page.goto('/hauskarte');
  const etagen = page.locator('nav.etagen');
  await expect(etagen.locator('a')).toHaveText(['Keller', 'Erdgeschoss', 'Obergeschoss']);
  await expect(etagen.locator('a[aria-current=page]')).toHaveText('Erdgeschoss');
  await expect(page.locator('figure.hauskarte')).toBeVisible();
  await etagen.getByText('Obergeschoss').click();
  await expect(page.getByText('Für diese Etage gibt es noch keine Karte. Lass Robert dort einmal saugen.')).toBeVisible();
  await expect(page.locator('#etage-raeume').getByRole('link', { name: 'Büro' })).toBeVisible();
  await expect(page.locator('figure.hauskarte')).toHaveCount(0);
  await bild(page, info, 'hauskarte-etage.png', { fullPage: true });
  await page.locator('nav.etagen').getByText('Erdgeschoss').click();
  await expect(page.locator('figure.hauskarte')).toBeVisible();
});

// The Wi-Fi Robert measured (owner 2026-12-16): the chip lays the levels
// over the map, on the map's own frame, with their legend; it stays on
// while the page refreshes itself; Bumper without a map or failing is said
// under the map, the map stays; the chip again takes it off.
test('wlan: the chip lays the coverage on the map, states said', async ({ page, request }, info) => {
  await request.get('/demo/wlan?zustand=da');
  await page.goto('/hauskarte');
  const chip = page.locator('form.wlan-wahl button');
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

// Robert's two maps (owner 2026-12-18: „Die Karte von Robert sieht aus
// wie von der Fahrt im Büro“): Homes keeps the picture of the map shown;
// with the Büro's map loaded the Erdgeschoss shows that kept picture, its
// age said, and the new map is no floor's: the admin is asked on top,
// with its picture, and his answer puts it upstairs, live there.
test('maps: the kept picture downstairs, the new map asked for', async ({ page, request }, info) => {
  await page.goto('/hauskarte');
  const karte = page.locator('figure.hauskarte img');
  await expect.poll(() => karte.evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  const frage = page.locator('section.neue-karte');
  await expect(frage).toContainText('Robert hat 1 Karte ohne Etage. Ist eine davon die Karte von Erdgeschoss? Dann tipp sie an.');
  await expect(frage).toContainText('Karte ohne Namen 1059044456');
  await request.get('/demo/karte?id=1059044456');
  await page.reload();
  await expect(page.getByText(/^Stand vom \d\d\.\d\d\., Robert hat gerade eine andere Karte geladen\.$/)).toBeVisible();
  const alt = page.locator('figure.hauskarte.bewahrt img');
  await expect.poll(() => alt.evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  await expect(page.locator('figure.hauskarte:not(.bewahrt)')).toHaveCount(0);
  await expect(frage.locator('label.kachel')).toContainText('gerade geladen');
  await expect.poll(() => frage.locator('img').evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  await bild(page, info, 'hauskarte-karten.png', { fullPage: true });
  await page.locator('nav.etagen').getByText('Obergeschoss').click();
  await expect(frage).toContainText('Ist eine davon die Karte von Obergeschoss?');
  await frage.locator('label.kachel').first().click();
  await frage.getByRole('button', { name: 'Als Karte dieser Etage nehmen' }).click();
  await expect(page.locator('section.neue-karte')).toHaveCount(0);
  await expect(page.locator('figure.hauskarte:not(.bewahrt) img')).toBeVisible();
  await bild(page, info, 'hauskarte-buero.png', { fullPage: true });
  await request.get('/demo/karte?id=422199614'); // as the demo had it
});

// „Karte dieser Etage“ (owner 2026-12-19: „Warum sortiere ich alle Ebenen
// ein wo ich doch angeblich gerade auf einer Ebene bin?“): this floor's
// map among Robert's as tiles, its picture each, the floor's own chosen, a
// number for a name read „Karte ohne Namen“, no list of every floor; the
// map Robert no longer reports is said on its floor, and Vergessen takes it.
test('maps: this floor picks its map from tiles, a forgotten one goes', async ({ page }, info) => {
  await page.goto('/hauskarte#etagen');
  const liste = page.locator('#etagen');
  await expect(liste.locator('h2')).toHaveText('Karte dieser Etage');
  await expect(liste.locator('select')).toHaveCount(0);
  const kacheln = liste.locator('label.kachel');
  await expect(kacheln).toHaveCount(2);
  const eigene = liste.locator('label.kachel:has(input:checked)');
  await expect(eigene).toContainText('Karte ohne Namen 422199614');
  await expect(eigene).toContainText('gerade geladen');
  await expect.poll(() => eigene.locator('img').evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  await expect(liste).not.toContainText('Karte „1059044456“');
  await expect(liste).not.toContainText('nicht mehr');
  await bild(liste, info, 'hauskarte-kartenwahl.png');
  await page.locator('nav.etagen').getByText('Keller').click();
  const keller = page.locator('#etagen');
  await expect(keller).toContainText('Robert kennt 1 Karte dieser Etage nicht mehr.');
  await keller.getByRole('button', { name: 'Vergessen' }).click();
  await expect(page.locator('#etagen')).toContainText('Gespeichert.');
  await expect(page.locator('#etagen')).not.toContainText('nicht mehr');
  await expect(page.locator('#etagen').getByRole('button', { name: 'Vergessen' })).toHaveCount(0);
});
