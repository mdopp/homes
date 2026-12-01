// A name's whole way, case by case (faelle.js): the contact made on a real Android, sent into Homes'
// mirror (a real Radicale) by the app's own export, asked by a link, answered on the guest's form,
// decided by the owner, written by the app's own correction run — then checked at three places
// exactly: the phone's StructuredName row and display name, the card in the mirror (N, FN, by GET
// from Radicale) and Homes' contact page; and the next export changes nothing and keeps the UID.
// Every check is soft: a case reports all of them (zusammenfassung.js makes the table).
//
// erwartet-rot.json names the cases today's code fails (Namen-Entwurf PR 2, „erst rot“): they are
// test.fail() — the run stays green while exactly they fail, and turns red when one of them passes
// (take it out of the list) or another fails. PR 8 of the plan empties the list.
const { test, expect, devices } = require('@playwright/test');
const fs = require('fs');
const path = require('path');
const FAELLE = require('./faelle');
const { Telefon } = require('./telefon');

const ERWARTET_ROT = JSON.parse(fs.readFileSync(path.join(__dirname, 'erwartet-rot.json'), 'utf8'));
const AUS = process.env.NAMEN_AUS || path.join(__dirname, 'namen-aus');
const RADICALE = process.env.RADICALE_URL || 'http://127.0.0.1:5232';
const app = { headers: { Authorization: 'Bearer demo' } };
const TEILE = ['praefix', 'vorname', 'weitere', 'nachname', 'suffix'];

const nfc = (s) => (s == null || s === '' ? null : String(s).normalize('NFC'));
const leer = (s) => nfc(s) ?? '';

// ohneZusatz is the display name a without the suffix s as Android or Homes put it after the name.
function ohneZusatz(a, s) {
  if (!a || !s) return a;
  for (const t of [`, ${s}`, ` (${s})`, ` ${s}`]) if (a.endsWith(t)) return a.slice(0, -t.length);
  return a;
}

// teile picks keys of a name row, empty as null, NFC.
function teile(z, keys) {
  const o = {};
  for (const k of keys) o[k] = k === 'data_version' ? (z?.[k] ?? null) : nfc(z?.[k]);
  return o;
}

// zeileDer is the row whose name counts (the plan's rule 3): the one Android shows when writable, else the first writable.
function zeileDer(stand) {
  const w = (stand?.roh || []).filter((r) => !r.nur_lesen && r.name);
  return w.find((r) => r.raw_id === stand?.kontakt?.name_raw_contact_id) || w[0] || null;
}

// karten parses vCards: each card's properties (the first of a name), N as its five parts unescaped.
function karten(text) {
  const out = [];
  const zeilen = text.replace(/\r?\n[ \t]/g, '').split(/\r?\n/);
  let k = null;
  for (const l of zeilen) {
    if (/^BEGIN:VCARD$/i.test(l)) k = {};
    else if (/^END:VCARD$/i.test(l)) { if (k) out.push(k); k = null; } else if (k) {
      const i = l.indexOf(':');
      if (i < 0) continue;
      const name = l.slice(0, i).split(';')[0].toUpperCase();
      const wert = l.slice(i + 1);
      if (name in k) continue;
      k[name] = name === 'N' ? wert.split(/(?<!\\);/).map((p) => p.replace(/\\([,;\\])/g, '$1')).concat(['', '', '', '', '']).slice(0, 5) : wert.replace(/\\([,;\\])/g, '$1');
    }
  }
  return out;
}

async function spiegel(request) {
  const r = await request.get(`${RADICALE}/anna/handy-kontakte/`, { headers: { Authorization: 'Basic ' + Buffer.from('homes:demo').toString('base64') } });
  return r.ok() ? karten(await r.text()) : [];
}

function uidVon(stand) {
  return stand?.karte ? karten(stand.karte)[0]?.UID ?? null : null;
}

