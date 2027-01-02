// The first start of Homes on a NAS, as a person does it (scripts/nas/pruefen.sh).
import { chromium } from '@playwright/test';
const [wo, aus] = process.argv.slice(2), HA = `http://${wo}:8123`, name = 'anna', wort = 'ein-Versuch-1';
const t0 = Date.now(), sagt = (...x) => console.log(`[${Math.round((Date.now() - t0) / 1000)} s]`, ...x);
const b = await chromium.launch(), p = await (await b.newContext({ viewport: { width: 1100, height: 760 }, locale: 'de-DE', colorScheme: 'dark' })).newPage();
const bild = n => p.screenshot({ path: `${aus}/${n}.png` });
try {
  for (let i = 0; ; i++) { try { await p.goto(`http://${wo}:8650/`); break; } catch (e) { if (i > 30) throw e; await p.waitForTimeout(1000); } }
  await p.getByText('Lege zuerst dein Konto').waitFor({ timeout: 240000 });
  await bild('1-konto'); sagt('Home Assistant is up');
  const a = await fetch(`${HA}/api/onboarding/users`, { method: 'POST', body: JSON.stringify({ client_id: HA + '/', name: 'Anna', username: name, password: wort, language: 'de' }) });
  if (!a.ok) throw new Error('the first account: ' + a.status);
  const { auth_code } = await a.json();
  const { access_token } = await (await fetch(`${HA}/auth/token`, { method: 'POST', body: new URLSearchParams({ grant_type: 'authorization_code', client_id: HA + '/', code: auth_code }) })).json();
  for (const s of ['core_config', 'analytics', 'integration'])
    await fetch(`${HA}/api/onboarding/${s}`, { method: 'POST', headers: { Authorization: 'Bearer ' + access_token }, body: JSON.stringify({ client_id: HA + '/', redirect_uri: HA + '/' }) });
  await p.getByRole('link', { name: 'Anmelden' }).click({ timeout: 30000 });
  const anmelden = async () => { await p.locator('input[name=username]').fill(name, { timeout: 30000 }); await p.locator('input[name=password]').fill(wort); await p.keyboard.press('Enter'); };
  await anmelden(); sagt('signed in');
  await p.getByText('Homes ist fertig').waitFor({ timeout: 240000 });
  await bild('2-fertig'); sagt('Homes is in the menu');
  await p.getByRole('link', { name: 'Home Assistant öffnen' }).click();
  await anmelden(); await p.waitForTimeout(6000);
  await p.getByRole('button', { name: 'Bestätigen' }).first().click({ timeout: 3000 }).catch(() => {}); // a changed http setting asks for it
  await p.goto(`${HA}/notizen-dokumente`);
  const f = p.frameLocator('iframe');
  await f.getByRole('button', { name: 'Neue Notiz' }).click({ timeout: 15000 }); await bild('3-notiz');
  await p.goto(`${HA}/zuhause`); await p.waitForTimeout(4000); await bild('4-zuhause');
  const t = await f.locator('body').innerText();
  if (t.includes('nicht zu Hause')) throw new Error('a device in the network counts as outside');
  await p.goto(`${HA}/homes-setup`);
  await f.getByRole('heading', { name: 'Neu im Haus' }).waitFor({ timeout: 20000 }); await p.waitForTimeout(1500); await bild('5-setup');
  await f.getByRole('link', { name: /Personen/ }).click();
  await f.getByText('Anna').first().waitFor({ timeout: 20000 }); await bild('6-personen');
  await f.getByRole('link', { name: 'Zurück zu Homes Setup' }).click();
  await f.getByRole('link', { name: /Displays/ }).click();
  await f.getByRole('heading', { name: 'Displays' }).waitFor({ timeout: 20000 });
  await f.getByRole('link', { name: 'Zurück' }).click();
  await f.getByRole('heading', { name: 'Homes Setup' }).waitFor({ timeout: 20000 });
  sagt('looked at: ok');
} catch (e) { sagt('NOT', e.message); await bild('x-fehler'); process.exitCode = 1; } finally { await b.close(); }
