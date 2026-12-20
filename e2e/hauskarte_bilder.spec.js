// The floor plan and the rooms' photos on the Hauskarte (owner 2026-12-18:
// „Grundriss hinzufügen“ per floor, „Foto machen“ per room), an admin's,
// in a browser on a phone: a PDF is refused with its sentence, a plan is
// uploaded in the edit mode („Lädt hoch …“ while it goes), laid on
// Robert's map by hand — one finger drags, two pinch and twist, the fine
// buttons, Spiegeln, the slider, Abbrechen, Speichern's states — and shown
// over it with the segment
// „Grundriss“; a room's photo is taken in its sheet, shown as a thumbnail
// and deleted; a picture Homes cannot read, no connection and no answer in
// a minute are each said; another person sees no photo and no edit mode,
// not even in its address. Pictures of the plan on the map and of a room's photos.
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

// zeichnung is a picture drawn in the page: a floor plan's walls, or a
// room's photo, as PNG bytes.
async function zeichnung(page, breite, hoehe, plan) {
  const url = await page.evaluate(([w, h, plan]) => {
    const c = document.createElement('canvas');
    c.width = w; c.height = h;
    const g = c.getContext('2d');
    g.fillStyle = 'white'; g.fillRect(0, 0, w, h);
    g.strokeStyle = 'black'; g.lineWidth = 8;
    if (plan) { g.strokeRect(20, 20, w - 40, h - 40); g.beginPath(); g.moveTo(w / 2, 20); g.lineTo(w / 2, h - 20); g.stroke(); } else { g.fillStyle = 'teal'; g.fillRect(w / 4, h / 4, w / 2, h / 2); }
    return c.toDataURL('image/png');
  }, [breite, hoehe, plan]);
  return Buffer.from(url.split(',')[1], 'base64');
}

// finger touches the screen with the fingers' paths: each step a list of
// points, one per finger, as a phone's touch events (CDP), not a mouse.
async function finger(page, schritte) {
  const cdp = await page.context().newCDPSession(page);
  const punkte = (ps) => ps.map(([x, y], id) => ({ x, y, id, radiusX: 4, radiusY: 4, force: 1 }));
  await cdp.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: punkte(schritte[0]) });
  for (const ps of schritte.slice(1)) await cdp.send('Input.dispatchTouchEvent', { type: 'touchMove', touchPoints: punkte(ps) });
  await cdp.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
  await cdp.detach();
}

// wege are n steps from a to b, each finger on its own line.
function wege(a, b, n = 8) {
  return Array.from({ length: n + 1 }, (_, i) => a.map(([x, y], f) => [x + (b[f][0] - x) * i / n, y + (b[f][1] - y) * i / n]));
}

// lage is the alignment the page holds now, as it would send it.
async function lage(page) {
  return page.locator('#ausrichten form').evaluate((f) => ({ s: +f.s.value, w: +f.w.value, x: +f.x.value, y: +f.y.value, seite: +f.seite.value, spiegel: f.spiegel.value === '1' }));
}

// mitte is where the plan's middle lies on the map, in the map's widths.
function mitte(l, h) {
  const my = l.spiegel ? -h / 2 : h / 2, c = Math.cos(l.w) * l.s, d = Math.sin(l.w) * l.s;
  return [c * 0.5 - d * my + l.x, d * 0.5 + c * my + l.y];
}

const nah = (a, b, eps, was) => expect(Math.abs(a - b), `${was}: ${a} vs ${b}`).toBeLessThan(eps);