// gast answers the link as the case's guest does: on a form that shows the name as it stands with
// „Stimmt so“ / „Ändern“ (the plan), or on today's two fields.
async function gast(browser, link, fall, vorher, pruefe, nr) {
  // each guest from a phone of their own: the public form's throttle counts per address (X-Forwarded-For, as Caddy sets it)
  const ctx = await browser.newContext({ ...devices['Pixel 7'], locale: 'de-DE', extraHTTPHeaders: { 'X-Forwarded-For': `198.51.100.${nr + 1}` } });
  const g = await ctx.newPage();
  try {
    await g.goto(link);
    const text = nfc(await g.locator('main').innerText()) || '';
    const wert = async (n) => (await g.locator(`input[name=${n}]`).count() ? nfc(await g.locator(`input[name=${n}]`).first().inputValue()) : null);
    const gezeigt = { text: text.slice(0, 160), vorname: await wert('vorname'), nachname: await wert('nachname') };
    // the row's display name (Anhang B: DISPLAY_NAME → FN → „So steht es“), the owner's Zusatz — the suffix, Anhang B: „Gastformular: nie“ —
    // aside as Android composes it („…, Kita“) or Homes did („… (Kita)“): one check cannot ask for „Thomas Müller, Kita“ and never „Kita“
    const z = zeileDer(vorher)?.name;
    const anzeige = z ? ohneZusatz(nfc(z.anzeige), nfc(z.suffix)) : nfc(vorher?.kontakt?.anzeige);
    pruefe('formular', 'zeigt den Namen, wie er auf dem Telefon steht', text.includes(anzeige) ? anzeige : gezeigt, anzeige);
    const nie = fall.gast.nieImFormular;
    if (nie) {
      const drin = text.includes(nie) || Object.values(gezeigt).some((v) => v && v.includes(nie));
      pruefe('formular', `zeigt den Zusatz des Besitzers „${nie}“ nicht`, drin ? gezeigt : 'nicht da', 'nicht da');
    }
    const stimmtNeu = g.getByRole('button', { name: 'Stimmt so', exact: true });
    const neu = (await stimmtNeu.count()) > 0;
    // a guest "repairs" only a name shown split into the fields (the field bug); empty fields leave it as it is
    const repariert = fall.gast.repariert && (gezeigt.vorname || gezeigt.nachname) ? fall.gast.repariert : null;
    if (fall.gast.stimmt && neu) await stimmtNeu.click();
    else if (fall.gast.stimmt && !repariert) await g.getByRole('button', { name: 'Alles stimmt so' }).click();
    else {
      if (neu) await g.getByRole('button', { name: 'Ändern', exact: true }).click();
      const tippt = { ...(fall.gast.aendern || repariert) };
      // a field the form left empty is filled with the guest's whole name, as a person would
      const d = fall.danach || {};
      const ohneWeitere = !(await g.locator('input[name=weitere]').count());
      const ganz = { vorname: [d.vorname, ohneWeitere ? d.weitere : null].filter(Boolean).join(' '), nachname: d.nachname || '' };
      for (const feld of ['vorname', 'nachname']) {
        if (!(feld in tippt) && ganz[feld] && (await wert(feld)) === null && (await g.locator(`input[name=${feld}]`).count())) tippt[feld] = ganz[feld];
      }
      for (const [feld, v] of Object.entries(tippt)) {
        const f = g.locator(`input[name=${feld}]`);
        if (!(await f.count())) { pruefe('formular', `hat ein Feld „${feld}“`, false, true); continue; }
        await f.first().fill(v);
      }
      await g.getByRole('button', { name: /^(Änderungen senden|Senden)$/ }).first().click();
    }
    const danke = await g.getByRole('heading', { name: /Danke/ }).waitFor({ timeout: 15_000 }).then(() => true, () => false);
    pruefe('formular', 'die Antwort kommt an („Danke“)', danke ? 'Danke' : (nfc(await g.locator('main').innerText()) || '').slice(0, 200), 'Danke');
  } finally {
    await ctx.close();
  }
}

