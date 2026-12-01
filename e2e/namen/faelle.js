// The cases of a name's whole way (Namen-Entwurf part 3), anonymised after the shapes names have in
// the field. Each: the phone's contact as a contacts app or a sync leaves it (telefon: raw contacts,
// each a StructuredName row by the plan's names, Anhang B), what the guest does on the form (gast:
// stimmt, or aendern with the fields they type), and what must be true at the end — on the phone,
// in Homes' mirror and on Homes' page. The target is the approved design (owner 2026-11-30, „Mach
// das“: decisions 1–5): nothing folded, nothing read out of the display name, a „Stimmt so“ writes
// nothing, a change writes the parts and leaves the display name to Android, the owner's Zusatz
// (the suffix) never on the guest's form, one UID for a contact for good.
//
// danach: the parts of the name row that must be there after (null: empty); anzeige: the contact's
// display name Android makes of them (Android's own composition, measured: android-split.json);
// seite: the name Homes' contact page shows. A case without danach must end as it began.

const anzeige = (s) => ({ roh: [{ name: { anzeige: s } }] });
const teile = (n) => ({ roh: [{ name: n }] });
const nfd = (s) => s.normalize('NFD');

module.exports = [
  {
    id: 'bjoern-geb-klammer', was: 'Feldfall: nur Anzeigename „Björn Würfel (Geb. Siebrands)“, der Gast bestätigt',
    telefon: anzeige('Björn Würfel (Geb. Siebrands)'),
    // what Björn typed into today's two fields (field bug 2026-11-30): he "repaired" the split he was shown
    gast: { stimmt: true, repariert: { vorname: 'Björn', nachname: 'Geb. Siebrands' } },
    seite: 'Björn Würfel (Geb. Siebrands)',
  },
  {
    id: 'joerg-geb-klammer', was: 'nur Anzeigename mit „(Geb. …)“, der Gast schreibt den Namen neu',
    telefon: anzeige('Jörg Kübel (Geb. Sander)'),
    gast: { aendern: { vorname: 'Jörg', nachname: 'Kübel geb. Sander' } },
    danach: { praefix: null, vorname: 'Jörg', weitere: null, nachname: 'Kübel geb. Sander', suffix: null },
    anzeige: 'Jörg Kübel geb. Sander', seite: 'Jörg Kübel geb. Sander',
  },
  { id: 'zusatz-klammer', was: 'nur Anzeigename, Zusatz in Klammern', telefon: anzeige('Alex (Urlaub Kreta)'), gast: { stimmt: true }, seite: 'Alex (Urlaub Kreta)' },
  { id: 'zusatz-strich', was: 'nur Anzeigename, Zusatz nach Schrägstrich', telefon: anzeige('Tom / Kita'), gast: { stimmt: true }, seite: 'Tom / Kita' },
  { id: 'komma', was: 'nur Anzeigename „Nachname, Vorname“', telefon: anzeige('Kraus, Tom'), gast: { stimmt: true }, seite: 'Kraus, Tom' },
  {
    id: 'doppelname', was: 'Doppelnamen, nur der Nachname geändert',
    telefon: anzeige('Anna-Lena Berg-Schmidt'),
    gast: { aendern: { nachname: 'Schmidt' } },
    danach: { praefix: null, vorname: 'Anna-Lena', weitere: null, nachname: 'Schmidt', suffix: null },
    anzeige: 'Anna-Lena Schmidt', seite: 'Anna-Lena Schmidt',
  },
  { id: 'adel', was: 'nur Anzeigename „von der“', telefon: anzeige('Ursula von der Heide'), gast: { stimmt: true }, seite: 'Ursula von der Heide' },
  {
    id: 'weitere-vornamen', was: 'zweiter Vorname im eigenen Feld, nur der Nachname geändert',
    telefon: teile({ vorname: 'Hans', weitere: 'Peter', nachname: 'Meier' }),
    gast: { aendern: { nachname: 'Meyer' } },
    danach: { praefix: null, vorname: 'Hans', weitere: 'Peter', nachname: 'Meyer', suffix: null },
    anzeige: 'Hans Peter Meyer', seite: 'Hans Peter Meyer',
  },
  {
    id: 'titel', was: 'Präfix „Dr.“, nur der Nachname geändert',
    telefon: teile({ praefix: 'Dr.', vorname: 'Eva', nachname: 'Roth' }),
    gast: { aendern: { nachname: 'Rot' } },
    danach: { praefix: 'Dr.', vorname: 'Eva', weitere: null, nachname: 'Rot', suffix: null },
    anzeige: 'Dr. Eva Rot', seite: 'Dr. Eva Rot',
  },
  { id: 'jr', was: 'Suffix „Jr.“, der Gast bestätigt', telefon: teile({ vorname: 'Karl', nachname: 'Weiß', suffix: 'Jr.' }), gast: { stimmt: true }, seite: 'Karl Weiß' },
  {
    id: 'zusatz-besitzer', was: 'der Zusatz des Besitzers im Suffix: nie beim Gast, bleibt beim Ändern',
    telefon: teile({ vorname: 'Thomas', nachname: 'Müller', suffix: 'Kita' }),
    gast: { aendern: { nachname: 'Müller-Lang' }, nieImFormular: 'Kita' },
    danach: { praefix: null, vorname: 'Thomas', weitere: null, nachname: 'Müller-Lang', suffix: 'Kita' },
    anzeige: 'Thomas Müller-Lang, Kita', seite: 'Thomas Müller-Lang',
  },
  { id: 'nfd', was: 'Umlaute zerlegt (NFD) auf dem Telefon', telefon: anzeige(nfd('Jürgen Öztürk')), gast: { stimmt: true }, seite: 'Jürgen Öztürk' },
  { id: 'ein-wort', was: 'ein einzelnes Wort', telefon: anzeige('Oma'), gast: { stimmt: true }, seite: 'Oma' },
  { id: 'emoji', was: 'ein Emoji im Namen', telefon: anzeige('Papa ❤️'), gast: { stimmt: true }, seite: 'Papa ❤️' },
  { id: 'firma', was: 'eine reine Firma, keine Namenszeile', telefon: { roh: [{ firma: 'Bäckerei Schmidt GmbH' }] }, gast: { stimmt: true }, seite: 'Bäckerei Schmidt GmbH' },
  {
    id: 'lautschrift', was: 'Lautschrift gesetzt, der Nachname geändert: die Lautschrift bleibt',
    telefon: teile({ vorname: 'Jürgen', nachname: 'Öztürk', phon_vorname: 'Juergen', phon_nachname: 'Oeztuerk' }),
    gast: { aendern: { nachname: 'Öztürk-Berg' } },
    danach: { praefix: null, vorname: 'Jürgen', weitere: null, nachname: 'Öztürk-Berg', suffix: null, phon_vorname: 'Juergen', phon_nachname: 'Oeztuerk' },
    anzeige: 'Jürgen Öztürk-Berg', seite: 'Jürgen Öztürk-Berg',
  },
  {
    id: 'zwei-roh', was: 'zwei Roh-Kontakte mit verschiedenen Namen (Telefon „Tom Kraus“, Konto „Thomas Kraus“): nur die gezeigte Zeile',
    telefon: { roh: [{ name: { anzeige: 'Tom Kraus' } }, { name: { anzeige: 'Thomas Kraus' }, konto: ['cloud.dopp.homes.e2e.konto', 'e2e'] }] },
    gast: { aendern: { nachname: 'Krause' } },
    danach: { praefix: null, vorname: 'Tom', weitere: null, nachname: 'Krause', suffix: null }, // the row Android shows; the other row keeps its own name
    anzeige: 'Tom Krause', seite: 'Tom Krause',
  },
  {
    id: 'messenger', was: 'ein schreibgeschützter Messenger-Roh-Kontakt „Tommy“ daneben: er bleibt',
    telefon: { roh: [{ name: { anzeige: 'Tom Kraus' } }, { name: { anzeige: 'Tommy' }, konto: ['cloud.dopp.homes.e2e.messenger', 'e2e'], nur_lesen: true }] },
    gast: { aendern: { vorname: 'Thomas' } },
    danach: { praefix: null, vorname: 'Thomas', weitere: null, nachname: 'Kraus', suffix: null },
    anzeige: 'Thomas Kraus', seite: 'Thomas Kraus',
  },
  {
    id: 'uid-umbenennen', was: 'reiner Telefon-Kontakt, dessen Lookup-Key den Namen trägt: umbenannt, dieselbe UID',
    telefon: anzeige('Tom Kraus'),
    gast: { aendern: { vorname: 'Thomas' } },
    danach: { praefix: null, vorname: 'Thomas', weitere: null, nachname: 'Kraus', suffix: null },
    anzeige: 'Thomas Kraus', seite: 'Thomas Kraus',
  },
  {
    id: 'konflikt', was: 'Konflikt: zwischen Link und Entscheidung auf dem Telefon umbenannt; beide Namen, ein Tipp',
    telefon: teile({ vorname: 'Hans', nachname: 'Meier' }),
    gast: { aendern: { nachname: 'Meyer' } },
    dazwischen: { roh: 0, werte: { nachname: 'Maier', anzeige: null }, jetzt: 'Hans Maier', gast: 'Hans Meyer' },
    danach: { praefix: null, vorname: 'Hans', weitere: null, nachname: 'Meyer', suffix: null },
    anzeige: 'Hans Meyer', seite: 'Hans Meyer',
  },
  {
    id: 'halb-abgelehnt', was: 'ein Schreibvorgang auf halbem Weg abgelehnt: nichts geschrieben, die Seite bietet es noch einmal an, dann geschrieben',
    telefon: teile({ vorname: 'Karl', nachname: 'Weiß' }),
    gast: { aendern: { nachname: 'Weiss' } },
    halb: true,
    danach: { praefix: null, vorname: 'Karl', weitere: null, nachname: 'Weiss', suffix: null },
    anzeige: 'Karl Weiss', seite: 'Karl Weiss',
  },
  // Frisch vor dem Schreiben (owner 2026-12-01, „Leg los“): the phone changed the contact after its last backup, so the
  // link and the owner's decision are made against a stale mirror; before it writes, the phone sends the card as it is
  // now and Homes checks each change again — the right result, or a conflict with both values; never a wrong write.
  {
    id: 'vor-sicherung-konflikt', was: 'entscheiden vor der Sicherung: auf dem Telefon schon umbenannt, der Gast sah den alten Namen — Konflikt, kein falsches Schreiben',
    telefon: teile({ vorname: 'Hans', nachname: 'Meier' }),
    vorLink: { roh: 0, werte: { nachname: 'Maier', anzeige: null } },
    gast: { aendern: { nachname: 'Meyer' } },
    konflikt: { jetzt: 'Hans Maier', gast: 'Hans Meyer', telefon: { vorname: 'Hans', nachname: 'Maier' } },
    danach: { praefix: null, vorname: 'Hans', weitere: null, nachname: 'Meyer', suffix: null },
    anzeige: 'Hans Meyer', seite: 'Hans Meyer',
  },
  {
    id: 'vor-sicherung-gleich', was: 'entscheiden vor der Sicherung: auf dem Telefon schon so, wie der Gast schreibt — richtig, kein Konflikt',
    telefon: teile({ vorname: 'Hans', nachname: 'Meier' }),
    vorLink: { roh: 0, werte: { nachname: 'Meyer', anzeige: null } },
    gast: { aendern: { nachname: 'Meyer' } },
    keinKonflikt: true,
    danach: { praefix: null, vorname: 'Hans', weitere: null, nachname: 'Meyer', suffix: null },
    anzeige: 'Hans Meyer', seite: 'Hans Meyer',
  },
  {
    id: 'vor-sicherung-firma', was: 'entscheiden vor der Sicherung: die Firma auf dem Telefon schon geändert — beide Werte, ein Tipp, nie still verworfen',
    telefon: { roh: [{ name: { vorname: 'Eva', nachname: 'Roth' }, firma: 'Bäckerei Berg' }] },
    vorLink: { roh: 0, firma: 'Bäckerei Krause' },
    gast: { aendern: { firma: 'Bäckerei Berg & Sohn' } },
    konflikt: { jetzt: 'Bäckerei Krause', gast: 'Bäckerei Berg & Sohn', firma: 'Bäckerei Krause' },
    firma: 'Bäckerei Berg & Sohn', seite: 'Eva Roth',
  },
  { id: 'stimmt-so', was: '„Stimmt so“ bei einem sauber geteilten Namen: nichts wird geschrieben', telefon: teile({ vorname: 'Anna', nachname: 'Berg' }), gast: { stimmt: true }, seite: 'Anna Berg' },
];
