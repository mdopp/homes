# ADR 0005 — Das Archiv veröffentlicht, Homes übernimmt

Applies when you build a page or a function in Homes that the person's
message archive (mdopp/archiv) has today, when you add a field to the
plugin contract, when you show in Homes something the archive computed,
or when you write or read a person's relations, family tree or the
people she added by hand.

- **Status:** Accepted, 2026-11-29 (the owner, on the plan's decisions 1,
  2, 4, 5 and 6: „Dem Rest schon einmal: ja“), and on decision 3 the same
  day: b, „Steht nahe“ and „Lange nichts gehört“ are shown in Homes live,
  like the suggestions (§7); the archive card (§8) is the owner's design
  of the same day. Docs only:
  the code follows in its own PRs (§8).
- **Deciders:** the owner (mdopp), 2026-11-29: „Wenn wir zwei bauen, sollte
  es auch ohne eins gehen. Hole alles, was darf, aus dem Archiv. Das Archiv
  sollte alles publizieren, was unkritisch ist, und Homes erlaubt,
  Funktionen zu übernehmen.“
- **Amends:** ADR 0002's „Homes bekommt dorthin einen Link“ for what the
  archive publishes and for its live suggestions (§2, §4); ADR 0003 §3's
  „It holds none of the plugin's data except the tasks“ and its
  Consequences' „a title, a count, a task“: Homes stores the published
  report too, and the tasks shrink to counts (§3).
- **Relates to:** ADR 0001 (modules: the new area `familie`), ADR 0002
  (household boundary), ADR 0003 (plugins), laib ADR 0029 (one archive per
  person, its vault, and its amendment of 2026-11-29 „Publiziert und
  live“), laib `docs/DATA.md` (flows 20, 27, 32, 34, 35), homes#416 (the
  relation writer into household cards), homes-android#313 (the label of
  a relation on the phone).

## Context

The archive grew, behind the person's vault, everything that has to do
with people: the relation questions, the family tree, the persons a
person added by hand, the Telefonbuch suggestions, a Datenpfleger for
contacts and calendars, and the start of a report „Was dein Archiv für
dich getan hat“ (archiv#81). Much of it is no secret: a relation the
person states herself, a grandmother she adds by hand, the number of
messages saved. It lives in the vault only because it was built there,
so it is gone whenever the vault is closed, and Homes, which already owns
and writes the address books, cannot use it.

The owner wants the two programs to work without each other, the archive
to keep only what must be sealed, and Homes to take over the rest.

## Decision

### 1. The rule: three classes, by what an item is made from

Not by where it is shown, but by its input:

- **Kritisch** (sealed): message content; who writes to whom and how
  often; group memberships and titles from chats; mail; raw imports
  (backups, exports, Facebook and LinkedIn lists); the vault's keys; the
  archive's private copies (its contact store, its calendar copy). It
  stays in the vault (laib ADR 0029 §3).
- **Unkritisch** (published, or never in the archive at all): counts and
  dates the archive keeps outside the vault or computes from them, and
  every **stated fact** that lives in the person's own address books:
  relations, the family tree, phone groups, a Zusatz, nicknames,
  birthdays, „verstorben“. Those books are readable by the box's admin
  already (laib ADR 0029, decision 9 and its amendments of 2026-11-02 and
  2026-11-10).
- **Vorschläge aus Nachrichten** (derived from kritisch input: „Sandra
  und Thomas Partner?“, „Thomas in die Gruppe Kita“, „Ben: 2. Juli?“,
  „Kim wohnt in Ulm?“):
  - only to **that person**, in her own Homes session;
  - only **while her vault is open** and she granted it at the opening;
  - **never stored** in Homes: no file, no log line with content, the
    page and the answer `Cache-Control: no-store`;
  - its **reason without content**: a source class only („aus euren
    Nachrichten“, „aus einer gemeinsamen Gruppe“, „aus einer Mail“, „aus
    einer Karte“, „aus Fotos“), never an excerpt, a title, a count or a
    third name; „Warum? Im Archiv ansehen ›“ links to the archive's
    evidence;
  - her tap makes it a stated fact, and **Homes** writes that fact.

  This is laib ADR 0029's 2026-11-10 design („A relation or a group leaves
  the archive only through Homes' confirmation page, which writes it
  after the person's tap“), and it narrows its 2026-11-29 „Homes shows
  only a count“ to „Homes **stores** only a count“.

**Conclusions from stated facts are Homes' own.** Partners with a child
are both its parents; „Partner/in von Thomas (Cousin/e) · angeheiratet“
is a chain over stated relations. Such a conclusion is made from
unkritisch input and is not a suggestion from messages: Homes computes it
from the books itself. ADR 0002's boundary („Was … neue Fakten
erschließt, gehört zu dem Dienst, dem die Daten gehören“) puts it in
Homes, because Homes owns and writes those books. A conclusion is shown
as a question or as a derived line; it is never written without the
person's tap.