// besitzer takes the answer on the contact's page (today: „Ausgewählte übernehmen“); false when there was none to take.
async function besitzer(page, uid) {
  await page.goto(`/kontakte/privat/${encodeURIComponent(uid)}`);
  const nimm = page.getByRole('button', { name: 'Ausgewählte übernehmen' });
  if (!(await nimm.count())) return false;
  await nimm.click();
  await expect(nimm).toHaveCount(0, { timeout: 15_000 }).catch(() => {});
  return true;
}

function pruefeTelefon(fall, vorher, nachher, pruefe) {
  const schluessel = [...TEILE, 'anzeige', 'phon_vorname', 'phon_weitere', 'phon_nachname', 'data_version'];
  const zv = zeileDer(vorher);
  for (const r of vorher.roh) {
    const n = nachher.roh.find((x) => x.raw_id === r.raw_id);
    if (fall.danach && zv && r.raw_id === zv.raw_id) {
      const keys = Object.keys(fall.danach);
      pruefe('telefon', 'die Namenszeile nach der Korrektur', teile(n?.name, keys), teile(fall.danach, keys));
    } else {
      pruefe('telefon', `Roh-Kontakt ${r.konto_typ || 'Telefon'}${r.nur_lesen ? ' (nur lesen)' : ''} unverändert`, teile(n?.name, schluessel), teile(r.name, schluessel));
    }
  }
  pruefe('telefon', 'Anzeigename des Kontakts', nfc(nachher.kontakt?.anzeige), fall.danach ? nfc(fall.anzeige ?? nachher.kontakt?.anzeige) : nfc(vorher.kontakt?.anzeige));
}

async function pruefeSpiegel(request, uid, nachher, pruefe) {
  const alle = await spiegel(request);
  pruefe('spiegel', 'eine Karte für den Kontakt', alle.length, 1);
  const k = alle.find((c) => c.UID === uid);
  pruefe('spiegel', 'die Karte unter der UID vom Anfang', k ? uid : alle.map((c) => c.UID), uid);
  const z = zeileDer(nachher)?.name;
  if (z) pruefe('spiegel', 'N = die Teile der Zeile, 1:1, NFC', k?.N ?? null, [z.nachname, z.vorname, z.weitere, z.praefix, z.suffix].map(leer));
  pruefe('spiegel', 'FN = der Anzeigename derselben Zeile, NFC', k?.FN ?? null, leer(z?.anzeige ?? nachher.kontakt?.anzeige));
  if (z?.phon_vorname || z?.phon_nachname) {
    pruefe('spiegel', 'die Lautschrift', [k?.['X-PHONETIC-FIRST-NAME'] ?? null, k?.['X-PHONETIC-LAST-NAME'] ?? null], [nfc(z.phon_vorname), nfc(z.phon_nachname)]);
  }
}

test.beforeAll(() => fs.mkdirSync(AUS, { recursive: true }));

