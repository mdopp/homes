// What a family member does, in a browser: a tap answers at once and the
// page stays where it was (no reload: a mark set on the window survives),
// a refusal is said on the page, a note is written, the page follows a
// change made elsewhere. No script error on any page.
const { createHash, randomBytes } = require('node:crypto');
const { test, expect } = require('@playwright/test');

let errors;
test.beforeEach(async ({ page, request }) => {
  errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
  await request.get('/demo/fehler?status=0');
  await request.get('/demo/setze?id=light.flur&state=off&name=Flurlicht');
});
test.afterEach(() => expect(errors, 'script errors').toEqual([]));

// A picture is a by-product, not the test (2026-11-27: the tag page's
// assertions passed, its picture failed with „Unable to capture
// screenshot“): taking it fails like that once more after a moment, a note
// goes with the run and the test goes on. Any other failure (an element
// that is not there) still fails the test.
// the field a number or an e-mail address is typed into on the contact's form: it wraps (owner 2026-11-30)
const feld = (p, name) => p.locator(`textarea[data-name=${name}]`);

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

test('a switch flips at once and the page stays', async ({ page }) => {
  await page.goto('/raeume');
  await mark(page);
  const flur = page.getByRole('switch', { name: 'Flurlicht' });
  await expect(flur).toHaveAttribute('aria-checked', 'false');
  await flur.click();
  await expect(page.getByRole('switch', { name: 'Flurlicht' })).toHaveAttribute('aria-checked', 'true');
  expect(await stays(page), 'no reload').toBe(true);
  await expect(page).toHaveURL(/\/raeume/);
});

test('a refusal is said on the page and the switch goes back', async ({ page, request }) => {
  await request.get('/demo/fehler?status=503');
  await page.goto('/raeume');
  await mark(page);
  await page.getByRole('switch', { name: 'Flurlicht' }).click();
  await expect(page.locator('#homes-hinweis')).toContainText('Das hat nicht geklappt');
  await expect(page.getByRole('switch', { name: 'Flurlicht' })).toHaveAttribute('aria-checked', 'false');
  expect(await stays(page)).toBe(true);
});

test('the page follows a change made elsewhere at once (push)', async ({ page, request }) => {
  await page.goto('/raeume');
  await mark(page);
  await page.waitForTimeout(500); // the stream is open
  await request.get('/demo/setze?id=light.flur&state=on&name=Flurlicht');
  await expect(page.getByRole('switch', { name: 'Flurlicht' })).toHaveAttribute('aria-checked', 'true', { timeout: 5_000 });
  expect(await stays(page), 'refreshed in place').toBe(true);
});

// owner 2026-11-03 (a screenshot of /raeume): scrolling the page moved
// the sliders. The card has none: the level in its line ("an · 60 %") is
// a button that opens a sheet with the thing's name, a large slider,
// quick steps and Fertig. A swipe over the card changes nothing.
const level = (page, name) => page.getByRole('button', { name: new RegExp('^' + name + ' (Helligkeit|Position) (\\d+ %|aus), einstellen$') });
const sheet = (page, name) => page.getByRole('dialog', { name });
const slider = (page, name) => page.getByRole('slider', { name });
async function swipe(page, from, dx, dy) {
  const cdp = await page.context().newCDPSession(page);
  const touch = (type, x, y) => cdp.send('Input.dispatchTouchEvent', { type, touchPoints: type === 'touchEnd' ? [] : [{ x, y }] });
  await touch('touchStart', from.x, from.y);
  for (let i = 1; i <= 12; i++) await touch('touchMove', from.x + (dx * i) / 12, from.y + (dy * i) / 12);
  await touch('touchEnd');
  await cdp.detach();
}
const posts = (page) => { const sent = []; page.on('request', (r) => { if (r.method() === 'POST') sent.push(r.url() + ' ' + (r.postData() || '')); }); return sent; };

test('a swipe over a card sends nothing; the level opens its sheet', async ({ page }, info) => {
  const sent = posts(page);
  await page.goto('/raeume');
  const kueche = level(page, 'Küchenlicht');
  await expect(kueche).toHaveText('60 %');
  await expect(slider(page, 'Küchenlicht Helligkeit')).toBeHidden();
  expect((await kueche.boundingBox()).height, 'a finger hits the level').toBeGreaterThanOrEqual(44);
  await kueche.scrollIntoViewIfNeeded();
  await bild(page, info, 'raeume-karte.png');

  // a finger scrolling the page over the card, up, across and aslant: nothing opens, nothing is sent
  const b = await kueche.boundingBox();
  const at = { x: b.x + b.width / 2, y: b.y + b.height / 2 };
  await swipe(page, at, 0, -220);
  await swipe(page, { x: 30, y: at.y }, 300, 0);
  await swipe(page, at, 200, 160);
  await page.waitForTimeout(500);
  await expect(sheet(page, 'Küchenlicht')).toBeHidden();
  expect(sent, 'a swipe sends nothing').toEqual([]);

  // a tap on the level opens the sheet, titled with the thing
  await kueche.scrollIntoViewIfNeeded();
  await kueche.tap();
  await expect(sheet(page, 'Küchenlicht')).toBeVisible();
  await expect(kueche).toHaveAttribute('aria-expanded', 'true');
  await expect(slider(page, 'Küchenlicht Helligkeit')).toHaveValue('60');
  await expect(sheet(page, 'Küchenlicht').locator('output')).toHaveText('60 %');
  const w = (await sheet(page, 'Küchenlicht').boundingBox()).width;
  expect(w, 'the sheet fits the phone').toBeLessThanOrEqual(page.viewportSize().width);
  await page.waitForTimeout(200);
  await bild(page, info, 'blatt-licht.png');
  // Fertig, Escape and a tap outside close it
  await sheet(page, 'Küchenlicht').getByRole('button', { name: 'Fertig' }).tap();
  await expect(sheet(page, 'Küchenlicht')).toBeHidden();
  await expect(kueche).toHaveAttribute('aria-expanded', 'false');
  await kueche.tap();
  await expect(sheet(page, 'Küchenlicht')).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(sheet(page, 'Küchenlicht')).toBeHidden();
  await kueche.tap();
  await expect(sheet(page, 'Küchenlicht')).toBeVisible();
  await page.evaluate(() => window.scrollTo(0, 0));
  const h1 = await page.locator('h1').boundingBox(); // outside the sheet and on nothing that acts (top left is „← Start“)
  await page.touchscreen.tap(h1.x + h1.width - 10, h1.y + h1.height / 2);
  await expect(sheet(page, 'Küchenlicht')).toBeHidden();

  // a cover's sheet: Auf, ½, Zu
  const rollo = level(page, 'Rollo');
  await rollo.scrollIntoViewIfNeeded();
  await rollo.tap();
  await expect(sheet(page, 'Rollo')).toBeVisible();
  for (const step of ['Auf', '½', 'Zu']) await expect(sheet(page, 'Rollo').getByRole('button', { name: 'Position ' + step })).toBeVisible();
  await page.waitForTimeout(200);
  await bild(page, info, 'blatt-rollo.png');
  await sheet(page, 'Rollo').getByRole('button', { name: 'Fertig' }).tap();
  expect(sent, 'opening and closing send nothing').toEqual([]);
});

// the lamp back at 60 %, for the next test
const kuecheAt60 = (request, info) => request.post('/schalten', { form: { geraet: 'light.kueche', tun: 'light.turn_on', wert: '60' }, headers: { 'X-Homes-Skript': '1', Origin: info.project.use.baseURL } });

test('a quick step sends exactly one request, the slider one when let go', async ({ page, request }, info) => {
  const sent = posts(page);
  await page.goto('/raeume');
  try {
    await level(page, 'Küchenlicht').tap();
    await sheet(page, 'Küchenlicht').getByRole('button', { name: 'Helligkeit 25 %' }).tap();
    await expect.poll(() => sent.length).toBe(1);
    await page.waitForTimeout(800);
    expect(sent).toHaveLength(1);
    expect(sent[0]).toContain('/schalten');
    expect(sent[0]).toContain('geraet=light.kueche');
    expect(sent[0]).toContain('wert=25');
    await expect(sheet(page, 'Küchenlicht'), 'the sheet stays open after the answer').toBeVisible();
    const s = slider(page, 'Küchenlicht Helligkeit');
    await expect(s, 'the sheet shows the level the step set').toHaveValue('25');
    await s.focus();
    await s.press('ArrowRight');
    await expect.poll(() => sent.length).toBe(2);
    expect(sent[1]).toContain('wert=26');
  } finally {
    await kuecheAt60(request, info);
  }
});

// owner 2026-12-09: „Du hast mir nirgends in der App die Möglichkeit
// gelassen die Farbe anzupassen.“ A colour lamp's sheet has colour chips,
// the one it shows now pressed. A tap answers at once („…“), sends one
// request and the new colour is pressed in place, the sheet staying open;
// a refusal is said on the page and the old colour stays pressed; an
// answer that never comes is said after a minute.
const chip = (page, name) => sheet(page, 'Küchenlicht').getByRole('button', { name: 'Farbe ' + name });
const kuecheNeutral = (request, info) => request.post('/schalten', { form: { geraet: 'light.kueche', tun: 'light.turn_on', farbe: 'neutral' }, headers: { 'X-Homes-Skript': '1', Origin: info.project.use.baseURL } });

test('a colour chip sets the lamp in place', async ({ page, request }, info) => {
  const sent = posts(page);
  await page.goto('/raeume');
  await mark(page);
  try {
    await level(page, 'Küchenlicht').tap();
    await expect(chip(page, 'Neutral')).toHaveAttribute('aria-pressed', 'true');
    await expect(chip(page, 'Warmweiß')).toHaveAttribute('aria-pressed', 'false');
    for (const c of ['Kaltweiß', 'Rot', 'Orange', 'Gelb', 'Grün', 'Blau', 'Lila', 'Pink']) await expect(chip(page, c)).toBeVisible();
    expect((await chip(page, 'Warmweiß').boundingBox()).height, 'a finger hits a chip').toBeGreaterThanOrEqual(44);
    const w = (await sheet(page, 'Küchenlicht').boundingBox()).width;
    expect(w, 'the sheet fits the phone').toBeLessThanOrEqual(page.viewportSize().width);
    await page.waitForTimeout(200);
    await bild(page, info, 'blatt-farbe.png');

    await chip(page, 'Warmweiß').tap();
    await expect.poll(() => sent.length).toBe(1);
    expect(sent[0]).toContain('geraet=light.kueche');
    expect(sent[0]).toContain('tun=light.turn_on');
    expect(sent[0]).toContain('farbe=warmweiss');
    await expect(chip(page, 'Warmweiß'), 'the new colour is pressed in place').toHaveAttribute('aria-pressed', 'true');
    await expect(chip(page, 'Neutral')).toHaveAttribute('aria-pressed', 'false');
    await expect(sheet(page, 'Küchenlicht'), 'the sheet stays open').toBeVisible();
    expect(await stays(page), 'no reload').toBe(true);
    await page.waitForTimeout(800);
    expect(sent, 'one request').toHaveLength(1);
    await bild(page, info, 'blatt-farbe-warmweiss.png');

    // failed: said on the page, Warmweiß stays pressed
    await request.get('/demo/fehler?status=503');
    await chip(page, 'Blau').tap();
    await expect(page.locator('#homes-hinweis')).toContainText('Das hat nicht geklappt');
    await expect(chip(page, 'Blau')).toHaveText('Blau');
    await expect(chip(page, 'Blau')).toHaveAttribute('aria-pressed', 'false');
    await expect(chip(page, 'Warmweiß')).toHaveAttribute('aria-pressed', 'true');
  } finally {
    await request.get('/demo/fehler?status=0');
    await kuecheNeutral(request, info);
  }
});

test('a colour chip running and timed out', async ({ page }) => {
  await page.clock.install();
  await page.goto('/raeume');
  let held = null;
  await page.route('**/schalten', (route) => { held = route; }); // an answer that never comes
  await level(page, 'Küchenlicht').tap();
  await chip(page, 'Rot').tap();
  // running: the chip says so at once
  await expect(chip(page, 'Rot')).toHaveText('…');
  await expect(chip(page, 'Rot')).toHaveAttribute('aria-busy', 'true');
  // timed out: after a minute an honest sentence, the chip back
  await page.clock.runFor(61_000);
  await expect(page.locator('#homes-hinweis')).toContainText('nach einer Minute noch nicht geantwortet');
  await expect(chip(page, 'Rot')).toHaveText('Rot');
  await expect(chip(page, 'Rot')).not.toHaveAttribute('aria-busy', 'true');
  await expect(chip(page, 'Neutral')).toHaveAttribute('aria-pressed', 'true');
  if (held) await held.abort().catch(() => {});
});

// owner 2026-12-10: a long press on Bambi opened its page, which showed
// „an · 100 % · Ausschalten“ and no colour. A colour lamp's own page has
// the brightness steps and the chips in sight under „Jetzt“, nothing to
// open first; a tap says „…“ at once, sends one request and the new colour
// is pressed in place; a refusal is said and the old colour stays pressed.
const direkt = (page) => page.locator('li.direkt');
const direktChip = (page, name) => direkt(page).getByRole('button', { name: 'Farbe ' + name });

test('a colour lamp\'s own page shows its colours and steps in place', async ({ page, request }, info) => {
  const sent = posts(page);
  await page.goto('/raeume/light.kueche');
  await mark(page);
  try {
    for (const st of ['25 %', '50 %', '75 %', '100 %']) await expect(direkt(page).getByRole('button', { name: 'Helligkeit ' + st })).toBeVisible();
    for (const c of ['Warmweiß', 'Neutral', 'Kaltweiß', 'Rot', 'Orange', 'Gelb', 'Grün', 'Blau', 'Lila', 'Pink']) await expect(direktChip(page, c)).toBeVisible();
    await expect(direktChip(page, 'Neutral')).toHaveAttribute('aria-pressed', 'true');
    expect((await direktChip(page, 'Rot').boundingBox()).height, 'a finger hits a chip').toBeGreaterThanOrEqual(44);
    const box = await direkt(page).boundingBox();
    expect(box.x + box.width, 'the controls fit the phone').toBeLessThanOrEqual(page.viewportSize().width);
    expect(box.y + box.height, 'in sight without scrolling').toBeLessThanOrEqual(page.viewportSize().height);
    expect(sent, 'looking sends nothing').toEqual([]);
    await bild(page, info, 'geraet-farbe.png', { fullPage: true });

    // running: „…“ at once, while the answer is held back
    let held = null;
    await page.route('**/schalten', (route) => { held = route; });
    await direktChip(page, 'Warmweiß').tap();
    await expect(direktChip(page, 'Warmweiß')).toHaveText('…');
    await expect(direktChip(page, 'Warmweiß')).toHaveAttribute('aria-busy', 'true');
    await expect.poll(() => held !== null).toBe(true);
    await held.continue();
    await page.unroute('**/schalten');
    // done: one request, the new colour pressed in place, no reload
    await expect(direktChip(page, 'Warmweiß')).toHaveAttribute('aria-pressed', 'true');
    await expect(direktChip(page, 'Neutral')).toHaveAttribute('aria-pressed', 'false');
    expect(sent).toHaveLength(1);
    expect(sent[0]).toContain('farbe=warmweiss');
    expect(sent[0]).toContain('zurueck=%2Fraeume%2Flight.kueche');
    expect(await stays(page), 'no reload').toBe(true);
    await expect(page).toHaveURL(/\/raeume\/light\.kueche$/);
    await bild(page, info, 'geraet-farbe-warmweiss.png', { fullPage: true });

    // a step: one request with its level
    await direkt(page).getByRole('button', { name: 'Helligkeit 25 %' }).tap();
    await expect.poll(() => sent.length).toBe(2);
    expect(sent[1]).toContain('wert=25');
    await expect(page.locator('button.stufe').first()).toHaveText('25 %');

    // refused: said on the page, Warmweiß stays pressed
    await request.get('/demo/fehler?status=503');
    await direktChip(page, 'Blau').tap();
    await expect(page.locator('#homes-hinweis')).toContainText('Das hat nicht geklappt');
    await expect(direktChip(page, 'Blau')).toHaveText('Blau');
    await expect(direktChip(page, 'Blau')).toHaveAttribute('aria-pressed', 'false');
    await expect(direktChip(page, 'Warmweiß')).toHaveAttribute('aria-pressed', 'true');
  } finally {
    await request.get('/demo/fehler?status=0');
    await kuecheNeutral(request, info);
    await kuecheAt60(request, info);
  }
});

// owner 2026-11-04 (a screenshot of /raeume): a lamp that is off said
// "aus" and nothing opened its sheet. A lamp HA can dim has "aus" as its
// level, accented like "60 %"; its sheet says "aus" large, and a step
// turns it on at that level in one request, the sheet staying open. A
// lamp that only switches says a plain "aus"; one HA does not reach has
// nothing to tap.
test('a dimmer that is off says aus as its level; a step turns it on', async ({ page, request }, info) => {
  const sent = posts(page);
  await page.goto('/raeume');
  const sw = page.getByRole('switch', { name: 'Küchenlicht' });
  await expect(sw).toHaveAttribute('aria-checked', 'true');
  try {
    await sw.click();
    await expect(page.getByRole('switch', { name: 'Küchenlicht' })).toHaveAttribute('aria-checked', 'false');
    const kueche = level(page, 'Küchenlicht');
    await expect(kueche).toHaveText('aus');
    await expect(kueche).toHaveAccessibleName('Küchenlicht Helligkeit aus, einstellen');
    await expect(kueche, 'accented like the %').toHaveCSS('text-decoration-style', 'dotted');
    expect((await kueche.boundingBox()).height, 'a finger hits it').toBeGreaterThanOrEqual(44);
    // a lamp that only switches says a plain "aus"
    await expect(page.getByRole('switch', { name: 'Flurlicht' })).toHaveAttribute('aria-checked', 'false');
    await expect(level(page, 'Flurlicht')).toHaveCount(0);
    await kueche.scrollIntoViewIfNeeded();
    await bild(page, info, 'aus-karte.png');

    await kueche.tap();
    await expect(sheet(page, 'Küchenlicht')).toBeVisible();
    await expect(sheet(page, 'Küchenlicht').locator('output')).toHaveText('aus');
    await expect(slider(page, 'Küchenlicht Helligkeit')).toHaveValue('0');
    await page.waitForTimeout(200);
    await bild(page, info, 'aus-licht.png');

    sent.length = 0;
    await sheet(page, 'Küchenlicht').getByRole('button', { name: 'Helligkeit 25 %' }).tap();
    await expect.poll(() => sent.length).toBe(1);
    await page.waitForTimeout(800);
    expect(sent, 'one request').toHaveLength(1);
    expect(sent[0]).toContain('geraet=light.kueche');
    expect(sent[0]).toContain('tun=light.turn_on');
    expect(sent[0]).toContain('wert=25');
    await expect(sheet(page, 'Küchenlicht'), 'the sheet stays open').toBeVisible();
    await expect(page.getByRole('switch', { name: 'Küchenlicht' })).toHaveAttribute('aria-checked', 'true');
    await expect(sheet(page, 'Küchenlicht').locator('output')).toHaveText('25 %');
    await expect(level(page, 'Küchenlicht')).toHaveText('25 %');
    await sheet(page, 'Küchenlicht').getByRole('button', { name: 'Fertig' }).tap();
  } finally {
    await kuecheAt60(request, info);
  }
  await page.goto('/raeume');
  await expect(level(page, 'Küchenlicht')).toHaveText('60 %');
});

test('a lamp HA does not reach has nothing to tap', async ({ page, request }) => {
  await request.get('/demo/setze?id=light.flur&state=unavailable&name=Flurlicht&dimmbar=1');
  await page.goto('/raeume');
  await expect(page.locator('section[aria-labelledby=karte-flur]')).toContainText('nicht erreichbar');
  await expect(level(page, 'Flurlicht')).toHaveCount(0);
  await expect(page.getByRole('dialog', { name: 'Flurlicht' })).toHaveCount(0);
  await request.get('/demo/setze?id=light.flur&state=off&name=Flurlicht&dimmbar=1');
  await page.goto('/raeume');
  await expect(level(page, 'Flurlicht'), 'the same lamp, off, says aus').toHaveText('aus');
});