test('floor plan: a PDF is refused, a plan uploaded, laid on the map, shown over it, removed', async ({ page }, info) => {
  await page.goto('/hauskarte?ordnen=1&etage=eg');
  const teil = page.locator('#grundriss');
  await expect(teil.getByText('Grundriss hinzufügen')).toBeVisible();
  // a PDF: said at once, nothing sent
  await teil.locator('input[type=file]').setInputFiles({ name: 'plan.pdf', mimeType: 'application/pdf', buffer: Buffer.from('%PDF-1.4\n') });
  await expect(teil.locator('.bild-stand')).toHaveText(/Ein PDF kann Homes nicht als Grundriss nehmen/);
  // a plan: „Lädt hoch …“ while it goes (the answer held a moment), then saved
  let halten = true;
  await page.route('**/hauskarte/grundriss', async (route) => { if (halten) await new Promise((ok) => setTimeout(ok, 1500)); route.continue(); });
  await teil.locator('input[type=file]').setInputFiles({ name: 'plan.png', mimeType: 'image/png', buffer: await zeichnung(page, 800, 500, true) });
  await expect(teil.getByRole('button', { name: 'Lädt hoch …' })).toBeVisible();
  halten = false;
  await expect(page.getByText('Grundriss gespeichert.')).toBeVisible();
  await expect(page.locator('#grundriss').getByText('Der Grundriss liegt noch nicht auf der Karte von Robert.')).toBeVisible();
  await expect.poll(() => page.locator('img.grundriss-bild').evaluate((i) => i.complete && i.naturalWidth)).toBe(800);
  // laid on the map by hand: the map under the plan, half through, the plan fitted into it and centred
  await page.getByRole('link', { name: 'Auf die Karte legen' }).click();
  const teilA = page.locator('#ausrichten'), feld = teilA.locator('.ausrichten-feld'), planA = feld.locator('.ausrichten-plan');
  const speichern = teilA.getByRole('button', { name: 'Speichern' });
  await expect(speichern).toBeEnabled();
  await expect(planA).toBeVisible();
  expect(await planA.evaluate((i) => getComputedStyle(i).opacity)).toBe('0.5');
  const h = 500 / 800;
  let l = await lage(page);
  const fit = Math.min(1, l.seite / h);
  nah(l.s, fit, 1e-4, 'fitted size'); nah(l.w, 0, 1e-9, 'not turned'); nah(l.x, (1 - fit) / 2, 1e-4, 'centred x'); nah(l.y, (l.seite - fit * h) / 2, 1e-4, 'centred y');
  expect(l.spiegel).toBe(false);
  await feld.scrollIntoViewIfNeeded();
  await page.evaluate(() => window.scrollBy(0, 60));
  let r = await feld.boundingBox();
  const B = r.width, c = [r.x + r.width / 2, r.y + r.height / 2];
  // one finger drags it 40 px right, 20 px down: only the place moves
  await finger(page, wege([[c[0], c[1]]], [[c[0] + 40, c[1] + 20]]));
  let n = await lage(page);
  nah(n.x - l.x, 40 / B, 1e-3, 'dragged x'); nah(n.y - l.y, 20 / B, 1e-3, 'dragged y'); nah(n.s, l.s, 1e-9, 'size kept'); nah(n.w, l.w, 1e-9, 'turn kept');
  // two fingers apart from 100 to 150 px: half as large again, not turned
  l = n;
  await finger(page, wege([[c[0] - 50, c[1]], [c[0] + 50, c[1]]], [[c[0] - 75, c[1]], [c[0] + 75, c[1]]]));
  n = await lage(page);
  nah(n.s / l.s, 1.5, 0.02, 'pinched'); nah(n.w, l.w, 0.01, 'pinch does not turn');
  // two fingers turned 30° about their middle: 30° more, the same size
  l = n;
  const um = (g) => [[c[0] - 60 * Math.cos(g), c[1] - 60 * Math.sin(g)], [c[0] + 60 * Math.cos(g), c[1] + 60 * Math.sin(g)]];
  await finger(page, Array.from({ length: 11 }, (_, i) => um(i * Math.PI / 180 * 3)));
  n = await lage(page);
  nah((n.w - l.w) * 180 / Math.PI, 30, 1, 'twisted'); nah(n.s / l.s, 1, 0.02, 'twist keeps the size');
  // the fine buttons: a degree and a percent about the plan's middle
  l = n;
  await teilA.getByRole('button', { name: 'Um 1 Grad nach rechts drehen' }).click();
  n = await lage(page);
  nah((n.w - l.w) * 180 / Math.PI, 1, 1e-4, '↻ 1°'); nah(mitte(n, h)[0], mitte(l, h)[0], 1e-4, 'middle stays'); nah(mitte(n, h)[1], mitte(l, h)[1], 1e-4, 'middle stays');
  l = n;
  await teilA.getByRole('button', { name: 'Um 1 Grad nach links drehen' }).click();
  await teilA.getByRole('button', { name: '1 Prozent größer' }).click();
  n = await lage(page);
  nah(n.w, l.w - Math.PI / 180, 1e-4, '↺ 1°'); nah(n.s / l.s, 1.01, 1e-4, '+ 1 %');
  await teilA.getByRole('button', { name: '1 Prozent kleiner' }).click();
  nah((await lage(page)).s / n.s, 0.99, 1e-4, '− 1 %');
  // Spiegeln: turned over about its middle, pressed
  l = await lage(page);
  const spiegeln = teilA.getByRole('button', { name: 'Spiegeln' });
  await spiegeln.click();
  await expect(spiegeln).toHaveAttribute('aria-pressed', 'true');
  n = await lage(page);
  expect(n.spiegel).toBe(true);
  nah(mitte(n, h)[0], mitte(l, h)[0], 1e-4, 'mirrored middle'); nah(mitte(n, h)[1], mitte(l, h)[1], 1e-4, 'mirrored middle');
  // the mouse: the wheel scales, with shift it turns
  l = n;
  await page.mouse.move(c[0], c[1]);
  await page.mouse.wheel(0, -100);
  n = await lage(page);
  expect(n.s, 'wheel up: larger').toBeGreaterThan(l.s * 1.02);
  await page.keyboard.down('Shift'); await page.mouse.wheel(0, 100); await page.keyboard.up('Shift');
  expect(Math.abs((await lage(page)).w - n.w), 'shift and wheel: turned').toBeGreaterThan(0.02);
  // the slider: the plan clearer
  await teilA.locator('.deckkraft input').fill('80');
  expect(await planA.evaluate((i) => getComputedStyle(i).opacity)).toBe('0.8');
  await bild(page, info, 'grundriss-ausrichten.png', { fullPage: true });
  // Abbrechen: back in the edit mode, nothing kept
  await teilA.getByRole('link', { name: 'Abbrechen' }).click();
  await expect(page).toHaveURL(/ordnen=1/);
  await expect(page.locator('#grundriss').getByText('Der Grundriss liegt noch nicht auf der Karte von Robert.')).toBeVisible();
  // again: fitted again; dragged, mirrored, then a refusal, no connection, and saved
  await page.getByRole('link', { name: 'Auf die Karte legen' }).click();
  await expect(speichern).toBeEnabled();
  nah((await lage(page)).s, fit, 1e-4, 'fitted again after Abbrechen');
  await feld.scrollIntoViewIfNeeded();
  r = await feld.boundingBox();
  await finger(page, wege([[r.x + r.width / 2, r.y + 30]], [[r.x + r.width / 2 + 30, r.y + 50]]));
  await spiegeln.click();
  await teilA.getByRole('button', { name: 'Um 1 Grad nach rechts drehen' }).click();
  const gesendet = await lage(page);
  await page.route('**/hauskarte/grundriss', (route) => route.fulfill({ status: 409, contentType: 'text/plain; charset=utf-8', body: 'Die Etage, der Raum oder die Karte hat sich inzwischen geändert. Lade die Seite neu.' }));
  await speichern.click();
  await expect(page.getByText('Die Etage, der Raum oder die Karte hat sich inzwischen geändert.', { exact: false })).toBeVisible();
  await expect(speichern).toBeEnabled();
  await page.unroute('**/hauskarte/grundriss');
  await page.route('**/hauskarte/grundriss', (route) => route.abort('internetdisconnected'));
  await speichern.click();
  await expect(page.getByText('Homes ist gerade nicht erreichbar.', { exact: false })).toBeVisible();
  await expect(speichern).toBeEnabled();
  await page.unroute('**/hauskarte/grundriss');
  let halten2 = true;
  await page.route('**/hauskarte/grundriss', async (route) => { if (halten2) await new Promise((ok) => setTimeout(ok, 1500)); route.continue(); });
  await speichern.click();
  await expect(teilA.getByRole('button', { name: 'Speichert …' })).toBeDisabled();
  halten2 = false;
  await expect(page).toHaveURL(/grundriss=1/);
  await expect(page.getByText('Gespeichert. Der Grundriss liegt jetzt auf der Karte.', { exact: false })).toBeVisible();
  await page.unroute('**/hauskarte/grundriss');
  const chip = page.locator('.ebenen-wahl button', { hasText: 'Grundriss' });
  await expect(chip).toHaveAttribute('aria-pressed', 'true');
  const plan = page.locator('figure.hauskarte .ebene.grundriss img');
  await expect(plan).toBeVisible();
  // the plan's point (10 %, 10 %) sits on the map where the alignment sent puts it, turned over
  const p = [0.1, 0.1 * h], q = [p[0], -p[1]], cs = Math.cos(gesendet.w) * gesendet.s, sn = Math.sin(gesendet.w) * gesendet.s;
  const soll = [cs * q[0] - sn * q[1] + gesendet.x, sn * q[0] + cs * q[1] + gesendet.y];
  const [k, ecke] = await Promise.all([page.locator('figure.hauskarte > img').boundingBox(), plan.evaluate((i) => {
    const m = new DOMMatrix(getComputedStyle(i).transform), p = m.transformPoint(new DOMPoint(i.offsetWidth * 0.1, i.offsetHeight * 0.1));
    const o = i.parentElement.getBoundingClientRect(); return { x: o.x + p.x, y: o.y + p.y };
  })]);
  nah(ecke.x, k.x + k.width * soll[0], 3, 'x of the plan point');
  nah(ecke.y, k.y + k.width * soll[1], 3, 'y of the plan point');
  // laid again, the page starts where it lies, as it was sent
  await page.goto('/hauskarte?ausrichten=1&etage=eg');
  await expect(speichern).toBeEnabled();
  const zurueck = await lage(page);
  for (const f of ['s', 'x', 'y']) nah(zurueck[f], gesendet[f], 1e-5, `kept ${f}`);
  nah(Math.cos(zurueck.w - gesendet.w), 1, 1e-9, 'kept w');
  expect(zurueck.spiegel).toBe(true);
  await page.goto('/hauskarte?etage=eg&grundriss=1');
  await bild(page.locator('figure.hauskarte'), info, 'grundriss-auf-karte.png');
  await chip.click();
  await expect(page).not.toHaveURL(/grundriss=1/);
  await expect(page.locator('.ebene.grundriss')).toHaveCount(0);
  // removed in the edit mode, after the question
  await page.getByRole('link', { name: 'Karte bearbeiten' }).click();
  page.once('dialog', (d) => d.accept());
  await page.locator('#grundriss').getByRole('button', { name: 'Grundriss entfernen' }).click();
  await expect(page.getByText('Grundriss entfernt.')).toBeVisible();
  await expect(page.locator('#grundriss').getByText('Grundriss hinzufügen')).toBeVisible();
});

