// „Möbel erkennen (Probe)“ on the Hauskarte (owner 2026-12-18), an admin's,
// in a browser on a phone, against the demo's fake model proxy: a room's
// photo taken, the probe started („Startet …“), its step said while it
// runs, the button off meanwhile, then one card per model
// (a list, words that are no list, a failure, a model not offered), a
// thing ticked and a missing one added, the count per model below; a
// model that never answers is said as such. Pictures of the running step
// and of the result.
const { test, expect } = require('@playwright/test');

let errors;
test.beforeEach(({ page }) => {
  errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
});
test.afterEach(() => expect(errors, 'script errors').toEqual([]));

async function bild(target, info, name, opts = {}) {
  await target.screenshot({ path: info.outputPath(name), ...opts }).catch((e) => info.attach(`${name}: kein Bild`, { body: String(e), contentType: 'text/plain' }));
}

async function foto(page) { // a room's photo drawn in the page, as PNG bytes
  const url = await page.evaluate(() => {
    const c = document.createElement('canvas');
    c.width = 640; c.height = 480;
    const g = c.getContext('2d');
    g.fillStyle = 'white'; g.fillRect(0, 0, 640, 480); g.fillStyle = 'brown'; g.fillRect(60, 260, 300, 120);
    return c.toDataURL('image/png');
  });
  return Buffer.from(url.split(',')[1], 'base64');
}

async function raum(page) {
  await page.goto('/hauskarte?etage=eg&raum=wohnzimmer');
  const r = page.locator('#raum-wohnzimmer');
  await expect(r).toBeVisible();
  if (!(await r.locator('.fotos img').count())) {
    await r.locator('input[type=file]').setInputFiles({ name: 'w.png', mimeType: 'image/png', buffer: await foto(page) });
    await expect(page.locator('#raum-wohnzimmer').getByText('Foto gespeichert.')).toBeVisible();
  }
  return page.locator('#raum-wohnzimmer');
}

test('furniture probe: idle, running, done; ticks and a missing thing; the count per model', async ({ page }, info) => {
  await page.request.get('/demo/erkennen');
  const r = await raum(page);
  const knopf = r.getByRole('button', { name: 'Möbel erkennen (Probe)' });
  await expect(knopf).toBeVisible();
  await expect(r.getByText(/Die Fotos verlassen die Box nicht/)).toBeVisible();
  let halten = true; // the start's answer held a moment: the button says it runs
  await page.route('**/hauskarte/erkennen', async (route) => { if (halten) await new Promise((ok) => setTimeout(ok, 800)); route.continue(); });
  await knopf.click();
  await expect(page.locator('#raum-wohnzimmer').getByRole('button', { name: 'Startet …' })).toBeVisible();
  halten = false;
  const stand = page.locator('#raum-wohnzimmer .erkennen-stand');
  await expect(stand).toHaveText(/schaut sich 1 Foto an … 1 von 4\. Die Sprache ist währenddessen etwas langsamer\./);
  await bild(page.locator('#raum-wohnzimmer'), info, 'erkennen-laeuft.png');
  // no second start while it runs
  await expect(page.locator('#raum-wohnzimmer').getByRole('button', { name: 'Möbel erkennen (Probe)' })).toBeDisabled();
  // done: the page follows by itself, one card per model
  const karten = page.locator('#raum-wohnzimmer .erkennen-modell');
  await expect(karten).toHaveCount(4, { timeout: 20_000 });
  await expect(stand).toHaveCount(0);
  await expect(karten.nth(0).locator('h3')).toHaveText('Qwen 3.6');
  await expect(karten.nth(0)).toContainText('Raumhöhe etwa 2,5 m (mittel) · Tür · Fenster');
  await expect(karten.nth(0)).toContainText('Sofa 2,2×0,9×0,8 · links an der Wand');
  await expect(karten.nth(1)).toContainText('Die Antwort war keine Liste');
  await expect(karten.nth(1).locator('pre')).toHaveText('Ich sehe ein Sofa und einen Tisch.');
  await expect(karten.nth(2)).toContainText('Das Modell hat mit einem Fehler geantwortet');
  await expect(karten.nth(3)).toContainText('Die Box bietet dieses Modell gerade nicht an; übersprungen.');
  // ticks and a missing thing, in place
  const sofa = karten.nth(0).locator('li', { hasText: /^Sofa / });
  await sofa.getByRole('button', { name: 'stimmt', exact: true }).click();
  await expect(page.locator('#raum-wohnzimmer .erkennen-modell').nth(0).locator('li', { hasText: /^Sofa / }).getByRole('button', { name: 'stimmt', exact: true })).toHaveAttribute('aria-pressed', 'true');
  await page.locator('#raum-wohnzimmer .erkennen-modell').nth(0).locator('li', { hasText: 'Regal' }).getByRole('button', { name: 'stimmt nicht' }).click();
  await expect(page.locator('#raum-wohnzimmer .erkennen-modell').nth(0).locator('li', { hasText: 'Regal' }).getByRole('button', { name: 'stimmt nicht' })).toHaveAttribute('aria-pressed', 'true');
  await page.locator('#raum-wohnzimmer .erkennen-modell').nth(0).getByPlaceholder('Fehlt etwas? Zum Beispiel: Sofa').fill('Teppich');
  await page.locator('#raum-wohnzimmer .erkennen-modell').nth(0).getByRole('button', { name: 'Ergänzen' }).click();
  await expect(page.locator('#raum-wohnzimmer .erkennen-modell').nth(0).locator('li', { hasText: 'Teppich' })).toContainText('fehlte');
  await bild(page.locator('#raum-wohnzimmer'), info, 'erkennen-fertig.png');
  await page.goto('/hauskarte?ordnen=1&etage=eg'); // the count per model is in the edit mode
  await expect(page.locator('#erkennen')).toContainText('Qwen 3.6: 50 % stimmen (1 von 2 beurteilten), 1 fehlten');
});

test('furniture probe: a model that never answers is said, the rest goes on', async ({ page }) => {
  await page.request.get('/demo/erkennen?zeit=1');
  try {
    const r = await raum(page);
    await r.getByRole('button', { name: 'Möbel erkennen (Probe)' }).click();
    await expect(page.locator('#raum-wohnzimmer .erkennen-stand')).toBeVisible();
    const gemma = page.locator('#raum-wohnzimmer .erkennen-modell', { hasText: 'Gemma 4 12B' });
    await expect(gemma).toContainText('Keine Antwort innerhalb von 1 Min.; abgebrochen.', { timeout: 30_000 });
    await expect(page.locator('#raum-wohnzimmer .erkennen-modell').nth(0)).toContainText('Sofa');
  } finally {
    await page.request.get('/demo/erkennen');
  }
});