// owner 2026-11-04 („Das Design ist großartig! Bitte auf der Webseite genau so umsetzen!“): Deine
// Geräte as the app's tiles. On a 360 px phone no name is cut and ▲ ■ ▼ stay inside their tile; a
// lamp's tile switches in place and says „schaltet …“; a blind's tile opens its sheet with Stopp; a
// garage asks before it opens; a long press opens the thing's page. Wider, every tile is one cell.
test('Deine Geräte are the app\'s tiles', async ({ page }, info) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto('/start');
  await mark(page);
  const tiles = page.locator('.kachel');
  await expect(tiles).toHaveCount(7); // and Robert, the robot vacuum (owner 2026-12-15)
  const fit = await page.evaluate(() => [...document.querySelectorAll('.kachel')].map((k) => {
    const n = k.querySelector('.name'), r = k.getBoundingClientRect();
    const out = [...k.querySelectorAll('.knoepfe > form button, .knoepfe > button')].filter((b) => { const x = b.getBoundingClientRect(); return x.left < r.left || x.right > r.right; });
    return n.scrollWidth > n.clientWidth || out.length ? n.textContent : '';
  }).filter(Boolean));
  expect(fit, 'cut names or buttons outside their tile').toEqual([]);
  const wide = await page.evaluate(() => [...document.querySelectorAll('.kachel')].map((k) => Math.round(k.getBoundingClientRect().width)));
  // the pinned order (owner 2026-12-26): Bürolicht, two blinds, the garage, Küchenlicht, the door, Robert
  expect(wide[1], 'a blind takes the row').toBe(wide[2]);
  expect(wide[4], 'the garage and Küchenlicht share a row').toBeLessThan(wide[1] / 2 + 1);
  expect(wide[6], 'Robert takes the row: his pill, as a blind (owner 2026-12-16)').toBe(wide[0]);
  await bild(page, info, 'kacheln-360.png', { fullPage: true });

  const buero = page.getByRole('switch', { name: 'Bürolicht' });
  await expect(buero).toHaveAttribute('aria-checked', 'false');
  await buero.click();
  await expect(page.getByRole('switch', { name: 'Bürolicht' })).toHaveAttribute('aria-checked', 'true');
  await expect(page.locator('[data-seite="/raeume/light.buero"] .bild path')).toHaveCount(2); // the lit lamp
  // switched on it stays where it was (owner 2026-12-26: „Sonst klickt man schnell das falsche“)
  await expect(page.locator('.kachel').first()).toHaveAttribute('data-seite', '/raeume/light.buero');
  await page.getByRole('switch', { name: 'Bürolicht' }).click();
  await expect(page.getByRole('switch', { name: 'Bürolicht' })).toHaveAttribute('aria-checked', 'false');


  await page.getByRole('button', { name: 'Esszimmerjalousien', exact: true }).click();
  const blatt = page.getByRole('dialog', { name: 'Esszimmerjalousien' });
  await expect(blatt).toBeVisible();
  for (const b of ['Position Auf', 'Position ½', 'Position Zu', 'Stopp']) await expect(blatt.getByRole('button', { name: b })).toBeVisible();
  await blatt.getByRole('button', { name: 'Fertig' }).click();

  const sent = posts(page);
  await page.locator('.knoepfe').getByRole('button', { name: 'Garagentor: Hoch' }).click();
  await expect(page.getByRole('dialog', { name: 'Garagentor öffnen?' })).toBeVisible();
  expect(sent, 'asking sends nothing').toEqual([]);
  await page.getByRole('dialog', { name: 'Garagentor öffnen?' }).getByRole('button', { name: 'Abbrechen' }).click();
  expect(await stays(page)).toBe(true);

  await page.locator('[data-seite="/raeume/lock.haustuer"]').scrollIntoViewIfNeeded(); // below the Sprechen field on a 360 px phone
  const lock = await page.locator('[data-seite="/raeume/lock.haustuer"]').boundingBox();
  await page.mouse.move(lock.x + 30, lock.y + 30);
  await page.mouse.down();
  await page.waitForURL(/\/raeume\/lock\.haustuer$/);
  await page.mouse.up();

  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto('/start');
  const cells = await page.evaluate(() => [...new Set([...document.querySelectorAll('.kachel')].map((k) => Math.round(k.getBoundingClientRect().width)))]);
  expect(cells, 'one width for every tile').toHaveLength(1);
});

// owner 2026-11-27 („Nicht schön“, on a 412 px phone): the tag page stacks its
// blocks — the one action as the primary button over the whole width, the
// automations as rows with a small Lösen, each way to another a card with its
// field over the whole width and its button under it. The picture is kept.
test('the tag page stacks its blocks on a phone', async ({ page }, info) => {
  await page.goto('/tag/homes-b0e70e000001');
  const box = async (sel) => page.locator(sel).first().boundingBox();
  const vw = page.viewportSize().width;
  const knopf = await box('form.tag-haupt button');
  expect(knopf.width, 'Auslösen over the whole width').toBeGreaterThan(vw - 60);
  const sel = await box('#tag-automation');
  const verbinden = await box('form:has(#tag-automation) button');
  expect(sel.width, 'the select over the whole width').toBeGreaterThan(vw - 60);
  expect(verbinden.y, 'Verbinden under the select').toBeGreaterThan(sel.y + sel.height - 1);
  expect(verbinden.width).toBeGreaterThan(vw - 60);
  const feld = await box('#tag-neu');
  const weiter = await box('form:has(#tag-neu) button');
  expect(feld.width).toBeGreaterThan(vw - 60);
  expect(weiter.y, 'Weitergeben under the field').toBeGreaterThan(feld.y + feld.height - 1);
  await expect(page.locator('#tag-automation option').first()).toHaveText('Automation wählen …');
  const loesen = await box('li.tu button');
  expect(loesen.width, 'Lösen small on its row').toBeLessThan(vw / 2);
  expect(knopf.y, 'Auslösen before the automations').toBeLessThan((await box('section.karte')).y);
  await bild(page, info, 'tag-seite.png', { fullPage: true });
});

// ADR 0004 §5, §8: a tag's own page. Its button acts in place as the signed-in
// person; another person's link shows its sentence, then waits for an admin
// (fetched again), who answers from Für dich; the page then says what came of it.
test('a tag page acts in place, and a link waits for an admin', async ({ page, context }, info) => {
  await page.goto('/tag/homes-b0e70e000001');
  await expect(page.getByRole('heading', { name: 'Bürotür' })).toBeVisible();
  await mark(page);
  await page.getByRole('button', { name: 'Auslösen' }).click();
  await expect(page.getByRole('status')).toContainText('Bürotür: ‚Flurlicht‘ ausgeführt');
  expect(await stays(page)).toBe(true);

  await context.addCookies([{ name: 'wer', value: 'ben', url: info.project.use.baseURL }]);
  await page.goto('/tag/homes-b0e70e000001');
  await page.getByLabel('Mit einer Automation verbinden').selectOption({ label: 'Gute Nacht' });
  await page.getByRole('button', { name: 'Verbinden', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'So wird es' })).toBeVisible();
  await expect(page.getByText('Ein Admin gibt das frei')).toBeVisible();
  await page.getByRole('button', { name: 'Ja, verbinden' }).click();
  await expect(page.getByRole('status')).toContainText('Wartet auf Freigabe: Ben möchte ‚Bürotür‘ mit ‚Gute Nacht‘ verbinden.');
  const waiting = page.url();

  await context.clearCookies();
  await page.goto('/fuer-dich'); // what waits for an admin's yes
  const wunsch = page.locator('article[data-fuer-dich]', { hasText: 'Ben möchte ‚Bürotür‘ mit ‚Gute Nacht‘ verbinden.' });
  await wunsch.getByRole('link', { name: 'Beantworten' }).click(); // the card's one tap
  await expect(page.getByRole('heading', { name: 'Freigabe' })).toBeVisible();
  await page.getByRole('button', { name: 'Freigeben' }).click();
  await expect(page.getByRole('status')).toContainText('Verbunden: ‚Bürotür‘ startet jetzt ‚Gute Nacht‘.');

  await context.addCookies([{ name: 'wer', value: 'ben', url: info.project.use.baseURL }]);
  await page.goto(waiting);
  await expect(page.getByRole('status').first()).toContainText('Verbunden');
  await context.clearCookies();
});

test('a player pauses in place', async ({ page }) => {
  await page.goto('/raeume');
  await mark(page);
  await page.getByRole('button', { name: 'Pause' }).first().click();
  await expect(page.getByRole('button', { name: 'Weiter' }).first()).toBeVisible();
  expect(await stays(page)).toBe(true);
});

test('a note is written and changed', async ({ page }) => {
  await page.goto('/notizen');
  await expect(page.getByText('Merk dir').first()).toBeHidden(); // the explanation is folded at the end
  await expect(page.getByRole('searchbox')).toBeVisible();
  await page.locator('summary', { hasText: 'Neue Notiz' }).click();
  await page.getByLabel('Titel').fill('Wasserzähler');
  await page.getByLabel('Text', { exact: true }).fill('Nummer 1234');
  await mark(page);
  await page.getByRole('button', { name: 'Anlegen' }).click();
  await expect(page.getByRole('status')).toContainText('Notiz angelegt.');
  await expect(page).toHaveURL(/\/notizen\/wasserzaehler\.md\?gesagt=angelegt/);
  expect(await stays(page)).toBe(true);

  await page.getByRole('link', { name: 'Bearbeiten' }).click();
  const field = page.locator('textarea[name=text]');
  await field.fill('# Wasserzähler\n\nNummer 1234, im Keller links');
  await page.getByRole('button', { name: 'Speichern' }).click();
  await expect(page.getByRole('status')).toContainText('Gespeichert.');
  await expect(page.getByText('im Keller links')).toBeVisible();
});

test('a note gets a kind and tags and is found by its tag', async ({ page }) => {
  await page.goto('/notizen');
  await page.locator('summary', { hasText: 'Neue Notiz' }).click();
  await page.getByLabel('Titel').fill('Lasagne');
  await page.getByLabel('Text', { exact: true }).fill('Nudeln, Tomaten');
  await page.getByLabel('Art', { exact: true }).selectOption('rezept');
  await page.getByLabel('#kochen').check();
  await page.getByLabel('Weitere Tags, mit Komma getrennt').fill('italienisch');
  await page.getByRole('button', { name: 'Anlegen' }).click();
  await expect(page.getByRole('status')).toContainText('Notiz angelegt.');
  await expect(page.locator('.kopf')).toContainText('Rezept');
  await page.locator('.kopf a', { hasText: '#italienisch' }).click();
  await expect(page).toHaveURL(/tag=italienisch/);
  await expect(page.getByRole('link', { name: 'Lasagne' })).toBeVisible();
  await expect(page.getByRole('link', { name: 'Einkaufsliste' })).toHaveCount(0);
});

test('a recipe link becomes a recipe note', async ({ page, baseURL }) => {
  await page.goto('/notizen');
  await page.getByLabel('Link zu einem Rezept, einer Rezension, einer Reise …').fill(baseURL + '/demo/rezept');
  await page.getByLabel('Dazu, wenn du magst').fill('#herbst');
  await page.getByRole('button', { name: 'Merken' }).click();
  await expect(page.getByRole('status')).toContainText('Gemerkt.');
  await expect(page).toHaveURL(/kuerbissuppe\.md/);
  await expect(page.locator('.kopf')).toContainText('Rezept');
  await expect(page.getByText('1 l Gemüsebrühe')).toBeVisible();
  await expect(page.locator('.kopf a', { hasText: '#herbst' })).toBeVisible();
});

test('a podcast is subscribed by its link and can be ended', async ({ page, baseURL }) => {
  await page.goto('/podcasts');
  await page.getByLabel('Link zum Podcast').fill(baseURL + '/demo/feed.xml');
  await page.getByRole('button', { name: 'Abonnieren' }).click();
  await expect(page.getByRole('status')).toContainText('Abonniert: „Demo-Podcast“');
  await expect(page.locator('#k-meine')).toBeVisible();
  // the Mehr audit (owner 2026-11-04): with a subscription the newest episodes first, subscribing last
  await expect(page.locator('#karte-neueste-folgen')).toBeVisible();
  expect(await above(page, '#karte-neueste-folgen', '#k-meine')).toBe(true);
  expect(await above(page, '#k-meine', '#k-abo')).toBe(true);
  page.once('dialog', (d) => d.accept());
  await page.getByRole('button', { name: 'Abo beenden' }).click();
  await expect(page.getByRole('status')).toContainText('Abo beendet');
});

// above says a's top is above b's on the page.
async function above(page, a, b) {
  const [ya, yb] = [await page.locator(a).first().boundingBox(), await page.locator(b).first().boundingBox()];
  return ya.y < yb.y;
}

// The Mehr audit (owner 2026-11-04): filing is the first and biggest thing on Dokumente; the title
// asks once a file is chosen; the mail is one quiet line below.
// homes#362 (owner 2026-11-12): Daten sichern is one page with Meine Daten — its old address lands
// there; below the sources the way to the keys, then what never goes and the phone change, folded.
test('Daten sichern is on Meine Daten, the phone change folded', async ({ page }) => {
  await page.goto('/daten-sichern');
  await expect(page).toHaveURL(/\/meine-daten$/);
  await expect(page.locator('h1')).toHaveText('Meine Daten');
  expect(await above(page, 'li.quelle', 'p.schluessel')).toBe(true);
  for (const d of await page.locator('details.wechsel').all()) await expect(d).not.toHaveAttribute('open', '');
  expect(await above(page, 'p.schluessel', 'details.wechsel')).toBe(true);
});

