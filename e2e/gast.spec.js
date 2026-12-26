// A guest's invitation (homes ADR 0007), in a browser: Anna (an admin in
// the demo) invites Oma to the Flur's lamp and the Küche, the link shows
// once, with „Auf NFC-Anhänger schreiben“ where Web NFC is; Oma's page shows exactly those, a switch flips
// at once and the page stays, a refusal is said; from outside the house
// the link says it works only on its Wi-Fi; ended, it says so.
const { test, expect } = require('@playwright/test');

let errors;
test.beforeEach(async ({ page, request }) => {
  errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
  await request.get('/demo/fehler?status=0');
  await request.get('/demo/setze?id=light.flur&state=off&name=Flurlicht');
});
test.afterEach(() => expect(errors, 'script errors').toEqual([]));

async function einladen(page, name, raum) {
  await page.goto('/box/gaeste');
  await page.getByLabel('Für wen? (freiwillig)').fill(name);
  await page.getByLabel('Flurlicht').check();
  await page.getByLabel('Alles in Küche, auch was später dazukommt').check();
  if (raum) {
    await page.getByLabel(`Alles in ${raum}, auch was später dazukommt`).check();
    await page.getByLabel('Eure Radiosender').check();
  }
  await page.getByRole('button', { name: 'Einladung anlegen' }).click();
  await expect(page.getByText(`Die Einladung für ${name} ist fertig.`)).toBeVisible();
  return page.locator('.einladung input').inputValue();
}

// The guest waits; an admin says yes under „Für dich“; the guest's page goes on by itself.
async function einlassen(page, gast, name) {
  await expect(gast.getByText('Deine Gastgeber lassen dich gleich rein.')).toBeVisible();
  await gast.screenshot({ path: test.info().outputPath('gast-wartet.png') });
  await page.goto('/fuer-dich');
  const karte = page.locator('article', { hasText: `${name} möchte als Gast rein` });
  await expect(page.locator('article').first()).toContainText(name); // before everything else that waits
  await page.screenshot({ path: test.info().outputPath('gast-frage.png') });
  await karte.getByRole('button', { name: 'Reinlassen' }).click();
  await expect(karte).toHaveCount(0);
  await expect(gast.getByRole('heading', { name: 'Wohnzimmer' }).or(gast.getByText('Küchenlicht')).first()).toBeVisible({ timeout: 15000 });
}

test('an admin invites a guest; the guest switches exactly that', async ({ page, browser }, info) => {
  const link = await einladen(page, 'Oma');
  expect(link).toMatch(/\/gast\/[A-Za-z0-9_-]{43}$/);
  await expect(page.getByRole('img', { name: 'QR-Code zum Link' })).toBeInViewport();
  await page.screenshot({ path: info.outputPath('gaeste-einladung.png'), fullPage: true });

  const gast = await (await browser.newContext({ ...test.info().project.use, extraHTTPHeaders: {} })).newPage();
  gast.on('pageerror', (e) => errors.push(String(e)));
  await gast.goto(new URL(link).pathname);
  await expect(gast.getByText('Küchenlicht')).toHaveCount(0); // first a name
  await gast.getByLabel('Wie heißt du?').fill('Lena');
  await gast.screenshot({ path: info.outputPath('gast-name.png') });
  await gast.getByRole('button', { name: 'Los geht’s' }).click();
  await einlassen(page, gast, 'Lena');
  await expect(gast.getByRole('heading', { name: 'Hallo Lena' })).toBeVisible();
  await expect(gast.getByText('Küchenlicht').first()).toBeVisible();
  await expect(gast.getByText('Kaffeemaschine')).toBeVisible();
  for (const not of ['Bürolicht', 'Garagentor Garage', 'Haustür', 'Rollo']) {
    await expect(gast.getByText(not, { exact: true })).toHaveCount(0);
  }
  await gast.evaluate(() => { window.homesBleibt = 1; });
  const flur = gast.getByRole('switch', { name: 'Flurlicht' });
  await expect(flur).toHaveAttribute('aria-checked', 'false');
  await flur.click();
  await expect(gast.getByRole('switch', { name: 'Flurlicht' })).toHaveAttribute('aria-checked', 'true');
  expect(await gast.evaluate(() => window.homesBleibt === 1), 'no reload').toBe(true);
  await gast.screenshot({ path: info.outputPath('gast-seite.png'), fullPage: true });

  // a switch that fails is said on the page, and the switch goes back
  const req = await page.request.get('/demo/fehler?status=503');
  expect(req.ok()).toBe(true);
  await gast.getByRole('switch', { name: 'Flurlicht' }).click();
  await expect(gast.locator('#homes-hinweis')).toContainText('Das hat nicht geklappt');
  await expect(gast.getByRole('switch', { name: 'Flurlicht' })).toHaveAttribute('aria-checked', 'true');
});

