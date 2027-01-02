// Pictures of the experiment homes#702 on a bare Home Assistant: Homes in its
// menu, a new display let in by the number, the lamp switched on its picture.
// Runs after scripts/ha-app/pruefen.py, which leaves the way in.
import { readFileSync } from 'node:fs';
import { chromium } from '@playwright/test';

const HA = 'http://127.0.0.1:8123', aus = process.env.AUS;
const { token, app, archiv, setup } = JSON.parse(readFileSync('/tmp/lauf.json', 'utf8'));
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
  let frame = await (async () => {
    for (let i = 0; i < 60; i++) {
      const f = p.frames().find(f => f.url().includes('hassio_ingress'));
      if (f) return f;
      await p.waitForTimeout(1000);
    }
    throw new Error('no panel');
  })();
  await frame.getByRole('link', { name: 'Einkauf' }).waitFor({ timeout: 30000 });
  await p.screenshot({ path: `${aus}/0-start.png` });
  for (const [name, bild] of [['Räume', 'l-raeume'], ['Personen', 'm-personen'], ['Einkauf', 'a-einkauf'], ['Notizen', 'b-notizen'], ['Hören', 'c-hoeren'], ['Fragen', 'j-fragen'], ['Musik', 'g-musik'], ['Kontakte', 'h-kontakte'], ['Dienste', 'i-dienste'], ['Wer ist da', 'd-wer'], ['NFC-Tags', 'e-tags'], ['Gäste', 'f-gaeste']]) {
    await frame.getByRole('link', { name: 'Einkauf', exact: true }).waitFor(); // the start is there again
    if (!await frame.getByRole('link', { name, exact: true }).count()) { console.log('no tile', name); continue; }
    await frame.getByRole('link', { name, exact: true }).click();
    await frame.locator('#teil').waitFor(); await p.waitForTimeout(1500);
    await p.screenshot({ path: `${aus}/${bild}.png` });
    await frame.getByRole('link', { name: 'Zurück zur Übersicht' }).click();
  }
  for (const [pfad, was, bild] of [['einkauf-rezepte', 'Rezepte', 'n-menue-einkauf'], ['hoeren', 'Musik', 'o-menue-hoeren']]) { // the entries of the menu itself
    await p.goto(`${HA}/${pfad}`);
    const e = p.frameLocator('iframe');
    await e.locator('.worte a[aria-current]').waitFor({ timeout: 40000 }); await p.waitForTimeout(2500);
    await p.screenshot({ path: `${aus}/${bild}.png` });
    await e.locator('.worte').getByRole('link', { name: was }).click(); await p.waitForTimeout(1500);
    await p.screenshot({ path: `${aus}/${bild}-2.png` });
  }
  for (const [pfad, bild] of [['home', 'p-zuhause'], ['energy', 'q-energie'], ['config/dashboard', 'r-einstellungen'], ['calendar', 's-kalender']]) {
    await p.goto(`${HA}/${pfad}`); await p.waitForTimeout(5000); await p.screenshot({ path: `${aus}/${bild}.png` });
  }
  await p.emulateMedia({ colorScheme: 'dark' });
  for (const [pfad, bild] of [['einkauf-rezepte', 't-dunkel-einkauf'], ['home', 'u-dunkel-zuhause'], ['config/dashboard', 'v-dunkel-einstellungen']]) {
    await p.goto(`${HA}/${pfad}`); await p.waitForTimeout(6000); await p.screenshot({ path: `${aus}/${bild}.png` });
  }
  await p.setViewportSize({ width: 390, height: 800 }); await p.goto(`${HA}/hoeren`); await p.waitForTimeout(6000); await p.screenshot({ path: `${aus}/w-handy.png` });
  await p.setViewportSize({ width: 1100, height: 760 }); await p.emulateMedia({ colorScheme: 'light' });
  await p.goto(`${HA}/${app}`); await p.waitForTimeout(5000);
  frame = p.frames().find(f => f.url().includes('hassio_ingress'));
  await frame.getByRole('link', { name: 'Displays' }).click();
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
  const karte = frame.locator('#liste section').filter({ hasText: 'Neu, noch ohne Raum' });
  await karte.waitFor({ timeout: 15000 });
  const wahl = karte.locator('select');
  await wahl.selectOption('Testküche');
  await d.waitForTimeout(2500); // it must notice by itself
  await d.screenshot({ path: `${aus}/4-display-raum.png` });
  const steht = await frame.locator('#liste section').filter({ hasText: 'Testküche' }).count();
  console.log('displays in the room:', steht);
  const tipp = async (x, y, name) => { // on the picture's own 600 by 800
    const r = await d.locator('#bild').boundingBox(), m = Math.min(r.width / 600, r.height / 800);
    await d.mouse.click(r.x + (r.width - 600 * m) / 2 + x * m, r.y + (r.height - 800 * m) / 2 + y * m);
    await d.waitForTimeout(2000);
    await d.screenshot({ path: `${aus}/${name}.png` });
  };
  await tipp(335, 155, '6-einkaufen');
  await tipp(469, 155, '7-raum');
  await p.screenshot({ path: `${aus}/5-panel-danach.png` });
  if (archiv) {
    await p.goto(`${HA}/${archiv}`); await p.waitForTimeout(6000);
    const a = p.frames().find(f => f.url().includes('hassio_ingress'));
    await p.screenshot({ path: `${aus}/k-archiv.png` });
    const n = a.locator('a[href$="/nachrichten"]').first();
    if (await n.count()) { await n.click(); await p.setViewportSize({ width: 1500, height: 900 }); await p.waitForTimeout(1500); await a.getByText('Everything', { exact: true }).first().click({ timeout: 30000 }); await a.getByText('Treffpunkt Leuchtturm').first().click({ timeout: 30000 }); await p.waitForTimeout(1500); await p.screenshot({ path: `${aus}/l-nachrichten.png` }); }
    else console.log('the archive offers no way to the messages');
  }
  if (setup) {
    await p.setViewportSize({ width: 1100, height: 760 });
    await p.goto(`${HA}/${setup}`); await p.waitForTimeout(6000);
    await p.screenshot({ path: `${aus}/p-setup.png` });
  }
  console.log('looked at: ok');
} catch (e) {
  console.log('looked at: NOT', e.message);
  await p.screenshot({ path: `${aus}/x-fehler.png` });
  process.exitCode = 1;
} finally {
  console.log('errors in the browser:', JSON.stringify(fehler.slice(0, 10)));
  await b.close();
}
