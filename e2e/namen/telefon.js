// The phone in a name's whole way: homes-android's LiveE2ENamenWeg on an emulator, one step per
// `am instrument`, its answer pulled from the app's files (what the phone has after the step).
const { execFileSync, execFile } = require('child_process');

const PKG = 'cloud.dopp.homes';
const HOMES = process.env.HOMES_FUER_TELEFON || 'https://10.0.2.2:8443'; // the emulator's way to the host's TLS in front of homesdemo

class Telefon {
  constructor(fall) {
    this.fall = fall;
  }

  // schritt runs one step on the phone and answers what the phone has after it.
  args(name, form, mehr = []) {
    const a = ['shell', 'am', 'instrument', '-w', '-e', 'class', `${PKG}.e2e.LiveE2ENamenWeg`, '-e', 'schritt', name, '-e', 'fall', this.fall, '-e', 'homes', HOMES, ...mehr];
    if (form) a.push('-e', 'form', Buffer.from(JSON.stringify(form), 'utf8').toString('base64'));
    a.push(`${PKG}.test/androidx.test.runner.AndroidJUnitRunner`);
    return a;
  }

  ergebnis(name, out) {
    if (!/OK \(1 test\)/.test(out)) throw new Error(`the phone's step ${name} did not run:\n${out}`);
    const j = JSON.parse(execFileSync('adb', ['exec-out', 'run-as', PKG, 'cat', `files/namen-weg/${this.fall}.json`], { encoding: 'utf8' }));
    if (j.fehler) throw new Error(`the phone's step ${name}: ${j.fehler}`);
    return j;
  }

  schritt(name, form) {
    return this.ergebnis(name, execFileSync('adb', this.args(name, form), { encoding: 'utf8', timeout: 150_000 }));
  }

  // strom holds the app's live stream for at most sekunden while the page is opened (owner 2026-12-01, „Seite
  // frisch“): it answers a karte frame with the contact's card and ends. A promise of what the phone has after it.
  strom(sekunden) {
    return new Promise((ok, nein) => {
      execFile('adb', this.args('strom', null, ['-e', 'sekunden', String(sekunden)]), { encoding: 'utf8', timeout: (sekunden + 60) * 1000 }, (err, out) => {
        if (err) return nein(err);
        try { ok(this.ergebnis('strom', out)); } catch (e) { nein(e); }
      });
    });
  }

  anlegen(form) { return this.schritt('anlegen', form).stand; }
  hochladen() { return this.schritt('hochladen'); }
  aendern(roh, werte, firma) { return this.schritt('aendern', { roh, werte, firma }).stand; }
  korrigieren() { return this.schritt('korrigieren'); }
  korrigierenHalb() { return this.schritt('korrigieren-halb'); }
  lesen() { return this.schritt('lesen').stand; }
  weg() { try { this.schritt('weg'); } catch (e) { console.log(String(e)); } }
}

module.exports = { Telefon };