// Owner 2026-12-22, „nur noch eine Stelle“ (ADR 0010): „Wenn du mal Zeit hast“ is open (2026-12-24) and has no
// number; each row one button to where it is done.
test('Für dich: what has time is there at once, each row one tap away', async ({ page, request }, info) => {
  await request.get('/demo/aufgaben');
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/aufgaben'); // the old address
  await expect(page).toHaveURL(/\/fuer-dich$/);
  const zeit = page.locator('section.zeit');
  const rows = zeit.locator('li[data-zeit]');
  await expect(rows.first()).toBeVisible();
  expect(await rows.locator('visible=true').count()).toBeGreaterThan(3);
  const key = zeit.locator('li', { hasText: 'Dokumenten-Mails: Passwort des Postfachs' });
  await expect(key.getByRole('link', { name: 'Schlüssel eintragen' })).toHaveAttribute('href', /schluessel\?name=DOKUMENTE_MAIL_PASSWORD_ANNA&zurueck=https%3A%2F%2Fhomes\.example%2Ffuer-dich$/);
  await expect(zeit.locator('li', { hasText: 'Im Archiv: 2 Fragen offen' }).locator('a.haupt')).toHaveAttribute('href', 'https://archiv.example/tresor');
  await expect(zeit.getByRole('link', { name: 'https://laib.example/hilfe/waechter' })).toBeVisible();
  await expect(zeit.locator('[data-anzahl]')).toHaveCount(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  await bild(page, info, 'fuer-dich-zeit.png', { fullPage: true });
});

// „Später“: one tap, four weeks; the button says it works, the page stays, open, and the row lies under
// „Weggelegt“ until „Zurückholen“. Laib not answering is said on the page and the button works again.
test('a thing is put off in place, brought back, and a failure is said', async ({ page, request }, info) => {
  await request.get('/demo/aufgaben');
  await request.get('/demo/laib?ms=600');
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/fuer-dich');
  await mark(page);
  const row = page.locator('#aufgabe-8');
  await expect(row.locator('a.haupt')).toHaveAttribute('href', '/willkommen');
  await row.getByRole('button', { name: 'Später' }).click();
  await expect(row.getByRole('button', { name: 'Stellt zurück …' })).toBeDisabled();
  await expect(page.locator('.gesagt')).toHaveText('Kommt in vier Wochen wieder.');
  await expect(page.locator('#aufgabe-8')).toHaveCount(0);
  expect(await stays(page)).toBe(true);
  await page.locator('details.weggelegt > summary').click();
  await bild(page, info, 'fuer-dich-weggelegt.png', { fullPage: true });
  await page.locator('details.weggelegt').getByRole('button', { name: 'Zurückholen' }).first().click();
  await expect(page.locator('.gesagt')).toHaveText('Wieder da.');
  await request.get('/demo/laib?fehler=1');
  await row.getByRole('button', { name: 'Später' }).click();
  await expect(page.locator('#homes-hinweis')).toContainText('Laib antwortet gerade nicht');
  await expect(row.getByRole('button', { name: 'Später' })).toBeEnabled();
  await request.get('/demo/laib?ms=0');
  await request.get('/demo/aufgaben');
});

// Meine Daten (homes#342) on a phone: one line per source with its dot and its threshold under it, what
// came first, the sources not set up below with their way in; nothing wider than the screen.
test('Meine Daten: one line per source, the ways in below', async ({ page }, info) => {
  await page.goto('/meine-daten');
  const da = page.locator('section:has(h2:text-is("Was ankommt"))');
  for (const q of ['Signal', 'WhatsApp', 'Anrufe', 'Kontakte', 'E-Mail', 'Standort']) await expect(da.locator('li.quelle', { hasText: q })).toHaveCount(1);
  await expect(da.locator('li.quelle', { hasText: 'E-Mail' })).toContainText('zuletzt heute');
  await expect(da.locator('li.quelle', { hasText: 'Signal' }).locator('.schwelle')).toHaveText('still nach 2 Tagen');
  const wege = page.locator('section:has(h2:text-is("So kommt mehr dazu"))');
  await expect(wege.locator('li.quelle', { hasText: 'Facebook und LinkedIn' })).toContainText('Ins Archiv');
  await expect(wege).toContainText('anna+doc@example.org');
  expect(await above(page, 'section:has(h2:text-is("Was ankommt"))', 'section:has(h2:text-is("So kommt mehr dazu"))')).toBe(true);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  await bild(page, info, 'meine-daten.png', { fullPage: true });
});

// Netzlaufwerk once the password is set: the addresses first, the state in a line, the change folded.
test('Netzlaufwerk leads with the addresses once set up', async ({ page, request }) => {
  await request.get('/demo/samba?gesetzt=1');
  await page.goto('/netzlaufwerk');
  expect(await above(page, 'text=So verbindest du dich', '.zustand')).toBe(true);
  await expect(page.locator('.zustand')).toContainText('Passwort seit');
  await expect(page.getByRole('button', { name: 'Kopieren' })).toHaveCount(3);
  await expect(page.locator('details.aendern', { hasText: 'Passwort ändern' })).not.toHaveAttribute('open', '');
  await expect(page.locator('section:has(h2:text-is("Was du dort findest")) li')).toHaveCount(3);
});

// laib DATA.md gap 6 (owner 2026-11-10): a scan Dokumente could not give anyone is seen by no one; an admin
// says whose it is, seeing only the sender, the date and the pages. The tap answers at once and the page says what comes next.
test('Wem gehört dieser Scan: an admin gives it to a person', async ({ page }, info) => {
  await page.goto('/dokumente/zuordnen');
  await expect(page.locator('h1')).toHaveText('Wem gehört dieser Scan?');
  await expect(page.locator('section.karte h2')).toHaveText('Von Praxis Dr. Muster');
  await expect(page.getByRole('button', { name: 'Haushalt (die ganze Familie)' })).toBeVisible();
  await bild(page, info, 'dokumente-zuordnen.png', { fullPage: true });
  await page.getByRole('button', { name: 'Ben' }).click();
  await expect(page.locator('.gut')).toContainText('Gemerkt. Dokumente gibt es beim nächsten Durchgang weiter');
  await expect(page.locator('.zustand')).toContainText('Geht an Ben');
});

// Owner 2026-11-04 (no link to Paperless on the web): the archive's way in leads, with its LAN-only line.
test('Dokumente leads with Paperless, then filing, the title after a file', async ({ page }, info) => {
  await page.goto('/dokumente');
  await expect(page.locator('a.vorne', { hasText: 'In Paperless öffnen' })).toHaveAttribute('href', /^https:\/\/paperless\.example\//);
  expect(await above(page, 'a.vorne', '.zustand')).toBe(true);
  await expect(page.locator('.zustand').first()).toContainText('Nur zu Hause im WLAN');
  const big = page.locator('label.vorne', { hasText: 'Foto machen oder Datei ablegen' });
  await expect(big).toBeVisible();
  expect(await above(page, 'a.vorne', 'label.vorne')).toBe(true);
  await bild(page, info, 'dokumente.png', { fullPage: true });
  expect(await above(page, 'label.vorne', 'text=Oder per Mail an')).toBe(true);
  await expect(page.getByLabel('Titel (wenn du magst)')).toBeHidden();
  await page.locator('input[type=file]').setInputFiles({ name: 'brief.pdf', mimeType: 'application/pdf', buffer: Buffer.from('%PDF-1.4') });
  await expect(page.getByLabel('Titel (wenn du magst)')).toBeVisible();
  await expect(page.locator('.gewaehlt')).toHaveText('brief.pdf');
});

// owner 2026-12-06: there is no Mehr and no bar; every page leads back to Start, whose tiles, Hören and the gear lead to every area.
test('there is no Mehr; a page leads back to Start, Start leads to every area', async ({ page }) => {
  expect((await page.goto('/mehr')).status()).toBe(404);
  await page.goto('/raeume');
  await expect(page.locator('nav.tabs')).toHaveCount(0);
  await page.getByRole('navigation', { name: 'Start' }).getByRole('link', { name: 'Start' }).click();
  await expect(page).toHaveURL(/\/start$/);
  const tiles = page.getByRole('region', { name: 'Alles auf einen Blick' });
  await tiles.getByRole('link', { name: /^Notizen/ }).click();
  await expect(page).toHaveURL(/\/notizen$/);
});

test('a film goes on the wish list from Sehen, one the box has does not', async ({ page }) => {
  await page.goto('/gesehen');
  await expect(page.getByText('Dark')).toBeVisible();
  const title = 'Arrival ' + Date.now();
  await page.getByLabel('Titel').fill(title);
  await page.getByRole('button', { name: 'Auf die Wunschliste' }).click();
  await expect(page.getByRole('status')).toContainText('Auf der Wunschliste „Filme & Bücher“: „' + title + '“');
  await expect(page.getByText(title + ' (Film)')).toBeVisible();
  await page.getByLabel('Titel').fill('Dune');
  await page.getByRole('button', { name: 'Auf die Wunschliste' }).click();
  await expect(page.getByRole('status')).toContainText('Hast du schon gesehen');
});

test('a line ticked on one phone is ticked on the other at once', async ({ page }) => {
  const other = await page.context().newPage();
  other.on('pageerror', (e) => errors.push(String(e)));
  await page.goto('/einkauf');
  await other.goto('/einkauf');
  await mark(other);
  const item = 'Hafermilch ' + Date.now();
  await page.getByLabel('Was fehlt?').fill(item);
  await page.getByRole('button', { name: 'Dazu' }).click();
  await expect(page.getByRole('status')).toContainText('1 Zeile neu auf der Liste');
  await expect(other.getByRole('switch', { name: item }), 'pushed to the other phone').toBeVisible({ timeout: 5_000 });
  const mine = page.getByRole('switch', { name: item });
  await mine.click();
  await expect(page.getByRole('switch', { name: item })).toHaveAttribute('aria-checked', 'true');
  await expect(other.getByRole('switch', { name: item })).toHaveAttribute('aria-checked', 'true', { timeout: 5_000 });
  expect(await stays(other), 'the other page swapped in place').toBe(true);
  page.once('dialog', (d) => d.accept());
  await page.getByRole('button', { name: 'Abgehakte entfernen' }).click();
  await expect(page.getByRole('status')).toContainText('entfernt');
  await expect(other.getByRole('switch', { name: item })).toHaveCount(0, { timeout: 5_000 });
  await other.close();
});

test('a recipe goes on the list for more portions, without what one has', async ({ page }) => {
  await page.goto('/notizen/rezepte/lasagne.md');
  await page.getByRole('link', { name: 'Auf die Einkaufsliste' }).click();
  await expect(page.getByLabel('Für')).toHaveValue('4');
  await page.getByLabel('Für').fill('8');
  await page.getByRole('button', { name: 'Zutaten zeigen' }).click();
  await expect(page.getByText('1 kg Hackfleisch')).toBeVisible();
  await page.getByLabel('2 Dosen Tomaten').uncheck();
  await page.getByRole('button', { name: 'Auf die Liste' }).click();
  await expect(page).toHaveURL(/\/einkauf$/);
  await expect(page.getByRole('status')).toContainText('auf der Liste');
  await expect(page.getByRole('switch', { name: '500 g Lasagneplatten' })).toBeVisible();
  await expect(page.getByRole('switch', { name: 'Dosen Tomaten' })).toHaveCount(0);
});

test("a list of one's own is made, switched to, and deleted", async ({ page }) => {
  await page.goto('/einkauf');
  await page.locator('summary', { hasText: 'Listen verwalten' }).click();
  const name = 'Nur ich ' + Date.now();
  await page.getByLabel('Neue Liste').fill(name);
  await page.getByLabel('Nur für mich').check();
  await page.getByRole('button', { name: 'Anlegen' }).click();
  await expect(page.getByRole('heading', { level: 1 })).toHaveText(name);
  await expect(page.getByRole('status')).toContainText('angelegt');
  await expect(page.getByRole('navigation', { name: 'Listen' }).getByRole('link', { name: name })).toHaveAttribute('aria-current', 'page');
  await page.getByLabel('Was fehlt?').fill('Geheimnis');
  await page.getByRole('button', { name: 'Dazu' }).click();
  await expect(page.getByRole('switch', { name: 'Geheimnis' })).toBeVisible();
  await page.getByRole('navigation', { name: 'Listen' }).getByRole('link', { name: 'Einkauf' }).click();
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Einkauf');
  await expect(page.getByRole('switch', { name: 'Geheimnis' })).toHaveCount(0);
  await page.getByRole('navigation', { name: 'Listen' }).getByRole('link', { name: name }).click();
  await page.locator('summary', { hasText: 'Listen verwalten' }).click();
  page.once('dialog', (d) => d.accept());
  await page.getByRole('button', { name: 'Diese Liste löschen' }).click();
  await expect(page.getByRole('status')).toContainText('gelöscht');
  await expect(page.getByRole('link', { name: name })).toHaveCount(0);
});

// Musik verwalten (owner 2026-11-04: „nur Dateien darstellen, aber nichts Komplexes“): how music
// gets in, one list of the files under it, a failed one with its actions on its row; Platten
// by whether one's Discogs is connected; with nothing uploaded only Hinzufügen and nothing refreshes.
test('Musik is how music gets in, its files, and the records by Discogs', async ({ page, request }, info) => {
  await request.get('/demo/musik?leer=0');
  await page.goto('/musik');
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Musik');
  await expect(page.getByRole('heading', { level: 2 })).toHaveText(['Hinzufügen', 'Platten']);
  const rows = page.locator('.musik-liste li');
  await expect(rows).toHaveText([/Sommerplatte.zip\s*wird einsortiert/, /kassette-1994.rar\s*nicht übernommen · .*: RAR/, /Erfundenes Album.zip\s*fertig: 2 Alben, 24 Titel/]);
  await expect(rows.nth(1).getByRole('button')).toHaveText(['Noch einmal einsortieren', 'Löschen']);
  await expect(page.locator('.musik-platten')).toContainText('Platte erfassen');
  await expect(page.locator('p.ruhig').last()).toContainText('Discogs: verbunden mit');
  await bild(page, info, 'musik-demo.png', { fullPage: true });
  await request.get('/demo/musik?leer=1&discogs=0');
  // the page shows Laib's last answer at once; the next one is read behind it
  await expect(async () => { await page.reload(); await expect(rows).toHaveCount(0, { timeout: 500 }); }).toPass({ timeout: 25_000 });
  await expect(page.locator('[data-auffrischen]')).toHaveCount(0);
  await expect(page.locator('.musik-platten a')).toHaveText([/Wunschliste · \d+/, 'Mit Discogs verbinden']);
  await bild(page, info, 'musik-leer.png', { fullPage: true });
  await request.get('/demo/musik?leer=0');
});

// owner 2026-10-26: after the photo the page stood still at „1 Foto(s)
// bereit“; it goes on by itself and ends with a sentence (here: this
// demo has no model to read photos, and no barcode was found)
test('a record photo is searched without a second tap', async ({ page }) => {
  await page.goto('/platte');
  await mark(page);
  const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==', 'base64');
  await page.setInputFiles('#platte-fotos', [{ name: 'rueckseite.png', mimeType: 'image/png', buffer: png }]);
  await expect(page.locator('#platte-gewaehlt')).toContainText('1 Foto(s) bereit');
  await expect(page.locator('#homes-hinweis')).toContainText('Homes hat nichts, wonach es suchen kann', { timeout: 15_000 });
  expect(await stays(page)).toBe(true);
});

// owner 2026-10-27 (a screenshot): on a wide screen the content stood at the left edge; it is centred
test('on a wide screen the content is centred', async ({ page }) => {
  await page.setViewportSize({ width: 1800, height: 900 });
  await page.goto('/start');
  const m = await page.evaluate(() => {
    const cards = [...document.querySelectorAll('body > .karte, body > section, body > h1')].map((e) => e.getBoundingClientRect()).filter((r) => r.width > 0);
    const left = Math.min(...cards.map((r) => r.left)), right = Math.max(...cards.map((r) => r.right));
    return { links: left, rechts: window.innerWidth - right };
  });
  expect(Math.abs(m.links - m.rechts), JSON.stringify(m)).toBeLessThan(60);
});

// haus#172: the forms on Box → Telefone had no action, so the script posted to /null; a phone is added and removed
test('a phone access is made and removed on Box → Telefone', async ({ page, request }) => {
  page.on('dialog', (d) => d.accept());
  await page.goto('/box/geraete');
  await mark(page);
  await page.fill('input[name=name]', 'Pixel von Test');
  await page.getByRole('button', { name: 'Anlegen' }).click();
  await expect(page.locator('h2', { hasText: 'Zugang für Pixel von Test' })).toBeVisible();
  expect(await stays(page)).toBe(true);
  const row = page.locator('tr', { hasText: 'Pixel von Test' });
  await expect(row).toHaveCount(0); // no phone yet: the QR code's one-time code waits for it (ADR 0011 §4)
  const code = (await page.locator('code').textContent()).split('&code=')[1];
  expect((await request.post('/napi/koppeln', { data: { code } })).status()).toBe(200);
  await page.goto('/box/geraete');
  await mark(page);
  await expect(row).toBeVisible();
  await row.getByRole('button', { name: 'Entfernen' }).click();
  await expect(page.locator('tr', { hasText: 'Pixel von Test' })).toHaveCount(0);
  expect(await stays(page)).toBe(true);
});

// owner 2026-11-28: a spam request is refused in place, its sender folded under
// „Abgelehnt: 1“ with when and by whom, and let in again from there.
test('a spam request is refused and its sender let in again on Zugangsanfragen', async ({ page, request }, info) => {
  await request.get('/demo/zugang');
  await page.goto('/zugang');
  await mark(page);
  const spam = page.locator('li', { hasText: 'Robertcox' });
  await spam.getByRole('button', { name: 'Ablehnen' }).click();
  await expect(page.getByRole('status')).toHaveText('Abgelehnt. Neue Anfragen von diesem Absender kommen nicht mehr an; er erfährt davon nichts.');
  await expect(page.locator('li', { hasText: 'Robertcox' })).toHaveCount(0);
  await expect(page.locator('li', { hasText: 'Oma Hilde' })).toBeVisible();
  const fold = page.locator('#abgelehnt');
  await expect(fold.locator('summary')).toHaveText('Abgelehnt: 1');
  await fold.locator('summary').click();
  await expect(fold.locator('li', { hasText: 'aveyekoha655@gmail.com' })).toContainText('von anna');
  await bild(page, info, 'zugang-abgelehnt.png', { fullPage: true });
  await fold.getByRole('button', { name: 'Wieder zulassen' }).click();
  await expect(page.getByRole('status')).toHaveText('Wieder zugelassen. Neue Anfragen von diesem Absender kommen wieder an.');
  await expect(page.locator('#abgelehnt')).toHaveCount(0);
  expect(await stays(page)).toBe(true);
  await request.get('/demo/zugang');
});

// haus#176: the connection drops while a form is sent: the page says so and sends nothing twice
test('a dropped connection is said, not sent again', async ({ page }) => {
  await page.goto('/einkauf');
  let posts = 0;
  await page.route('**/einkauf', (r) => { if (r.request().method() === 'POST') { posts++; return r.abort('internetdisconnected'); } return r.continue(); });
  await page.fill('input[name=was]', 'Milch');
  await page.locator('input[name=was]').press('Enter');
  await expect(page.locator('#homes-hinweis')).toContainText('Homes ist gerade nicht erreichbar');
  expect(posts).toBe(1);
  await page.locator('#homes-hinweis .zu').click();
  await expect(page.locator('#homes-hinweis')).not.toHaveClass(/zeigt/);
});

test('a form in a card stacks its fields on a phone', async ({ page }) => {
  await page.goto('/kalender/verwalten');
  await page.locator('summary', { hasText: 'Neuen Kalender anlegen' }).click();
  const name = page.locator('form.eingabe input[name=name]').last();
  const box = await name.boundingBox();
  expect(box.width, 'the name field has room').toBeGreaterThan(250);
});

// owner 2026-11-04: a module's setup is a task; „Ist eingerichtet“ says it
// runs, the block then keeps its steps without the tick, in place, and it
// is gone from „Für dich“
test('ticking a setup by hand takes it off Für dich', async ({ page }) => {
  await page.goto('/einrichten/filme');
  await mark(page);
  const block = page.locator('#einrichten-filme');
  await expect(block).toContainText('Lade die App „Jellyfin“ aufs Handy.');
  await page.route('**/einrichten/filme', async (r) => { await new Promise((res) => setTimeout(res, 400)); await r.continue(); });
  await block.getByRole('button', { name: 'Ist eingerichtet' }).click();
  await expect(block.getByRole('button')).toHaveText('Hakt ab …');
  await expect(block.getByRole('button')).toHaveCount(0);
  await expect(block).toContainText('https://media.example');
  expect(await stays(page), 'ticked in place').toBe(true);
  await page.goto('/fuer-dich');
  await expect(page.locator('body')).not.toContainText('Filme und Musik auf dem Handy einrichten');
});

// owner 2026-10-30: the wake word the speaker reports, and „Okay Nabu“ Laib selects (2026-12-04)
// owner 2026-12-23: Start's row „Für dich“ is there only while something waits, and comes after the page;
// the Box's red and yellow stand on its row behind the gear.
test("Start's Für dich row fills itself after the page", async ({ page, request }) => {
  await request.get('/demo/laib?ms=1500');
  await page.goto('/start');
  await mark(page);
  const zeile = page.locator('a.aufgaben-zeile[href="/fuer-dich"]');
  await expect(zeile).toHaveCount(0);
  await expect(zeile.locator('.naechste')).toContainText('1 Freigabe · 1 Auftrag fragt dich · 1 Auftrag kommt nicht weiter', { timeout: 10_000 });
  await expect(zeile.locator('.zahl')).toHaveClass(/dringend/);
  await expect(page.locator('[data-nachladen]')).toHaveCount(0);
  await expect(page.getByRole('link', { name: 'Einstellungen' })).toHaveClass(/warn/); // the box wants a look
  expect(await stays(page), 'filled in place').toBe(true);
  await page.getByRole('link', { name: 'Einstellungen' }).click();
  await expect(page).toHaveURL(/\/einstellungen$/);
  await expect(page.getByRole('link', { name: /^Box/ }).locator('small')).toHaveText(/^1 rot · \d gelb$/);
  await request.get('/demo/laib?ms=0');
});

test("Start's Für dich row never says nothing waits when Laib does not answer", async ({ page, request }) => {
  await request.get('/demo/laib?fehler=1');
  await page.goto('/start');
  const zeile = page.locator('a.aufgaben-zeile[href="/fuer-dich"]');
  await expect(zeile).toBeVisible();
  await expect(page.locator('[data-nachladen]')).toHaveCount(0);
  await expect(zeile).not.toContainText('Freigabe');
  await expect(zeile).not.toContainText('nichts');
  await expect(page.getByText(/500|Fehler/i)).toHaveCount(0);
  await request.get('/demo/laib?ms=0&fehler=0');
});

test('Aktivierungswort shows the wake word the speaker listens for', async ({ page }) => {
  await page.goto('/aktivierungswort');
  const card = page.locator('section[aria-labelledby=karte-aktivierungswort]');
  await expect(card).toContainText('„Hey Jarvis“');
  await expect(card).toContainText('Lautsprecher „Voice PE“ · Küche');
  await expect(card).toContainText('„Okay Nabu“ kann der Lautsprecher schon, Laib wählt es für ihn aus. Bis dahin hört er auf „Hey Jarvis“.');
});

// Standortverlauf once connected (owner 2026-11-04: „Ab dem Moment der
// Koppelung ist es aber das wichtigste“): the timeline first and big, the
// state, the step only while no point has come, Trennen last and quiet.
test('Standortverlauf, connected, leads with the timeline and ends with a quiet Trennen', async ({ page, request }, info) => {
  const y = async (sel) => (await page.locator(sel).boundingBox()).y;
  await request.get('/demo/standort?punkte=0');
  await page.goto('/standort');
  const open = page.getByRole('link', { name: 'Zeitleiste öffnen' });
  await expect(open).toHaveAttribute('href', 'https://reitti.example');
  expect((await open.boundingBox()).height).toBeGreaterThanOrEqual(48);
  await expect(page.locator('.zustand')).toContainText('Verbunden seit');
  await expect(page.locator('.schritt')).toContainText('die Aufzeichnung ein');
  await expect(page.locator('form.leise-weg')).toHaveAttribute('data-frage', /Reitti/);
  expect(await y('.vorne')).toBeLessThan(await y('.zustand'));
  expect(await y('.zustand')).toBeLessThan(await y('.schritt'));
  expect(await y('.schritt')).toBeLessThan(await y('form.leise-weg'));
  await bild(page, info, 'standort-verbunden-ohne-punkte.png', { fullPage: true });

  await request.get('/demo/standort?punkte=1');
  await page.reload();
  await expect(page.locator('.zustand')).toContainText(/Verbunden · zuletzt aufgezeichnet (heute|gestern) \d\d:\d\d/);
  await expect(page.locator('.schritt')).toHaveCount(0);
  expect(await y('.vorne')).toBeLessThan(await y('.zustand'));
  expect(await y('.zustand')).toBeLessThan(await y('form.leise-weg'));
  await bild(page, info, 'standort-verbunden.png', { fullPage: true });
});

// Every page, every field, on a phone (owner 2026-10-24: "werden alle
// Felder geprüft?"): with every fold open, the page is no wider than the
// screen, a field to type in has room, a button is big enough for a
// finger, and no text runs out of its box.
const PAGES = ['/start', '/raeume', '/raeume/light.kueche', '/energie', '/energie?zeitraum=jahr', '/kalender', '/kalender/verwalten', '/kontakte', '/kontakte?fehlt=1', '/kontakte/h2', '/kontakte/h3', '/kontakte/privat', '/kontakte/privat/k0', '/kontakte/dieselbe',
  '/notizen', '/notizen?tag=kochen', '/notizen/einkaufsliste.md', '/notizen/markdown.md', '/notizen/einkaufsliste.md?bearbeiten=1', '/sprechen', '/musik', '/platte', '/discogs', '/aktivierungswort', '/fuer-dich', '/dokumente', '/dokumente/zuordnen', '/dokumente/suche?q=strom', '/dokumente/suche?nur=versicherungen', '/willkommen', '/einrichten/fotos', '/box/geraete', '/pair-device', '/podcasts', '/gesehen', '/standort',
  '/meine-daten', '/netzlaufwerk', '/box', '/box/haushalt', '/box/personen', '/box/module', '/adresse',
  '/einkauf', '/einkauf?liste=liste-baumarkt', '/einkauf?liste=liste-musik', '/einkauf/rezepte', '/einkauf/rezepte?n=rezepte%2Flasagne.md', '/notizen/rezepte/lasagne.md', '/tag/homes-b0e70e000001', '/rezepte', '/zugang', '/familie', '/familie/person?k=haushalt%2Fh2', '/familie/person?neu=Uroma+Erna', '/kontakte/wer-ist-wer'];
for (const path of PAGES) {
  test(`layout of ${path}`, async ({ page }) => {
    await page.goto(path);
    await page.evaluate(() => document.querySelectorAll('details').forEach((d) => { d.open = true; }));
    const problems = await page.evaluate(() => {
      const out = [];
      const vw = document.documentElement.clientWidth;
      if (document.documentElement.scrollWidth > vw + 1) out.push(`page ${document.documentElement.scrollWidth}px wide on a ${vw}px screen`);
      const seen = (el) => { const r = el.getBoundingClientRect(); const cs = getComputedStyle(el);
        return r.width > 0 && r.height > 0 && cs.visibility !== 'hidden' && cs.display !== 'none'; };
      const what = (el) => (el.getAttribute('aria-label') || el.name || el.textContent || el.tagName).trim().slice(0, 40);
      for (const el of document.querySelectorAll('input, select, textarea')) {
        if (!seen(el) || ['hidden', 'checkbox', 'radio', 'range', 'file', 'submit'].includes(el.type)) continue;
        const r = el.getBoundingClientRect();
        if (r.width < 120) out.push(`field "${what(el)}" only ${Math.round(r.width)}px wide`);
        if (r.right > vw + 1) out.push(`field "${what(el)}" runs off the screen`);
      }
      for (const el of document.querySelectorAll('button, .knopf, nav a, summary')) {
        if (!seen(el)) continue;
        const r = el.getBoundingClientRect();
        if (r.height < 40) out.push(`"${what(el)}" only ${Math.round(r.height)}px high`);
        if (r.right > vw + 1) out.push(`"${what(el)}" runs off the screen`); // Box's tabs fit too (owner 2026-11-06)
      }
      for (const el of document.querySelectorAll('p, li, h1, h2, label, td, th, .k')) {
        if (!seen(el)) continue;
        if (el.scrollWidth > el.clientWidth + 2 && getComputedStyle(el).overflowX === 'visible') out.push(`text overflows: "${what(el)}"`);
      }
      return out;
    });
    expect(problems, `${path} on a phone`).toEqual([]);
    // haus#176: every POST form names where it goes and says it runs (or is a switch)
    const forms = await page.evaluate(() => [...document.querySelectorAll('form')].filter((f) => (f.getAttribute('method') || '').toLowerCase() === 'post')
      .map((f) => ({ a: f.getAttribute('action'), ok: f.hasAttribute('data-ganz') || [...f.querySelectorAll('button:not([type=button])')].every((b) => b.hasAttribute('data-laeuft') || b.getAttribute('role') === 'switch'), html: f.outerHTML.slice(0, 120) }))
      .filter((f) => !f.a || !f.ok));
    expect(forms, `${path}: POST forms without an action or a running label`).toEqual([]);
  });
}

// owner 2026-11-06: Box's tabs (the Aufgaben tab went to „Für dich“; Auslastung went to
// Laib's own page, laib ADR 0035, owner 2026-12-06) fit a 411 px phone without scrolling sideways; the Übersicht says
// only what needs the admin, red before yellow, and links to Laib's page for the load, the Operator, the morning
// report and the journal; Haushalt is a list of rows with their state, each opening its page.
test('Box: the tabs fit a phone, the Übersicht says what needs me, Haushalt lists its rows', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/box');
  const tabs = page.locator('nav.parts a');
  await expect(tabs).toHaveText(['Übersicht', 'Haushalt']);
  const nav = await page.locator('nav.parts').evaluate((n) => ({ sw: n.scrollWidth, cw: n.clientWidth }));
  expect(nav.sw, 'the tabs do not scroll sideways').toBeLessThanOrEqual(nav.cw);
  for (const t of await tabs.all()) {
    const b = await t.boundingBox();
    expect(b.x + b.width, 'each tab on the screen').toBeLessThanOrEqual(411);
  }
  const stand = page.locator('#box-stand');
  await expect(stand).toContainText('Machine-Learning-Container startet nicht');
  await expect(stand).toContainText('Nachrichten über Signal kommen vielleicht nicht an.');
  await expect(stand).toContainText('Für dich: 1 Freigabe');
  await expect(stand).not.toContainText('kein Wächter');
  await expect(stand).not.toContainText('Alles in Ordnung');
  const text = await stand.innerText();
  expect(text.indexOf('Immich'), 'red first').toBeLessThan(text.indexOf('Paperless'));
  await expect(stand.getByRole('link', { name: /auf der Laib-Seite/ })).toBeVisible();
  await expect(page.locator('details#operator')).toHaveCount(0);
  await bild(page, info, 'box-uebersicht-411.png', { fullPage: true });

  await tabs.filter({ hasText: 'Haushalt' }).click();
  await expect(page).toHaveURL(/\/box\/haushalt$/);
  const rows = page.locator('#box-haushalt li');
  await expect(rows.filter({ hasText: 'Personen' })).toContainText('1 Einladung offen');
  await expect(rows.filter({ hasText: 'Telefone' })).toContainText(/Telefone? gekoppelt/);
  await expect(rows.filter({ hasText: 'Adresse' })).toContainText('Adresse gesetzt');
  await expect(rows.filter({ hasText: 'Module' })).toContainText('Modulen an');
  await bild(page, info, 'box-haushalt-411.png', { fullPage: true });
  await rows.filter({ hasText: 'Personen' }).locator('a').click();
  await expect(page).toHaveURL(/\/box\/personen$/);
  await expect(page.locator('nav.parts a[aria-current=page]')).toHaveText('Haushalt');
});

// owner 2026-11-05 („Web zeigt, Handy bearbeitet“): the household's address book, by name;
// typing filters at once, the number is a tap of its own, the row opens the contact.
// owner 2026-11-08: the area's segments at the top of every Kontakte page, the search and the
// one action above the list, the path back on a contact, its links right under its name
test('Kontakte lists the address book, the search filters while typing, a row opens the contact', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/kontakte');
  const rows = page.locator('.kontakte li');
  await expect(rows).toHaveCount(9);
  const segmente = page.locator('nav.parts a');
  await expect(segmente).toHaveText(['Haushalt', 'Meine', 'Familie']); // owner 2026-11-08: no lists of questions or answers; Familie since ADR 0005 §2
  await expect(segmente.first()).toHaveAttribute('aria-current', 'page');
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  expect((await page.getByRole('searchbox').boundingBox()).y).toBeLessThan((await rows.first().boundingBox()).y);
  await expect(page.getByRole('button', { name: 'Suchen' })).toHaveCount(0); // it filters while typing
  // each row: its share icon (anna is an admin), and what waits about it as a count
  await expect(rows.getByRole('button', { name: /^Daten von .* prüfen lassen$/ })).toHaveCount(9);
  await expect(rows.filter({ hasText: 'Oma Hilde' }).locator('.anzahl')).toBeVisible();
  await expect(page.getByText('Neue Kontakte und Änderungen machst du auf dem Handy')).toBeHidden();
  await page.getByText('Wie das funktioniert').click();
  await expect(page.getByText('Neue Kontakte und Änderungen machst du auf dem Handy')).toBeVisible();
  await expect(page.locator('a.ruf', { hasText: '0711 556677' })).toHaveAttribute('href', 'tel:0711556677');
  await bild(page, info, 'kontakte-411.png', { fullPage: true });
  const suche = page.getByRole('searchbox', { name: 'Name, Nummer, E-Mail' });
  await suche.fill('müller');
  await expect(page.locator('.kontakte li:visible')).toHaveCount(1);
  await suche.fill('0711 9');
  await expect(page.locator('.kontakte li:visible')).toHaveText(/Kita Sonnenschein/);
  await suche.fill('niemand');
  await expect(page.locator('.kontakte li:visible')).toHaveCount(0);
  await expect(page.getByText('Nichts gefunden für „niemand“')).toBeVisible();
  await suche.fill('');
  await expect(rows).toHaveCount(9);
  await page.getByRole('link', { name: 'Oma Hilde' }).click();
  await expect(page).toHaveURL(/\/kontakte\/h6$/);
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Oma Hilde');
  await expect(page.locator('nav.pfad')).toHaveText('Kontakte › Oma Hilde');
  await expect(page.locator('nav.parts a[aria-current]')).toHaveText('Haushalt');
  const oben = page.locator('.oben a, .oben button');
  await expect(oben.first()).toBeVisible();
  await expect(page.locator('section.fehlt').getByRole('button', { name: 'Oma selbst fragen' })).toBeVisible(); // what it lacks, at the top (owner 2026-11-28)
  await expect(page.getByRole('heading', { name: 'Dieselbe Person?' })).toBeVisible(); // its questions on it, under its fields
  expect((await oben.last().boundingBox()).y).toBeLessThan((await page.locator('.karte').first().boundingBox()).y); // its links before its fields
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'kontakt-411.png', { fullPage: true });
  await page.locator('nav.pfad').getByRole('link', { name: 'Kontakte' }).click();
  await expect(page).toHaveURL(/\/kontakte$/);
  await page.goto('/kalender');
  await expect(page.getByText('Neue Termine und Änderungen machst du auf dem Handy')).toBeVisible();
});

