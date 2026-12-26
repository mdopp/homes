// Gruppen (owner 2026-11-30: „Gruppen sollte man auch später anpassen und mergen/splitten können“):
// her own groups, the largest first, the phone's own never; three ticked, Zusammenlegen, the
// preview follows the name picked or typed; Zusammenlegen says how many cards change while the
// phone writes them, and „Fertig“ once it did (the test plays the phone). A group's page: rename,
// split, add, delete folded away. Phone first, 411 px.
const { test, expect } = require('@playwright/test');

let errors;
test.beforeEach(async ({ page }) => {
  errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
});
test.afterEach(() => expect(errors, 'script errors').toEqual([]));

// as homes.spec.js: a picture is a by-product, not the test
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

const breit = (page) => page.evaluate(() => document.documentElement.scrollWidth);

test('Gruppen: the list, a merge with its preview, the phone writing it', async ({ page, request }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/kontakte/privat');
  await page.locator('.weiter-in a[href="/kontakte/gruppen"]').click(); // „Gruppen ↗“
  await expect(page).toHaveURL(/\/kontakte\/gruppen$/);
  await expect(page.getByRole('heading', { name: 'Gruppen', level: 1 })).toBeVisible();
  await expect(page.locator('nav.pfad')).toHaveText('Kontakte › Meine › Gruppen');
  const zeilen = page.locator('ul.gruppen-liste > li');
  await expect(zeilen.locator('b')).toHaveText(['Lasertag', 'Renegades', 'TFC OS Renegades', 'TFC OS Renegades ORGAGRUPPE']);
  await expect(zeilen.first().locator('.k')).toHaveText('2 Personen');
  await expect(page.getByText('My Contacts')).toHaveCount(0);
  expect(await breit(page)).toBeLessThanOrEqual(411);
  await bild(page, info, 'gruppen-liste-411.png', { fullPage: true });

  // three ticked: the merge, its preview following the name picked or typed
  for (const g of ['Renegades', 'TFC OS Renegades', 'TFC OS Renegades ORGAGRUPPE']) await page.getByLabel(`„${g}“ zum Zusammenlegen auswählen`).check();
  await page.getByRole('button', { name: 'Zusammenlegen' }).click();
  await expect(page.getByRole('heading', { name: 'Gruppen zusammenlegen' })).toBeVisible();
  const vorschau = page.locator('.vorschau-zeile');
  await expect(vorschau).toHaveText('3 Gruppen → „Renegades“, 3 Personen (1 doppelt)');
  await page.getByLabel('Neuer Name').fill('Die Renegades');
  await expect(vorschau).toHaveText('3 Gruppen → „Die Renegades“, 3 Personen (1 doppelt)');
  await expect(page.getByRole('radio', { name: 'Anderer Name' })).toBeChecked();
  await page.getByRole('radio', { name: 'Renegades', exact: true }).check();
  await expect(vorschau).toHaveText('3 Gruppen → „Renegades“, 3 Personen (1 doppelt)');
  await expect(page.getByLabel('Neuer Name')).toHaveValue('');
  expect(await breit(page)).toBeLessThanOrEqual(411);
  await bild(page, info, 'gruppen-zusammen-411.png', { fullPage: true });

  // Zusammenlegen: how many cards change, waiting for the phone; the group as it will be
  await page.getByRole('button', { name: 'Zusammenlegen' }).click();
  await expect(page).toHaveURL(/\/kontakte\/gruppen\?auftrag=[0-9a-f]+&gruppe=Renegades$/);
  await expect(page.getByRole('heading', { name: 'Renegades', level: 1 })).toBeVisible();
  const stand = page.locator('.auftrag');
  await expect(stand).toContainText('2 Karten werden geändert – dein Telefon trägt es ein.');
  await expect(stand).toContainText('0 von 2 eingetragen.');
  await expect(page.locator('form.mitglieder li')).toHaveCount(3);
  await bild(page, info, 'gruppen-wartet-411.png', { fullPage: true });

  // the phone writes them (the app's /napi), the page says so
  const app = { headers: { Authorization: 'Bearer demo' } };
  const fuersHandy = (await (await request.get('/napi/kontakte/korrekturen', app)).json()).korrekturen;
  const meine = fuersHandy.filter((k) => k.aenderungen.every((a) => a.art === 'gruppe'));
  expect(meine.map((k) => k.uid).sort()).toEqual(['a1', 'a2']);
  for (const k of meine) {
    const r = await request.post(`/napi/kontakte/korrekturen/${k.id}`, { ...app, data: { geschrieben: k.aenderungen.map((a) => a.nr) } });
    expect(r.ok()).toBeTruthy();
  }
  await page.reload();
  await expect(stand).toHaveText('Fertig – dein Telefon hat 2 Karten geändert.');
  await expect(page.locator('form.mitglieder li')).toHaveCount(3); // the mirror brought along: still all three

  // the group's own buttons: rename and delete folded away until tapped, the delete's line said first
  const loeschen = page.getByRole('button', { name: 'Gruppe löschen', exact: true });
  await loeschen.click();
  await expect(page.getByText('„Renegades“ löschen? Wer drin ist (3 Personen), bleibt in deinen Kontakten – nur die Gruppe geht.')).toBeVisible();
  await loeschen.click();
  await expect(page.getByRole('button', { name: 'Ja, Gruppe löschen' })).toBeHidden();
  // someone to add: the search shows who matches
  await page.getByLabel('Name suchen, dann anhaken').fill('oma');
  await expect(page.locator('ul.andere li:visible')).toHaveText(['Oma Hilde']);
  await page.getByLabel('Name suchen, dann anhaken').fill('zzz');
  await expect(page.getByText('Nichts gefunden für')).toBeVisible();
  expect(await breit(page)).toBeLessThanOrEqual(411);
  await page.goto('/kontakte/gruppen');
  await expect(zeilen.locator('b')).toHaveText(['Renegades', 'Lasertag']);
});