for (const fall of FAELLE) {
  test(fall.id, async ({ page, browser, request }) => {
    if (ERWARTET_ROT[fall.id]) test.fail(true, ERWARTET_ROT[fall.id]);
    const ergebnis = { id: fall.id, was: fall.was, erwartetRot: ERWARTET_ROT[fall.id] || null, pruefungen: [] };
    const pruefe = (ort, was, ist, soll) => {
      const ok = JSON.stringify(ist) === JSON.stringify(soll);
      ergebnis.pruefungen.push({ ort, was, ok, ist, soll });
      expect.soft(ist, `${ort}: ${was}`).toEqual(soll);
    };
    const t = new Telefon(fall.id);
    try {
      // 1–2: the contact on the phone, „Kontakte übertragen“ into the mirror
      const vorher = t.anlegen(fall.telefon);
      t.hochladen();
      const uid = uidVon(vorher);
      // changed on the phone after its last backup (owner 2026-12-01): the mirror is stale from here on
      if (fall.vorLink) t.aendern(fall.vorLink.roh, fall.vorLink.werte, fall.vorLink.firma);
      expect(uid, 'the phone exports the contact').toBeTruthy();
      // 3: the link, as the app's „Daten erfragen“ asks for it
      const r = await request.post('/napi/kontakte/fragen', { ...app, data: { uid } });
      expect(r.status(), await r.text()).toBe(200);
      const { link } = await r.json();
      // 4: the guest
      await gast(browser, link, fall, vorher, pruefe, FAELLE.indexOf(fall));
      if (fall.dazwischen) t.aendern(fall.dazwischen.roh, fall.dazwischen.werte, fall.dazwischen.firma);
      // 5–6: the owner decides, the phone writes
      await besitzer(page, uid);
      if (fall.halb) {
        t.korrigierenHalb();
        const halb = t.lesen();
        for (const r0 of vorher.roh) {
          const n = halb.roh.find((x) => x.raw_id === r0.raw_id);
          pruefe('telefon', 'halb abgelehnt: nichts geschrieben', teile(n?.name, [...TEILE, 'data_version']), teile(r0.name, [...TEILE, 'data_version']));
        }
        // the page says it honestly and offers it again: one tap, and the phone writes it
        await page.goto(`/kontakte/privat/${encodeURIComponent(uid)}`);
        const nochmal = page.getByRole('button', { name: /eintragen|noch einmal|übernehmen/i });
        pruefe('seite', 'halb abgelehnt: bietet die Änderung noch einmal an', (await nochmal.count()) > 0, true);
        if (await nochmal.count()) {
          await nochmal.first().click();
          await page.waitForLoadState('networkidle');
        }
      }
      t.korrigieren();
      const konflikt = fall.konflikt || fall.dazwischen;
      if (fall.konflikt) { // checked fresh before it wrote: the phone keeps what it has
        const st = t.lesen();
        const k = fall.konflikt;
        if (k.telefon) pruefe('telefon', 'frisch geprüft: nichts Falsches geschrieben', teile(zeileDer(st)?.name, Object.keys(k.telefon)), teile(k.telefon, Object.keys(k.telefon)));
        if (k.firma) pruefe('telefon', 'frisch geprüft: die Firma nicht überschrieben', nfc(st.firma), nfc(k.firma));
      }
      if (fall.keinKonflikt) {
        await page.goto(`/kontakte/privat/${encodeURIComponent(uid)}`);
        pruefe('seite', 'kein Konflikt: nichts zu entscheiden', await page.getByRole('button', { name: / (eintragen|lassen)$/ }).count(), 0);
      }
      if (konflikt) {
        await page.goto(`/kontakte/privat/${encodeURIComponent(uid)}`);
        const text = nfc(await page.locator('body').innerText()) || '';
        const { jetzt, gast: b } = konflikt;
        pruefe('seite', 'Konflikt: zeigt beide Namen', [text.includes(jetzt), text.includes(b)], [true, true]);
        const eintragen = page.getByRole('button', { name: `${b} eintragen` });
        const zwei = (await eintragen.count()) > 0 && (await page.getByRole('button', { name: `${jetzt} lassen` }).count()) > 0;
        pruefe('seite', `Konflikt: zwei Knöpfe „${b} eintragen“ / „${jetzt} lassen“`, zwei, true);
        const tipp = zwei ? eintragen : page.getByRole('button', { name: 'Trotzdem so eintragen' });
        if (await tipp.count()) {
          await tipp.first().click();
          await page.waitForLoadState('networkidle');
        }
        t.korrigieren();
      }
      // 7: three places
      const nachher = t.lesen();
      pruefeTelefon(fall, vorher, nachher, pruefe);
      await pruefeSpiegel(request, uid, nachher, pruefe);
      if (fall.firma) {
        pruefe('telefon', 'die Firma', nfc(nachher.firma), nfc(fall.firma));
        const k = (await spiegel(request)).find((c) => c.UID === uid);
        pruefe('spiegel', 'ORG = die Firma', nfc((k?.ORG ?? '').split(/(?<!\\);/)[0]), nfc(fall.firma));
      }
      await page.goto(`/kontakte/privat/${encodeURIComponent(uid)}`); // the contact as Homes knows it
      pruefe('seite', 'der Name auf Homes\' Kontaktseite', nfc((await page.locator('h1').first().innerText().catch(() => '')).trim()), nfc(fall.seite));
      // 8: the next export changes nothing, and the UID stayed
      const e = t.hochladen().hochgeladen;
      pruefe('export', 'der nächste Export ändert nichts', { neu: e?.neu, geaendert: e?.geaendert, entfernt: e?.entfernt }, { neu: 0, geaendert: 0, entfernt: 0 });
      pruefe('export', 'dieselbe UID', uidVon(t.lesen()), uid);
    } catch (err) {
      ergebnis.abbruch = String(err).slice(0, 500);
      // a case that could not run to its checks is no expected red: the run says so
      test.info().expectedStatus = 'passed';
      throw err;
    } finally {
      fs.writeFileSync(path.join(AUS, `${fall.id}.json`), JSON.stringify(ergebnis, null, 1));
      t.weg();
    }
  });
}