// On a tablet too (owner 2026-12-27): the family's tiles, a lamp's level and
// colours in their sheet and a blind's height, sent as the finger lets go,
// though the page lets no script in an attribute run.
for (const [geraet, groesse] of [['phone', { width: 360, height: 780 }], ['tablet', { width: 1280, height: 800 }]]) {
  test(`a guest dims, colours and moves on a ${geraet}`, async ({ page, browser }, info) => {
    const link = await einladen(page, 'Tablet', 'Wohnzimmer');
    const gast = await (await browser.newContext({ ...test.info().project.use, viewport: groesse, extraHTTPHeaders: {} })).newPage();
    gast.on('pageerror', (e) => errors.push(String(e)));
    gast.on('console', (m) => { if (m.type() === 'error' && /Content.Security/i.test(m.text())) errors.push(m.text()); });
    await gast.goto(new URL(link).pathname);
    await gast.getByLabel('Wie heißt du?').fill('Lena');
    await gast.getByRole('button', { name: 'Los geht’s' }).click();
    await einlassen(page, gast, 'Lena');
    const stufe = gast.getByRole('button', { name: /Küchenlicht Helligkeit/ });
    await stufe.click();
    const blatt = gast.locator('[popover]:popover-open');
    await expect(blatt).toBeVisible();
    await gast.screenshot({ path: info.outputPath(`gast-stufe-${geraet}.png`) });
    await blatt.locator('input[type=range]').fill('30');
    await expect(blatt.locator('output')).toHaveText('30 %');
    await expect(stufe).toHaveText('30 %');
    await blatt.getByRole('button', { name: 'Farbe Rot' }).click();
    await expect(blatt.getByRole('button', { name: 'Farbe Rot' })).toHaveAttribute('aria-pressed', 'true');
    await blatt.getByRole('button', { name: 'Farbe Neutral' }).click(); // as the other tests know it
    await expect(blatt.getByRole('button', { name: 'Farbe Neutral' })).toHaveAttribute('aria-pressed', 'true');
    await blatt.locator('input[type=range]').fill('60');
    await expect(stufe).toHaveText('60 %');
    await gast.keyboard.press('Escape');
    expect(await gast.evaluate(() => document.documentElement.scrollWidth <= innerWidth), 'nothing sticks out').toBe(true);
    await gast.screenshot({ path: info.outputPath(`gast-${geraet}.png`), fullPage: true });
  });
}

test('from outside the house the link only says so', async ({ page, browser }, info) => {
  const link = await einladen(page, 'Paul');
  const draussen = await (await browser.newContext({ ...test.info().project.use, extraHTTPHeaders: { 'X-Forwarded-For': '203.0.113.9' } })).newPage();
  const res = await draussen.goto(new URL(link).pathname);
  expect(res.status()).toBe(403);
  await expect(draussen.getByRole('heading', { name: 'Dieser Link funktioniert nur im WLAN des Hauses.' })).toBeVisible();
  await expect(draussen.getByText('Flurlicht')).toHaveCount(0);
  await draussen.screenshot({ path: info.outputPath('gast-draussen.png') });
});

