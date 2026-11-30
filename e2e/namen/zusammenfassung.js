// The table of a name's whole way: each case → Formular / Telefon / Spiegel / Seite / Export, ok or
// FAIL, and below it every FAIL with what was there and what should be. Read from the cases' JSON
// (namen.spec.js), printed and, in CI, added to the job's summary.
const fs = require('fs');
const path = require('path');

const AUS = process.argv[2] || process.env.NAMEN_AUS || path.join(__dirname, 'namen-aus');
const ORTE = ['formular', 'telefon', 'spiegel', 'seite', 'export'];
const faelle = require('./faelle').map((f) => f.id);
const zeilen = ['| Fall | Formular | Telefon | Spiegel | Seite | Export | erwartet |', '|---|---|---|---|---|---|---|'];
const fehler = [];
let rot = 0;
for (const id of faelle) {
  const p = path.join(AUS, `${id}.json`);
  if (!fs.existsSync(p)) { zeilen.push(`| ${id} | – | – | – | – | – | nicht gelaufen |`); continue; }
  const e = JSON.parse(fs.readFileSync(p, 'utf8'));
  const zelle = (ort) => {
    const ps = e.pruefungen.filter((x) => x.ort === ort);
    if (!ps.length) return e.abbruch ? 'abgebrochen' : '–';
    return ps.every((x) => x.ok) ? 'ok' : '**FAIL**';
  };
  const schlecht = e.pruefungen.filter((x) => !x.ok);
  if (schlecht.length || e.abbruch) rot++;
  zeilen.push(`| ${id} | ${ORTE.map(zelle).join(' | ')} | ${e.erwartetRot ? 'rot erwartet' : 'grün erwartet'} |`);
  const nfc = (v) => JSON.stringify(v).normalize('NFC');
  for (const x of schlecht) {
    const nurForm = nfc(x.ist) === nfc(x.soll) ? ' (gleich gelesen, aber zerlegte Umlaute, NFD, statt NFC)' : '';
    fehler.push(`- **${id}** · ${x.ort}: ${x.was} — ist \`${JSON.stringify(x.ist)}\`, soll \`${JSON.stringify(x.soll)}\`${nurForm}`);
  }
  if (e.abbruch) fehler.push(`- **${id}** · abgebrochen: ${e.abbruch.replace(/\n/g, ' ')}`);
}
const erwartet = faelle.filter((id) => { try { return JSON.parse(fs.readFileSync(path.join(AUS, `${id}.json`), 'utf8')).erwartetRot; } catch { return false; } }).length;
const text = [`### Namen: der ganze Weg — ${rot} von ${faelle.length} Fällen rot (${erwartet} rot erwartet, erwartet-rot.json)`, '', ...zeilen, '', ...(fehler.length ? ['#### Was nicht stimmt', '', ...fehler] : [])].join('\n') + '\n';
process.stdout.write(text);
if (process.env.GITHUB_STEP_SUMMARY) fs.appendFileSync(process.env.GITHUB_STEP_SUMMARY, text);
fs.writeFileSync(path.join(AUS, 'zusammenfassung.md'), text);