test('laying the plan: no answer in a minute is said, nothing kept', async ({ page }) => {
  await page.clock.install();
  await page.goto('/hauskarte?ordnen=1&etage=eg');
  await page.locator('#grundriss input[type=file]').setInputFiles({ name: 'plan.png', mimeType: 'image/png', buffer: await zeichnung(page, 600, 400, true) });
  await expect(page.getByText('Grundriss gespeichert.')).toBeVisible();
  await page.goto('/hauskarte?ausrichten=1&etage=eg');
  const speichern = page.locator('#ausrichten').getByRole('button', { name: 'Speichern' });
  await expect(speichern).toBeEnabled();
  await page.route('**/hauskarte/grundriss', () => {}); // an answer that never comes
  await speichern.click();
  await expect(page.locator('#ausrichten').getByRole('button', { name: 'Speichert …' })).toBeVisible();
  await page.clock.runFor(61_000);
  await expect(page.getByText('Homes hat nach einer Minute noch nicht geantwortet.', { exact: false })).toBeVisible();
  await expect(speichern).toBeEnabled();
  await page.unroute('**/hauskarte/grundriss');
  await page.clock.resume();
  await page.goto('/hauskarte?ordnen=1&etage=eg');
  await expect(page.locator('#grundriss').getByText('Der Grundriss liegt noch nicht auf der Karte von Robert.')).toBeVisible();
  page.once('dialog', (d) => d.accept());
  await page.locator('#grundriss').getByRole('button', { name: 'Grundriss entfernen' }).click();
  await expect(page.getByText('Grundriss entfernt.')).toBeVisible();
});

