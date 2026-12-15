// The robot vacuum and the automations (owner 2026-12-15), in a browser on
// a phone: Robert's tile on Start starts him and then sends him home, each
// tap answered at once and the page staying; his page with its buttons,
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

test('Robert’s tile: a tap starts him, the next sends him home, the page stays', async ({ page }, info) => {
  await page.goto('/start');
  await mark(page);
  const k = kachel(page);
  await expect(k.locator('.worte')).toHaveText('lädt · 46 %');
  await k.scrollIntoViewIfNeeded();
  await bild(page.locator('section.geraete'), info, 'sauger-kachel.png');
  await k.getByRole('button', { name: 'Robert: Saugen' }).click();
  await expect(kachel(page).locator('.worte')).toHaveText('saugt · 12,5 m²');
  expect(await stays(page), 'no reload').toBe(true);
  await kachel(page).getByRole('button', { name: 'Robert: Zur Station' }).click();
  await expect(kachel(page).locator('.worte')).toHaveText('fährt zur Station … · 46 %');
  expect(await stays(page)).toBe(true);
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
  expect(await karte.getAttribute('src')).toBe(`/raeume/${robert}/karte`);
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