### 2. What moves to Homes

From the archive into Homes, as pages and as the household logic behind
them (a new module `familie`, on when Radicale is on; ADR 0001):

- **Familie** (`/familie`): the family tree, „Wer ist wer für dich“, all
  lines as a list, and editing it with free places (ported from the
  archive's `stammbaum*.go`, `verwandt.go`). Only the person sees her own.
- **The relation sheet** on a contact's page and on a tree place: a short
  role list, Ex/Stief/Halb only where they fit, several roles per pair,
  „… von <Person>“, „Andere …“ as free text only to her phone (homes#416),
  „Weiß ich nicht“, „Später“. It replaces homes#416's „Im Archiv ändern ›“.
- **Fragen**, one queue: Homes' own questions from stated facts
  (conclusions, a relation stated one way only, name patterns like
  „Mama von Lena“, empty tree places) always; the archive's live
  suggestions (§4) beside them while the vault is open.
- **The persons added by hand** and **„verstorben“**, as cards in
  `privat-familie` (§5).
- **Fürs Telefonbuch** (`/kontakte/telefonbuch`): the archive's
  suggestions of a group, „Kennengelernt über“ and a Zusatz, live (§4);
  Homes writes what the person takes, as it does today for
  `/intern/telefonbuch`.
- **Aufräumen** of contacts and calendars (cards without a name, numbers
  without an area code or doubled, doubled events): Homes reads these
  books anyway. Photos without a date or place stay the archive's, as one
  published count (the person's Immich key is in her vault).
- **„Was dein Archiv für dich getan hat“** (archiv#81's card): a card on
  „Meine Daten“ and a row on Start while there is news, rendered from the
  published report (§3). „Seit dem letzten Mal“ is since this person last
  saw the card in Homes; Homes keeps the numbers she saw, per person.

Every state per AGENTS.md (idle, „Speichert …“, done, failed with a
German reason, timed out), plus two of the archive's: „Archiv ist zu“ and
„Archiv antwortet nicht“.

Stays in the archive: the vault, passkeys, Freigaben and the protocol,
the imports and the Briefkasten, msgvault and its search, the contact and
calendar copies, the mail cleanup, the Quellen and their keys, and the
analysis that needs sealed input (model hints, couples, birthday wishes,
town and employer, group categories and names, the Telefonbuch
suggester, msgvault's identities, the edge page as the evidence behind
„Warum? ›“). „Kennen sich X und Y?“ is dropped, not moved.

### 3. The contract: `GET /homes/v2`

Homes pulls, as for contract 1 (ADR 0003): the same per-person key
(`HOMES_PLUGINKEY_ARCHIV_<PERSON>`, the archive's `ARCHIV_HOMES_SECRET`),
the same polling, no new route into Homes for it.

- `GET /homes/v2?person=<p>` with `X-Homes-Plugin-Key`. Contract 1's
  fields stay. `aufgaben` carries **counts only, no name** (archiv#81).
- New, optional, `bericht`: `version`, `stand` (RFC 3339), `offen`,
  `offen_bis` (RFC 3339, while open: when the session ends), and
  at most 20 `zeilen` of `{id, zahl | datum, text, link?, stand}`: numbers,
  dates, fixed texts and https links only. Homes checks them as it checks
  contract 1 (lengths, no markup) and refuses a row whose text names one
  of the person's contacts.
- `zeichen` = base64url(HMAC-SHA256(key, `archiv-bericht-1.` + the
  canonical JSON of `bericht`)). Homes keeps the report with its proof in
  `plugins.json`; a report whose `zeichen` does not hold counts as no
  answer.
- Fresh while the vault is closed: what lies outside it (import counts
  per source, the backups' dates, waiting Briefkasten packets). Computed
  inside it (rescued contacts, the suggestion count, photo findings):
  absent while closed; Homes shows the last signed one with its date
  („Stand: 28.11.“).
- The archive answers only for its own person; Homes asks only the
  signed-in person's instance and shows the answer only to her.
- Homes asks `/homes/v2` first and falls back to `/homes/v1` on 404 until
  every archive serves 2. Both are pinned in tests (`vertrag-v1.json`,
  `vertrag-v2.json`).

### 4. Live suggestions and the decisions back

- `GET /homes/v2/vorschlaege?person=<p>&art=beziehung|telefonbuch|karte|naehe&nach=<cursor>`:
  while the vault is open and the program „Vorschläge in Homes zeigen“
  is granted (deselectable at the opening, like every program), at most 50
  rows of `{id, art, x, y?, rolle? | gruppe? | ueber? | zusatz? |
  geburtstag? | ort? | firma?, quelle}`; `quelle` is one of
  `nachrichten | gruppe | karte | mail | fotos`; `id` is an HMAC of the
  suggestion, opaque. Closed or not granted: `423 {"zu": true}`, and Homes
  says „Öffne dein Archiv, dann siehst du sie hier“ with a link.
- `POST /homes/v2/entscheiden` from Homes to the archive, `{person, nonce,
  am, ids: [{id, antwort: ja | nein | spaeter | weissnicht}]}`, signed like
  the uebernahme packets (`archiv-entscheid-1.`, valid two minutes, each
  nonce once). Homes writes the fact first, then posts the decision. A
  `ja` needs no record if the vault closed in between (the archive sees
  the fact in the book next round); a `nein` waits in Homes as its opaque
  id until the next post.
- Homes keeps nothing of a suggestion but those opaque ids of refused
  ones. Tests per viewer: only the signed-in person's instance is asked;
  an admin sees nothing of another person's.

### 5. Where stated facts live: the person's own books

- **Both ends on household cards:** `RELATED;TYPE=…;X-HOMES-LABEL=…:urn:uuid:<other>`
  on both household cards (homes#416; the family sees it).
- **Otherwise in her own book, and shown on her phone:** the relation is
  kept in `<person>/privat-familie` (below), and Homes' correction
  (`kontaktantwort`, homes-android#313's label) writes it as a Relation
  row on her phone card. The phone row is a copy for her phone, not the
  record: the app's export brings back only „Kennengelernt über“
  (`TYPE_REFERRED_BY`, homes-android `sicherung/Handy.kt`), so no other
  relation returns to `<person>/handy-kontakte`, and a Relation row holds
  a name, not a UID.
- **Everyone without a phone or household card** (Uroma, a cousin's
  child, someone only on photos), every relation that is not between two
  household cards, and the links that hold the tree together: a new
  address book **`<person>/privat-familie`**, „nur für mich“. Homes writes it, the archive reads it; Radicale's rights allow
  that already (`[homes-privat]`: `homes` `Rrw` on `privat-*`;
  `[archiv-lesen]`: `archiv-<person>` `r`). One card per tree person;
  `X-HOMES-KARTE:handy/<uid>` and `haushalt/<uid>` link it to her real
  cards; relations as `RELATED;TYPE;X-HOMES-LABEL:urn:uuid:<uid>`;
  `DEATHDATE` (RFC 6474) for „verstorben“. The card's UID is the one key
  of that person for her: a link is made automatically only on a unique
  number or e-mail with a fitting name, otherwise once by her on a review
  list, never by a name alone, so two Thomases stay two.
- **The relation to the person herself** („Partner/in von Thomas
  (Cousin/e)“) is derived, never stored; it reaches her phone only as a
  label.
- **„Weiß ich nicht“, „Später“, „Passt so“ and refused suggestion ids:**
  `HOMES_DATA/familie/<person>.json`, keyed by card UIDs.

`privat-familie` is an address book in the namespace of the person's
calendars „nur für mich“. Homes' and the archive's calendar lists keep
only collections whose `resourcetype` is a calendar, so it is never
listed as one (Homes `caldav.collectionsAt`, the archive's
`Sammlung.KalenderZumLesen`). Two places must still learn it, in the PR
that makes the book: a private calendar named „Familie“ would get the
same path (`calSlug`), so Homes reserves that slug; and
`caldav.DeleteCalendar` checks only the name, so it must refuse an
address book.

### 6. The move of the old answers, with one tap

The stated answers about pairs without both household cards, the persons
added by hand and the „verstorben“ marks have never left the vault. One
tap in the open archive, „Deine Familie nach Homes bringen“, sends them
once to Homes over the existing `/intern/uebernahme` v3 (homes#416) with
a new target `familie`; Homes writes them into `privat-familie` and onto
her phone. The archive keeps them read-only for a month, then deletes
them in the vault. After that run, `/intern/uebernahme` and
`/intern/telefonbuch` go from Homes (the writers stay).

### 7. „Steht nahe“ and „Lange nichts gehört“: live, like the suggestions

The owner, 2026-11-29 (decision 3 = b): they are shown in Homes under §1's
rule for suggestions from messages, because they say who writes to whom
how often. Only to that person, in her own Homes session; only while her
vault is open (and the program „Vorschläge in Homes zeigen“ is granted);
never stored in Homes: no names, no ranking, no count of them outside the
vault, no file, no log line, `no-store`. They come from the archive over
the same live route (`GET /homes/v2/vorschlaege`, `art=naehe`: at most 50
rows of `{x, stufe, zuletzt?}`, `zuletzt` as a coarse bucket („seit
Monaten“), never a message count), and the computing stays in the
archive. Closed, Homes shows neither the list nor its length. This
replaces ADR 0002's link „Dein Netzwerk im Archiv ›“ as the only view;
the link stays for the archive's own picture and evidence.

### 8. One archive card in Homes

The owner's design, 2026-11-29: „kurz zusammenfassen, was das Archiv kann
und was getan werden muss/könnte, mit dem Hinweis ‚nur wenn das Archiv
offen ist‘, und dann die Möglichkeit, den Tresor zu öffnen und die
Funktionen freizuschalten.“ Homes has one archive card (on „Meine Daten“,
and as a page of its own behind it), shown only to the person whose
archive it is:

- **While the vault is closed** it lists in plain German what the archive
  offers, each marked „nur wenn das Archiv offen ist“, with its count
  where the report publishes one: Nachrichten durchsuchen; Vorschläge aus
  Nachrichten („12 Vorschläge warten“); Steht nahe und Lange nichts
  gehört (no count, §7); Vorschläge fürs Telefonbuch. Beside it, what
  works without the archive, always: Familie, Beziehungen, Fragen,
  Aufräumen. The report's rows (§3, „Was dein Archiv für dich getan
  hat“) are part of the same card, with their date.
- **One button, „Archiv öffnen“:** a link to the archive's opening page
  (passkey first, the password second), which, once the vault is open
  and the programs granted there, sends her back to the Homes page she
  came from (a return address the archive accepts only on Homes' own
  `HOMES_PUBLIC_URL`). Homes then asks again, and the live parts appear
  on the card and in their places (Fragen, Fürs Telefonbuch, Steht nahe).
- **While the vault is open** the same card shows the live parts and
  „offen bis 23:40 · schließen“ (`offen_bis` from the report; „schließen“
  links to the archive's lock, Homes never closes it itself).
- States per AGENTS.md: „Archiv öffnen“ answers at once on the button;
  coming back, „Archiv wird gefragt …“ until the answer, then the live
  parts, or „Das Archiv ist noch zu“, or „Archiv antwortet nicht“ with
  the next step.

### 9. Order

Server first, additive. laib's ADR 0029 amendment and `docs/DATA.md`
first (docs only). Then two chains, independent of each other: contract 2
(Homes' reader and the report card, then the archive serves it, the live
suggestions and the decisions), and `internal/familie` (facts per pair,
`privat-familie`, one person across the three books, conclusions, name
patterns), then its pages. Then the one-time move, the Telefonbuch page,
Aufräumen; only after a family member has the new pages does the archive
lose the old ones (redirects for one release), and only then do the
`/intern` receivers go.

## Consequences

- Homes works fully without the archive for the family tree, relations,
  questions from stated facts and contact cleanup: the owner's „es sollte
  auch ohne eins gehen“. With a closed archive it shows the last signed
  report and says suggestions wait there.
- Homes grows by about 3,700 production lines over the PRs (pages most),
  the archive shrinks by about 6,300 (owner's yes, decision 6); each PR
  raises or lowers its caps with its reason.
- Homes stores more of the archive than ADR 0003 allowed: the signed
  report's counts and dates, nothing with a name. It stores nothing of a
  suggestion but an opaque id.
- A new kind of crossing: suggestions computed from sealed data pass
  through Homes' process to the person's browser, live (laib
  `docs/DATA.md` flow 35). Root on the box can read Homes' memory while it
  does, as it can read an open vault.
- „Steht nahe“ comes back into Homes, but live only (§7): ADR 0002's
  move of the network into the archive holds for its computing and its
  data, not for where the person looks at it.
- `internal/netz` is absorbed into `internal/familie`; homes#416's link
  „Im Archiv ändern ›“ is dropped.