test('room photos: taken, a thumbnail, deleted; refusals and no answer said', async ({ page }, info) => {
  await page.goto('/hauskarte?etage=eg');
  await page.locator('.raum-marke', { hasText: 'Küche' }).click();
  const kueche = page.locator('#raum-kueche');
  await expect(kueche).toBeVisible();
  await expect(kueche.locator('input[type=file]')).toHaveAttribute('capture', 'environment');
  await kueche.locator('input[type=file]').setInputFiles({ name: 'kueche.png', mimeType: 'image/png', buffer: await zeichnung(page, 3000, 2000, false) });
  await expect(page.locator('#raum-kueche').getByText('Foto gespeichert.')).toBeVisible();
  await expect(page.locator('#raum-kueche .fotos figure')).toHaveCount(1);
  await expect(page.locator('#raum-kueche').getByRole('button', { name: 'Möbel erkennen', exact: true })).toBeVisible();
  const klein = page.locator('#raum-kueche .fotos img');
  await expect.poll(() => klein.evaluate((i) => i.complete && i.naturalWidth)).toBe(320);
  const gross = await page.locator('#raum-kueche .fotos a').getAttribute('href');
  const groesse = await page.evaluate(async (u) => { const b = await createImageBitmap(await (await fetch(u)).blob()); return [b.width, b.height]; }, gross);
  expect(groesse, 'kept at most 2048 pixels long').toEqual([2048, 1365]);
  await bild(page, info, 'raum-fotos.png');
  // a picture Homes cannot read: said at the bottom, nothing kept
  await page.locator('#raum-kueche input[type=file]').setInputFiles({ name: 'kaputt.png', mimeType: 'image/png', buffer: Buffer.from('kein Bild') });
  await expect(page.getByText('Dieses Bild kann Homes nicht lesen.', { exact: false })).toBeVisible();
  await expect(page.locator('#raum-kueche .fotos figure')).toHaveCount(1);
  // no connection
  await page.route('**/hauskarte/foto', (route) => route.abort('internetdisconnected'));
  await page.locator('#raum-kueche input[type=file]').setInputFiles({ name: 'k.png', mimeType: 'image/png', buffer: await zeichnung(page, 400, 300, false) });
  await expect(page.getByText('Homes ist gerade nicht erreichbar.', { exact: false })).toBeVisible();
  await expect(page.locator('#raum-kueche').getByRole('button', { name: 'Hochladen' })).toBeEnabled();
  await page.unroute('**/hauskarte/foto');
  // deleted, after the question
  page.once('dialog', (d) => d.accept());
  await page.locator('#raum-kueche .fotos').getByRole('button', { name: 'Löschen' }).click();
  await expect(page.locator('#raum-kueche').getByText('Foto gelöscht.')).toBeVisible();
  await expect(page.locator('#raum-kueche .fotos figure')).toHaveCount(0);
});

