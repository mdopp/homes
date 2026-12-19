// The Hauskarte (owner 2026-12-16; redrawn 2026-12-19: „Die Karte ist die
// Bedienung“), in a browser on a phone: live, the kitchen lamp glows and a
// tap switches it in place, a refusal is said; a tap on a room's name
// opens its sheet with its devices, switched there, and „Nur hier
// saugen“; Robert's dot opens his; the pencil opens the edit mode on the
// same map, where an admin drags the hall lamp from the tray onto the
// map, taps the coffee machine and then its spot, drags one off again.
// Pictures of the live map, a room's sheet and the edit mode.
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
  await expect(blatt.getByText('Foto machen')).toBeVisible();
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
  await expect(robert.getByRole('button', { name: 'Karte löschen …' })).toBeVisible();
  await bild(page, info, 'hauskarte-robert.png');
  await page.keyboard.press('Escape');
  await expect(robert).toBeHidden();
});

test('edit mode: drag from the tray, tap then spot, drag off the map', async ({ page }, info) => {
  await page.goto('/hauskarte');
  await page.getByRole('link', { name: 'Karte bearbeiten' }).click();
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
// die Etage“): pills on top, Robert's floor first with its map; upstairs
// has no map yet, says so, and has its rooms, each opening its sheet;
// back down, the map again.
test('floors: a chip per floor, a floor without a map says so', async ({ page }, info) => {
  await page.goto('/hauskarte');
  const etagen = page.locator('nav.etagen');
  await expect(etagen.locator('a')).toHaveText(['Keller', 'Erdgeschoss', 'Obergeschoss']);
  await expect(etagen.locator('a[aria-current=page]')).toHaveText('Erdgeschoss');
  await expect(page.locator('figure.hauskarte')).toBeVisible();
  await etagen.getByText('Obergeschoss').click();
  await expect(page.getByText('Für diese Etage gibt es noch keine Karte. Lass Robert dort einmal saugen.')).toBeVisible();
  await expect(page.locator('figure.hauskarte')).toHaveCount(0);
  await page.locator('.raum-liste').getByRole('button', { name: 'Büro' }).click();
  await expect(page.locator('#raum-buero')).toBeVisible();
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
// wie von der Fahrt im Büro“; 2026-12-19: „Mit den ganzen Infos kann das
// System doch fast alles selbst machen“): the Erdgeschoss' map is put
// there by Homes itself; on the Obergeschoss, which has none, one line
// says „Noch offen: Karte für diese Etage“ and opens the edit mode at
// Robert's maps, pictures without a number; a tap on the Büro's saves it
// at once; with the Büro's map loaded the Erdgeschoss shows the picture
// Homes kept, its age said.
test('maps: one placed by itself, the new one a tap in the edit mode, the kept picture downstairs', async ({ page, request }, info) => {
  await page.goto('/hauskarte');
  const karte = page.locator('figure.hauskarte img');
  await expect.poll(() => karte.evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  await expect(page.locator('p.offen')).not.toContainText('Karte für diese Etage'); // this floor has its map
  await page.locator('nav.etagen').getByText('Obergeschoss').click();
  await page.getByRole('link', { name: 'Noch offen: Karte für diese Etage – jetzt einrichten' }).click();
  await expect(page).toHaveURL(/ordnen=1/);
  const wahl = page.locator('#etagen');
  await expect(wahl.locator('label.kachel')).toHaveCount(2);
  await expect(wahl).not.toContainText('422199614');
  await expect(wahl).not.toContainText('1059044456');
  await expect(wahl.getByRole('button', { name: 'Als Karte dieser Etage nehmen' })).toHaveCount(0);
  await bild(page, info, 'hauskarte-frage.png', { fullPage: true });
  await wahl.locator('label.kachel', { hasNotText: 'liegt auf Erdgeschoss' }).click();
  await expect(page.locator('p[role=status]', { hasText: 'Gespeichert.' })).toBeVisible();
  await expect(page.locator('#etagen label.kachel:has(input:checked)')).toHaveCount(1);
  await request.get('/demo/karte?id=1059044456');
  await page.goto('/hauskarte?etage=og');
  await expect(page.locator('figure.hauskarte:not(.bewahrt) img')).toBeVisible();
  await expect(page.locator('p.offen')).not.toContainText('Karte für diese Etage');
  await bild(page, info, 'hauskarte-buero.png', { fullPage: true });
  await page.locator('nav.etagen').getByText('Erdgeschoss').click();
  await expect(page.getByText(/^Stand vom \d\d\.\d\d\., Robert hat gerade eine andere Karte geladen\.$/)).toBeVisible();
  const alt = page.locator('figure.hauskarte.bewahrt img');
  await expect.poll(() => alt.evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  await expect(page.locator('figure.hauskarte:not(.bewahrt)')).toHaveCount(0);
  await bild(page, info, 'hauskarte-karten.png', { fullPage: true });
  await request.get('/demo/karte?id=422199614'); // as the demo had it
});

// What is still open, one line above the map (owner 2026-12-19): on the
// Erdgeschoss „Grundriss für diese Etage“ opens the edit mode at the plan;
// a plan added there („Lädt hoch …“, then said) makes laying it on the
// map the open line; removed again, the plan's line is back. „Durchs Haus
// gehen“ is the one button under the map; no setup card, no „Später“.
test('open line: one step above the map, into the edit mode at that step', async ({ page }, info) => {
  await page.goto('/hauskarte?etage=eg');
  await expect(page.getByRole('link', { name: 'Durchs Haus gehen' })).toHaveAttribute('href', /\/rundgang\/$/);
  await expect(page.getByRole('link', { name: 'Später' })).toHaveCount(0);
  await expect(page.locator('#grundriss, #etagen, #zuordnen')).toHaveCount(0);
  await page.getByRole('link', { name: 'Noch offen: Grundriss für diese Etage – jetzt einrichten' }).click();
  await expect(page).toHaveURL(/ordnen=1.*#grundriss$/);
  const teil = page.locator('#grundriss');
  await page.route('**/hauskarte/grundriss', async (route) => { await new Promise((ok) => setTimeout(ok, 1200)); route.continue(); });
  await teil.locator('input[type=file]').setInputFiles({ name: 'plan.png', mimeType: 'image/png', buffer: await plan(page) });
  await expect(teil.getByRole('button', { name: 'Lädt hoch …' })).toBeVisible();
  await expect(page.getByText('Grundriss gespeichert.')).toBeVisible();
  await page.unroute('**/hauskarte/grundriss');
  await bild(page, info, 'hauskarte-bearbeiten.png', { fullPage: true });
  await page.getByRole('link', { name: 'Fertig' }).click();
  await expect(page.locator('p.offen')).toContainText('Noch offen: Auf die Karte legen');
  await page.getByRole('link', { name: 'Karte bearbeiten' }).click();
  page.once('dialog', (d) => d.accept());
  await page.locator('#grundriss').getByRole('button', { name: 'Grundriss entfernen' }).click();
  await expect(page.locator('#grundriss').getByText('Grundriss hinzufügen')).toBeVisible();
  await page.getByRole('link', { name: 'Fertig' }).click();
  await expect(page.locator('p.offen')).toContainText('Grundriss für diese Etage');
});

// plan is a floor plan's walls drawn in the page, as PNG bytes.
async function plan(page) {
  const url = await page.evaluate(() => {
    const c = document.createElement('canvas');
    c.width = 600; c.height = 400;
    const g = c.getContext('2d');
    g.fillStyle = 'white'; g.fillRect(0, 0, 600, 400); g.strokeStyle = 'black'; g.lineWidth = 8; g.strokeRect(20, 20, 560, 360);
    return c.toDataURL('image/png');
  });
  return Buffer.from(url.split(',')[1], 'base64');
}