// owner 2026-11-28 („Kontakte fragen auffindbar“): a contact that lacks what the link asks for says so at
// the top of its page with „<Vorname> selbst fragen“; a complete one keeps its button; Kontakte's chip
// „Unvollständig (n)“ lists those alone, each with „Fragen“ and what it lacks. The button's states: running,
// refused in words, Homes not reached (as a timeout ends), done (the share sheet with the message)
test('Kontakte fragen: what lacks on top, Unvollständig on Kontakte, every state of Fragen', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.addInitScript(() => { navigator.share = (d) => { window.geteilt = d.text; return Promise.resolve(); }; });
  await page.goto('/kontakte/h0'); // Anna: all there
  await expect(page.locator('section.fehlt')).toHaveCount(0);
  await expect(page.locator('.oben').getByRole('button', { name: 'Daten prüfen lassen' })).toBeVisible();
  await page.goto('/kontakte/h2');
  const karte = page.locator('section.fehlt');
  await expect(karte.locator('p')).toHaveText('Bei Clara fehlt noch: Mobilnummer.');
  await expect(page.getByRole('button', { name: 'Daten prüfen lassen' })).toHaveCount(0);
  expect((await karte.boundingBox()).y).toBeLessThan((await page.locator('.karte').first().boundingBox()).y);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'kontakt-fehlt-411.png', { fullPage: true });

  await page.goto('/kontakte');
  const chip = page.locator('ul.chips a', { hasText: /^Unvollständig \(\d+\)$/ });
  await expect(chip).toHaveText('Unvollständig (7)');
  await chip.click();
  await expect(page).toHaveURL(/\/kontakte\?fehlt=1$/);
  await expect(chip).toHaveAttribute('aria-current', 'page');
  const rows = page.locator('.kontakte li');
  await expect(rows).toHaveCount(7);
  await expect(rows.filter({ hasText: 'Anna Beispiel' })).toHaveCount(0);
  const clara = rows.filter({ hasText: 'Clara Beispiel' });
  await expect(clara.locator('.fehlt-zeile')).toHaveText('Mobilnummer');
  await expect(rows.filter({ hasText: 'Oma Hilde' }).locator('.fehlt-zeile')).toHaveText('E-Mail · Adresse · Geburtstag');
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'kontakte-unvollstaendig-411.png', { fullPage: true });
  const fragen = clara.getByRole('button', { name: 'Clara selbst fragen' });
  await expect(fragen).toHaveText('Fragen');

  // running, then refused: the sentence under the button, the button back
  let los;
  const halt = new Promise((r) => { los = r; });
  await page.route('**/kontakte/pruefen', async (route) => { await halt; await route.fulfill({ status: 503, contentType: 'text/plain; charset=utf-8', body: 'Der Link ließ sich nicht erstellen. Versuch es gleich noch einmal.' }); });
  await fragen.click();
  await expect(clara.getByRole('button')).toHaveText('Erstellt den Link …');
  await expect(clara.getByRole('button')).toBeDisabled();
  los();
  await expect(clara.getByRole('alert')).toHaveText('Der Link ließ sich nicht erstellen. Versuch es gleich noch einmal.');
  await expect(fragen).toBeEnabled();
  // Homes not reached (as when the 30 s run out): said in words
  await page.unroute('**/kontakte/pruefen');
  await page.route('**/kontakte/pruefen', (route) => route.abort());
  await fragen.click();
  await expect(clara.getByRole('alert')).toHaveText('Homes ist gerade nicht erreichbar. Versuch es gleich noch einmal.');
  // done: the share sheet with the message and the link, the page where it was
  await page.unroute('**/kontakte/pruefen');
  await fragen.click();
  await page.waitForFunction(() => window.geteilt);
  expect(await page.evaluate(() => window.geteilt)).toMatch(/^Hallo Clara, .*http:\/\/127\.0\.0\.1:8652\/[A-Za-z0-9_-]{43}$/);
  await expect(page).toHaveURL(/\/kontakte\?fehlt=1$/);
  await expect(fragen).toBeEnabled();

  // a family member: neither the chip nor the card
  await page.context().addCookies([{ name: 'wer', value: 'ben', url: info.project.use.baseURL }]);
  await page.goto('/kontakte');
  await expect(page.locator('ul.chips a', { hasText: 'Unvollständig' })).toHaveCount(0);
  await page.goto('/kontakte/h2');
  await expect(page.locator('section.fehlt')).toHaveCount(0);
  await page.context().clearCookies();
});

// owner 2026-11-11 (ADR 0002): the contact net lives in the person's archive; Kontakte and a contact's
// page carry one link to it, and the old page is gone
test('Dein Netzwerk im Archiv: one link on Kontakte and on a contact, no net page in Homes', async ({ page }) => {
  await page.setViewportSize({ width: 411, height: 900 });
  for (const pfad of ['/kontakte', '/kontakte/h1']) {
    await page.goto(pfad);
    const link = page.getByRole('link', { name: 'Dein Netzwerk im Archiv ›' });
    await expect(link).toHaveCount(1);
    await expect(link).toHaveAttribute('href', 'https://archiv.example/tresor?tab=nahe');
    await expect(page.getByText('Wer steht wem nahe')).toHaveCount(0);
    await expect(page.getByRole('heading', { name: 'Steht nahe' })).toHaveCount(0);
  }
});

// owner 2026-11-29 (decision 6; ADR 0005): a contact's relations on its page are only shown, the
// other and the word the phone books carry, with no choice and no link into the archive
test('Beziehungen: a contact shows its relations, without a choice', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/kontakte/h1');
  await expect(page.getByRole('heading', { name: 'Beziehungen', exact: true })).toBeVisible();
  const zeile = page.locator('ul.bzeile li', { hasText: 'Anna Beispiel' });
  await expect(zeile).toHaveCount(1);
  await expect(page.locator('ul.bzeile select')).toHaveCount(0);
  await expect(page.locator('a[href*="/tresor/umfeld"]')).toHaveCount(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await zeile.scrollIntoViewIfNeeded();
  await bild(page, info, 'kontakt-beziehungen-411.png', { fullPage: true });
});

// owner 2026-11-10 (ADR 0002): the public form no longer shows how the household recorded the
// contact's relations — the key owner's link has no „Beziehungen“ either
test('Kontakt prüfen lassen: the form shows no relations', async ({ page, browser }) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.addInitScript(() => { navigator.share = (d) => { window.geteilt = d.text; return Promise.resolve(); }; });
  await page.goto('/kontakte/h2');
  await page.getByRole('button', { name: 'Clara selbst fragen' }).click();
  await page.waitForFunction(() => window.geteilt);
  const link = (await page.evaluate(() => window.geteilt)).match(/http:\/\/127\.0\.0\.1:8652\/[A-Za-z0-9_-]{43}/)[0];
  const ctx = await browser.newContext({ viewport: { width: 411, height: 900 }, colorScheme: 'light' });
  const kontakt = await ctx.newPage();
  kontakt.on('pageerror', (e) => errors.push(String(e)));
  await kontakt.goto(link);
  await expect(kontakt.getByRole('button', { name: 'Änderungen senden' })).toBeVisible();
  await expect(kontakt.locator('legend', { hasText: 'Beziehungen' })).toHaveCount(0);
  await expect(kontakt.getByText('Anna Beispiel')).toHaveCount(0);
  await ctx.close();
});

// owner 2026-11-10 (ADR 0002, „Gruppen“): a contact's groups as chips; an admin adds one from the
// names used (or a new one) and takes one away, said on the page; Kontakte lists a group's contacts
test('Gruppen: a contact joins and leaves a group, Kontakte picks by group', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/kontakte/h1');
  const chips = page.locator('form ul.chips');
  await expect(chips.getByRole('link', { name: 'Stammtisch', exact: true })).toBeVisible();
  await page.getByLabel('Zu Gruppe hinzufügen').fill('Chor');
  await page.getByRole('button', { name: 'Hinzufügen', exact: true }).click();
  await expect(page.getByText('Hinzugefügt: „Chor“.')).toBeVisible();
  await expect(chips.getByRole('link', { name: 'Chor', exact: true })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'kontakt-gruppen-411.png', { fullPage: true });
  await page.getByRole('button', { name: 'Aus „Stammtisch“ entfernen' }).click();
  await expect(page.getByText('Aus „Stammtisch“ entfernt.')).toBeVisible();
  await expect(chips.getByRole('link', { name: 'Stammtisch', exact: true })).toHaveCount(0);
  await page.goto('/kontakte?gruppe=Chor');
  await expect(page.getByRole('link', { name: 'Chor', exact: true })).toHaveAttribute('aria-current', 'page');
  await expect(page.getByRole('link', { name: /^Oma Hilde/ })).toBeVisible();
  await expect(page.getByRole('link', { name: /^Anna Beispiel/ })).toHaveCount(0);
});

// owner 2026-11-06: Immich's people are no longer offered as contacts; every contact is a person in
// Immich. owner 2026-11-08: each of the own Handy-Kontakte has its page, with Fotos to its person
test('Meine Kontakte: the own Handy-Kontakte, each with its page and its person in Immich', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/kontakte');
  await expect(page.getByText('In Immich, aber noch kein Haushalts-Kontakt')).toHaveCount(0);
  await page.locator('nav.parts').getByRole('link', { name: 'Meine', exact: true }).click();
  await expect(page).toHaveURL(/\/kontakte\/privat$/);
  await expect(page.locator('nav.pfad')).toHaveText('Kontakte › Meine');
  await expect(page.locator('.kontakte li')).toHaveCount(8); // with the owner's two rows of Namen aufräumen (2026-11-30)
  await bild(page, info, 'meine-kontakte-411.png', { fullPage: true });
  await page.getByRole('link', { name: /^Opa Karl/ }).click();
  await expect(page).toHaveURL(/\/kontakte\/privat\/k1$/);
  await expect(page.locator('nav.pfad')).toHaveText('Kontakte › Meine › Opa Karl');
  await expect(page.locator('.oben').getByRole('link', { name: 'Fotos in Immich' })).toHaveAttribute('href', 'https://photos.example/people/p-karl');
  await expect(page.locator('section.fehlt').getByRole('button', { name: 'Opa selbst fragen' })).toBeVisible(); // his own: what lacks, and asking
});