test('room photos: no answer in a minute is said', async ({ page }) => {
  await page.clock.install();
  await page.goto('/hauskarte?etage=eg&raum=flur');
  await page.route('**/hauskarte/foto', () => {}); // an answer that never comes
  await expect(page.locator('#raum-flur')).toBeVisible();
  await page.locator('#raum-flur input[type=file]').setInputFiles({ name: 'f.png', mimeType: 'image/png', buffer: await zeichnung(page, 400, 300, false) });
  await expect(page.locator('#raum-flur').getByRole('button', { name: 'Lädt hoch …' })).toBeVisible();
  await page.clock.runFor(61_000);
  await expect(page.getByText('Homes hat nach einer Minute noch nicht geantwortet.', { exact: false })).toBeVisible();
});

test('another person sees no photos and no edit mode', async ({ page, context }) => {
  await context.addCookies([{ name: 'wer', value: 'ben', url: 'http://127.0.0.1:8651' }]);
  await page.goto('/hauskarte?ordnen=1&etage=eg&raum=kueche');
  await expect(page.locator('figure.hauskarte:not(.ordnen)')).toBeVisible();
  await expect(page.locator('#raum-kueche')).toBeVisible();
  await expect(page.locator('#grundriss, .raum-fotos, a.stift, p.offen, #ablage')).toHaveCount(0);
  const r = await page.request.get('/hauskarte/daten');
  expect(r.status()).toBe(403);
});
