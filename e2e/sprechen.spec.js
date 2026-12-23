// Sprechen in a real browser (owner 2026-12-06: as simple and as clean as
// the app): what was sent shows at once and the field is empty at once;
// the reply is Markdown; its choices are buttons that answer; a send that
// never arrives keeps its bubble, says why and offers „Nochmal senden“,
// and only then the text goes back; a slow line ends the same way; the
// Start tile listens in place. A fake microphone (Chromium's) and the
// demo's speech-to-text, which always hears „Mach das Licht im Flur an“.
const { test, expect } = require('@playwright/test');

test.use({
  permissions: ['microphone'],
  launchOptions: { args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream'] },
});

let errors;
test.beforeEach(async ({ page, request }) => {
  errors = [];
  page.on('pageerror', (e) => errors.push(String(e)));
  await request.get('/demo/bote');
});
test.afterEach(() => expect(errors, 'script errors').toEqual([]));

const feld = (page) => page.getByRole('textbox', { name: 'Sprechen' });
const senden = (page) => page.getByRole('button', { name: 'Senden' });

test('idle: one round button, the mic on an empty field, the arrow with text', async ({ page }, info) => {
  await page.goto('/sprechen');
  await expect(page.getByText('Was du hier schreibst')).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Sprechen statt tippen' })).toBeVisible();
  await expect(senden(page)).toBeHidden();
  await feld(page).fill('Hallo');
  await expect(senden(page)).toBeVisible();
  await expect(page.getByRole('button', { name: 'Sprechen statt tippen' })).toBeHidden();
  await page.screenshot({ path: info.outputPath('sprechen-leer.png') });
});

test('sending: the sentence at once, the field empty at once, then the reply as Markdown with its choices', async ({ page, request }, info) => {
  await request.get('/demo/bote?antwort=' + encodeURIComponent('**Stand:**\n- alles grün\n- keine Fehler\n\nWillst du mehr?\nwahl: ["Weiter untersuchen", "Nur der Stand"]'));
  await page.goto('/sprechen');
  let weiter;
  const gehalten = new Promise((r) => { weiter = r; });
  await page.route('/sprechen', async (route) => { // the request is held a moment: the „sending“ state is seen
    if (route.request().method() === 'POST') await gehalten;
    await route.continue();
  });
  await feld(page).fill('Wie steht es?');
  await senden(page).click();
  const frage = page.locator('.gespraech .frage');
  await expect(frage).toContainText('Wie steht es?');
  await expect(frage).toContainText('wird gesendet …');
  await expect(feld(page)).toHaveValue('');
  weiter();
  await expect(frage.locator('.mark')).toHaveCount(0);
  const antwort = page.locator('.gespraech .antwort');
  await expect(antwort.locator('strong')).toHaveText('Stand:');
  await expect(antwort.locator('li')).toHaveText(['alles grün', 'keine Fehler']);
  await expect(antwort).not.toContainText('**');
  await expect(antwort).not.toContainText('wahl:');
  await page.screenshot({ path: info.outputPath('sprechen-antwort.png') });

  // a choice answers like typed words, and the choices go
  await request.get('/demo/bote?antwort=' + encodeURIComponent('Gut, ich untersuche weiter.'));
  await page.getByRole('button', { name: 'Weiter untersuchen' }).click();
  await expect(page.locator('.gespraech .frage')).toContainText('Weiter untersuchen');
  await expect(page.locator('.gespraech .antwort')).toContainText('Gut, ich untersuche weiter.');
  await expect(page.locator('form.wahl')).toHaveCount(0);
});

test('failed: the bubble stays, says why, offers „Nochmal senden“, and the text comes back', async ({ page }) => {
  await page.goto('/sprechen');
  await page.route('/sprechen', (route) => (route.request().method() === 'POST' ? route.abort() : route.continue()));
  await feld(page).fill('Mach das Licht an');
  await senden(page).click();
  const sec = page.locator('.gespraech');
  await expect(sec.locator('.frage')).toContainText('Mach das Licht an');
  await expect(sec.locator('.mark')).toHaveText('nicht gesendet');
  await expect(sec).toContainText('Nicht gesendet: Homes hat nicht geantwortet.');
  await expect(feld(page)).toHaveValue('Mach das Licht an');
  await page.unroute('/sprechen');
  await sec.getByRole('button', { name: 'Nochmal senden' }).click();
  await expect(feld(page)).toHaveValue('');
  await expect(page.locator('.gespraech .antwort')).toContainText('das Licht im Flur ist an');
  await expect(page.locator('.gespraech')).toHaveCount(1);
});

test('timed out: no answer within 20 s ends as not sent, never an endless wait', async ({ page }) => {
  await page.clock.install();
  await page.goto('/sprechen');
  await page.route('/sprechen', (route) => { if (route.request().method() !== 'POST') return route.continue(); }); // never answers
  await feld(page).fill('Hallo?');
  await senden(page).click();
  await expect(page.locator('.gespraech .mark')).toHaveText('wird gesendet …');
  await page.clock.runFor(21_000);
  await expect(page.locator('.gespraech .mark')).toHaveText('nicht gesendet');
  await expect(page.locator('.gespraech')).toContainText('Deine Nachricht ist noch hier.');
  await expect(feld(page)).toHaveValue('Hallo?');
});

test("Start's microphone listens at once and the reply comes under the head", async ({ page }, info) => {
  await page.goto('/start');
  await page.evaluate(() => localStorage.removeItem('homes.sprechen.tippen'));
  await page.reload();
  const tile = page.locator('a[data-hoeren]');
  await expect(tile).toContainText('Tippen, sprechen, noch einmal tippen.');
  await tile.click();
  await expect(tile).toContainText('Hört zu … 0:0');
  await expect(tile).toHaveAttribute('aria-pressed', 'true');
  await expect(page).toHaveURL(/\/start$/);
  await page.waitForTimeout(800);
  await bild(tile, info, 'start-hoert.png');
  await tile.click();
  const sec = page.locator('.gespraech');
  await expect(sec.locator('.frage')).toContainText('Mach das Licht im Flur an');
  await expect(sec.locator('.antwort')).toContainText('das Licht im Flur ist an');
  await expect(tile).not.toHaveAttribute('aria-pressed', 'true');
  await expect(tile).not.toContainText('Tippen, sprechen'); // the hint only the first time
  await page.screenshot({ path: info.outputPath('start-antwort.png'), fullPage: true });
});

async function bild(target, info, name) {
  try {
    await target.screenshot({ path: info.outputPath(name) });
  } catch (e) {
    await info.attach(`${name}: kein Bild`, { body: String(e), contentType: 'text/plain' });
  }
}

// owner 2026-12-07: a research question ran minutes and he saw only
// waiting. While the assistant works, its step shows under „… denkt nach“
// with the count, the steps before it folded away; then the answer.
test('running with steps: the step now, its count, the last steps folded, then the answer', async ({ page, request }, info) => {
  await request.get('/demo/bote?recherche=1&antwort=' + encodeURIComponent('Der K2 ist 8611 m hoch.'));
  await page.goto('/sprechen');
  await feld(page).fill('Wie hoch ist der K2?');
  await senden(page).click();
  const jetzt = page.locator('.gespraech .fortschritt .jetzt');
  await expect(jetzt).toHaveText('Sucht im Netz: „Höhe des K2“ · Schritt 2');
  await expect(page.locator('.gespraech .denkt')).toContainText('denkt nach');
  const zuletzt = page.locator('.gespraech .fortschritt details.zuletzt');
  await expect(zuletzt).not.toHaveAttribute('open', /.*/);
  await expect(zuletzt.locator('summary')).toHaveText('Letzte Schritte');
  await expect(jetzt).toHaveText('Liest 2 Seiten · Schritt 4');
  await zuletzt.locator('summary').click();
  await expect(zuletzt.locator('li')).toHaveText(['Schaut in Home Assistant nach', 'Sucht im Netz: „Höhe des K2“', 'Liest eine Seite']);
  await page.screenshot({ path: info.outputPath('sprechen-schritte.png') });
  await expect(page.locator('.gespraech .antwort')).toContainText('Der K2 ist 8611 m hoch.');
  await expect(page.locator('.gespraech .fortschritt')).toHaveCount(0);
  await expect(page.locator('.gespraech')).not.toContainText('mcp__');
});
