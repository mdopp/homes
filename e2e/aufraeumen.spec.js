// Namen aufräumen, Anpassen (field bug 2026-11-30: „wenn etwas nicht passt … kann ich nichts machen
// oder anpassen“): the owner's two rows, a row's fields opened inline, the list's name following her
// typing, a group taken away and added, Abbrechen putting it all back, a refusal said in the row,
// Übernehmen folding it; „So lassen“ reopened under „Erledigte anzeigen“. Phone first, 411 px.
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

test('Namen aufräumen: Anpassen, the owner\'s two rows, Erledigte', async ({ page }, info) => {
  await page.setViewportSize({ width: 411, height: 900 });
  await page.goto('/kontakte/privat/aufraeumen');
  await expect(page.getByRole('heading', { name: 'Namen aufräumen' })).toBeVisible();
  await expect(page.getByText('My Contacts')).toHaveCount(0);

  // the remark is a note, the name cleaned; Ginten's groups stay out of the row
  const block = page.locator('ul.aufraeumen > li', { hasText: 'Alexander Block, Lasertag OS aber wann?' });
  await expect(block.locator('dl.vorschau dt')).toHaveText(['Vorname', 'Nachname', 'Zusatz', 'Notiz']);
  await expect(block.locator('dl.vorschau dd').last()).toHaveText('Lasertag OS aber wann?');
  await expect(block.locator('.liste-name').first()).toHaveText('In der Liste: „Alexander Block“');
  const ginten = page.locator('ul.aufraeumen > li', { hasText: 'Alexander Ginten, Renegades' });
  await expect(ginten.locator('dl.vorschau dt')).toHaveText(['Vorname', 'Nachname', 'Zusatz']);

  // Anpassen opens the fields, prefilled; the list's name follows her typing
  const anpassen = ginten.getByRole('button', { name: 'Anpassen' });
  await anpassen.click();
  await expect(anpassen).toHaveAttribute('aria-expanded', 'true');
  const form = ginten.locator('.anpassen form');
  await expect(form).toBeVisible();
  await expect(form.getByLabel('Vorname')).toHaveValue('Alexander');
  await expect(form.getByLabel('Vorname')).toBeFocused();
  await expect(form.locator('.chips li span')).toHaveText(['Renegades', 'TFC OS Renegades ORGAGRUPPE', 'TFC OS Renegades']);
  await form.getByLabel('Zusatz').fill('Kicker');
  await expect(form.locator('.liste-name')).toHaveText('In der Liste: „Alexander Ginten (Kicker)“');
  await form.getByRole('button', { name: 'Aus „TFC OS Renegades ORGAGRUPPE“ entfernen' }).click();
  await form.getByLabel('Gruppe dazu').fill('Kickerrunde');
  await form.getByLabel('Gruppe dazu').press('Enter');
  await expect(form.locator('.chips li span')).toHaveText(['Renegades', 'TFC OS Renegades', 'Kickerrunde']);
  await form.getByLabel('Notiz').fill('Spielt Torwart');
  expect(await breit(page)).toBeLessThanOrEqual(411);
  await bild(ginten, info, 'aufraeumen-anpassen-411.png');

  // Abbrechen puts every field back and folds the row
  await form.getByRole('button', { name: 'Abbrechen' }).click();
  await expect(form).toBeHidden();
  await expect(anpassen).toHaveAttribute('aria-expanded', 'false');
  await anpassen.click();
  await expect(form.getByLabel('Zusatz')).toHaveValue('Renegades');
  await expect(form.locator('.chips li span')).toHaveText(['Renegades', 'TFC OS Renegades ORGAGRUPPE', 'TFC OS Renegades']);
  await expect(form.locator('.liste-name')).toHaveText('In der Liste: „Alexander Ginten (Renegades)“');

  // a refusal is said in the row, the row stays open with what she typed
  await form.getByLabel('Vorname').fill('Alex');
  await form.getByLabel('Zusatz').fill('<b>');
  await form.getByRole('button', { name: 'Übernehmen' }).click();
  await expect(form.getByRole('alert')).toContainText('Ein Zusatz hat höchstens 40 Zeichen');
  await expect(form.getByLabel('Vorname')).toHaveValue('Alex');

  // Übernehmen: exactly what she set, the row folds at once
  await form.getByLabel('Zusatz').fill('Kicker');
  await form.getByRole('button', { name: 'Übernehmen' }).click();
  await expect(page.getByText('1 übernommen.')).toBeVisible();
  await expect(ginten.getByRole('status')).toHaveText('Übernommen – dein Telefon trägt es ein.');
  await expect(ginten.getByRole('button')).toHaveCount(0);

  // So lassen, then reopened under Erledigte anzeigen
  await block.getByRole('button', { name: 'So lassen' }).click();
  await expect(page.getByText('Bleibt so.')).toBeVisible();
  const erledigt = page.locator('details.erledigt');
  await erledigt.locator('summary').click();
  const wieder = erledigt.locator('li', { hasText: 'Alexander Block, Lasertag OS aber wann?' });
  await wieder.getByRole('button', { name: 'Doch anpassen' }).click();
  await expect(wieder.locator('.anpassen form').getByLabel('Notiz')).toHaveValue('Lasertag OS aber wann?');
  expect(await breit(page)).toBeLessThanOrEqual(411);
  await bild(page, info, 'aufraeumen-erledigt-411.png', { fullPage: true });
});
