// The floor plan and the rooms' photos on the Hauskarte (owner 2026-12-18:
// „Grundriss hinzufügen“ per floor, „Foto machen“ per room), an admin's,
// in a browser on a phone: a PDF is refused with its sentence, a plan is
// uploaded in the edit mode („Lädt hoch …“ while it goes), laid on
// Robert's map by four taps and shown over it with the segment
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

async function tippe(page, sel, fx, fy) { // the point scrolled into view first: a click lands only on the screen
  await page.locator(sel).evaluate((i, f) => { const r = i.getBoundingClientRect(); window.scrollBy(0, r.top + r.height * f - innerHeight / 2); }, fy);
  const r = await page.locator(sel).boundingBox();
  await page.mouse.click(r.x + r.width * fx, r.y + r.height * fy);
}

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
  // laid on the map: two points on the plan, the same two on the map
  await page.getByRole('link', { name: 'Auf die Karte legen' }).click();
  const stand = page.locator('.ausrichten-stand');
  await expect(stand).toHaveText('Tipp Punkt 1 auf dem Grundriss an.');
  const speichern = page.locator('#ausrichten').getByRole('button', { name: 'Speichern' });
  await expect(speichern).toBeDisabled();
  await expect.poll(() => page.locator('[data-was=k] img').evaluate((i) => i.complete && i.naturalWidth > 0)).toBe(true);
  await tippe(page, '[data-was=g] img', 0.1, 0.1);
  await tippe(page, '[data-was=k] img', 0.5, 0.5); // the map's turn is not yet: ignored
  await expect(stand).toHaveText('Tipp Punkt 2 auf dem Grundriss an.');
  await tippe(page, '[data-was=g] img', 0.9, 0.9);
  await expect(stand).toHaveText('Tipp jetzt Punkt 1 auf der Karte an.');
  await tippe(page, '[data-was=k] img', 0.2, 0.2);
  await tippe(page, '[data-was=k] img', 0.8, 0.7);
  await expect(stand).toHaveText('Alle vier Punkte sind gesetzt. Speichern legt den Grundriss auf die Karte.');
  await expect(page.locator('.marke')).toHaveCount(4);
  await bild(page, info, 'grundriss-ausrichten.png', { fullPage: true });
  await page.getByRole('button', { name: 'Neu anfangen' }).click();
  await expect(page.locator('.marke')).toHaveCount(0);
  await expect(speichern).toBeDisabled();
  await tippe(page, '[data-was=g] img', 0.1, 0.1);
  await tippe(page, '[data-was=g] img', 0.9, 0.9);
  await tippe(page, '[data-was=k] img', 0.2, 0.2);
  await tippe(page, '[data-was=k] img', 0.8, 0.7);
  await speichern.click();
  await expect(page).toHaveURL(/grundriss=1/);
  await expect(page.getByText('Der Grundriss liegt jetzt auf der Karte.', { exact: false })).toBeVisible();
  const chip = page.locator('.ebenen-wahl button', { hasText: 'Grundriss' });
  await expect(chip).toHaveAttribute('aria-pressed', 'true');
  const plan = page.locator('figure.hauskarte .ebene.grundriss img');
  await expect(plan).toBeVisible();
  // the plan's first corner (10 %, 10 %) sits where the map's first point was tapped (20 %, 20 %)
  const [k, ecke] = await Promise.all([page.locator('figure.hauskarte > img').boundingBox(), plan.evaluate((i) => {
    const r = i.getBoundingClientRect(), m = new DOMMatrix(getComputedStyle(i).transform), p = m.transformPoint(new DOMPoint(i.offsetWidth * 0.1, i.offsetHeight * 0.1));
    const o = i.parentElement.getBoundingClientRect(); return { x: o.x + p.x, y: o.y + p.y, w: r.width };
  })]);
  expect(Math.abs(ecke.x - (k.x + k.width * 0.2)), 'x of the first point').toBeLessThan(3);
  expect(Math.abs(ecke.y - (k.y + k.height * 0.2)), 'y of the first point').toBeLessThan(3);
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
