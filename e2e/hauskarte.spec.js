// The Hauskarte (owner 2026-12-16; redrawn 2026-12-19: „Die Karte ist die
// Bedienung“; 2026-12-21: one picture of the house, the Rundgang's plan),
// in a browser on a phone: each floor's plan drawn from the Rundgang's
// list, live — the kitchen lamp glows and a tap switches it in place, a
// refusal is said; a tap on a room opens its sheet with its devices,
// switched there, and „Nur hier saugen“; Robert's dot opens his, and says
// beside it when he does not answer. The layers „Roberts Karte“ and „WLAN“
// lie under the walls. Under the plan „Im Haus ansehen“ for everyone and
// „Einrichten“ for an admin, both into the Rundgang. Pictures of each
// floor, the layers, a room's sheet and the page as an admin and as a
// family member.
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
// a room is tapped near its lower left corner, where no device's dot or name lies
async function raum(page, id) {
  const p = page.locator(`svg.plan a[data-blatt="raum-${id}"] path`);
  const b = await p.boundingBox();
  await p.click({ position: { x: 8, y: b.height - 8 } });
}

// symboleWieImRundgang: each device a round symbol of its kind, as wide against the plan as the Rundgang's (26 of its
// 390 px), none on another, no name written beside one (only Robert's line, while he is silent)
async function symboleWieImRundgang(page) {
  const breite = (await page.locator('svg.plan').boundingBox()).width;
  const boxen = await page.locator('.platz').evaluateAll((ps) => ps.map((p) => { const b = p.getBoundingClientRect(); return [b.x, b.y, b.width, b.height]; }));
  expect(boxen.length).toBeGreaterThan(5);
  for (const [, , w, h] of boxen) {
    expect(Math.abs(w - (breite * 26) / 390)).toBeLessThan(1);
    expect(Math.abs(w - h)).toBeLessThan(1);
  }
  for (let i = 0; i < boxen.length; i++) for (let j = i + 1; j < boxen.length; j++) {
    const [a, b] = [boxen[i], boxen[j]], d = Math.hypot(a[0] - b[0], a[1] - b[1]);
    expect(d, 'two symbols on each other').toBeGreaterThanOrEqual(a[2]);
  }
  await expect(page.locator('.platz svg.symbol')).toHaveCount(boxen.length);
  await expect(page.locator('.platz-name')).toHaveCount(0);
  await expect(page.locator('.platz')).toHaveText(Array(boxen.length).fill(''));
}

test('each floor: the plan as the Rundgang draws it, chips in its order', async ({ page }, info) => {
  await page.goto('/hauskarte');
  const etagen = page.locator('nav.etagen');
  await expect(etagen.locator('a')).toHaveText(['Keller', 'Erdgeschoss', '1 OG', 'Draußen']);
  await expect(etagen.locator('a[aria-current=page]')).toHaveText('Erdgeschoss');
  const plan = page.locator('svg.plan');
  await expect(plan).toBeVisible();
  await expect(plan.locator('a[data-blatt]')).toHaveCount(5); // Küche, Wohnzimmer, Esszimmer, Flur, Garage: the Bad has no HA area
  await expect(plan.locator('path.treppe')).toHaveCount(1);
  expect(await plan.locator('line.wand').count()).toBeGreaterThan(8);
  await expect(page.locator('.raum-name')).toHaveText(['Küche', 'Wohnzimmer', 'Esszimmer', 'Bad', 'Garage', 'Treppe']);
  await expect(page.locator('.raum-name.draussen')).toHaveText('Garage');
  await expect(page.locator('p.k[role=status]')).toHaveCount(0); // no sentence above the plan
  // a symbol pushed aside from its place (the blinds from their windows, the lock from its door …): a thin line and a dot there
  await expect(plan.locator('line.linie')).toHaveCount(6);
  await expect(plan.locator('circle.linie-ort')).toHaveCount(6);
  await symboleWieImRundgang(page);
  await bild(page, info, 'hauskarte-erdgeschoss.png', { fullPage: true });
  await etagen.getByText('Keller').click();
  await expect(page.locator('.raum-name')).toHaveText(['Waschkeller', 'Kellerflur', 'Heizung', 'Vorrat', 'Treppe']);
  await expect(page.locator('svg.plan path.raum.zu')).toHaveCount(1);
  await expect(page.locator('.ebenen-wahl')).toHaveCount(0); // nothing to switch on it, no map laid
  await bild(page, info, 'hauskarte-keller.png', { fullPage: true });
  await page.locator('nav.etagen').getByText('1 OG').click();
  await expect(punkt(page, 'light.buero')).toBeVisible();
  await bild(page, info, 'hauskarte-1_og.png', { fullPage: true });
  // Draußen: no plan in the Rundgang, a chip as it has a lamp; its rooms as a list
  await page.locator('nav.etagen').getByText('Draußen').click();
  await expect(page.locator('svg.plan')).toHaveCount(0);
  await expect(page.getByRole('switch', { name: 'Gartenlicht' })).toBeVisible();
  await bild(page, info, 'hauskarte-draussen.png', { fullPage: true });
});

