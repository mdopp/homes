// The robot vacuum and the automations (owner 2026-12-15), in a browser on
// a phone: Robert's tile on Start has his buttons by his state (▶ ⏸ ⌂),
// each tap answered at once, the page staying, the tile washed while he
// works, a tap on the tile his page; his page with its buttons,
// the map fetched through Homes, the care bars; the Automationen page,
// whose switches flip in place and go back on a refusal. Pictures of each.
const { test, expect } = require('@playwright/test');

let errors;
test.beforeEach(async ({ page, request }) => {
  errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
  await request.get('/demo/fehler?status=0');
  await request.get('/demo/sauger?state=docked');
});
test.afterEach(() => expect(errors, 'script errors').toEqual([]));

async function bild(target, info, name, opts = {}) {
  for (let i = 0; ; i++) {
    try {
      await target.screenshot({ path: info.outputPath(name), ...opts });
      return;
    } catch (e) {
      if (!/Unable to capture screenshot/.test(String(e))) throw e;
      if (i > 0) {
        await info.attach(`${name}: kein Bild`, { body: String(e), contentType: 'text/plain' });
        return;
      }
      await new Promise((r) => setTimeout(r, 1000));
    }
  }
}

const stays = (page) => page.evaluate(() => window.homesBleibt === 1);
const mark = (page) => page.evaluate(() => { window.homesBleibt = 1; });
const robert = 'vacuum.homeassistant_bumper_local';
const kachel = (page) => page.locator(`li.kachel[data-seite="/raeume/${robert}"]`);

test('Robert’s tile: its pill says what each tap does, Saugen, Pause, Zur Station, the page stays', async ({ page }, info) => {
  await page.goto('/start');
  await mark(page);
  const k = kachel(page);
  await expect(k.locator('.worte')).toHaveText('lädt · 46 %');
  await expect(k).not.toHaveClass(/aktiv/); // docked: quiet
  await expect(k.getByRole('button', { name: 'Robert: Pause' })).toHaveCount(0);
  await k.scrollIntoViewIfNeeded();
  await bild(page.locator('section.geraete'), info, 'sauger-kachel.png');
  await k.getByRole('button', { name: 'Robert: Saugen' }).click();
  await expect(kachel(page).locator('.worte')).toHaveText('saugt · 12,5 m²');
  await expect(kachel(page)).toHaveClass(/aktiv/); // at work: the lamps' „on“ wash (owner 2026-12-16)
  await expect(kachel(page).getByRole('button', { name: 'Robert: Saugen' })).toHaveCount(0);
  expect(await stays(page), 'no reload').toBe(true);
  await bild(page.locator('section.geraete'), info, 'sauger-kachel-saugt.png');
  await kachel(page).getByRole('button', { name: 'Robert: Pause' }).click();
  await expect(kachel(page).locator('.worte')).toHaveText('pausiert · 46 %');
  await expect(kachel(page)).not.toHaveClass(/aktiv/);
  await kachel(page).getByRole('button', { name: 'Robert: Zur Station' }).click();
  await expect(kachel(page).locator('.worte')).toHaveText('fährt zur Station … · 46 %');
  await expect(kachel(page)).toHaveClass(/aktiv/);
  await expect(kachel(page).getByRole('button')).toHaveCount(1); // on his way: only ⏸
  expect(await stays(page)).toBe(true);
});

test('Robert says nothing: his tile and his page say since when, grey, no button (owner 2026-12-17)', async ({ page, request }, info) => {
  await request.get('/demo/sauger?state=docked&stumm=40'); // „lädt“, but nothing heard for 40 minutes
  await page.goto('/start');
  const k = kachel(page);
  await expect(k.locator('.worte')).toHaveText(/^keine Antwort seit (\d\d:\d\d|\d\d\.\d\d\.)$/);
  await expect(k).toHaveAttribute('style', /--faint/);
  await expect(k.getByRole('button')).toHaveCount(0);
  await k.scrollIntoViewIfNeeded();
  await bild(page.locator('section.geraete'), info, 'sauger-kachel-stumm.png');
  await page.goto(`/raeume/${robert}`);
  await expect(page.getByText('Robert meldet sich nicht mehr', { exact: false })).toBeVisible();
  for (const name of ['Saugen', 'Pause', 'Zur Station', 'Finden']) {
    await expect(page.getByRole('button', { name, exact: true })).toHaveCount(0);
  }
  await bild(page, info, 'sauger-seite-stumm.png', { fullPage: true });
  await request.get('/demo/sauger?state=docked'); // he answers again
  await page.goto('/start');
  await expect(kachel(page).locator('.worte')).toHaveText('lädt · 46 %');
  await expect(kachel(page).getByRole('button', { name: 'Robert: Saugen' })).toBeVisible();
});

