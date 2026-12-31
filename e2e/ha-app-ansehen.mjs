// Pictures of the experiment homes#702 on a bare Home Assistant: Homes in its
// menu, a new display let in by the number, the lamp switched on its picture.
// Runs after scripts/ha-app/pruefen.py, which leaves the way in.
import { readFileSync } from 'node:fs';
import { chromium } from '@playwright/test';

const HA = 'http://127.0.0.1:8123', aus = process.env.AUS;
const { token, app } = JSON.parse(readFileSync('/tmp/lauf.json', 'utf8'));
const b = await chromium.launch();
const c = await b.newContext({ viewport: { width: 1100, height: 760 }, locale: 'de-DE' });
await c.addInitScript(([HA, token]) => {
  if (location.origin === HA) localStorage.setItem('hassTokens', JSON.stringify({ access_token: token, token_type: 'Bearer', expires_in: 1800, expires: Date.now() + 1.7e6, hassUrl: HA, clientId: HA + '/', refresh_token: '' }));
}, [HA, token]);
const p = await c.newPage();
const fehler = [];
p.on('console', m => m.type() === 'error' && fehler.push(m.text()));
try {
  await p.goto(`${HA}/${app}`); await p.waitForTimeout(6000);
  const frame = await (async () => {
    for (let i = 0; i < 60; i++) {
      const f = p.frames().find(f => f.url().includes('hassio_ingress'));
      if (f) return f;
      await p.waitForTimeout(1000);
    }
    throw new Error('no panel');
  })();
  await frame.getByRole('button', { name: 'Neues Display' }).waitFor({ timeout: 30000 });
  await p.screenshot({ path: `${aus}/1-panel.png` });
  await frame.getByRole('button', { name: 'Neues Display' }).click();
  await frame.locator('#ziffern').filter({ hasText: /\d{6}/ }).waitFor({ timeout: 20000 });
  const zahl = (await frame.locator('#ziffern').textContent()).trim();
  await p.waitForTimeout(1500);
  await p.screenshot({ path: `${aus}/2-neues-display.png` });
  const d = await (await b.newContext({ viewport: { width: 800, height: 1100 } })).newPage();
  d.on('console', m => m.type() === 'error' && fehler.push('display: ' + m.text()));
  await d.goto('http://127.0.0.1:8650/display');
  await d.screenshot({ path: `${aus}/3-display-leer.png` });
  await d.locator('#zahl').fill(zahl);
  await d.getByRole('button', { name: 'Verbinden' }).click();
  await d.locator('#bild').waitFor({ timeout: 20000 });
  const wahl = frame.locator('select').last();
  await wahl.waitFor({ timeout: 15000 });
  await wahl.selectOption('Testküche');
  await d.waitForTimeout(4000);
  await d.reload();
  await d.locator('#bild').waitFor({ timeout: 20000 });
  await d.waitForTimeout(3000);
  await d.screenshot({ path: `${aus}/4-display-raum.png` });
  await p.screenshot({ path: `${aus}/5-panel-danach.png` });
  console.log('looked at: ok');
} catch (e) {
  console.log('looked at: NOT', e.message);
  await p.screenshot({ path: `${aus}/x-fehler.png` });
  process.exitCode = 1;
} finally {
  console.log('errors in the browser:', JSON.stringify(fehler.slice(0, 10)));
  await b.close();
}
