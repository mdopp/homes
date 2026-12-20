// „Möbel erkennen“ on the Hauskarte (owner 2026-12-18; 2026-12-19: Inkling
// 2 Mini, then Qwen 3.6), an admin's, in a browser on a phone, against the
// demo's fake Rundgang, which runs it (ADR 0008 step 3): a room's photo taken, the run started
// („Startet …“), its steps said while it runs (Inkling, Qwen, Qwen once
// more after a repetition loop, Qwen merging what is left), the button off meanwhile, then one list:
// what both saw sure, what one saw vermutet; a thing confirmed, one said
// wrong, a missing one added, one renamed. Qwen broken twice, never answering or never
// loading is said by name, and everything is vermutet. Pictures of the running step and of
// the result.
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

test('furniture: idle, running per step, done; one list, sure and vermutet; corrected in place', async ({ page }, info) => {
  await page.request.get('/demo/erkennen');
  const r = await raum(page);
  const knopf = r.getByRole('button', { name: 'Möbel erkennen', exact: true });
  await expect(knopf).toBeVisible();
  await expect(r.getByText(/Die Fotos verlassen die Box nicht/)).toBeVisible();
  let halten = true; // the start's answer held a moment: the button says it runs
  await page.route('**/hauskarte/erkennen', async (route) => { if (halten) await new Promise((ok) => setTimeout(ok, 800)); route.continue(); });
  await knopf.click();
  await expect(page.locator('#raum-wohnzimmer').getByRole('button', { name: 'Startet …' })).toBeVisible();
  halten = false;
  const stand = page.locator('#raum-wohnzimmer .erkennen-stand');
  await expect(stand).toHaveText(/^Inkling 2 Mini (wird geladen|schaut sich 1 Foto an) … 1 von 2\. Die Sprache ist währenddessen etwas langsamer\.$/);
  await bild(page.locator('#raum-wohnzimmer .erkennen'), info, 'erkennen-laeuft.png');
  await expect(page.locator('#raum-wohnzimmer').getByRole('button', { name: 'Möbel erkennen', exact: true })).toBeDisabled(); // no second start
  await expect(stand).toHaveText(/^Qwen 3\.6 schaut noch einmal hin … 2 von 2\./, { timeout: 15_000 });
  await expect(stand).toHaveText(/^Qwen 3\.6 legt zusammen, was beide Modelle verschieden genannt haben …/, { timeout: 15_000 }); // stage 2
  await bild(page.locator('#raum-wohnzimmer .erkennen'), info, 'erkennen-zusammen.png');
  // done: the page follows by itself, one list
  const dinge = page.locator('#raum-wohnzimmer .erkennen-dinge li');
  await expect(dinge).toHaveCount(7, { timeout: 20_000 });
  await expect(stand).toHaveCount(0);
  const modelle = page.locator('#raum-wohnzimmer .erkennen-modelle li');
  await expect(modelle.nth(0)).toHaveText(/^Inkling 2 Mini: 4 Dinge in \d+ s · Raumhöhe etwa 2,5 m \(mittel\) · Tür · Fenster$/);
  await expect(modelle.nth(1)).toContainText('Qwen 3.6: 6 Dinge in');
  await expect(dinge.nth(0)).toContainText('Sofa sicher 2,2×0,9×0,8 · links an der Wand');
  await expect(dinge.nth(1)).toContainText('Holzbank sicher auch: Sitzbank · 1,4×0,4×0,45 · am Fenster');
  await expect(dinge.nth(2)).toContainText('Regal vermutet: nur Inkling 2 Mini');
  await expect(dinge.nth(3)).toContainText('Kaminofen sicher auch: Kamin · in der Ecke');
  await expect(dinge.nth(4)).toContainText('Stehlampe vermutet: nur Qwen 3.6');
  // corrected in place
  const ding = (name) => page.locator('#raum-wohnzimmer .erkennen-dinge li', { hasText: name });
  await ding('Regal').getByRole('button', { name: 'stimmt', exact: true }).click();
  await expect(ding('Regal').getByRole('button', { name: 'stimmt', exact: true })).toHaveAttribute('aria-pressed', 'true');
  await expect(ding('Regal')).toContainText('Regal sicher');
  await ding('Stehlampe').getByRole('button', { name: 'stimmt nicht' }).click();
  await expect(ding('Stehlampe').getByRole('button', { name: 'stimmt nicht' })).toHaveAttribute('aria-pressed', 'true');
  await expect(ding('Stehlampe')).toHaveClass('nein');
  await page.locator('#raum-wohnzimmer').getByPlaceholder('Fehlt etwas? Zum Beispiel: Sofa').fill('Teppich');
  await page.locator('#raum-wohnzimmer').getByRole('button', { name: 'Ergänzen' }).click();
  await expect(ding('Teppich')).toContainText('von dir ergänzt');
  // renamed in place: his name first, the models' beside it (owner 2026-12-20: „Schreibtisch“ is the Esstisch)
  await ding('Holzbank').getByText('Umbenennen').click();
  const neu = ding('Holzbank').getByLabel('Neuer Name');
  await expect(neu).toHaveValue('Holzbank');
  await neu.fill('Sitzbank am Fenster');
  await ding('Holzbank').getByRole('button', { name: 'Speichern' }).click();
  await expect(ding('Sitzbank am Fenster')).toContainText('Sitzbank am Fenster sicher auch: Holzbank, Sitzbank');
  await bild(page.locator('#raum-wohnzimmer .erkennen'), info, 'erkennen-fertig.png');
});