test('Robert’s tile: a pressed button says what runs at once', async ({ page }) => {
  await page.route('**/schalten', async (route) => { await new Promise((r) => setTimeout(r, 800)); await route.continue(); });
  await page.goto('/start');
  await kachel(page).getByRole('button', { name: 'Robert: Saugen' }).click();
  await expect(kachel(page).locator('.schaltet.saugen')).toBeVisible();
  await expect(kachel(page).locator('.schaltet.saugen')).toHaveText('startet …');
  await expect(kachel(page).locator('.worte')).toHaveText('saugt · 12,5 m²');
});

test('a tap on Robert’s tile opens his page', async ({ page }) => {
  await page.goto('/start');
  const box = await kachel(page).locator('.bild').boundingBox();
  await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2); // the tile's body, where the picture is
  await page.waitForURL(new RegExp(`/raeume/${robert}$`), { timeout: 3000 });
  await expect(page.locator('h1')).toHaveText('Robert');
});

test('Robert’s tile: a refusal is said and the tile stays as it was', async ({ page, request }) => {
  await request.get('/demo/fehler?status=503');
  await page.goto('/start');
  await mark(page);
  await kachel(page).getByRole('button', { name: 'Robert: Saugen' }).click();
  await expect(page.locator('#homes-hinweis')).toContainText('Das hat nicht geklappt');
  await expect(kachel(page).locator('.worte')).toHaveText('lädt · 46 %');
  expect(await stays(page)).toBe(true);
});

test('a long press on Robert opens his page', async ({ page }) => {
  await page.goto('/start');
  const box = await kachel(page).boundingBox();
  await page.mouse.move(box.x + 20, box.y + 20);
  await page.mouse.down();
  await page.waitForURL(new RegExp(`/raeume/${robert}$`), { timeout: 3000 });
  await page.mouse.up();
  await expect(page.locator('h1')).toHaveText('Robert');
});