// owner 2026-11-08 („alles auf dem Kontakt, damit weniger Listen“): „Dieselbe Person?“ — faces Immich
// holds close — is asked on the contact whose person it is; Nein is said there and the pair is gone
test('Dieselbe Person? on the contact takes a Nein', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/kontakte/privat/k0');
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Oma Hilde');
  await expect(page.getByRole('heading', { name: 'Dieselbe Person?' })).toHaveCount(1);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  const paare = page.locator('section.paar:not(.frage):not(.wer)');
  const n = await paare.count();
  expect(n).toBe(1); // only the closest face per person (owner 2026-11-09)
  await expect(paare.first()).toContainText('Oma Hilde');
  await expect(paare.first()).toContainText('ohne Namen');
  // 412 in Immich, one of them Tante Ruth's contact picture Homes uploaded: not the family's (homes#352)
  await expect(paare.first()).toContainText('411 Fotos');
  // owner 2026-11-11: under each face three more from other photos, each opening its photo; the
  // unnamed one's face in Immich is only a shadow, so one cut from a photo is shown big instead
  const klein = paare.first().locator('.weitere a');
  await expect(klein).toHaveCount(5);
  for (const a of await klein.all()) {
    await expect(a).toHaveAttribute('href', /^https:\/\/photos\.example\/photos\/paar-\d$/);
    const b = await a.boundingBox();
    expect(b.x + b.width, 'each small face on the screen').toBeLessThanOrEqual(411);
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'dieselbe-411.png', { fullPage: true });
  await paare.last().getByRole('button', { name: 'Nein' }).click();
  await expect(page.getByText('Gemerkt: Nach diesen beiden fragt Homes nicht wieder.')).toBeVisible();
  await expect(page).toHaveURL(/\/kontakte\/privat\/k0$/);
  await expect(paare).toHaveCount(n - 1);
  // owner 2026-11-11: after the Nein, the unnamed face to name right there
  await expect(page.getByRole('heading', { name: 'Wer ist das dann?' })).toBeVisible();
  const dann = page.locator('section.paar.wer').first();
  await expect(dann).toContainText('ohne Namen');
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'dieselbe-nein-411.png', { fullPage: true });
  await dann.getByRole('textbox', { name: 'Name' }).fill('Tante Erika');
  await dann.getByRole('button', { name: 'Speichern' }).click();
  await expect(page.getByText('Gespeichert: Das Gesicht heißt in Immich jetzt Tante Erika.')).toBeVisible();
  await expect(page).toHaveURL(/\/kontakte\/privat\/k0$/);
  await expect(page.getByRole('heading', { name: 'Wer ist das dann?' })).toHaveCount(0);
  // the task's address asks every question right there, no click-through (owner 2026-11-09), one at a
  // time (owner 2026-11-11, „rigoros einfach“): one card under one heading, which of how many, the next
  await page.goto('/kontakte/dieselbe');
  await expect(page).toHaveURL(/\/kontakte\/dieselbe$/);
  await expect(page.locator('section.paar')).toHaveCount(1);
  await expect(page.locator('h1, h2')).toHaveText([/^(Dieselbe Person\?|Ist das …\?)$/]);
  await expect(page.getByText(/^Frage 1 von \d+/)).toBeVisible();
  await bild(page, info, 'eine-frage-411.png', { fullPage: true });
  // owner 2026-11-11: one tap first — every „Dieselbe Person?“ and „Ist das …?“ before „Wer ist das?“ (typing)
  const anzahl = Number((await page.getByText(/^Frage 1 von \d+/).textContent()).match(/von (\d+)/)[1]);
  const fragen = [];
  for (let i = 0; i < anzahl; i++) {
    await expect(page.getByText(new RegExp(`^Frage ${i + 1} von ${anzahl}`))).toBeVisible();
    await expect(page.locator('section.paar')).toHaveCount(1);
    fragen.push(await page.locator('h1').textContent());
    await page.getByRole('link', { name: 'Nächste Frage' }).click();
  }
  const erstesTippen = fragen.indexOf('Wer ist das?');
  expect(erstesTippen, fragen.join(' · ')).toBeGreaterThan(0);
  expect(fragen.slice(erstesTippen).every((h) => h === 'Wer ist das?'), fragen.join(' · ')).toBe(true);
  await expect(page).toHaveURL(/\/kontakte\/dieselbe\?ab=0$/);
  await page.getByRole('link', { name: 'Alle zeigen' }).click();
  await expect(page).toHaveURL(/\/kontakte\/dieselbe\?alle=1$/);
  // „Wer ist das?“ (owner 2026-11-09): unnamed faces to name, below the one-tap questions, each its field and two buttons
  const wer = page.locator('section.paar.wer');
  expect(await wer.count()).toBeGreaterThan(0);
  await expect(wer.first().getByRole('textbox', { name: 'Name' })).toBeVisible();
  await expect(wer.first().getByRole('button', { name: 'Kenne ich nicht' })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'wer-ist-das-411.png', { fullPage: true });
  const offen = page.locator('section.paar:not(.frage):not(.wer)');
  const vorher = await offen.count();
  expect(vorher).toBeGreaterThan(0);
  await offen.first().getByRole('button', { name: 'Nein' }).click();
  await expect(page).toHaveURL(/\/kontakte\/dieselbe/);
  await expect(page.locator('section.paar').first()).toBeVisible();
});

// owner 2026-11-14 (a toy's face asked as a person): „Kein Mensch“ hides the face at once, says so with
// Rückgängig beside it and the next question follows; Rückgängig asks again
test('Kein Mensch: a face hidden at once, Rückgängig brings it back', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/kontakte/dieselbe?alle=1');
  const wer = page.locator('section.paar.wer');
  const id = await wer.first().locator('input[name=wer]').first().getAttribute('value');
  await wer.first().getByRole('button', { name: 'Kein Mensch' }).click();
  const status = page.getByRole('status');
  await expect(status).toContainText('Ausgeblendet.');
  await expect(page.locator(`section.paar.wer input[name=wer][value="${id}"]`)).toHaveCount(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'kein-mensch-411.png', { fullPage: true });
  await status.getByRole('button', { name: 'Rückgängig' }).click();
  await expect(page.getByRole('status')).toContainText('Wieder da');
  await expect(page.locator(`section.paar.wer input[name=wer][value="${id}"]`).first()).toBeAttached();
});

// owner 2026-11-11 (Android Chrome, 411 px): a name field's datalist showed nothing while typing; the field
// shows the matching names as rows under it instead, a tap fills it (as archiv#41), a group field the same
test('Namensvorschläge: typing shows the matching names as rows, a tap fills the field', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/kontakte/dieselbe?alle=1');
  const feld = page.locator('section.paar.wer').first().getByRole('textbox', { name: 'Name' });
  await expect(feld).not.toHaveAttribute('list', /./); // the browser's own popup cannot cover the rows
  await feld.pressSequentially('hil');
  const zeilen = page.locator('section.paar.wer').first().locator('ul.vorschlaege');
  await expect(zeilen.getByRole('button')).toHaveText(['Oma Hilde']);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'namen-vorschlaege-411.png', { fullPage: true });
  await zeilen.getByRole('button', { name: 'Oma Hilde' }).click();
  await expect(feld).toHaveValue('Oma Hilde');
  await expect(zeilen).toBeHidden();
  await feld.fill('');
  await feld.pressSequentially('ruth tante'); // every word, in any order
  await expect(zeilen.getByRole('button')).toHaveText(['Tante Ruth']);
  await feld.fill('');
  await feld.pressSequentially('baecker'); // ä as ae, and as a
  await expect(zeilen.getByRole('button')).toHaveText(['Bäckerei Müller']);
  await feld.fill('');
  await feld.pressSequentially('mull');
  await expect(zeilen.getByRole('button')).toHaveText(['Bäckerei Müller']);
  await page.goto('/kontakte/h1');
  const gruppe = page.getByLabel('Zu Gruppe hinzufügen');
  await gruppe.pressSequentially('kick');
  await page.locator('ul.vorschlaege').getByRole('button', { name: 'Kickermannschaft Renegades' }).click();
  await expect(gruppe).toHaveValue('Kickermannschaft Renegades');
});

// owner 2026-11-06: a contact's picture is a suggestion, never an answer — „Ist das …?“ shows it
// beside the person Immich gave its face, on the contact; Nein takes Homes' upload out at once
test('Ist das …? asks on the contact and takes a Nein', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/kontakte/privat');
  await expect(page.locator('.kontakte li', { hasText: 'Lena Schmidt' }).locator('.anzahl')).toBeVisible();
  await page.goto('/kontakte/privat/b0');
  const fragen = page.locator('section.frage');
  await expect(fragen).toHaveCount(1);
  await expect(fragen).toContainText('Ist das Lena Schmidt?');
  await expect(fragen).toContainText('Bild im Kontakt');
  await expect(fragen.getByRole('button', { name: 'Ja, das ist Lena Schmidt' })).toBeVisible();
  await bild(page, info, 'ist-das-411.png', { fullPage: true });
  await page.goto('/kontakte/privat/b1');
  await expect(fragen).toContainText('Oma Hilde');
  await fragen.getByRole('button', { name: 'Nein' }).click();
  await expect(page.getByText('Gemerkt: Homes hat das Bild aus Immich genommen und fragt nach dieser Person nicht wieder.')).toBeVisible();
  await expect(fragen).toHaveCount(0);
  await bild(page, info, 'ist-das-nein-411.png', { fullPage: true });
});

// Pictures of the main pages as a phone shows them, for a look at the
// run (the CI keeps them).
for (const path of ['/start', '/raeume', '/energie', '/notizen', '/musik', '/kalender/verwalten', '/kontakte']) {
  test(`picture of ${path}`, async ({ page }, info) => {
    await page.goto(path);
    await bild(page, info, path.slice(1) + '.png', { fullPage: true });
  });
}

// owner 2026-12-06 (Start „wie in der App“): Homes' mark, then Deine Geräte in the pinned order with
// who is home under it, Für dich as one line above while something waits, Alles auf einen Blick (at most
// twelve tiles, a line each); in the head the microphone and the gear, behind it what the box lacks and
// the account (owner 2026-12-23); no bar, no date, no Sprechen field, no Heute, no Im Haus.
test("Start is the app's start screen", async ({ page }) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/start');
  await page.waitForLoadState('networkidle');
  const blocks = await page.evaluate(() => [...document.querySelectorAll('section.karte h2, section h2#spuren')].map((h) => h.textContent));
  expect(blocks).toEqual(['Deine Geräte', 'Alles auf einen Blick']);
  const y = async (sel) => (await page.locator(sel).first().boundingBox()).y;
  expect(await y('a.aufgaben-zeile')).toBeLessThan(await y('#karte-deine-geraete'));
  expect(await y('#karte-deine-geraete')).toBeLessThan(await y('#karte-bereiche'));
  // Deine Geräte: as pinned, whatever is on (owner 2026-12-26)
  const names = await page.locator('section.geraete a.name').allTextContents();
  expect(names.indexOf('Bürolicht')).toBe(0);
  expect(names.indexOf('Küchenlicht')).toBeGreaterThan(0);
  const tiles = page.getByRole('region', { name: 'Alles auf einen Blick' });
  await expect(tiles.getByRole('link', { name: /^Energie/ })).toContainText(/Haus .* · heute .* kWh erzeugt/);
  // Sprechen listens in place (owner 2026-12-06): a button that keeps its link for a browser without script;
  // under it the first time's hint (e2e/sprechen.spec.js)
  const sprechen = page.locator('header.marke').getByRole('button', { name: /^Sprechen/ });
  await expect(sprechen).toHaveAttribute('href', '/sprechen');
  expect(await tiles.getByRole('listitem').count()).toBeLessThanOrEqual(12);
  await expect(tiles.getByRole('link', { name: /^Einkauf/ })).toHaveAttribute('href', '/einkauf');
  await expect(tiles.getByRole('link', { name: /^(Kalender|Fotos)/ })).toHaveCount(0); // owner 2026-12-24
  await expect(page.getByRole('textbox', { name: 'Sprechen' })).toHaveCount(0);
  for (const gone of ['Braucht dich', 'Heute', 'Im Haus', 'Alles in Ordnung']) await expect(page.getByRole('heading', { name: gone, exact: true })).toHaveCount(0);
  await expect(page.locator('.datum')).toHaveCount(0);
  await expect(page.locator('nav.tabs')).toHaveCount(0);
  await tiles.getByRole('link', { name: /^Hören/ }).click();
  for (const area of [/^Musik für dich/, /^Musik(?! für)/, /^Podcasts/]) await expect(page.getByRole('link', { name: area })).toBeVisible();
  await expect(page.getByText('Krabat')).toBeVisible(); // heard last; what is watched has its own tile (owner 2026-12-25)
  await page.goto('/einstellungen');
  await expect(page.getByRole('link', { name: /^Meine Daten/ })).toBeVisible();
  await expect(page.locator('p.konto').getByRole('link', { name: 'Abmelden' })).toHaveAttribute('href', '/abmelden');
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto('/start');
  const wide = await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth + 1);
  expect(wide, 'no sideways scroll at 1280 px').toBe(true);
});

// owner 2026-12-06: Im Haus' lights moved to Geräte, beside Läuft gerade: „Küchenlicht an · Aus“,
// switched in place.
test('Geräte says the lights that are on, and turns them off in place', async ({ page }) => {
  await page.goto('/raeume');
  await mark(page);
  const an = page.locator('section.lichter-an');
  await expect(an).toContainText(/Küchenlicht an|Lichter an/);
  await an.getByRole('button').click();
  await expect(page.locator('section.lichter-an')).toHaveCount(0, { timeout: 10_000 });
  expect(await stays(page)).toBe(true);
  // on again, as it was (the demo's house is shared): the line comes back
  await page.getByRole('switch', { name: 'Küchenlicht' }).click();
  await expect(page.locator('section.lichter-an')).toContainText('Küchenlicht an', { timeout: 10_000 });
});

// Start at 411 px (owner 2026-11-07, „Rigoros einfach“): the picture the owner compares before and after.
for (const path of ['start', 'hoeren-sehen', 'einstellungen']) {
  test(`picture of /${path} at 411 px`, async ({ page }, info) => {
    await page.setViewportSize({ width: 411, height: 900 });
    await page.goto('/' + path);
    await page.waitForLoadState('networkidle');
    await bild(page, info, `${path}-411.png`, { fullPage: true });
  });
}

// Energie in the widget's look (owner, 2026-11-03), for the owner to see
// before it merges: the Jahr span, and the page in the light.
test('picture of /energie in Jahr', async ({ page }, info) => {
  await page.goto('/energie?zeitraum=jahr');
  await bild(page, info, 'energie-jahr.png', { fullPage: true });
});
// The chosen hour (owner 2026-11-11: „was in der Stunde, die ich ausgewählt
// habe, auch verbraucht wurde“): the latest hour is chosen at first; a tap
// on the first bar says 0–1 Uhr at once, the arrow moves to the next hour,
// the device line follows; the scale's bottom is negative.
test('a tapped hour says what the house used in it', async ({ page }, info) => {
  await page.goto('/energie');
  const line = page.locator('.verlauf .stunde');
  await expect(line).toContainText(/\d+–\d+ Uhr: [\d,]+ kWh verbraucht/);
  await expect(page.locator('.verlauf g[aria-pressed=true]')).toHaveCount(1);
  const first = page.locator('.verlauf g[data-zeile]').first();
  await first.tap();
  await expect(line).toContainText(/^0–1 Uhr: [\d,]+ kWh verbraucht · .* aus dem Netz/);
  await expect(line.locator('.geraete')).toContainText(/Wärmepumpe [\d,]+ kWh/);
  await expect(first).toHaveAttribute('aria-pressed', 'true');
  await first.focus();
  await page.keyboard.press('ArrowRight');
  await expect(line).toContainText(/^1–2 Uhr:/);
  await expect(page.locator('.verlauf g[data-zeile]').nth(1)).toBeFocused();
  await expect(page.locator('.verlauf svg text', { hasText: /^−[\d,]*[1-9][\d,]* kWh$/ })).toHaveCount(1); // never „−0 kWh“
  await bild(page.locator('.verlauf').first(), info, 'energie-stunde.png');
});
// Every span (owner 2026-11-11: „Das sollte bei jedem stehen“): Woche
// names the day, Jahr the month; a tap on the first bar says its name.
test('a tapped day and month say what the house used', async ({ page }) => {
  const line = page.locator('.verlauf .stunde');
  await page.goto('/energie?zeitraum=woche');
  await expect(line).toContainText(/^\S+, \d+\. \S+: [\d,.]+ kWh verbraucht/);
  await expect(page.locator('.verlauf g[aria-pressed=true]')).toHaveCount(1);
  await expect(page.locator('.verlauf th', { hasText: 'Verbrauch' })).toHaveCount(1);
  await page.goto('/energie?zeitraum=jahr');
  await expect(line).toContainText(/^\S+ \d{4}: [\d,.]+ kWh verbraucht/);
  await expect(line.locator('.geraete')).toContainText(/Wärmepumpe [\d,.]+ kWh/);
  const first = page.locator('.verlauf g[data-zeile]').first();
  await first.tap();
  await expect(line).toContainText(/^Januar \d{4}: /);
  await expect(first).toHaveAttribute('aria-pressed', 'true');
});
test.describe('light', () => {
  test.use({ colorScheme: 'light' });
  test('picture of /energie in the light', async ({ page }, info) => {
    await page.goto('/energie');
    await bild(page, info, 'energie-hell.png', { fullPage: true });
  });
});

// ADR 0001 §10 (owner 2026-11-04: „Keine Funktion soll versteckt werden.“):
// Start ends with what this box lacks, quiet; „Hier anfordern“ answers at
// once and ends with the wish's state, which follows Laib.
test('what the box lacks is a quiet trace; a wish follows Laib', async ({ page, request }, info) => {
  await request.get('/demo/laib?ms=0&fehler=0');
  await page.goto('/einstellungen');
  const card = page.getByRole('region', { name: 'Gibt es hier noch nicht' });
  const standort = card.locator('#spur-standort');
  await expect(standort).toContainText('Standortverlauf');
  await expect(standort).toContainText('auf dieser Box nicht eingerichtet');
  // switched off on purpose (MODULE_AUS) is no trace at all (owner 2026-11-07, ADR 0001 §12)
  await expect(card.locator('#spur-netzlaufwerk')).toHaveCount(0);
  await expect(card.locator('#spur-geraete')).toHaveCount(0);
  // quiet: the trace's text is the muted colour, never the danger colour
  const color = await standort.evaluate((el) => getComputedStyle(el).color);
  const muted = await page.evaluate(() => { const d = document.createElement('span'); d.style.color = 'var(--muted)'; document.body.appendChild(d); const c = getComputedStyle(d).color; d.remove(); return c; });
  expect(color).toBe(muted);
  await card.scrollIntoViewIfNeeded();
  await bild(card, info, 'spuren-1-nicht-eingerichtet.png');

  await mark(page);
  const ask = standort.getByRole('button', { name: 'Standortverlauf: Hier anfordern' });
  await request.get('/demo/laib?ms=600&fehler=0'); // Laib takes a moment: the button says what runs
  await ask.click();
  await expect(standort.getByRole('button')).toHaveText('Wird angefordert …');
  await bild(standort, info, 'spuren-2-wird-angefordert.png');
  await expect(page.locator('#spur-standort')).toContainText('angefordert', { timeout: 10_000 });
  await expect(page.locator('#spur-standort').getByRole('button')).toHaveCount(0);
  expect(await stays(page), 'no reload').toBe(true);
  await bild(page.locator('#spur-standort'), info, 'spuren-3-angefordert.png');

  await request.get('/demo/laib?ms=0&fehler=0');
  await request.get('/demo/wunsch?modul=standort&stand=wartet');
  await page.goto('/einstellungen');
  await expect(page.locator('#spur-standort')).toContainText('wartet auf Freigabe');
  await bild(page.locator('#spur-standort'), info, 'spuren-4-wartet.png');

  await request.get('/demo/wunsch?modul=standort&stand=eingerichtet');
  await page.goto('/einstellungen');
  await expect(page.locator('#spur-standort')).toContainText('wird eingerichtet');
  await bild(page.locator('#spur-standort'), info, 'spuren-5-wird-eingerichtet.png');

  await request.get('/demo/wunsch?modul=standort&stand=abgelehnt');
  await page.goto('/einstellungen');
  await expect(page.locator('#spur-standort')).toContainText('abgelehnt');
  await expect(page.locator('#spur-standort').getByRole('button', { name: 'Standortverlauf: Hier anfordern' })).toBeVisible();
  await bild(page.getByRole('region', { name: 'Gibt es hier noch nicht' }), info, 'spuren-6-abgelehnt.png');
});

test('a wish Laib cannot take is said on the page, the trace stays', async ({ page, request }, info) => {
  await request.get('/demo/laib?ms=0&fehler=0');
  await request.get('/demo/wunsch?modul=standort&stand=abgelehnt'); // offered again, whatever ran before
  await page.goto('/einstellungen');
  await mark(page);
  const spur = page.locator('#spur-standort'); // its backend missing in the demo
  await expect(spur.getByRole('button')).toBeVisible();
  await request.get('/demo/laib?ms=0&fehler=1');
  await spur.getByRole('button').click();
  await expect(page.locator('#homes-hinweis')).toContainText('nicht aufschreiben');
  await expect(spur.getByRole('button')).toHaveText('Hier anfordern');
  expect(await stays(page)).toBe(true);
  await bild(page, info, 'spuren-7-fehler.png');
  await request.get('/demo/laib?ms=0&fehler=0');
});