for (const [art, satz] of [['kaputt', 'keine brauchbare Antwort (keine Liste), auch nicht beim zweiten Versuch'], ['zeit', 'Keine Antwort innerhalb von 1 Min.; abgebrochen.'],
  ['laden', 'Das Modell konnte nicht starten (die Grafikkarte war noch belegt). Versuch es gleich noch einmal.']]) {
  test(`furniture: Qwen ${art} is said by name, Inkling's things are vermutet`, async ({ page }, info) => {
    await page.request.get(`/demo/erkennen?qwen=${art}`);
    try {
      const r = await raum(page);
      await r.getByRole('button', { name: 'Möbel erkennen', exact: true }).click();
      await expect(page.locator('#raum-wohnzimmer .erkennen-stand')).toBeVisible();
      const qwen = page.locator('#raum-wohnzimmer .erkennen-modelle li', { hasText: 'Qwen 3.6' });
      await expect(qwen).toContainText(satz, { timeout: 30_000 });
      await expect(page.locator('#raum-wohnzimmer')).toContainText('Nur ein Modell hat geantwortet; darum ist alles nur vermutet.');
      await expect(page.locator('#raum-wohnzimmer .erkennen-dinge li', { hasText: 'Kaminofen' })).toContainText('vermutet: nur Inkling 2 Mini');
      await bild(page.locator('#raum-wohnzimmer .erkennen'), info, `erkennen-${art}.png`);
    } finally {
      await page.request.get('/demo/erkennen');
    }
  });
}

// What the models saw is the real device (owner 2026-12-19): two players on the list and one
// in the room are asked once each, with a chip for it and „keine davon“; the answer saves in place
// („Speichert …“ on the chip) and shows „von dir zugeordnet“; the one left over is said not switchable,
// in one line, until „Ausblenden“; the Stehlampe (no lamp in the room) is that line until „stimmt nicht“.
test('devices: asked, linked, not switchable, hidden', async ({ page }, info) => {
  await page.request.get('/demo/erkennen');
  const r = await raum(page);
  await r.getByRole('button', { name: 'Möbel erkennen', exact: true }).click();
  await expect(page.locator('#raum-wohnzimmer .erkennen-stand')).toBeVisible();
  await expect(page.locator('#raum-wohnzimmer .erkennen-stand')).toHaveCount(0, { timeout: 30_000 });
  const ding = (name) => page.locator('#raum-wohnzimmer .erkennen-dinge li', { hasText: name });
  await expect(ding('Stehlampe')).toBeVisible();
  if (await ding('Stehlampe').getByRole('button', { name: 'stimmt nicht' }).getAttribute('aria-pressed') === 'true') {
    await ding('Stehlampe').getByRole('button', { name: 'stimmt', exact: true }).click(); // a run before said „stimmt nicht“
    await expect(ding('Stehlampe').getByRole('button', { name: 'stimmt', exact: true })).toHaveAttribute('aria-pressed', 'true');
  }
  const teil = page.locator('#raum-wohnzimmer .verbinden');
  const zeile = (text) => teil.locator('li', { hasText: text });
  await expect(zeile('Die Stehlampe ist nicht schaltbar. Mit einer smarten Steckdose ginge das.')).toBeVisible();
  const frage = zeile('Welches Gerät ist der Fernseher?');
  await expect(frage).toBeVisible();
  await expect(zeile('Welches Gerät ist die Soundbar?')).toBeVisible();
  await expect(frage.getByRole('button')).toHaveText(['Wohnzimmer', 'keine davon']);
  await bild(teil, info, 'verbinden-frage.png');
  let halten = true; // the answer held a moment: the chip says it saves
  await page.route('**/hauskarte/erkennen', async (route) => { if (halten) await new Promise((ok) => setTimeout(ok, 800)); route.continue(); });
  await frage.getByRole('button', { name: 'Wohnzimmer' }).click();
  await expect(page.locator('#raum-wohnzimmer .verbinden').getByRole('button', { name: 'Speichert …' })).toBeVisible();
  halten = false;
  await expect(zeile('Der Fernseher ist „Wohnzimmer“.')).toContainText('von dir zugeordnet');
  const uebrig = zeile('Die Soundbar ist nicht schaltbar. Mit einer smarten Steckdose ginge das.');
  await expect(uebrig).toBeVisible();
  await expect(teil.locator('li.frage')).toHaveCount(0);
  await bild(teil, info, 'verbinden-fertig.png');
  await uebrig.getByRole('button', { name: 'Ausblenden' }).click();
  await expect(zeile('Soundbar')).toHaveCount(0);
  await ding('Stehlampe').getByRole('button', { name: 'stimmt nicht' }).click();
  await expect(zeile('Stehlampe')).toHaveCount(0);
  await expect(zeile('Der Fernseher ist „Wohnzimmer“.')).toBeVisible();
});