test('live: the lamp glows, a tap switches it in place, a refusal is said', async ({ page, request }, info) => {
  await page.goto('/hauskarte');
  await page.evaluate(() => { window.homesBleibt = 1; });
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

// A room's sheet: opened by a tap on the room in the plan, in place (no
// page fetched), its lamp switched in it (pressed, then the new state; a
// refusal said, the sheet open), closed by its × and the address without
// it; Robert's sheet from his dot.
test('sheets: a room sheet opens from the plan, switches, closes; Robert from his dot', async ({ page, request }, info) => {
  await page.goto('/hauskarte');
  await page.evaluate(() => { window.homesBleibt = 1; });
  await raum(page, 'kueche');
  const blatt = page.locator('#raum-kueche');
  await expect(blatt).toBeVisible();
  expect(await page.evaluate(() => window.homesBleibt === 1), 'opened in place').toBe(true);
  await expect(blatt.locator('h2')).toHaveText('Küche');
  await expect(blatt.getByRole('button', { name: 'Nur hier saugen' })).toBeVisible();
  await expect(blatt.getByRole('link', { name: 'Im Haus einrichten' })).toHaveAttribute('href', 'https://apps.demo.invalid/rundgang/?einrichten=raeume&raum=kueche');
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
  await bild(page, info, 'hauskarte-robert.png');
  await page.keyboard.press('Escape');
  await expect(robert).toBeHidden();
});

// Robert silent for 40 minutes: one short line beside his symbol, nothing
// above the plan; answering again, his name.
test('Robert says nothing: one line beside him, only then', async ({ page, request }, info) => {
  await page.goto('/hauskarte');
  await expect(page.locator('.platz-stumm')).toHaveCount(0);
  await request.get('/demo/sauger?state=docked&stumm=40');
  await page.reload();
  await expect(punkt(page, 'vacuum.homeassistant_bumper_local').locator('.platz-stumm')).toHaveText(/^Robert antwortet nicht – Stand \d\d:\d\d$/);
  await expect(page.locator('p.k[role=status]')).toHaveCount(0);
  await bild(page.locator('figure.hauskarte'), info, 'hauskarte-robert-stumm.png');
  await request.get('/demo/sauger?state=docked');
  await page.reload();
  await expect(page.locator('.platz-stumm')).toHaveCount(0);
});

// Robert's map laid on the plan: its segment lays the kept picture under
// the walls, through Homes; the Wi-Fi he measured lies in the same frame,
// on the picture (each floor its own map's measurement); Bumper without a
// measurement or failing is said under the plan, the plan stays; the
// segments again take them off.
test('layers: Roberts Karte and WLAN in one frame under the walls, states said', async ({ page, request }, info) => {
  await request.get('/demo/wlan?zustand=da');
  await page.goto('/hauskarte?etage=eg');
  const karte = page.locator('.ebenen-wahl button', { hasText: 'Roberts Karte' });
  const wlan = page.locator('.ebenen-wahl button', { hasText: 'WLAN' });
  await expect(karte).toHaveAttribute('aria-pressed', 'false');
  await expect(page.locator('image.karte-bild')).toHaveCount(0);
  await karte.click();
  await expect(page).toHaveURL(/karte=1/);
  await expect(karte).toHaveAttribute('aria-pressed', 'true');
  const bildchen = page.locator('svg.plan image.karte-bild');
  await expect(bildchen).toHaveCount(1);
  const src = await bildchen.getAttribute('href');
  const r = await page.request.get(src);
  expect(r.status(), src).toBe(200);
  expect(r.headers()['content-type']).toContain('image/svg+xml');
  await bild(page, info, 'hauskarte-karte.png', { fullPage: true });
  await wlan.click();
  await expect(page).toHaveURL(/wlan=1/);
  await expect(page).toHaveURL(/karte=1/);
  const ebene = page.locator('svg.plan svg.wlan');
  await expect(ebene.locator('g.gut rect')).toHaveCount(1);
  await expect(page.locator('ul.wlan-legende li')).toHaveText(['gut', 'mittel', 'schwach']);
  // the good level's rectangle (8, 8, 50 × 40 of the picture's 120 × 80) where the picture has it
  const [b, g] = await Promise.all([bildchen.boundingBox(), ebene.locator('g.gut rect').boundingBox()]);
  const soll = { x: b.x + (b.width * 8) / 120, y: b.y + (b.height * 8) / 80, width: (b.width * 50) / 120, height: (b.height * 40) / 80 };
  expect(Math.abs(soll.x - g.x) + Math.abs(soll.y - g.y) + Math.abs(soll.width - g.width) + Math.abs(soll.height - g.height), 'the Wi-Fi lies on the picture').toBeLessThan(2);
  await karte.click(); // the picture off, the Wi-Fi stays
  await expect(page).not.toHaveURL(/karte=1/);
  await expect(page.locator('image.karte-bild')).toHaveCount(0);
  await expect(ebene.locator('g.gut rect')).toHaveCount(1);
  await bild(page, info, 'hauskarte-wlan.png', { fullPage: true });
  // the 1 OG: Robert's Büro map, its own measurement
  await page.locator('nav.etagen').getByText('1 OG').click();
  await expect(page).toHaveURL(/etage=og/);
  await wlan.click();
  await expect(page).toHaveURL(/wlan=1/);
  await expect(ebene).toHaveAttribute('viewBox', '0 0 60 40');
  await expect(ebene.locator('g.schwach rect')).toHaveCount(1);
  await expect(page.getByText('So gut war das WLAN, als Robert am 15.12.', { exact: false })).toBeVisible();
  await request.get('/demo/wlan?zustand=leer');
  await page.reload();
  await expect(page.getByText('Noch keine WLAN-Karte: Robert misst beim nächsten Saugen.')).toBeVisible();
  await request.get('/demo/wlan?zustand=fehler');
  await page.reload();
  await expect(page.getByText('Die WLAN-Karte ist gerade nicht zu bekommen', { exact: false })).toBeVisible();
  await expect(page.locator('svg.plan')).toBeVisible();
  await request.get('/demo/wlan?zustand=da');
  await wlan.click();
  await expect(page).not.toHaveURL(/wlan=1/);
  await expect(page.locator('svg.wlan')).toHaveCount(0);
});

// The Rundgang down (AGENTS.md: no raw error, no endless spinner): no
// picture, no sentence, the floor's rooms with their devices, the kitchen
// lamp switched in the list; too slow, the same within seconds; back, the
// plan.
test('the Rundgang down or slow: the devices in a list, no sentence', async ({ page, request }, info) => {
  await request.get('/demo/rundgang?zustand=weg');
  await page.goto('/hauskarte?etage=eg');
  await expect(page.locator('svg.plan')).toHaveCount(0);
  await expect(page.locator('p.k[role=status]')).toHaveCount(0);
  await expect(page.locator('nav.etagen a')).toHaveText(['Erdgeschoss', 'Obergeschoss', 'Draußen']); // HA's floors by level, each with something to switch
  const licht = () => page.locator('#karte-kueche').locator('..').getByRole('switch', { name: 'Küchenlicht' });
  await expect(licht()).toBeVisible();
  await bild(page, info, 'hauskarte-rundgang-weg.png', { fullPage: true });
  const vorher = await licht().getAttribute('aria-checked');
  await licht().click();
  await expect(licht()).not.toHaveAttribute('aria-checked', vorher);
  await licht().click(); // back as the demo had it
  await expect(licht()).toHaveAttribute('aria-checked', vorher);
  await request.get('/demo/rundgang?zustand=langsam');
  const began = Date.now();
  await page.goto('/hauskarte?etage=eg');
  await expect(licht()).toBeVisible();
  expect(Date.now() - began, 'the page waits a few seconds at most').toBeLessThan(8000);
  await request.get('/demo/rundgang?zustand=da');
  await page.goto('/hauskarte?etage=eg');
  await expect(page.locator('svg.plan')).toBeVisible();
});

// The ways into the Rundgang under the plan (owner 2026-12-21, ADR 0008):
// one row, „Im Haus ansehen“ for everyone and, for an admin only,
// „Einrichten“ at its first tab.
test('under the plan: an admin has „Im Haus ansehen“ and „Einrichten“', async ({ page }, info) => {
  await page.goto('/hauskarte?etage=eg');
  const reihe = page.locator('p.haus-knoepfe');
  await expect(reihe.getByRole('link')).toHaveCount(2);
  await expect(reihe.getByRole('link', { name: 'Im Haus ansehen' })).toHaveAttribute('href', 'https://apps.demo.invalid/rundgang/');
  await expect(reihe.getByRole('link', { name: 'Einrichten', exact: true })).toHaveAttribute('href', 'https://apps.demo.invalid/rundgang/?einrichten=grundriss');
  await expect(page.locator('a.stift, #ablage, #etagen, input[type=file]')).toHaveCount(0);
  await expect(page.locator('svg.plan')).toBeVisible();
  await bild(page, info, 'hauskarte-admin.png', { fullPage: true });
});

test('under the plan: a family member has only „Im Haus ansehen“', async ({ page, context }, info) => {
  await context.addCookies([{ name: 'wer', value: 'ben', url: info.project.use.baseURL }]);
  await page.goto('/hauskarte?etage=eg');
  const reihe = page.locator('p.haus-knoepfe');
  await expect(reihe.getByRole('link')).toHaveCount(1);
  await expect(reihe.getByRole('link', { name: 'Im Haus ansehen' })).toHaveAttribute('href', 'https://apps.demo.invalid/rundgang/');
  await expect(page.getByRole('link', { name: 'Einrichten', exact: true })).toHaveCount(0);
  await expect(page.locator('a[href*="einrichten="]')).toHaveCount(0);
  await expect(page.locator('svg.plan')).toBeVisible();
  await bild(page, info, 'hauskarte-familie.png', { fullPage: true });
});

// A room's sheet for another person (not an admin): its devices, no „Im
// Haus einrichten“; the old setup's addresses are gone.
test('a room sheet: another person has no „Im Haus einrichten“', async ({ page, context }, info) => {
  await context.addCookies([{ name: 'wer', value: 'ben', url: info.project.use.baseURL }]);
  await page.goto('/hauskarte?raum=kueche');
  const blatt = page.locator('#raum-kueche');
  await expect(blatt).toBeVisible();
  await expect(blatt.getByRole('button', { name: 'Nur hier saugen' })).toBeVisible();
  await expect(page.getByRole('link', { name: 'Im Haus einrichten' })).toHaveCount(0);
  await expect(page.locator('.im-haus, .raum-fotos, a.stift')).toHaveCount(0);
  for (const p of ['/hauskarte/daten', '/hauskarte/foto/kueche/20261218-090000-abcdef.jpg']) {
    expect((await page.request.get(p)).status(), p).toBe(404);
  }
});