// owner 2026-11-06 („Dokumente … von der Oberfläche suchbar“): the Dokumente page opens with one
// search field, the shortcuts, the Bereiche and the types; typing fetches the list into the page
// (no reload), a number's piece or an IBAN's finds its document, a tile opens its list in Homes.
// owner 2026-12-26: „das suchen überall gleich funktionieren“
for (const [seite, wort, treffer] of [['/notizen', 'lasag', 'Lasagne'], ['/rezepte', 'LASAG', 'Lasagne'], ['/dokumente', '104711', 'Stromrechnung Oktober'], ['/kontakte', 'MULLER', 'Bäckerei Müller']]) {
  test(`searching works the same on ${seite}`, async ({ page }) => {
    await page.goto(seite);
    await mark(page);
    const vorher = await page.locator('body').innerText();
    const feld = page.getByRole('searchbox');
    await expect(page.getByRole('button', { name: 'Suchen' })).toHaveCount(0);
    await feld.pressSequentially(wort);
    await expect(page.getByText(treffer).first()).toBeVisible();
    await feld.fill('gibtsnicht');
    await expect(page.getByText('Nichts gefunden für „gibtsnicht“')).toBeVisible();
    await feld.fill('');
    await expect.poll(() => page.locator('body').innerText()).toBe(vorher);
    expect(await stays(page), 'no reload').toBe(true);
  });
}

for (const scheme of ['dark', 'light']) {
  test.describe(`dokumente suche ${scheme}`, () => {
    test.use({ colorScheme: scheme });
    test(`Dokumente finden at 411 px, ${scheme}`, async ({ page }, info) => {
      await page.setViewportSize({ width: 411, height: 900 });
      await page.goto('/dokumente');
      const finden = page.getByRole('region', { name: 'Finden' });
      await expect(finden.locator('.bereiche a', { hasText: 'Haus' })).toContainText('3 Dokumente');
      await expect(finden.getByRole('link', { name: 'Versicherungen' })).toBeVisible();
      await expect(finden.getByRole('link', { name: /^Rechnung/ })).toBeVisible();
      await expect(finden.getByRole('link', { name: 'Für Anna' })).toBeVisible();
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
      await bild(page, info, `dokumente-finden-411-${scheme}.png`, { fullPage: true });
      await mark(page);
      const suche = finden.getByRole('searchbox', { name: 'Name, Nummer, Produkt' });
      await suche.fill('104711');
      await expect(page.locator('#treffer')).toContainText('Stromrechnung Oktober');
      await expect(page.locator('#treffer')).toContainText('Rechnung SW-2026-104711 · 84,50 €');
      expect(await stays(page), 'no reload').toBe(true);
      await bild(page, info, `dokumente-suche-nummer-411-${scheme}.png`, { fullPage: true });
      await suche.fill('3704 0044');
      await expect(page.locator('#treffer')).toContainText('Abschlag Strom 2027');
      await suche.fill('kfz123456');
      await expect(page.locator('#treffer')).toContainText('Kfz-Versicherung 2026');
      await suche.fill('gibtsnicht');
      await expect(page.locator('#treffer')).toContainText('Nichts gefunden für „gibtsnicht“');
      await suche.fill('');
      await expect(finden.locator('.bereiche a', { hasText: 'Haus' })).toBeVisible(); // the page is back
      expect(await stays(page), 'still no reload').toBe(true);
      await finden.locator('.bereiche a', { hasText: 'Haus' }).click();
      await expect(page).toHaveURL(/\/dokumente\/suche\?bereich=Haus$/);
      await expect(page.locator('h1')).toHaveText('Haus');
      await expect(page.locator('.karte li')).toHaveCount(3);
      await bild(page, info, `dokumente-bereich-411-${scheme}.png`, { fullPage: true });
      await page.goto('/dokumente/suche?nur=versicherungen');
      await expect(page.locator('.karte li', { hasText: 'Vollkasko' })).toContainText('HUK-Coburg · Vers.-Nr. KFZ 123 456 789 · kündbar bis 01.12.2026');
      await expect(page.locator('.karte li', { hasText: 'Privathaftpflicht' })).toContainText('kündbar bis 15.12.2026');
      await bild(page, info, `dokumente-versicherungen-411-${scheme}.png`, { fullPage: true });
      await page.goto('/dokumente/suche?nur=garantie');
      await expect(page.locator('.karte li')).toHaveText(/Waschmaschine WM 7 Pro.*Garantie bis 03\.06\.2027/);
      await bild(page, info, `dokumente-garantie-411-${scheme}.png`, { fullPage: true });
    });
  });
}