// „Seite frisch“ (owner 2026-12-01): the phone changed the contact after its last backup; its page in Homes says how old
// its card is while no app listens („Stand vom …“), and opened while the app's live stream is open it asks the phone,
// says „aktualisiert gerade …“ and shows the fresh card when it comes — without a reload.
test('seite-frisch', async ({ page, request }) => {
  const ergebnis = { id: 'seite-frisch', was: 'Seite frisch: die Kontaktseite holt die Karte vom Telefon, „Stand vom …“ ohne Verbindung', erwartetRot: null, pruefungen: [] };
  const pruefe = (ort, was, ist, soll) => {
    ergebnis.pruefungen.push({ ort, was, ok: JSON.stringify(ist) === JSON.stringify(soll), ist, soll });
    expect.soft(ist, `${ort}: ${was}`).toEqual(soll);
  };
  const t = new Telefon('seite-frisch');
  const h1 = async () => nfc((await page.locator('h1').first().innerText().catch(() => '')).trim());
  try {
    const vorher = t.anlegen({ roh: [{ name: { vorname: 'Anna', nachname: 'Berg' } }] });
    t.hochladen();
    const uid = uidVon(vorher);
    expect(uid, 'the phone exports the contact').toBeTruthy();
    t.aendern(0, { nachname: 'Bergmann', anzeige: null });
    const pfad = `/kontakte/privat/${encodeURIComponent(uid)}`;
    await page.goto(pfad);
    const ohne = nfc(await page.locator('body').innerText()) || '';
    pruefe('seite', 'ohne Verbindung: „Stand vom …“, eine Zeile', (ohne.match(/Stand vom \d\d\.\d\d\., \d\d:\d\d/) || [null])[0] !== null, true);
    pruefe('seite', 'ohne Verbindung: der Name der letzten Sicherung', await h1(), 'Anna Berg');
    const strom = t.strom(90);
    let gesehen = false;
    for (let i = 0; i < 40 && !gesehen; i++) {
      await page.goto(pfad);
      if ((nfc(await page.locator('body').innerText()) || '').includes('aktualisiert gerade')) gesehen = true;
      else if ((await h1()) === 'Anna Bergmann') break;
      else await page.waitForTimeout(1500);
    }
    pruefe('seite', '„aktualisiert gerade …“, solange die Karte kommt', gesehen, true);
    await expect(page.locator('h1').first()).toHaveText('Anna Bergmann', { timeout: 30_000 }).catch(() => {});
    pruefe('seite', 'die frische Karte, ohne neu zu laden', await h1(), 'Anna Bergmann');
    pruefe('seite', 'danach kein „aktualisiert gerade …“ mehr', (nfc(await page.locator('body').innerText()) || '').includes('aktualisiert gerade'), false);
    const nach = await strom;
    pruefe('telefon', 'eine Karte geschickt', nach.karten, 1);
    await pruefeSpiegel(request, uid, t.lesen(), pruefe);
  } catch (err) {
    ergebnis.abbruch = String(err).slice(0, 500);
    throw err;
  } finally {
    fs.writeFileSync(path.join(AUS, 'seite-frisch.json'), JSON.stringify(ergebnis, null, 1));
    t.weg();
  }
});