test('an ended invitation says it has expired', async ({ page, browser }, info) => {
  const link = await einladen(page, 'Lena');
  await page.goto('/box/gaeste');
  const zeile = page.locator('li', { hasText: 'Lena' });
  await zeile.getByRole('button', { name: 'Beenden' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Beenden' }).click();
  await expect(page.getByText('Die Einladung für Lena ist beendet.')).toBeVisible();
  const gast = await (await browser.newContext({ ...test.info().project.use })).newPage();
  const res = await gast.goto(new URL(link).pathname);
  expect(res.status()).toBe(404);
  await expect(gast.getByRole('heading', { name: 'Diese Einladung ist abgelaufen.' })).toBeVisible();
  await gast.screenshot({ path: info.outputPath('gast-abgelaufen.png') });
});

// Writing the link on an NFC tag (owner 2026-12-18: „Statt QR Code nehmen wir
// einfach NFC“): without Web NFC a sentence says where it works; with it
// (a fake NDEFReader here) the button writes one url record, the link only,
// and says holding, done, refused and timed out (30 s).
test('the link goes on an NFC tag where the browser can, and says each state', async ({ page }, info) => {
  await einladen(page, 'Ohne');
  await expect(page.getByText('NFC-Anhänger beschreiben geht mit Chrome auf Android.')).toBeVisible();
  await expect(page.getByRole('button', { name: 'Auf NFC-Anhänger schreiben' })).toBeHidden();

  await page.addInitScript(() => {
    window.geschrieben = [];
    window.NDEFReader = class { write(m, o) {
      window.geschrieben.push(m);
      return new Promise((ok, nein) => {
        const art = window.nfcArt || 'ok';
        if (art === 'ok') setTimeout(ok, 300);
        else if (art === 'verboten') nein(new DOMException('no', 'NotAllowedError'));
        else o.signal.addEventListener('abort', () => nein(new DOMException('abort', 'AbortError')));
      });
    } };
  });
  await page.clock.install();
  const link = await einladen(page, 'Mit');
  const knopf = page.getByRole('button', { name: 'Auf NFC-Anhänger schreiben' });
  const stand = page.locator('[data-nfc-stand]');
  await expect(knopf).toBeVisible();
  await expect(page.getByText('NFC-Anhänger beschreiben geht mit Chrome auf Android.')).toHaveCount(0);
  await knopf.click();
  await expect(stand).toHaveText('Halte den Anhänger an die Rückseite des Handys …');
  await expect(knopf).toBeDisabled();
  await page.clock.runFor(400);
  await expect(stand).toHaveText('Fertig: Gäste halten ihr Handy an den Anhänger.');
  expect(await page.evaluate(() => window.geschrieben)).toEqual([{ records: [{ recordType: 'url', data: link }] }]);
  await page.screenshot({ path: info.outputPath('gaeste-nfc.png'), fullPage: true });

  await page.evaluate(() => { window.nfcArt = 'verboten'; });
  await knopf.click();
  await expect(stand).toContainText('Das Handy erlaubt NFC hier nicht.');
  await expect(knopf).toBeEnabled();

  await page.evaluate(() => { window.nfcArt = 'haengt'; });
  await knopf.click();
  await expect(stand).toHaveText('Halte den Anhänger an die Rückseite des Handys …');
  await page.clock.runFor(30000);
  await expect(stand).toHaveText('Kein Anhänger gefunden. Tipp noch einmal und halte ihn ruhig an die Rückseite.');
  await expect(knopf).toBeEnabled();
});

test('a guest picks music, is in the list, and is thrown out', async ({ page, browser }, info) => {
  await page.goto('/box/gaeste');
  await page.getByLabel('Für wen? (freiwillig)').fill('Fest');
  await page.getByLabel('Alles in Wohnzimmer, auch was später dazukommt').check();
  await page.getByLabel('Eure Radiosender').check();
  await page.getByRole('button', { name: 'Einladung anlegen' }).click();
  const link = new URL(await page.locator('.einladung input').inputValue()).pathname;
  const gast = await (await browser.newContext({ ...test.info().project.use })).newPage();
  gast.on('pageerror', (e) => errors.push(String(e)));
  await gast.goto(link);
  await gast.getByLabel('Wie heißt du?').fill('Milan');
  await gast.getByRole('button', { name: 'Los geht’s' }).click();
  await einlassen(page, gast, 'Milan');
  await gast.getByText('Auf Wohnzimmer aussuchen').click();
  await gast.getByRole('button', { name: 'Kanal Jazz' }).click();
  await expect(gast.getByRole('button', { name: 'Kanal Jazz' })).toBeEnabled();
  await expect(gast.locator('#homes-hinweis')).toHaveCount(0);
  await page.goto('/box/gaeste');
  const zeile = page.locator('li', { hasText: 'Milan' });
  await expect(zeile).toContainText('1× geschaltet');
  await zeile.getByRole('button', { name: 'Rauswerfen' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Rauswerfen' }).click();
  await expect(page.getByText('Milan ist draußen.')).toBeVisible();
  await gast.reload();
  await expect(gast.getByRole('heading', { name: 'Du hast hier keinen Zugang.' })).toBeVisible();
  await gast.screenshot({ path: info.outputPath('gast-raus.png') });
});