// owner 2026-11-07: Kontakt prüfen lassen — an admin makes the link from a house contact, the
// contact checks and corrects their own fields on a page without a login (its own host and
// listener, kontakt.<domain>), the link dies on the answer, and the review shows each field
// before → after with the checks; only what is ticked is written
// owner 2026-11-08: „nicht Link erstellen und dann teilen, sondern direkt Daten prüfen lassen“ — one tap
// makes the link and opens the phone's share sheet with the prepared message
test('Kontakt prüfen lassen: link, the public form, the review', async ({ page, browser }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.addInitScript(() => { navigator.share = (d) => { window.geteilt = d.text; return Promise.resolve(); }; });
  await page.goto('/kontakte/h6');
  await page.getByRole('button', { name: 'Oma selbst fragen' }).click();
  await page.waitForFunction(() => window.geteilt);
  const text = await page.evaluate(() => window.geteilt);
  expect(text).toContain('Hallo Oma,');
  const link = text.match(/http:\/\/127\.0\.0\.1:8652\/[A-Za-z0-9_-]{43}/)[0];
  await expect(page.getByRole('button', { name: 'Oma selbst fragen' })).toBeEnabled();
  await expect(page).toHaveURL(/\/kontakte\/h6$/);

  // the contact, without a login, in a browser of their own
  const ctx = await browser.newContext({ viewport: { width: 411, height: 900 }, colorScheme: 'light' });
  const kontakt = await ctx.newPage();
  kontakt.on('pageerror', (e) => errors.push(String(e)));
  await kontakt.goto(link);
  await expect(kontakt.getByRole('heading', { name: 'Stimmen deine Kontaktdaten?' })).toBeVisible();
  await expect(kontakt.locator('input[name=vorname]')).toHaveValue('Oma');
  await expect(kontakt.locator('input[name=nachname]')).toHaveValue('Hilde');
  await expect(kontakt.locator('input[name=tel]').first()).toHaveValue('0711 445566');
  await expect(kontakt.getByText('Anna Beispiel')).toHaveCount(0);
  // nothing wider than the phone: no field pushed off the right edge
  expect(await kontakt.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await expect(kontakt.locator('[data-liste=tel] .lesen .text').first()).toHaveText('0711 445566'); // the number whole, not „071“ (owner 2026-11-30: a list)
  await bild(kontakt, info, 'kontakt-formular-411.png', { fullPage: true });
  await kontakt.getByRole('button', { name: 'Neue Nummer' }).click();
  await feld(kontakt, 'tel').nth(1).fill('0171 2345678');
  await feld(kontakt, 'mail').first().fill('hilde@nowhere.example'); // no address yet: its row is open
  await kontakt.locator('input[name=adr-strasse]').first().fill('Lindenweg 3');
  await kontakt.locator('input[name=adr-plz]').first().fill('70173');
  await kontakt.locator('input[name=adr-ort]').first().fill('Stuttgart');
  await kontakt.locator('input[name=geb-tag]').fill('8');
  await kontakt.locator('select[name=geb-monat]').selectOption('3');
  await kontakt.locator('input[name=geb-jahr]').fill('1941');
  await kontakt.getByRole('button', { name: 'Änderungen senden' }).click();
  await expect(kontakt.getByRole('heading', { name: 'Danke!' })).toBeVisible();
  await bild(kontakt, info, 'kontakt-danke-411.png', { fullPage: true });
  await kontakt.goto(link);
  await expect(kontakt.getByRole('heading', { name: 'Link ungültig oder abgelaufen' })).toBeVisible();
  await ctx.close();

  // the review on the contact, from the task: before → after, the e-mail flagged and so not ticked
  await antwortPruefen(page);
  await expect(page).toHaveURL(/\/kontakte\/h6$/);
  await expect(page.getByRole('heading', { name: 'Antwort auf deinen Link' })).toBeVisible();
  const zeilen = page.locator('.aenderung');
  await expect(zeilen).toHaveCount(4);
  await expect(zeilen.filter({ hasText: 'hilde@nowhere.example' })).toContainText('gibt es nicht');
  await expect(zeilen.filter({ hasText: 'hilde@nowhere.example' }).locator('input')).not.toBeChecked();
  await expect(zeilen.filter({ hasText: '0171 2345678' }).locator('input')).toBeChecked();
  await bild(page, info, 'kontakt-antwort-411.png', { fullPage: true });
  await page.getByRole('button', { name: 'Ausgewählte übernehmen' }).click();
  await expect(page.getByText('3 Änderungen ins Adressbuch geschrieben')).toBeVisible();
  await expect(zeilen.filter({ hasText: 'hilde@nowhere.example' })).toContainText('nicht übernommen');
  await bild(page, info, 'kontakt-antwort-entschieden-411.png', { fullPage: true });
  await expect(page.locator('.karte').first()).toContainText('+49 171 2345678'); // the card as written (the household's form), on the same page
  await page.goto('/kontakte/h6');
  await expect(page.locator('body')).toContainText('+49 171 2345678');
  await expect(page.locator('body')).not.toContainText('nowhere.example');
});

// owner 2026-11-08: Kontakt prüfen lassen, the second round — every field's form in the browser with
// its German error beside it, street and house number apart (a card's „7 Gartenstraße“ read as
// Gartenstraße 7), the kinds and the main number, „entfernen“, the own photo (made a JPEG in the
// browser, again on the server) and a message; the review shows the removal unticked, the photo
// and the message; „Alle übernehmen“ leaves the removal and the note alone
test('Kontakt prüfen lassen: formats, address, removal, photo, message', async ({ page, browser }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  // a browser without a share sheet: the row's icon copies the message and says so
  await page.addInitScript(() => { Object.defineProperty(Navigator.prototype, 'share', { value: undefined, configurable: true }); });
  await page.context().grantPermissions(['clipboard-read', 'clipboard-write']);
  await page.goto('/kontakte');
  const knopf = page.locator('.kontakte li', { hasText: 'Ben Beispiel' }).getByRole('button', { name: 'Daten von Ben Beispiel prüfen lassen' });
  await knopf.click();
  await expect(knopf).toHaveText('Link kopiert');
  const link = (await page.evaluate(() => navigator.clipboard.readText())).match(/http:\/\/127\.0\.0\.1:8652\/[A-Za-z0-9_-]{43}/)[0];
  await bild(page, info, 'kontakte-kopiert-411.png', { fullPage: true });

  const ctx = await browser.newContext({ viewport: { width: 411, height: 900 }, colorScheme: 'light' });
  const k = await ctx.newPage();
  k.on('pageerror', (e) => errors.push(String(e)));
  k.on('console', (m) => { if (m.type() === 'error' || /pattern/i.test(m.text())) errors.push(m.text()); });
  await k.goto(link);
  await expect(k.locator('input[name=adr-strasse]').first()).toHaveValue('Gartenstraße');
  await expect(k.locator('input[name=adr-nr]').first()).toHaveValue('7');
  await expect(k.locator('select[name=geb-monat] option').nth(3)).toHaveText('März');
  // every pattern is one the browser compiles (v flag), and each says its German error
  const bad = await k.evaluate(() => [...document.querySelectorAll('[pattern]')].filter((e) => { try { new RegExp('^(?:' + e.pattern + ')$', 'v'); return !e.dataset.fehler; } catch (x) { return true; } }).map((e) => e.name));
  expect(bad).toEqual([]);
  expect(await k.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(k, info, 'kontakt-v2-leer-411.png', { fullPage: true });

  // wrong forms: the browser stops, each error in German beside its field
  // the rows first: a field's error said on leaving it moves the page under the next tap
  await k.getByRole('button', { name: 'Neue Nummer' }).click();
  await k.getByRole('button', { name: 'Neue E-Mail' }).click();
  await k.locator('[data-liste=adr] .wert').first().click();
  await k.getByRole('button', { name: 'Ändern', exact: true }).click(); // the name as it stands, its fields behind „Ändern“ (Namen-Entwurf 2026-11-30)
  await k.locator('input[name=vorname]').fill('Ben2');
  await feld(k, 'tel').nth(1).fill('0171 12x');
  await feld(k, 'mail').nth(1).fill('ben@');
  await k.locator('input[name=adr-plz]').first().fill('7017');
  await k.locator('input[name=adr-nr]').first().fill('x7');
  await k.locator('input[name=geb-jahr]').fill('85');
  await k.getByRole('button', { name: 'Änderungen senden' }).click();
  for (const t of ['Ein Name hat nur Buchstaben', 'So ist es keine Telefonnummer', 'So ist die E-Mail-Adresse nicht gültig', 'in Deutschland sind es fünf Ziffern', 'Eine Hausnummer beginnt mit einer Ziffer', 'Das Jahr mit vier Ziffern']) {
    await expect(k.locator('.fehler', { hasText: t })).toBeVisible();
  }
  await expect(k.getByRole('heading', { name: 'Danke!' })).toHaveCount(0);
  await bild(k, info, 'kontakt-v2-fehler-411.png', { fullPage: true });

  // right: the kinds, a new main number, the old one removed, the photo, a message
  await k.locator('input[name=vorname]').fill('Ben');
  await expect(k.locator('.fehler', { hasText: 'Ein Name hat nur Buchstaben' })).toBeHidden();
  await feld(k, 'tel').nth(1).fill('0711 2345678');
  await k.locator('select[name=tel-art]').nth(1).selectOption('geschaeftlich');
  const nummern = k.locator('[data-liste=tel] .eintrag');
  await nummern.nth(1).locator('.stern').click(); // ★, the main number (owner 2026-11-30)
  await expect(nummern.nth(1).locator('.stern')).toHaveAttribute('aria-pressed', 'true');
  // Löschen asks once, then greys the row and offers Rückgängig; undone and done again (owner 2026-11-08, 2026-11-30)
  const alt = nummern.first();
  await alt.locator('.wert').click();
  await alt.getByRole('button', { name: 'Löschen' }).click();
  await alt.getByRole('button', { name: 'Ja' }).click();
  await expect(k.locator('.eintrag.geloescht')).toHaveCount(1);
  await alt.getByRole('button', { name: 'Rückgängig' }).click();
  await expect(k.locator('.eintrag.geloescht')).toHaveCount(0);
  await alt.locator('.wert').click();
  await alt.getByRole('button', { name: 'Löschen' }).click();
  await alt.getByRole('button', { name: 'Ja' }).click();
  await expect(alt.getByRole('button', { name: 'Rückgängig' })).toBeVisible();
  await expect(k.locator('input[name=weg][value="tel.0"]')).toHaveCount(1);
  await feld(k, 'mail').nth(1).fill('ben@arbeit.example');
  await k.locator('select[name=mail-art]').nth(1).selectOption('geschaeftlich');
  await k.locator('input[name=adr-plz]').first().fill('70372');
  await k.locator('input[name=adr-nr]').first().fill('9');
  await k.locator('input[name=adr-ort]').first().fill('Stuttgart-Bad Cannstatt');
  await k.locator('input[name=geb-tag]').fill('24');
  await k.locator('select[name=geb-monat]').selectOption('12');
  await k.locator('input[name=geb-jahr]').fill('1985');
  const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAEUlEQVR4nGM4UWGDFTEMLQkAQfNfAVTFtrMAAAAASUVORK5CYII=', 'base64');
  await k.locator('input[name=foto]').setInputFiles({ name: 'ben.png', mimeType: 'image/png', buffer: png });
  await expect(k.locator('#foto-bild')).toBeVisible();
  await k.locator('textarea[name=nachricht]').fill('Wir sind umgezogen, die neue Nummer ist die vom Büro.');
  await bild(k, info, 'kontakt-v2-ausgefuellt-411.png', { fullPage: true });
  await k.getByRole('button', { name: 'Änderungen senden' }).click();
  await expect(k.getByRole('heading', { name: 'Danke!' })).toBeVisible();
  await ctx.close();

  await page.goto('/kontakte');
  await page.locator('.kontakte li', { hasText: 'Ben Beispiel' }).getByRole('link', { name: /^Ben Beispiel/ }).click();
  await expect(page).toHaveURL(/\/kontakte\/h1$/);
  const zeilen = page.locator('.aenderung');
  const weg = zeilen.filter({ hasText: '+49 160 9876543' });
  await expect(weg).toContainText('entfernen');
  await expect(weg.locator('input')).not.toBeChecked();
  await expect(zeilen.filter({ hasText: '0711 2345678 (geschäftlich, Haupt-Nummer)' }).locator('input')).toBeChecked();
  await expect(zeilen.filter({ hasText: 'Gartenstraße 9, 70372 Stuttgart-Bad Cannstatt' })).toBeVisible();
  await expect(zeilen.locator('img.foto')).toBeVisible();
  const notiz = zeilen.filter({ hasText: 'Wir sind umgezogen' });
  await expect(notiz.locator('input')).not.toBeChecked();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'kontakt-v2-antwort-411.png', { fullPage: true });
  await page.getByRole('button', { name: 'Alle übernehmen' }).click();
  await expect(page.getByText('ins Adressbuch geschrieben')).toBeVisible();
  await expect(weg).toContainText('nicht übernommen');
  await expect(notiz).toContainText('nicht übernommen');
  await bild(page, info, 'kontakt-v2-entschieden-411.png', { fullPage: true });
  await page.goto('/kontakte/h1');
  await expect(page.locator('body')).toContainText('+49 711 2345678');
  await expect(page.locator('body')).toContainText('Gartenstraße 9');
  await expect(page.locator('body')).toContainText('+49 160 9876543');
});

// owner 2026-11-30 („Man sollte immer die ganze E-Mail-Adresse sehen können … Ich mag B (Liste + Bearbeiten pro
// Zeile) … Da ist das Sternchen besser“): the contact's numbers, e-mail addresses and addresses are lists — each
// value whole, wrapping where it must, its kind beside it, ★ the main one at its left, set with one tap; a tap
// on a row opens it with Löschen (asked once) and Fertig; „+ Neu“ opens an empty row; what cannot be is said
test('Kontaktfelder als Liste: whole values, ★ the main one, a row opened, Löschen, + Neu', async ({ page, browser }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.addInitScript(() => { navigator.share = (d) => { window.geteilt = d.text; return Promise.resolve(); }; });
  await page.goto('/kontakte/h8');
  await page.getByRole('button', { name: /selbst fragen$/ }).first().click();
  await page.waitForFunction(() => window.geteilt);
  const link = (await page.evaluate(() => window.geteilt)).match(/http:\/\/127\.0\.0\.1:8652\/[A-Za-z0-9_-]{43}/)[0];

  const ctx = await browser.newContext({ viewport: { width: 411, height: 900 }, colorScheme: 'light' });
  const k = await ctx.newPage();
  k.on('pageerror', (e) => errors.push(String(e)));
  await k.goto(link);
  const mails = k.locator('fieldset[data-liste=mail]');
  const zeilen = mails.locator('.eintrag:visible');
  await expect(zeilen).toHaveCount(5);
  const lang = 'buchhaltung.nebenkosten@hausverwaltung-schmidt-stuttgart.example';
  const z = zeilen.filter({ hasText: lang });
  // the whole address: not cut, on two lines, inside the phone
  const text = z.locator('.text');
  await expect(text).toHaveText(lang);
  expect(await text.evaluate((e) => e.scrollWidth <= e.clientWidth)).toBe(true);
  const box = await text.boundingBox();
  expect(box.height, 'the long address wraps').toBeGreaterThan(36);
  expect(box.x + box.width).toBeLessThanOrEqual(411);
  await expect(z.locator('.art')).toHaveText('geschäftlich');
  // the kind on its own line under the value: a usual address keeps one line (coordinator 2026-11-30)
  const kurz = zeilen.filter({ hasText: 'verwaltung@hv-schmidt.example' }).locator('.text');
  expect((await kurz.boundingBox()).height, 'verwaltung@hv-schmidt.example on one line').toBeLessThan(30);
  expect((await z.locator('.art').boundingBox()).y).toBeGreaterThan(box.y + box.height - 2);
  await expect(z.locator('.stern')).toHaveAttribute('aria-pressed', 'true');
  await expect(mails.locator('.stern[aria-pressed=true]')).toHaveCount(1);
  await expect(mails.locator('label.wahl').first()).toBeHidden(); // no „Haupt-Adresse“ radio any more
  expect(await k.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await mails.scrollIntoViewIfNeeded();
  await bild(mails, info, 'kontakt-mails-411.png');

  // ★: one tap makes another the main one, at once
  const zweite = zeilen.filter({ hasText: 'verwaltung@hv-schmidt.example' });
  await zweite.locator('.stern').click();
  await expect(zweite.locator('.stern')).toHaveAttribute('aria-pressed', 'true');
  await expect(zweite.locator('.stern')).toHaveText('★');
  await expect(z.locator('.stern')).toHaveText('☆');
  await expect(zweite.locator('input[type=radio]')).toBeChecked();

  // a row opens: the whole value in a field that wraps, its kind, Löschen and Fertig
  await z.locator('.wert').click();
  await expect(z.locator('.wert')).toHaveAttribute('aria-expanded', 'true');
  const eingabe = z.locator('textarea.spiegel');
  await expect(eingabe).toHaveValue(lang);
  await expect(eingabe).toBeFocused();
  const fb = await eingabe.boundingBox();
  expect(fb.height, 'the field wraps the long address').toBeGreaterThan(60);
  expect(fb.x + fb.width).toBeLessThanOrEqual(411);
  await expect(z.getByRole('button', { name: 'Löschen' })).toBeVisible();
  await expect(z.getByRole('button', { name: 'Fertig' })).toBeVisible();
  expect(await k.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(mails, info, 'kontakt-mail-offen-411.png');
  // Fertig on a wrong address: stays open with the reason beside it; right, it closes with the line as typed
  await eingabe.fill('buchhaltung@');
  await z.getByRole('button', { name: 'Fertig' }).click();
  await expect(z.locator('.fehler', { hasText: 'So ist die E-Mail-Adresse nicht gültig' })).toBeVisible();
  await expect(z.locator('.wert')).toHaveAttribute('aria-expanded', 'true');
  await eingabe.fill(lang);
  await z.locator('select[name=mail-art]').selectOption('privat');
  await z.getByRole('button', { name: 'Fertig' }).click();
  await expect(z.locator('.wert')).toHaveAttribute('aria-expanded', 'false');
  await expect(z.locator('.art')).toHaveText('privat');

  // Löschen asks once; Nein keeps the row, Ja marks it to go with Rückgängig on its line
  const notdienst = zeilen.filter({ hasText: 'notdienst@hv-schmidt.example' });
  await notdienst.locator('.wert').click();
  await notdienst.getByRole('button', { name: 'Löschen' }).click();
  await expect(notdienst.getByText('Wirklich löschen?')).toBeVisible();
  await notdienst.getByRole('button', { name: 'Nein' }).click();
  await expect(notdienst.getByRole('button', { name: 'Fertig' })).toBeVisible();
  await notdienst.getByRole('button', { name: 'Löschen' }).click();
  await notdienst.getByRole('button', { name: 'Ja' }).click();
  await expect(notdienst).toHaveClass(/geloescht/);
  await expect(notdienst.getByRole('button', { name: 'Rückgängig' })).toBeVisible();
  // ★ where it cannot be: said on the row, nothing changed
  await notdienst.locator('.stern').click();
  await expect(notdienst.getByRole('alert')).toHaveText(/zum Löschen markiert/);
  await expect(zweite.locator('.stern')).toHaveAttribute('aria-pressed', 'true');

  // + Neu: an empty row, open; ★ before a value says why, then sets it
  await mails.getByRole('button', { name: 'Neue E-Mail' }).click();
  const neu = mails.locator('.eintrag').nth(5);
  await expect(neu.locator('textarea.spiegel')).toBeFocused();
  await neu.locator('.stern').click();
  await expect(neu.getByRole('alert')).toHaveText(/Trag erst die Adresse ein/);
  await neu.locator('textarea.spiegel').fill('neu@hv-schmidt.example');
  await neu.locator('.stern').click();
  await expect(neu.getByRole('alert')).toBeHidden();
  await expect(neu.locator('.stern')).toHaveAttribute('aria-pressed', 'true');
  await neu.getByRole('button', { name: 'Fertig' }).click();
  await expect(zeilen).toHaveCount(6);
  await expect(mails.locator('.stern[aria-pressed=true]')).toHaveCount(1);

  // sent: the review has the new main address and the removal
  await k.getByRole('button', { name: 'Änderungen senden' }).click();
  await expect(k.getByRole('heading', { name: 'Danke!' })).toBeVisible();
  await ctx.close();
  await page.goto('/kontakte/h8');
  const aenderungen = page.locator('.aenderung');
  await expect(aenderungen.filter({ hasText: 'neu@hv-schmidt.example' })).toContainText('Haupt-Adresse');
  await expect(aenderungen.filter({ hasText: 'notdienst@hv-schmidt.example' })).toContainText('entfernen');
  await page.getByRole('button', { name: 'Alle übernehmen' }).click(); // decided, so the later tests' tasks are theirs
  await expect(page.getByText('ins Adressbuch geschrieben')).toBeVisible();
});

// owner 2026-11-09: „ich kann nicht einmal einen Eintrag aufrufen aus der Liste“ — a tap on a row's name opens the contact
for (const liste of ['/kontakte', '/kontakte/privat']) {
  test(`a row of ${liste} opens its contact`, async ({ page }) => {
    await page.setViewportSize({ width: 411, height: 900 });
    await page.goto(liste);
    const zeile = page.locator('.kontakte li').filter({ has: page.locator('a:not(.ruf)') }).first();
    const name = zeile.locator('a:not(.ruf)').first();
    const ziel = await name.getAttribute('href');
    await name.click({ position: { x: 20, y: 10 } });
    await expect(page).toHaveURL(new RegExp(ziel.replace(/[?]/g, '\\?') + '$'));
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
    // the middle of the row opens it too, not only the name's letters
    await page.goBack();
    const box = await zeile.boundingBox();
    await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
    await expect(page).toHaveURL(new RegExp(ziel.replace(/[?]/g, '\\?') + '$'));
  });
}

// owner 2026-11-10: „Dokumente-Adresse kopieren“ on Dokumente puts <login>+doc+ on the clipboard
test('Dokumente: the person’s own address is copied as <login>+doc+', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write']);
  await page.goto('/dokumente');
  const knopf = page.getByRole('button', { name: 'Dokumente-Adresse kopieren' });
  await knopf.click();
  await expect(page.getByRole('button', { name: 'Kopiert' })).toBeVisible();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('anna+doc+');
});

// owner 2026-11-28: „eine URL, in der die Person ihre Kontaktdaten eintragen kann“ — as „Kontakt
// prüfen lassen“: Kontakte's button makes the link and opens the share sheet; the same public form,
// empty, on a phone; a name needed; thanks; the link used up; on „Für dich“ the arrival card
// (owner 2026-11-28: one card, the Signal line's address): initials, name, chips, „In meine
// Kontakte“ when nobody in one's own contacts may be that person; it waits for one's phone
test('Kontaktdaten eintragen lassen: the link, the empty form, a new contact', async ({ page, browser, request }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.addInitScript(() => { navigator.share = (d) => { window.geteilt = d.text; return Promise.resolve(); }; });
  await page.goto('/kontakte');
  const knopf = page.getByRole('button', { name: 'Jemanden seine Kontaktdaten eintragen lassen' });
  await knopf.click();
  await page.waitForFunction(() => window.geteilt);
  const text = await page.evaluate(() => window.geteilt);
  expect(text).toContain('7 Tage und nur einmal');
  const link = text.match(/http:\/\/127\.0\.0\.1:8652\/[A-Za-z0-9_-]{43}/)[0];
  await expect(page).toHaveURL(/\/kontakte$/);
  await expect(knopf).toBeEnabled();

  const ctx = await browser.newContext({ viewport: { width: 360, height: 800 }, colorScheme: 'light' });
  const person = await ctx.newPage();
  person.on('pageerror', (e) => errors.push(String(e)));
  await person.goto(link);
  await expect(person.getByRole('heading', { name: 'Trag deine Kontaktdaten ein' })).toBeVisible();
  await expect(person.locator('input[name=vorname]')).toHaveValue('');
  await expect(person.getByRole('button', { name: 'Stimmt so' })).toHaveCount(0);
  expect(await person.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  await bild(person, info, 'kontakt-eintragen-360.png', { fullPage: true });
  // no name: said beside the field, nothing kept
  await feld(person, 'mail').first().fill('erika@example.org');
  await person.getByRole('button', { name: 'Angaben senden' }).click();
  await expect(person.getByText('Trag deinen Vor- oder Nachnamen ein.')).toBeVisible();
  await expect(person.locator('input[name=mail]').first()).toHaveValue('erika@example.org');
  await person.locator('input[name=vorname]').fill('Erika');
  await person.locator('input[name=nachname]').fill('Muster');
  await feld(person, 'tel').first().fill('0170 9876543');
  const senden = person.getByRole('button', { name: 'Angaben senden' });
  await senden.click();
  await expect(person.getByRole('heading', { name: /Danke – .* sieht deine Angaben und übernimmt sie\./ })).toBeVisible();
  await person.goto(link);
  await expect(person.getByRole('heading', { name: 'Link ungültig oder abgelaufen' })).toBeVisible();
  await ctx.close();

  // the arrival card (owner 2026-11-28: the Signal line's address, the same card as the exchange's)
  await antwortPruefen(page);
  await expect(page).toHaveURL(/\/kontakte\/antworten\/[0-9a-f]+$/);
  const karte = page.locator('.ankunft');
  await expect(karte.getByRole('heading', { name: 'Erika Muster' })).toBeVisible();
  await expect(karte.locator('.avatar')).toHaveText('EM');
  await expect(karte.locator('.chips li')).toHaveCount(2);
  await expect(karte.getByRole('link', { name: 'Später' })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'kontakt-ankunft-411.png', { fullPage: true });
  const nimm = karte.getByRole('button', { name: 'In meine Kontakte' });
  await nimm.click();
  await expect(page.getByText('Übernommen – dein Telefon trägt Erika Muster ein, sobald die Homes-App darauf läuft.')).toBeVisible();
  await expect(page.locator('.ankunft .haken')).toBeVisible();
  await expect(page.getByRole('button', { name: 'In meine Kontakte' })).toHaveCount(0);
  await bild(page, info, 'kontakt-ankunft-fertig-411.png', { fullPage: true });
  const app = { headers: { Authorization: 'Bearer demo' } };
  const fuersHandy = (await (await request.get('/napi/kontakte/korrekturen', app)).json()).korrekturen;
  expect(fuersHandy.find((k) => k.name === 'Erika Muster')?.uid).toBe('');
});

// owner 2026-11-28: „Was machen wir, wenn der Kontakt die Daten eines vorhandenen Kontakts einträgt?“ —
// the arrival card asks „Gehört zu Opa Karl?“ (his name, one's own card), and Zusammenführen leaves
// what came for one's phone to write into him.
test('Kontaktdaten eintragen lassen: a person already in the book is offered to merge', async ({ page, browser, request }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.addInitScript(() => { navigator.share = (d) => { window.geteilt = d.text; return Promise.resolve(); }; });
  await page.goto('/kontakte');
  await page.getByRole('button', { name: 'Jemanden seine Kontaktdaten eintragen lassen' }).click();
  await page.waitForFunction(() => window.geteilt);
  const link = (await page.evaluate(() => window.geteilt)).match(/http:\/\/127\.0\.0\.1:8652\/[A-Za-z0-9_-]{43}/)[0];
  const ctx = await browser.newContext({ viewport: { width: 360, height: 800 } });
  const person = await ctx.newPage();
  person.on('pageerror', (e) => errors.push(String(e)));
  await person.goto(link);
  await person.locator('input[name=vorname]').fill('Karl');
  await person.locator('input[name=nachname]').fill('Opa');
  await feld(person, 'tel').first().fill('0160 9876543');
  await person.locator('input[name=firma]').fill('Kicker GmbH');
  await person.getByRole('button', { name: 'Angaben senden' }).click();
  await expect(person.getByRole('heading', { name: /Danke/ })).toBeVisible();
  await ctx.close();

  await antwortPruefen(page);
  const karte = page.locator('.ankunft');
  await expect(karte.getByRole('heading', { name: 'Karl Opa' })).toBeVisible();
  await expect(karte.locator('.gehoert')).toContainText('Gehört zu Opa Karl?');
  await expect(karte.locator('.gehoert')).toContainText('ähnlicher Name');
  await expect(karte).not.toContainText('Ben Beispiel'); // the household's card: not one's own
  await expect(karte.getByRole('button', { name: 'Neu anlegen' })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'kontakt-ankunft-gehoert-411.png', { fullPage: true });
  await karte.getByRole('button', { name: 'Zusammenführen' }).click();
  await expect(page.getByText('Übernommen – dein Telefon ergänzt Opa Karl, sobald die Homes-App darauf läuft.')).toBeVisible();
  const app = { headers: { Authorization: 'Bearer demo' } };
  const fuersHandy = (await (await request.get('/napi/kontakte/korrekturen', app)).json()).korrekturen;
  const k = fuersHandy.find((x) => x.uid === 'k1');
  expect(k?.aenderungen.map((a) => a.nachher)).toContain('Kicker GmbH');
});

// owner 2026-11-28 („Kontakt austauschen“): the other phone opens the link at once and sees the
// sharer's first name; the page follows what the sharer releases in the app, live and without a
// reload; the card's big button comes first; the Wi-Fi password is copied; „Und du?“ is filled from
// a .vcf and sent — then the finale („Fertig! Michael hat deine Daten.“, the check) and the card
// downloads at once (owner 2026-11-28: „Warum wird nicht direkt die vCard heruntergeladen?“); the
// app sees what came and takes it in one tap for the sharer's own phone; ended, it says so.
test('Kontakt austauschen: the shared page follows the app live', async ({ browser, request }, info) => {
  const app = { headers: { Authorization: 'Bearer demo' } };
  const neu = await request.post('/napi/teilen', { ...app, data: { vorname: 'Michael' } });
  expect(neu.status()).toBe(201);
  const { id, link } = await neu.json();
  expect(link).toMatch(/^http:\/\/127\.0\.0\.1:8652\/t\/[A-Za-z0-9_-]{43}$/);

  const ctx = await browser.newContext({ viewport: { width: 360, height: 800 }, colorScheme: 'light' });
  await ctx.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: 'http://127.0.0.1:8652' });
  const gast = await ctx.newPage();
  gast.on('pageerror', (e) => errors.push(String(e)));
  await gast.goto(link);
  await expect(gast.getByRole('heading', { name: 'Michael möchte etwas mit dir teilen …' })).toBeVisible();
  await expect(gast.getByText('Michael wählt gerade aus, was geteilt wird.')).toBeVisible();
  await bild(gast, info, 'teilen-wartet-360.png', { fullPage: true });
  expect((await (await request.get(`/napi/teilen/${id}`, app)).json()).geoeffnet).toBe(true);
  await mark(gast);

  // released in the app: the card's mobile number and the guest Wi-Fi, on the page at once
  const put = await request.put(`/napi/teilen/${id}`, { ...app, data: { vorname: 'Michael', karte: { name: 'Michael Dopp', mobil: '+49 170 1234567' }, wlan: { ssid: 'Gast', kennwort: 'Sommer-2026', offen: false }, eintragen: false } });
  expect(put.status()).toBe(200);
  await expect(gast.getByRole('heading', { name: 'Michael Dopp' })).toBeVisible({ timeout: 5000 });
  await expect(gast.getByRole('link', { name: 'Michaels Karte speichern' })).toBeVisible();
  await expect(gast.getByText('+49 170 1234567')).toBeVisible();
  await expect(gast.getByText('Michael wählt gerade aus, was geteilt wird.')).toBeHidden();
  expect(await stays(gast), 'the page was not reloaded').toBe(true);
  const vcf = await (await request.get(`${link}/karte.vcf`)).text();
  expect(vcf).toContain('TEL;TYPE=CELL:+49 170 1234567');
  expect(vcf).not.toContain('EMAIL');
  await gast.locator('.kopie', { hasText: 'Kennwort' }).getByRole('button', { name: 'Kopieren' }).click();
  await expect(gast.getByRole('button', { name: 'Kopiert ✓' })).toBeVisible();
  expect(await gast.evaluate(() => navigator.clipboard.readText())).toBe('Sommer-2026');

  // „Und du?“: the intake form, filled from a .vcf (the iPhone's way)
  await request.put(`/napi/teilen/${id}`, { ...app, data: { vorname: 'Michael', karte: { name: 'Michael Dopp', mobil: '+49 170 1234567' }, wlan: null, eintragen: true } });
  await expect(gast.getByRole('heading', { name: 'Und du?' })).toBeVisible({ timeout: 5000 });
  await expect(gast.getByRole('heading', { name: 'Gast-WLAN' })).toBeHidden();
  await gast.locator('#t-vcf').setInputFiles({ name: 'ich.vcf', mimeType: 'text/vcard',
    buffer: Buffer.from('BEGIN:VCARD\r\nVERSION:3.0\r\nN:Muster;Erika;;;\r\nFN:Erika Muster\r\nTEL;TYPE=CELL:0170 9876543\r\nEMAIL:erika@example.org\r\nBDAY:1990-04-01\r\nEND:VCARD\r\n') });
  await expect(gast.locator('input[name=vorname]')).toHaveValue('Erika');
  await expect(gast.locator('input[name=nachname]')).toHaveValue('Muster');
  await expect(gast.locator('input[name=tel]').first()).toHaveValue('0170 9876543');
  await expect(gast.locator('input[name=geb-jahr]')).toHaveValue('1990');
  await expect(gast.getByText('Übernommen – schau kurz drüber')).toBeVisible();
  await expect(gast.getByText('Geteilt mit Homes – das Zuhause der ganzen Familie')).toBeVisible();
  expect(await gast.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  await bild(gast, info, 'teilen-360.png', { fullPage: true });

  // „Angaben senden“: the page goes on — the finale, and the card downloads by itself
  const download = gast.waitForEvent('download', { timeout: 8000 });
  const senden = gast.getByRole('button', { name: 'Angaben senden' });
  await senden.click();
  await expect(gast.getByRole('heading', { name: 'Fertig! Michael hat deine Daten.' })).toBeVisible({ timeout: 5000 });
  await expect(gast.locator('.fertig svg.haken')).toBeVisible();
  await expect(gast.getByRole('link', { name: 'Michaels Karte speichern' })).toBeVisible();
  await expect(gast.getByRole('heading', { name: 'Und du?' })).toBeHidden();
  expect((await download).suggestedFilename()).toBe('Michael.vcf');
  expect(new URL(gast.url()).hash, 'the download runs once').toBe('');
  expect(await gast.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  await gast.waitForTimeout(900); // the check has drawn
  await bild(gast, info, 'teilen-fertig-360.png', { fullPage: true });

  // the app: what came, the sharer's own card it may be, and „In meine Kontakte“ in one tap
  const stand = await (await request.get(`/napi/teilen/${id}`, app)).json();
  expect(stand.eingetragen).toBe(true);
  expect(stand.eingang.name).toBe('Erika Muster');
  expect(stand.eingang.initialen).toBe('EM');
  expect(stand.eingang.stand).toBe('offen');
  expect(stand.eingang.felder.map((f) => f.wert)).toContain('erika@example.org');
  const nimm = await request.post(`/napi/teilen/${id}/uebernehmen`, { ...app, data: { ziel: '' } });
  expect(nimm.status()).toBe(200);
  const genommen = await nimm.json();
  expect(genommen.korrektur.uid).toBe('');
  expect(genommen.korrektur.aenderungen.map((a) => a.art)).toEqual(expect.arrayContaining(['name', 'mail'])); // a whole name, field bug 2026-11-30
  const fuersHandy = await (await request.get('/napi/kontakte/korrekturen', app)).json();
  expect(fuersHandy.korrekturen.map((k) => k.id)).toContain(genommen.korrektur.id);
  expect((await (await request.get(`/napi/teilen/${id}`, app)).json()).eingang.stand).toBe('wartet');

  // ended in the app: said on the page, the card gone
  expect((await request.delete(`/napi/teilen/${id}`, app)).status()).toBe(200);
  await expect(gast.getByRole('heading', { name: 'Michael hat das Teilen beendet.' })).toBeVisible({ timeout: 5000 });
  await expect(gast.getByText('+49 170 1234567')).toBeHidden();
  expect((await request.get(`${link}/karte.vcf`)).status()).toBe(404);
  await ctx.close();
});

// owner 2026-11-29: nicknames and gamer tags, but „so einfach und wenig verwirrend wie möglich“ — the
// public form looks as before, one closed „+ Spitzname oder Gamer-Tag (freiwillig)“ at its end; a tap
// opens it, a nickname becomes a chip in place, a tag row takes a platform from the suggestions
test('Kontakt prüfen lassen: Spitznamen and tags stay folded at the end until tapped', async ({ page, browser }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.addInitScript(() => { navigator.share = (d) => { window.geteilt = d.text; return Promise.resolve(); }; });
  await page.goto('/kontakte/h6');
  await page.getByRole('button', { name: 'Daten prüfen lassen' }).or(page.getByRole('button', { name: 'Oma selbst fragen' })).first().click();
  await page.waitForFunction(() => window.geteilt);
  const link = (await page.evaluate(() => window.geteilt)).match(/http:\/\/127\.0\.0\.1:8652\/[A-Za-z0-9_-]{43}/)[0];
  const ctx = await browser.newContext({ viewport: { width: 411, height: 900 }, colorScheme: 'light' });
  const kontakt = await ctx.newPage();
  kontakt.on('pageerror', (e) => errors.push(String(e)));
  await kontakt.goto(link);
  const teil = kontakt.locator('details.spitz');
  await expect(teil).not.toHaveAttribute('open', '');
  await expect(teil.locator('summary')).toHaveText('+ Spitzname oder Gamer-Tag (freiwillig)');
  await expect(kontakt.locator('input[name=spitzname-neu]')).toBeHidden();
  await expect(kontakt.locator('input[name=profil-name]')).toBeHidden();
  const nachricht = await kontakt.locator('textarea[name=nachricht]').boundingBox();
  expect((await teil.boundingBox()).y).toBeGreaterThan(nachricht.y); // at the very end, after everything the form had
  expect(await kontakt.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(kontakt, info, 'kontakt-formular-standard-411.png', { fullPage: true });

  await teil.locator('summary').click();
  await expect(kontakt.locator('input[name=spitzname-neu]')).toBeVisible();
  await kontakt.locator('input[name=spitzname-neu]').fill('Omi');
  await kontakt.locator('input[name=spitzname-neu]').press('Enter');
  await expect(teil.locator('.chip')).toHaveText(['Omi✕']);
  await expect(kontakt.locator('input[name=spitzname-neu]')).toHaveValue('');
  await expect(kontakt.getByRole('heading', { name: 'Danke!' })).toHaveCount(0); // Enter made a chip, it sent nothing
  await kontakt.locator('input[name=spitzname-neu]').fill('<b>');
  await teil.getByRole('button', { name: 'Hinzufügen' }).click();
  await expect(teil.locator('.chip')).toHaveCount(1);
  await expect(teil.locator('.fehler')).toContainText('Höchstens 40 Zeichen');
  await kontakt.locator('input[name=spitzname-neu]').fill('');
  await kontakt.locator('input[name=profil-plattform]').first().fill('Discord');
  await kontakt.locator('input[name=profil-name]').first().fill('oma.hilde_41');
  await teil.getByRole('button', { name: 'Weiteres Profil' }).click();
  await expect(kontakt.locator('input[name=profil-name]')).toHaveCount(2);
  expect(await kontakt.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(kontakt, info, 'kontakt-formular-spitznamen-411.png', { fullPage: true });
  await teil.getByRole('button', { name: 'Omi' }).click();
  await expect(teil.locator('.chip')).toHaveCount(0);
  await ctx.close();
});

// owner 2026-11-29: Kennengelernt über, bei and the Zusatz on one's own contact's page — saved with a
// tap, said on the page, waiting for the phone; Namen aufräumen says when there is nothing to tidy
test('Kennengelernt: one\'s own contact\'s notes, saved for the phone', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/kontakte/privat/k1');
  await expect(page.getByRole('heading', { name: 'Kennengelernt' })).toBeVisible();
  const zusatz = page.locator('input[name=zusatz]');
  await zusatz.fill('Kita');
  const knopf = page.locator('form.kennen', { has: zusatz }).getByRole('button', { name: 'Speichern' });
  await knopf.click();
  await expect(page.getByText('Gespeichert: Zusatz „Kita“.', { exact: false })).toBeVisible();
  await expect(page.locator('.wartet-tel')).toContainText('Dein Telefon trägt es ein: Zusatz „Kita“.');
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'kennengelernt-411.png', { fullPage: true });
  await page.goto('/kontakte/privat/aufraeumen');
  await expect(page.getByRole('heading', { name: 'Namen aufräumen' })).toBeVisible();
});

// homes ADR 0005 §2 (owner 2026-11-29): Familie — her tree, generations as rows, each with what
// they are for her; a tap opens the relation sheet, where a modifier that does not fit is said on
// the page, a role is saved with where it went, and someone without a card is added by name
test('Familie: the tree, the relation sheet, someone new', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/familie');
  await expect(page.getByRole('heading', { name: 'Familie', exact: true })).toBeVisible();
  const reihe = (name) => page.locator('.reihe', { has: page.getByRole('heading', { name, exact: true }) });
  await expect(reihe('Eltern')).toContainText('Oma Hilde');
  await expect(reihe('Großeltern')).toContainText('Karl Beispiel');
  await expect(reihe('Deine Generation').locator('.mensch.ich')).toContainText('Anna Beispiel');
  await expect(reihe('Kinder')).toContainText('Clara Beispiel');
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'familie-411.png', { fullPage: true });

  await reihe('Kinder').getByRole('link', { name: /Clara Beispiel/ }).click();
  await expect(page.getByRole('heading', { name: 'Clara Beispiel', exact: true })).toBeVisible();
  await expect(page.getByText('Für dich: Kind')).toBeVisible();
  await page.locator('label.chip', { hasText: 'Partner/in' }).first().click();
  await page.getByText('Genauer: früher, Stief-, Halb-, eigene Worte').click();
  await page.locator('label.chip', { hasText: 'Stief-' }).click();
  await page.getByRole('button', { name: 'Speichern', exact: true }).click();
  await expect(page.getByText('Das passt nicht zusammen')).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(page, info, 'familie-bogen-411.png', { fullPage: true });

  await page.goto('/familie');
  await page.getByPlaceholder('Neue Person: Name').fill('Uroma Erna');
  await page.getByRole('button', { name: 'Neu anlegen' }).click();
  await expect(page.getByRole('heading', { name: 'Uroma Erna', exact: true })).toBeVisible();
  await page.locator('select[name=art_mehr]').selectOption('grosseltern');
  await page.getByRole('button', { name: 'Speichern', exact: true }).click();
  await expect(page.getByText('Gespeichert: in deinem Adressbuch „Familie“, nur für dich.')).toBeVisible();
  await expect(page.getByText('Für dich: Großeltern')).toBeVisible();
  await expect(page).toHaveURL(/\/familie\/person\?k=familie%2F/);
});

// owner 2026-11-30: Namen aufräumen shows what lands in which field, as the phone's contact will
// (Vorname, Nachname, Zusatz, Gruppe; the list's name under it); „Passt“ folds the row to
// „Übernommen – dein Telefon trägt es ein.“ at once, its buttons gone (field bug 2026-11-30)
test('Namen aufräumen: each field as the phone will show it, and Passt folds the row', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/kontakte/privat/aufraeumen');
  const zeile = page.locator('ul.aufraeumen li', { hasText: 'Alex (Griche Haren)' });
  const felder = zeile.locator('dl.vorschau');
  await expect(felder.locator('dt')).toHaveText(['Vorname', 'Nachname', 'Zusatz']); // a group only where it changes (owner 2026-11-30)
  await expect(felder.locator('dd')).toHaveText(['Alex', '—', 'Griche Haren']); // a card of FN alone: its old split is no field
  await expect(felder.locator('ins')).toHaveText(['Alex', 'Griche Haren']); // what changes, marked
  await expect(zeile.locator('.liste-name')).toHaveText('In der Liste: „Alex (Griche Haren)“');
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(411);
  await bild(zeile, info, 'aufraeumen-zeile-411.png');
  await zeile.getByRole('button', { name: 'Passt' }).click();
  await expect(page.getByText('1 übernommen.')).toBeVisible();
  await expect(zeile.getByRole('status')).toHaveText('Übernommen – dein Telefon trägt es ein.');
  await expect(zeile.getByRole('button')).toHaveCount(0);
  await bild(page, info, 'aufraeumen-passt-411.png', { fullPage: true });
});

