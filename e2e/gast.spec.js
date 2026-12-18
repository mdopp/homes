// A guest's invitation (homes ADR 0007), in a browser: Anna (an admin in
// the demo) invites Oma to the Flur's lamp and the Küche, the link and
// its QR code show once; Oma's page shows exactly those, a switch flips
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

async function einladen(page, name) {
  await page.goto('/box/gaeste');
  await page.getByLabel('Für wen? (freiwillig)').fill(name);
  await page.getByLabel('Flurlicht').check();
  await page.getByLabel('Alles in Küche, auch was später dazukommt').check();
  await page.getByRole('button', { name: 'Einladung anlegen' }).click();
  await expect(page.getByText(`Die Einladung für ${name} ist fertig.`)).toBeVisible();
  await expect(page.locator('.einladung svg[role=img]')).toBeVisible();
  return page.locator('.einladung input').inputValue();
}

test('an admin invites a guest; the guest switches exactly that', async ({ page, browser }, info) => {
  const link = await einladen(page, 'Oma');
  expect(link).toMatch(/\/gast\/[A-Za-z0-9_-]{43}$/);
  await page.screenshot({ path: info.outputPath('gaeste-einladung.png'), fullPage: true });

  const gast = await (await browser.newContext({ ...test.info().project.use, extraHTTPHeaders: {} })).newPage();
  gast.on('pageerror', (e) => errors.push(String(e)));
  await gast.goto(new URL(link).pathname);
  await expect(gast.getByRole('heading', { name: 'Hallo Oma' })).toBeVisible();
  await expect(gast.getByText('Küchenlicht')).toBeVisible();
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