test('Robert’s page: Jetzt, the buttons, the map through Homes, the care bars, the last clean', async ({ page }, info) => {
  await page.goto(`/raeume/${robert}`);
  await mark(page);
  await expect(page.locator('h1')).toHaveText('Robert');
  for (const name of ['Saugen', 'Pause', 'Zur Station', 'Finden']) {
    await expect(page.getByRole('button', { name, exact: true })).toBeVisible();
  }
  const karte = page.locator('.sauger-karte img');
  await karte.scrollIntoViewIfNeeded();
  await expect.poll(() => karte.evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  expect(await karte.getAttribute('src')).toMatch(new RegExp(`^/raeume/${robert}/karte\\?v=.+`)); // a new picture, a new address
  await expect(page.locator('.sauger-pflege li.bald')).toContainText('Filter');
  await expect(page.locator('.sauger-pflege li.bald')).toContainText('12 % · bald tauschen');
  await expect(page.getByRole('meter', { name: 'Hauptbürste' })).toHaveAttribute('aria-valuenow', '63');
  await expect(page.locator('#karte-letzte-reinigung')).toBeVisible();
  await expect(page.locator('#karte-automationen-mit-diesem-geraet')).toBeVisible();
  await expect(page.getByRole('switch', { name: 'Robert saugt werktags um 9' })).toBeVisible();
  await bild(page, info, 'sauger-seite.png', { fullPage: true });
  await page.getByRole('button', { name: 'Finden', exact: true }).click();
  await expect(page.getByRole('button', { name: 'Finden', exact: true })).toBeEnabled();
  expect(await stays(page), 'the page stays').toBe(true);
});

test('Pflege: „Gewechselt“ asks once, says it is set to 100 % shortly, the bar follows HA; a refusal is a sentence', async ({ page, request }, info) => {
  const filter = 'sensor.homeassistant_bumper_local_lebensdauer_des_filters';
  await request.get(`/demo/setze?id=${filter}&state=12`);
  await page.goto(`/raeume/${robert}`);
  await mark(page);
  const zeile = () => page.locator('.sauger-pflege li').filter({ hasText: 'Filter' });
  await zeile().scrollIntoViewIfNeeded();
  await expect(page.locator('#gewechselt-heap')).toBeHidden();
  await zeile().getByRole('button', { name: 'Gewechselt' }).click();
  await expect(page.locator('#gewechselt-heap')).toContainText('Neuen Filter eingesetzt? Robert zählt dann wieder ab 100 %.');
  await bild(page.locator('#pflege'), info, 'sauger-gewechselt-frage.png');

  await request.get('/demo/fehler?status=503'); // HA does not take it: a sentence, the bar stays
  await page.getByRole('button', { name: 'Ja, eingesetzt' }).click();
  await expect(page.locator('#homes-hinweis')).toContainText('Home Assistant hat den Befehl nicht angenommen, Robert zählt weiter wie bisher.');
  await expect(zeile()).toContainText('12 % · bald tauschen');
  await expect(page.getByRole('button', { name: 'Ja, eingesetzt' })).toBeEnabled();
  await request.get('/demo/fehler?status=0');

  await page.getByRole('button', { name: 'Ja, eingesetzt' }).click();
  await expect(zeile()).toContainText('gewechselt');
  await expect(page.locator('#gewechselt-heap')).toHaveCount(0); // done: the question closes
  await expect(zeile().getByRole('status')).toHaveText('Wird gleich auf 100 % gesetzt: Robert zeigt es an, sobald er seinen Stand das nächste Mal meldet.');
  await expect(page).toHaveURL(new RegExp(`/raeume/${robert}\\?gewechselt=heap`)); // the script swaps in place (a fetch drops the #pflege the redirect has), the scroll stays
  expect(await stays(page), 'the page stays').toBe(true);
  await bild(page.locator('#pflege'), info, 'sauger-gewechselt.png');

  await request.get(`/demo/setze?id=${filter}&state=100`); // Robert reports: the bar follows within 15 s, the note goes
  await expect(zeile().locator('.wert')).toHaveText('100 %', { timeout: 20_000 });
  await expect(zeile().getByRole('status')).toHaveCount(0);
  await expect(page.getByRole('meter', { name: 'Filter' })).toHaveAttribute('aria-valuenow', '100');
  await bild(page.locator('#pflege'), info, 'sauger-gewechselt-100.png');
  await request.get(`/demo/setze?id=${filter}&state=12`);
});

test('Automationen: by room, a switch flips in place and goes back on a refusal', async ({ page, request }, info) => {
  await page.goto('/automationen');
  await mark(page);
  await expect(page.locator('h1')).toHaveText('Automationen');
  await expect(page.locator('#karte-flur')).toBeVisible();
  await expect(page.getByText('Urlaubsmodus')).toBeVisible();
  await bild(page, info, 'automationen.png', { fullPage: true });
  const sw = page.getByRole('switch', { name: 'Robert saugt werktags um 9' });
  await expect(sw).toHaveAttribute('aria-checked', 'true');
  await sw.click();
  await expect(page.getByRole('switch', { name: 'Robert saugt werktags um 9' })).toHaveAttribute('aria-checked', 'false');
  expect(await stays(page)).toBe(true);
  await request.get('/demo/fehler?status=503');
  await page.getByRole('switch', { name: 'Robert saugt werktags um 9' }).click();
  await expect(page.locator('#homes-hinweis')).toContainText('Das hat nicht geklappt');
  await expect(page.getByRole('switch', { name: 'Robert saugt werktags um 9' })).toHaveAttribute('aria-checked', 'false');
  await request.get('/demo/fehler?status=0');
  await page.getByRole('switch', { name: 'Robert saugt werktags um 9' }).click(); // back on for the next run
  await expect(page.getByRole('switch', { name: 'Robert saugt werktags um 9' })).toHaveAttribute('aria-checked', 'true');
});

// The joystick (owner 2026-12-15; measured on the box: the robot drives on
// send_command move and stops by itself when the commands end, `stop` took
// about 2 s): held, the act goes out again and again, short apart, the key
// pressed and its words said; let go, stop at once and again 300 ms later,
// „hält an …“ until it settled; a refusal stops the repeats and says why.
const fahrten = (reqs) => reqs.map((r) => new URLSearchParams(r.postData() || '')).filter((q) => q.get('tun') === 'vacuum.send_command').map((q) => q.get('fahrt') + (q.get('wieder') ? '+' : ''));

test('the joystick: held it drives, let go it stops twice and says so', async ({ page }, info) => {
  await page.goto(`/raeume/${robert}`);
  await mark(page);
  const reqs = [];
  page.on('request', (r) => { if (r.url().endsWith('/schalten') && r.method() === 'POST') reqs.push(r); });
  const vor = page.getByRole('button', { name: 'Vorwärts', exact: true });
  await vor.scrollIntoViewIfNeeded();
  const box = await vor.boundingBox();
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await expect(page.locator('#fahren .fahren-stand')).toHaveText('fährt vorwärts …');
  await expect(vor).toHaveClass(/drueckt/);
  await bild(page.locator('#fahren'), info, 'sauger-fahren.png');
  await page.waitForTimeout(900);
  await page.mouse.up();
  await expect(page.locator('#fahren .fahren-stand')).toHaveText('hält an …');
  await page.waitForTimeout(500);
  const f = fahrten(reqs);
  expect(f[0], 'the first is said').toBe('forward');
  expect(f.filter((x) => x === 'forward+').length, 'repeated while held').toBeGreaterThanOrEqual(3);
  expect(f.slice(-2), 'stop at once, and again').toEqual(['stop', 'stop+']);
  await expect(page.locator('#fahren .fahren-stand')).toHaveText('steht', { timeout: 4000 });
  expect(await stays(page), 'no reload').toBe(true);
});

test('the joystick: a refusal stops the repeats and is said', async ({ page, request }) => {
  await page.goto(`/raeume/${robert}`);
  await request.get('/demo/fehler?status=503');
  const reqs = [];
  page.on('request', (r) => { if (r.url().endsWith('/schalten') && r.method() === 'POST') reqs.push(r); });
  const links = page.getByRole('button', { name: 'Nach links drehen', exact: true });
  await links.scrollIntoViewIfNeeded();
  const box = await links.boundingBox();
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await expect(page.locator('#fahren .fahren-stand')).toContainText('nimmt das Fahren gerade nicht an');
  await expect(links).not.toHaveClass(/drueckt/);
  const n = fahrten(reqs).length;
  await page.waitForTimeout(700);
  expect(fahrten(reqs).length, 'no more repeats after the refusal').toBe(n);
  await page.mouse.up();
});

test('the joystick: a hidden page stops it', async ({ page }) => {
  await page.goto(`/raeume/${robert}`);
  const reqs = [];
  page.on('request', (r) => { if (r.url().endsWith('/schalten') && r.method() === 'POST') reqs.push(r); });
  const zur = page.getByRole('button', { name: 'Rückwärts', exact: true });
  await zur.scrollIntoViewIfNeeded();
  const box = await zur.boundingBox();
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await page.waitForTimeout(400);
  await page.evaluate(() => {
    Object.defineProperty(document, 'hidden', { value: true, configurable: true });
    document.dispatchEvent(new Event('visibilitychange'));
  });
  await page.waitForTimeout(500);
  expect(fahrten(reqs)).toContain('stop');
  const n = fahrten(reqs).filter((x) => x.startsWith('backward')).length;
  await page.waitForTimeout(600);
  expect(fahrten(reqs).filter((x) => x.startsWith('backward')).length, 'no more after hiding').toBe(n);
  await page.mouse.up();
});

// The Hauskarte: the robot's rooms whose names say it are matched by
// Homes itself; the one left is asked in the edit mode; then the Küche's
// sheet has „Nur hier saugen“, and it answers in place.
test('Hauskarte: rooms matched by name, the rest asked once, then one room cleaned', async ({ page }, info) => {
  await page.goto('/hauskarte');
  await expect(page.locator('h1')).toHaveText('Hauskarte');
  const karte = page.locator('figure.hauskarte img');
  await expect.poll(() => karte.evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  await page.getByRole('link', { name: 'Karte bearbeiten' }).click();
  const frage = page.locator('#zuordnen');
  await expect(frage.locator('select')).toHaveCount(1); // Küche, Wohnzimmer and Flur said by their names; Bad not
  await frage.locator('select').selectOption({ index: 1 });
  await frage.getByRole('button', { name: 'Speichern' }).click();
  await expect(page.getByText('Gespeichert.')).toBeVisible();
  await expect(page.locator('#zuordnen select')).toHaveCount(0);
  await page.getByRole('link', { name: 'Fertig' }).click();
  await expect(page.locator('figure.hauskarte img')).toBeVisible();
  await mark(page);
  await page.locator('.raum-marke', { hasText: 'Küche' }).click();
  const nur = page.locator('#raum-kueche').getByRole('button', { name: 'Nur hier saugen' });
  await expect(nur).toBeVisible();
  await bild(page, info, 'hauskarte.png');
  await nur.click();
  await expect(page.locator('#raum-kueche').getByRole('button', { name: 'Nur hier saugen' })).toBeEnabled();
  await expect(page.locator('#raum-kueche')).toBeVisible();
  expect(await stays(page)).toBe(true);
});

// Einstellungen (owner 2026-12-16): his title without the device's name; a
// chip says „stellt …“ at once and then is the pressed one, in place; the
// switch flips; a refusal is said and nothing moves.
test('Einstellungen: suction power, water, a switch, in place; a refusal is said', async ({ page, request }, info) => {
  await page.goto(`/raeume/${robert}`);
  await mark(page);
  await expect(page.locator('h1')).toHaveText('Robert');
  const e = page.locator('#einstellungen');
  await e.scrollIntoViewIfNeeded();
  await bild(e, info, 'einstellungen.png');
  const stark = e.getByRole('button', { name: 'Stark', exact: true });
  await expect(stark).toHaveAttribute('aria-pressed', 'false');
  await stark.click();
  await expect(page.locator('#einstellungen').getByRole('button', { name: 'Stark', exact: true })).toHaveAttribute('aria-pressed', 'true');
  await expect(page.locator('#einstellungen').getByRole('button', { name: 'Normal', exact: true })).toHaveAttribute('aria-pressed', 'false');
  await page.locator('#einstellungen').getByRole('button', { name: 'Viel', exact: true }).click();
  await expect(page.locator('#einstellungen').getByRole('button', { name: 'Viel', exact: true })).toHaveAttribute('aria-pressed', 'true');
  const boost = page.locator('#einstellungen').getByRole('switch', { name: 'Teppich-Boost' });
  await expect(boost).toHaveAttribute('aria-checked', 'true');
  await boost.click();
  await expect(page.locator('#einstellungen').getByRole('switch', { name: 'Teppich-Boost' })).toHaveAttribute('aria-checked', 'false');
  // the switch's change comes back once more by push and redraws the card: fill and send on the card as it then stands
  await expect(async () => {
    await page.locator('#einstellungen input[type=number]').fill('3');
    await page.locator('#einstellungen').getByRole('button', { name: 'Setzen' }).click();
    await expect(page.locator('#einstellungen input[type=number]')).toHaveValue('3', { timeout: 1500 });
  }).toPass({ timeout: 10000 });
  expect(await stays(page), 'no reload').toBe(true);
  await request.get('/demo/fehler?status=503');
  await page.locator('#einstellungen').getByRole('button', { name: 'Leise', exact: true }).click();
  await expect(page.getByText('Das hat nicht geklappt: Licht und Geräte antworten gerade nicht.')).toBeVisible();
  await expect(page.locator('#einstellungen').getByRole('button', { name: 'Leise', exact: true })).toHaveAttribute('aria-pressed', 'false');
  await request.get('/demo/fehler?status=0');
});
