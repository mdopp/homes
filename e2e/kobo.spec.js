// An old Kobo becomes a display from the computer it is plugged into
// (/gast/kobo): the browser's own private folder stands for its drive.
const { test, expect } = require('@playwright/test');

let errors;
test.beforeEach(({ page }) => {
  errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
});
test.afterEach(() => expect(errors, 'script errors').toEqual([]));

/** The drive of a Kobo whose .kobo/version ends as it says; none: not a Kobo's. */
const laufwerk = (page, version) =>
  page.addInitScript((v) => {
    window.showDirectoryPicker = async () => {
      const o = await navigator.storage.getDirectory();
      if (v) {
        const k = await o.getDirectoryHandle('.kobo', { create: true });
        const s = await (await k.getFileHandle('version', { create: true })).createWritable();
        await s.write(v);
        await s.close();
      }
      return o;
    };
  }, version);

const liegt = (page) =>
  page.evaluate(async () => {
    const o = await navigator.storage.getDirectory();
    const lies = async (d, n) => { try { return await (await (await d.getFileHandle(n)).getFile()).text(); } catch { return null; } };
    let k = null;
    try { k = await (await o.getDirectoryHandle('.kobo')).getFileHandle('KoboRoot.tgz'); } catch {}
    return { wlan: await lies(o, 'wlan.txt'), programm: k ? (await k.getFile()).size : 0 };
  });

const VON = (ende, stand = '4.38.23684') => `N905000000000,4.1.15,${stand},4.1.15,4.1.15,00000000-0000-0000-0000-000000000${ende}`;

test('the right Kobo gets both files, and only then', async ({ page }) => {
  await laufwerk(page, VON('310'));
  await page.goto('/gast/kobo');
  await expect(page.getByRole('button', { name: 'Kobo auswählen' })).toBeHidden(); // first which one it is
  await page.getByLabel('Ein anderer Kobo').check();
  await expect(page.getByText('Dafür gibt es Homes noch nicht.')).toBeVisible();
  await expect(page.getByRole('button', { name: 'Kobo auswählen' })).toBeHidden();
  await page.getByLabel(/^Kobo Touch\s*Die Seriennummer/).check();
  await page.screenshot({ path: 'test-results/kobo-seite.png', fullPage: true });
  await page.getByLabel('Name des WLANs').fill('Baumhaus');
  await page.getByLabel('Passwort des WLANs').fill('kurz');
  await page.getByRole('button', { name: 'Kobo auswählen' }).click();
  await expect(page.locator('#stand')).toContainText('mindestens 8 Zeichen');
  expect(await liegt(page)).toEqual({ wlan: null, programm: 0 });
  await page.getByLabel('Passwort des WLANs').fill('nur ein Test');
  const fort = [];
  page.on('request', (r) => fort.push(r.url() + (r.postData() || '')));
  await page.getByRole('button', { name: 'Kobo auswählen' }).click();
  await expect(page.locator('#stand')).toHaveText('Alles ist auf dem Kobo. Weiter mit Schritt 4.');
  const da = await liegt(page);
  expect(da.wlan).toBe('Baumhaus\nnur ein Test\n');
  expect(da.programm).toBeGreaterThan(100);
  expect(fort.join(), 'the Wi-Fi leaves the browser').not.toContain('Baumhaus');
  await expect(page.getByLabel('Passwort des WLANs')).toHaveValue('');
});

test('another make, or no Kobo at all, stays as it is', async ({ page }) => {
  await laufwerk(page, VON('320'));
  await page.goto('/gast/kobo');
  await page.getByLabel(/^Kobo Touch\s*Die Seriennummer/).check();
  await page.getByRole('button', { name: 'Kobo auswählen' }).click();
  await expect(page.locator('#stand')).toContainText('anderes Kobo-Modell');
  expect(await liegt(page)).toEqual({ wlan: null, programm: 0 });
});

test('a folder that is no Kobo is said, an old one is told of the update', async ({ page, context }) => {
  await laufwerk(page, '');
  await page.goto('/gast/kobo');
  await page.getByLabel(/^Kobo Touch\s*Die Seriennummer/).check();
  await page.getByRole('button', { name: 'Kobo auswählen' }).click();
  await expect(page.locator('#stand')).toContainText('Das ist kein Kobo');
  const alt = await context.newPage();
  await laufwerk(alt, VON('310', '3.19.5761'));
  await alt.goto('/gast/kobo');
  await alt.getByLabel(/^Kobo Touch\s*Die Seriennummer/).check();
  await alt.getByRole('button', { name: 'Kobo auswählen' }).click();
  await expect(alt.locator('#stand')).toContainText('Kobo-Software 3.19.5761');
  expect((await liegt(alt)).wlan).toBeNull(); // it had one before
});

test('a browser that cannot write hands out the files', async ({ page }) => {
  await page.addInitScript(() => { delete window.showDirectoryPicker; });
  await page.goto('/gast/kobo');
  await page.getByLabel(/^Kobo Touch\s*Die Seriennummer/).check();
  await expect(page.getByRole('button', { name: 'Kobo auswählen' })).toBeHidden();
  await page.getByLabel('Name des WLANs').fill('Baumhaus');
  await page.getByLabel('Passwort des WLANs').fill('nur ein Test');
  for (const [link, name] of [['KoboRoot.tgz herunterladen', 'KoboRoot.tgz'], ['wlan.txt herunterladen', 'wlan.txt']]) {
    const [d] = await Promise.all([page.waitForEvent('download'), page.getByRole('link', { name: link }).click()]);
    expect(d.suggestedFilename()).toBe(name);
  }
});