// Onboarding 2026-11-30: a family member's first visit. Willkommen puts the
// Homes app first; its page says what Android asks of the downloaded app
// and the app's own taps; the pairing page tells her where she undoes it
// herself (the app), not Box → Geräte, which is the admins'.
test("a family member's first day leads to the Homes app and its pairing", async ({ page, context }, info) => {
  await context.addCookies([{ name: 'wer', value: 'carola', url: info.project.use.baseURL }]);
  await page.goto('/willkommen');
  await expect(page.getByRole('heading', { name: 'Hallo carola' })).toBeVisible();
  await bild(page, info, 'willkommen-familie-411.png', { fullPage: true });
  await page.getByRole('link', { name: 'Homes-App auf dem Handy einrichten' }).first().click();
  await expect(page).toHaveURL(/\/einrichten\/homes$/);
  await expect(page.getByRole('link', { name: 'App laden' })).toBeVisible();
  await expect(page.getByText('Android fragt beim ersten Mal')).toBeVisible();
  await expect(page.getByText('in der App noch einmal auf „Koppeln“')).toBeVisible();
  await bild(page, info, 'einrichten-homes-411.png', { fullPage: true });
  await page.goto('/pair-device');
  await expect(page.getByRole('heading', { name: 'Dieses Telefon koppeln' })).toBeVisible();
  await expect(page.getByText('Box → Geräte')).toHaveCount(0);
  await bild(page, info, 'koppeln-familie-411.png', { fullPage: true });
  await page.goto('/start');
  await expect(page.getByRole('heading', { name: 'Alles auf einen Blick' })).toBeVisible();
  await bild(page, info, 'start-familie-411.png', { fullPage: true });
  await context.clearCookies();
});

// ADR 0011: the link to the app carries a one-time code, and only the app's secret turns it into a token, once.
test('pairing hands the app a code only its own secret opens', async ({ page, request }) => {
  const geheimnis = randomBytes(32).toString('base64url');
  await page.goto('/pair-device?pruefsumme=' + createHash('sha256').update(geheimnis).digest('base64url'));
  await page.getByPlaceholder('Name, z.B. Pixel von Anna').fill('Pixel vom e2e');
  const antwort = page.waitForResponse((r) => r.request().method() === 'POST' && r.url().includes('/pair-device'));
  await page.getByRole('button', { name: 'Koppeln', exact: true }).click();
  const link = await (await antwort).headerValue('location');
  expect(link).toMatch(/^cloud\.dopp\.homes:\/\/pair#code=[A-Z2-7]+$/);
  const einloesen = (g) => request.post('/napi/koppeln', { data: { code: link.split('code=')[1], geheimnis: g } });
  expect((await einloesen('eine andere App')).status()).toBe(410);
  const { token, id } = await (await einloesen(geheimnis)).json();
  expect(token).toMatch(/^homes_device_/);
  const nochmal = await einloesen(geheimnis);
  expect(nochmal.status()).toBe(410);
  expect((await nochmal.json()).fehler).toContain('noch einmal');
  await page.goto('/pair-device');
  await expect(page.getByText('Pixel vom e2e')).toBeVisible();
  await request.post('/pair-device', { form: { entfernen: id }, headers: { 'Sec-Fetch-Site': 'same-origin' } });
});

// The owner, 2026-12-11: „Die App sagt mir …, dass 3 Dinge auf mich warten … aber wo und welche …
// finde ich nirgends. … Ein Frontend muss immer konsistent sein!“ The badge's number (/napi/jetzt),
// Start's row, the page and the Box page say the same, and each item opens itself.
test('what waits: the badge, Start, the list and the Box agree', async ({ page, request }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  const jetzt = await (await request.get('/napi/jetzt', { headers: { Authorization: 'Bearer demo' } })).json();
  const n = jetzt.wartet.anzahl;
  expect(n).toBeGreaterThanOrEqual(3); // the demo's decision, question and failed card; a tag's wish of another test may wait too
  expect(jetzt.wartet.entscheidungen + jetzt.wartet.fragen).toBe(n);
  const zeile = jetzt.zeilen.find((z) => z.art === 'wartet');
  expect(zeile.seite).toBe('/fuer-dich');
  expect(zeile.text).toBe('Für dich: ' + jetzt.wartet.satz);
  await page.goto('/start');
  const row = page.locator('a.aufgaben-zeile');
  await expect(row.locator('[data-anzahl]')).toHaveText(String(n), { timeout: 10_000 });
  await row.click();
  await expect(page).toHaveURL(/\/fuer-dich$/);
  await expect(page.locator('h2 [data-anzahl]')).toHaveText(String(n));
  const karten = page.locator('article[data-fuer-dich]');
  await expect(karten).toHaveCount(n);
  await expect(karten.getByRole('link', { name: 'Entscheiden' })).toHaveAttribute('href', 'https://laib.example/inbox#412');
  await expect(karten.getByRole('link', { name: 'Antworten', exact: true })).toHaveAttribute('href', /^\/auftraege\/t_/);
  await expect(karten.getByRole('button', { name: 'Weiter versuchen' })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  await bild(page, info, 'fuer-dich.png', { fullPage: true });
  const nochmal = await (await request.get('/napi/jetzt', { headers: { Authorization: 'Bearer demo' } })).json();
  await page.goto('/box');
  await expect(page.getByRole('link', { name: 'Für dich: ' + nochmal.wartet.satz })).toHaveAttribute('href', '/fuer-dich', { timeout: 10_000 });
});

// zip packs one file as Google's export does: deflated, its directory at the end.
function zip(name, text) {
  const n = Buffer.from(name), roh = Buffer.from(text), b = require('zlib').deflateRawSync(roh);
  const kopf = Buffer.alloc(30), dir = Buffer.alloc(46), ende = Buffer.alloc(22);
  kopf.writeUInt32LE(0x04034b50, 0); kopf.writeUInt16LE(8, 8); kopf.writeUInt16LE(n.length, 26);
  dir.writeUInt32LE(0x02014b50, 0); dir.writeUInt16LE(8, 10); dir.writeUInt32LE(b.length, 20); dir.writeUInt32LE(roh.length, 24); dir.writeUInt16LE(n.length, 28);
  ende.writeUInt32LE(0x06054b50, 0); ende.writeUInt16LE(1, 10); ende.writeUInt32LE(46 + n.length, 12); ende.writeUInt32LE(30 + n.length + b.length, 16);
  return Buffer.concat([kopf, n, b, dir, n, ende]);
}

test('Musik für dich: the YouTube Music history is read on the device, only its songs are sent', async ({ page }) => {
  const e = (header, title, name, time) => ({ header, title, subtitles: [{ name }], time });
  const verlauf = JSON.stringify([
    e('YouTube Music', 'Licht angesehen', 'Glasperlen - Topic', '2026-07-01T10:00:00Z'),
    e('YouTube Music', 'Licht angesehen', 'Glasperlen - Topic', '2026-07-02T10:00:00Z'),
    e('YouTube Music', 'Hafen angesehen', 'Seeband - Topic', '2026-07-02T10:00:00Z'),
    e('YouTube', 'Geheimes Video angesehen', 'Kanal', '2026-07-02T10:00:00Z')]);
  await page.goto('/musik-fuer-dich?bands=1');
  await page.getByText('Aus YouTube Music übernehmen').click();
  const datei = page.locator('#mf-verlauf input[type=file]');
  await datei.setInputFiles({ name: 'takeout.zip', mimeType: 'application/zip', buffer: Buffer.from('kaputt') });
  await expect(page.locator('#mf-verlauf-sagt')).toContainText('nicht vollständig');
  await datei.setInputFiles({ name: 'takeout.zip', mimeType: 'application/zip', buffer: zip('Takeout/YouTube und YouTube Music/Verlauf/Wiedergabeverlauf.html', '<p>') });
  await expect(page.locator('#mf-verlauf-sagt')).toContainText('JSON');
  const post = page.waitForRequest((r) => r.method() === 'POST');
  await datei.setInputFiles({ name: 'takeout.zip', mimeType: 'application/zip', buffer: zip('Takeout/YouTube und YouTube Music/Verlauf/Wiedergabeverlauf.json', verlauf) });
  expect((await post).postData()).not.toContain('Geheimes');
  await expect(page.getByRole('status')).toContainText('Übernommen: 2 Lieder von 2 Bands');
  await expect(page.getByRole('switch', { name: 'Seeband' })).toHaveAttribute('aria-checked', 'true');
  await page.screenshot({ path: 'test-results/musik-verlauf.png' });
  page.once('dialog', (d) => d.accept());
  await page.getByRole('button', { name: 'Löschen', exact: true }).click();
  await expect(page.getByRole('status')).toContainText('gelöscht');
  for (const n of ['Glasperlen', 'Seeband']) await page.getByRole('switch', { name: n, exact: true }).click();
  await page.getByText('Aus YouTube Music übernehmen').click();
  await page.screenshot({ path: 'test-results/musik-verlauf-offen.png' });
});

// antwortPruefen opens the answer to a contact's link from „Für dich“.
async function antwortPruefen(page) {
  await page.goto('/fuer-dich');
  const zeile = page.locator('li[data-zeit]', { hasText: '1 Kontakt-Antwort prüfen' });
  await zeile.locator('a.haupt').click();
}

test('Musik für dich: asks for bands first; a mix is made in place, renewed and switched off', async ({ page }) => {
  await page.goto('/musik-fuer-dich');
  const band = page.getByRole('switch', { name: 'Moos', exact: true });
  for (let i = 0; i < 3 && !(await band.count()); i++) await page.getByRole('button', { name: 'Andere Bands zeigen' }).click();
  // owner 2026-12-25: „Zeilenumbrüche...“: a long name stays in its own column
  const lang = page.getByRole('switch', { name: /Donaudampf/ });
  for (let i = 0; i < 4 && !(await lang.count()); i++) await page.getByRole('button', { name: 'Andere Bands zeigen' }).click();
  await expect(lang).toBeVisible();
  const zuBreit = await page.locator('.mf-wahl .mf-name').evaluateAll((ns) => ns.map((n) => [n.textContent, n.scrollWidth, n.clientWidth, n.closest('form').clientWidth]).filter(([, s, c, f]) => s > c + 4 || c > f + 1));
  expect(zuBreit).toEqual([]);
  expect((await lang.locator('.mf-name').boundingBox()).height).toBeLessThan(50); // two lines
  await lang.scrollIntoViewIfNeeded();
  await page.screenshot({ path: 'test-results/musik-namen.png' });
  await band.click();
  await expect(band).toHaveAttribute('aria-checked', 'true');
  await expect(page.getByRole('switch', { name: 'Hafenlicht' })).toBeVisible();
  await page.getByRole('button', { name: 'Fertig (1 gewählt)' }).click();
  await expect(page.getByRole('status')).toContainText('Fertig: 40 Lieder');
  await expect(page.getByText('Neu für dich')).toBeVisible();
  await page.getByRole('link', { name: /^Hafenlicht/ }).click();
  await expect(page.getByRole('heading', { name: 'Hafenlicht' })).toBeVisible();
  await page.getByRole('button', { name: '+ Wunsch' }).first().click();
  await expect(page.getByRole('status')).toContainText('Wunschliste');
  await page.getByRole('button', { name: 'Nicht meins' }).click();
  await expect(page.getByRole('status')).toContainText('Hafenlicht kommt nicht mehr');
  await page.getByText('Dein Mix', { exact: true }).click();
  await expect(page.getByRole('button', { name: 'Neu mischen' })).toBeVisible();
  await page.getByRole('button', { name: 'Nicht mehr erneuern' }).click();
  await expect(page.getByRole('status')).toContainText('nicht mehr erneuert');
  await expect(page.getByRole('button', { name: 'Nicht mehr erneuern' })).toHaveCount(0);
});
