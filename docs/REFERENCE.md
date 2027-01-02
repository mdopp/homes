# Homes in detail

The full reference of what Homes serves: every page, its states and words,
the `/napi` API the app speaks, and the areas on Start's tiles. The short version
is the [README](../README.md); how areas become modules is
[ADR 0001](adr/0001-modules.md). Issue numbers `haus#…` are this repo's
issues from before it was renamed (GitHub redirects them).

**Homes** is the family's surface for the box that [Laib](https://github.com/mdopp/laib)
runs: pages for people, cards, and `/napi`, the API the widgets of the Homes
app ([mdopp/homes-android](https://github.com/mdopp/homes-android)) speak.
Homes renders and decides nothing; Laib acts; the Bote is who you talk to,
and messages to people go through their chat channel, not the app (laib ADR
0014, 0016, 0022). The assistant has one name for the whole box, set once in
Laib (box.yml `assistant:`, reaching Homes as `HOMES_ASSISTANT`; *Homes*
without it), and so has the wake word (box.yml `wakeword:`, as
`HOMES_WAKEWORD`; *Okay Nabu* without it). The
app's names (scheme `cloud.dopp.homes`, token prefix
`homes_device_`, the Box key under `/napi/box`) live in `internal/app`; a
`/napi` path wants a paired device (`Authorization: Bearer homes_device_…`,
else 401, the unknown paths too); one Homes does not serve, or whose backend
is not set, then answers 404 `{"ok":false,"reason":"not_found"}`.

**The page patterns** (gestaltung ADR 0002, owner 2026-12-26: „Die Muster
sollen ab jetzt gelten.“): `writePage` lifts a page's `<h1>` into the head,
beside the way back and the area's sign; the head is large when the page is
opened from outside Homes (no Referer of its own). Parts are words with a
line (`nav.parts`), rows stand without boxes.

**Searching is the same on every page** (`internal/pages/suche.go`; owner:
„das suchen überall gleich funktionieren“): one field with the magnifier and
no button; what is found comes while typing (300 ms, from two letters) in
`#treffer`, an emptied field brings the page back, nothing found is the same
sentence everywhere. Without script the form works by Enter. Notizen leaves
the model's judging out while typing (`X-Homes-Tippt`). The search for a band
asks the internet and waits for its button.

## Pages, cards and `/napi` (laib#28)

**The app's alone** (owner 2026-12-27: „Alles auf dem Handy. Alles Android.“,
`internal/pages/in_der_app.go`): `/raeume`, `/energie`, `/notizen` and every
note, `/einkauf`, `/rezepte`, `/dokumente`, `/dokumente/zuordnen`,
`/fuer-dich`, `/musik-fuer-dich`, `/familie`, `/hoeren-sehen`, `/kontakte`
with its lists (`privat`, `privat/aufraeumen`, `gruppen`, `dieselbe`,
`wer-ist-wer`, `telefonbuch`) have no web page. What is said about these areas
below is what Homes does and what the app's screen shows, over `/napi`. Their
addresses stay, as messages, notes and tags carry them: a browser reads „Das
findest du in der Homes-App auf deinem Handy.“, with a button that opens the
app at that place (`intent://seite/<path>`, scheme `cloud.dopp.homes`) and the
app's download. Pages that stay: Start and the gear, the Box and its pages,
pairing, the calendar, Standort, Meine Daten and the archive's way in, the
network drive, Sprechen, `/scannen`, `/automationen`, a tag's page, a thing's
page (`/raeume/<id>`), one contact's page and its review, a guest's page.

- `GET /start` — the family's page behind Authelia (haus#12, haus#35;
  owner 2026-12-06: „Die Webseite sollte genau so clean werden“ as the
  app's start screen, which is the reference, [DOMAIN.md](DOMAIN.md#gestaltungsregeln)):
  Homes' mark, *Homes* and the claim — no date — then the sections of
  `modul.Start` in that one order, each only while it has something to say.
  In the head, as in the app, two round buttons (owner 2026-12-23): the
  microphone (Sprechen; where Homes can hear it listens in place, the reply
  comes under the head) and the gear to `/einstellungen`, marked orange
  while the backup or the box behind it wants a look. The app reads the same
  order from `GET /napi/start`.
  *Jetzt*, as the app's (homes-android `ui/Jetzt`): at most two hints, each
  a line with ×, only while something wants attention, each also in its own
  area: a pinned device that needs a look (its words, as `/napi`'s
  `achtung`: *Weg-Lampe: nicht erreichbar*, to its page), the box when a
  person must act — a service the family uses down or the box wrong beyond
  one, with nobody automatic on it (*Gerade nicht erreichbar: Immich
  (Fotos). Wer die Box betreut, weiß Bescheid.*, to /box for an admin;
  the box mending it itself is only the neutral claim) — and a part of the
  person's phone backup quiet for more than two days (*WhatsApp: zuletzt
  vor 3 Tagen gesichert*, to Meine Daten). × keeps the hint's id with what
  it said in this browser (`localStorage`, `homes.jetzt.<id>`): it comes
  back when it says something else; the next waiting hint takes its place.
  Without script the first two show, without ×.
  *Deine Geräte*: the person's own things as the app's tiles (homes-android
  #245, variant A2; laib ADR 0017: favorites go to Homes):
  `HOMES_DATA/favoriten.json`, `{"<Remote-User>": ["light.buero", …]}`,
  read on each page load, in the person's order, at most twelve; what a
  thing's page would not show (not a card domain, unknown to HA, hidden
  by HA) is left out. The head says *Alle →* (to Geräte) and *Tippen
  schaltet, lange drücken öffnet das Gerät.* Each tile is the widgets'
  picture on a round of the state's colour (a lamp lit or dark, a blind
  up, part-way or down, the garage door up or down, the padlock), words
  only where the picture cannot say it (moving, not reachable, jammed, a
  heating's reading, *schaltet …* right after a tap). A tap switches a
  lamp or a switch, opens a blind's sheet, opens what is shut or shuts
  what is open on a cover without a position; a lock and anything else
  lead to their page; a long press opens the page (script). A dimmer's
  *60 %* or *aus* and a blind's *32 %* open the sheet. On a phone two
  columns: a lamp or a lock half the row, a cover across it with ▲ ■ ▼ (a
  garage ▲ ▼ without stop), a tile left without a neighbour across it;
  from two cells of 320 px on, every tile one cell as one line, in order.
  While the page cannot reach Homes (offline, the live stream or a fetch
  failing) the tiles grey under *Box nicht erreichbar … Stand 08:14*. None says how
  to get one (*Tippe unter Geräte bei einem Gerät auf ☆,
  dann erscheint es hier.*); no `Remote-User`, no store: no part.
  The person's things stand in the order they were pinned, in the app too, and
  never move by their state (owner 2026-12-26: „diese Reihenfolge sollte fix
  sein“); what needs a look says so under *Jetzt*.
  Under them one quiet line who is home (`person.*`: *Anna und Ben da*,
  *Niemand zu Hause*; owner 2026-12-06: the web's only, the app has none).
  *Für dich* (owner 2026-12-22: one place, ADR 0010; 2026-12-23: only
  while something waits), above *Deine Geräte*, a tap to `/fuer-dich`: the
  parts in words (*2 Freigaben · 1 Auftrag fragt dich*) and the orange
  number, the app's badge; nothing to decide, no row. A source that did not
  answer is said to who would decide there, never passed over. Start does
  not wait for Laib (haus#67): the row comes from `GET /start/box` (HTML:
  the row, the claim's marker, and for an admin the Box row's line;
  `?nur=box`, the gear's page, that line alone; for admins `laib befunde`
  and `laib inbox`).
  *Alles auf einen Blick* (owner 2026-12-23: the same in the app, „radikal
  einfach“): at most twelve tiles, those this box has for the viewer
  (`modul.Katalog`'s `Kachel`, its order, the app's pictures; three a row,
  four from 600 px): Einkauf, Notizen, Kontakte, Dokumente, Dateien (`/netzlaufwerk`; the app opens the
  files), Hören, Energie, Archiv, Standort, and in the app also Sehen, for
  admins Werkstatt. Each with one line of where it stands, else of
  what is there (*Briefe und Belege*, as in the app): Energie in the app's words (*Haus
  800 W · heute 5,4 kWh erzeugt*, else *heute 3,1 kWh Netzbezug*; owner
  2026-12-06: web and app said it differently, the app's wording won;
  today from HA's history at most every five minutes, within 2 s),
  the app's line for an area (`/napi/einrichtung` "bereiche"), Dateien
  *Noch kein Passwort*. *Hören* (`/hoeren-sehen`): *Was magst du?*, and what
  the person heard last; the tile is there while a row is. Musik, Podcasts,
  Platte erfassen, Discogs and Sehen are the app's alone: their web pages went
  (owner 2026-12-27: „Die 5 genannten können sofort weg“). *Einstellungen*
  (`/einstellungen`, the gear): Meine Daten with the box's backup
  (*Gesichert von gestern Abend*, *Nur hier im Haus gesichert*; orange
  *Seit 3 Tagen nicht gesichert*, *Noch nicht gesichert*), Kalender verwalten,
  Apps, another plugin's entry, *Wenn du mal Zeit hast* (to
  `/fuer-dich`); under *Nur für Admins* the Box with its red and yellow
  (*1 rot · 2 gelb*, the services not green and laib diag's findings beyond
  them, the Übersicht's rule; after the page); *Gibt es hier noch nicht*
  (ADR 0001 §10); last, quiet, *Angemeldet als anna · Abmelden*.
  There is no bar, no Haushalt pills and no Mehr (owner 2026-12-06: „wie in
  der App“): every other family page starts with the shared head (way back, sign, name); `/mehr` is a
  404. *Im Haus*'s lamps moved to Geräte (`/raeume`), beside *Läuft gerade*:
  one line, *Küchenlicht an* · *Aus*, *3 Lichter an* · *Alle aus* (a group,
  any entity with an `entity_id` list, is not a lamp); none on, no line.
  The claim under *Homes* (owner 2026-11-27) is *Deinem Zuhause geht es
  gut.* only while Laib says all is well (readiness `bereit`, no problem,
  every service green: `laib.Gut`; yellow is not well), else *Dein Zuhause,
  klar im Blick.*: the page says it as the kept status does (neutral with
  none), and `/start/box`'s answer carries it as Laib says it now
  (`<span hidden data-claim>`), which the page's script puts in place, one
  swap; Laib silent, neutral. In the reader's language.
  One thing is one row, on Start and Geräte alike (haus#83): HA
  devices that share an identifier (dashes and case aside: a Chromecast
  through Cast and through Music Assistant) are twins, shown and steered
  through the one that plays, else the paused one, else not Music
  Assistant's mirror; a Jellyfin session is someone's app, not shown. The
  page Medien went with homes#362 (nothing led to it): `/medien` is a 404.
  A player refusing a command (HA 500) is said as such.
  Each part only when its backend is set (`HOMES_HA_URL` + `HOMES_HA_TOKEN`,
  `HOMES_RADICALE_*`); one not set is not mentioned. One not
  answering within 4s is one plain line where its rows would be (*Licht
  und Geräte antworten gerade nicht. Schalten geht im Moment nicht.* in
  *Deine Geräte*, *antwortet gerade nicht* on the Kalender tile), never its
  name or its error, which go to Homes' log. The page is always a 200. Cards are one renderer,
  `internal/cards` (title, rows, optional link; a list, boxes, tiles or a
  time column; a row may carry one button), for the pages and later the
  widgets' JSON. `/` redirects to `/start`; every other page path Homes
  does not serve is a 404 in the family's frame: *Diese Seite gibt es
  nicht.* and *Zur Startseite* (haus#12).
- The family's page frame (haus#35): the house palette (the chat's tokens
  and homes-android's `colors.xml`: ground `#070709`, cards `#14141A`,
  orange `#F97316` for what you can do, amber `#FFC107` for what is on,
  green and red only for a state, never alone), dark or light as the phone
  is, the phone's own font (gestaltung's `--font`, the system stack, as
  in the app; owner 2026-12-06 „Schrift: Systemschrift“; no font is
  fetched), Homes' icon under `/symbol/` (the terminal prompt
  inside a green house, the app's mark; `internal/pages/symbol/icon.svg`
  is the master, `tools/icons` renders the favicon, the touch icon and the
  web app manifest's icons from it), and the way between the pages (owner
  2026-12-06, „wie in der App“): Start's tiles, Hören and the gear lead to every area, and
  every other family page starts with the shared head (way back, sign, name); no bar, no pills, no Mehr.
  Who is signed in and *Abmelden* are the gear page's last line. From 900 px wide
  the cards stand in two columns, Jetzt, Deine Geräte and the tiles across
  both. The assistant's name stays off the top of the family's pages; it
  appears where a sentence says how to address it („Sag Homes: Merk dir …“).
- Setup per module (owner 2026-11-04: „die Einrichtung gehört zur
  Funktion, als Aufgabe pro App“). Each module declares its setup in the
  catalog (`modul.Einrichtung`, `cmd/homes/module.go`): the address to
  open, its own Android app (name, package, Play link) or none, short
  steps (`internal/texte`, `schritt.*`) and the vendor's guide. A module
  that is on and has an app is one task per person
  (`internal/einrichten`), „<Titel> auf dem Handy einrichten“, and so is
  the Homes app; a module that is off has none. Today: Sprechen
  (Signal, with `HOMES_BOTE_SIGNAL`), and three modules Homes only leads
  to, on while Laib runs their service (`laib status`, asked at start,
  again every 30 s doubling to 5 min until Laib answers, then hourly;
  until the first answer they are not listed at all, never „Hier
  anfordern“): `fotos` (immich, the Immich app), `passwoerter` (vaultwarden,
  Bitwarden), `filme` (media, Jellyfin). Kalender has no setup task (owner
  2026-11-04: the iPhone's way is to be thought anew first). A task is done when Homes can
  tell — a phone paired for the person (the Homes app), the phone
  reporting the module's app installed (`POST /napi/einrichtung/apps`),
  the module's service having seen a device or app login of theirs —
  Jellyfin a device other than its web page (`GET /Devices` with
  `HOMES_JELLYFIN_KEY`), and where Homes holds no such key Laib's own
  checks (owner 2026-12-11; laib docs/DATA.md, flow 40): Immich a
  phone-app session (`fotos`), the Bote a first message answered
  (`sprechen`), each a login in `laib status immich|bote`'s field „gesehen“
  (`laib.Client.Gesehen`; a status without the field was not measured
  and ticks nothing) — shown as „Erledigt, gesehen am …“; `passwoerter`
  has no such check (no second program reads Vaultwarden's database,
  owner 2026-12-11) — or when the person ticks it on
  the module's block („Ist eingerichtet“, `POST /einrichten/<name>`, from
  Homes' own page, back to `zurueck`). Done tasks are kept per person in
  `HOMES_DATA/einrichtung.json` (`{"anna":{"fotos":{"am":"2026-11-04",
  "wie":"hand|app|gesehen"}}}`; what was kept as `erkannt`
  before 2026-12-11 is rewritten to `gesehen` once at start). The block sits on the module's own page
  (`/sprechen`) on top while the task is open,
  and shrinks to a quiet „Auf einem weiteren Gerät einrichten“ at the
  bottom once done; a module without a page has `/einrichten/<name>`.
  *Für dich* (`/fuer-dich`, owner 2026-12-22, ADR 0010) is the one place
  for what is a person's to do; `/wartet`, `/aufgaben` and `/box/aufgaben`
  lead there (302). It has two parts.
  *Entscheiden*, open, is what does not go on without her, counted once by
  `internal/warten` for every place that shows it: the one orange number of
  the app's badge and notification (`GET /napi/jetzt`), `GET /napi/wartet`,
  Start's row, this page and the Box page's line; nowhere else (the tile
  *Werkstatt* says only what runs there). For an admin: each
  open entry of Laib's Inbox (*Freigabe*, *Entscheiden* to
  `<Laib>/inbox#<n>`), each card of the Auftragsbrett that asks
  (`rueckfrage`, *Antworten*), that is stuck (`blockiert`: a failed run, or
  a worker stopped with a report and no question, i.e. neither choices nor
  a question mark; *Der Auftrag kommt nicht weiter. Weiter versuchen oder
  beenden?* with both as buttons, the report behind *Mehr*) or waits for the
  check (`pruefung`, *Ansehen*), each card's page `<Homes>/auftraege/<id>`,
  and Homes' own requests (`/zugang`, a wish for a tag's automation,
  `/tag/freigabe/<id>`). A card in Besprechung is his own draft and waits on
  nobody; a card that talks an open Inbox entry through counts once, as the
  entry; the standing card „Wissen“ counts only while its newest line ends
  with choices (laib#1558), and then alone the board says it asks (else it
  carries `ruht` and the app says *Zum Nachlesen*). Another person has none
  of these: no number anywhere.
  *Wenn du mal Zeit hast*, open and whole (owner 2026-12-24), no number, no
  urging. First what protects the
  household's data (a second disk, a copy outside the house, the second
  factor), then the keys the box waits for (`laib_aufgabe list`'s
  `schluessel`, laib#1195: name, label, why, never a value; its form on
  Laib's page `…/schluessel?name=<NAME>&zurueck=<Homes>/fuer-dich`; the key
  and the task that waits for it are one row) and the permissions the Immich
  key lacks, then questions (Immich's, *Wem gehört dieser Scan?* for admins,
  the contacts' answers, what the viewer's plugins hand over, *Stand: <day>*
  while a plugin cannot say anew), then setup — Laib's tasks (`alle`,
  `person:<login>`, for admins `admins`), a vacuum's part to change, Homes'
  own (Netzlaufwerk-Passwort) — and the modules' apps last. Nothing
  moves to *Entscheiden* by its age. Each row: its title, one sentence
  (Laib's `https://…` in it are links), one button that leads there: a Laib
  task's `weg` (a Homes page, a conversation with the Bote, `{"schluessel",
  "link"}`, or `{"laib": true}`: *In Laib öffnen*, as for an admins' task
  with a `fertig_wenn` and no way). *Erledigt* is the button only for a Laib
  task without a way that nothing measures (no `fertig_wenn`). *Später* is
  four weeks, one tap; *Nicht nötig* puts it away. A Laib task's go to Laib
  (`zurueckstellen`, `ablehnen`: for everyone it was for, so asked once
  more), only the task's own may (a person's that person, the admins' an
  admin, everyone's anyone); the others are kept per person in
  `HOMES_DATA/fuer-dich.json`. *Weggelegt*, folded, has them with
  *Zurückholen* (a rejected Laib task is gone). A row is gone once done.
  Laib's task with the way `/netzlaufwerk` is left out where Homes shows its
  own from the same file (laib#1168). A source that does not answer is said
  (*Die Werkstatt hat nicht geantwortet: was dort wartet, fehlt hier.*).
  Neither part has anything: *Gerade ist nichts für dich zu tun.* The page
  speaks the reader's language (de/en/es/fr); titles are their sources'.
  `/willkommen`, where the first login lands: „Hallo <Vorname>“, the
  username, and *Deine nächsten Schritte*, the open tasks of Homes' own as
  links (or „Alles eingerichtet.“).
- **`GET /napi/fuer-dich`** is the page for the app's own screen (owner
  2026-12-26): `{"karten":[{"titel","zu","zeilen":[{"titel","text","mehr",
  "knoepfe":[{"wort","haupt","laeuft","frage","link"|"tun","id","name"}]}]}],
  "stumm":[…]}`. A button with a `link` opens it; one with `tun` goes back as
  `POST {"tun","id","name"}` (after its `frage`), answered with the new state
  and `satz`, what it did, or `{"fehler"}`.
- **`GET /napi/geraete`** is Geräte's rooms for the app's own screen (owner
  2026-12-26): `{"ok":true,"lichter":3,"raeume":[{"room","cards":[card +
  "stern"]}]}`, the things and their order the page's (`raumDinge`), the cards
  the favourites'. `POST {"tun":"licht_aus"}` turns off the lamps `lichter`
  counts, `{"tun":"stern","entity_id","an"}` pins one to the person's start.
- **`/napi/anzeige`** is a display's own door (owner 2026-12-28, homes#637): a
  tablet in the kitchen, nobody's account. `POST …/koppeln {"code"}` →
  `{"token","id"}`, once, within ten minutes, for a code an admin's phone shows;
  the token (`homes_display_…`, its SHA-256 in `HOMES_DATA/anzeigen.json`) opens
  `/napi/anzeige` and what is below it, from the house's network only (403
  outside, 401 once it was sent away). `GET` is the page: `{"raum","raeume",
  "jetzt" (Homes' clock, ms),"heute":[{"text","wann"}],"morgen","einkauf":[{"id",
  "text"}],"laeuft":{"raum","titel","von","spielt","hier","vor","laut","wartet","bild"},"strom":{"sonne","haus",
  "netz","akku"} (W, %; `netz` below zero is fed in),"an":[lamps],"timer":[{"id",
  "name","rest" (ms, below zero once it rang),"steht","stimme","stoppt"}],
  "geraete":[{"id","name","art","wort","an"}],"jemand" (the room's
  motion sensors; absent without one),"licht" (a lamp of the room is on),"app" (the app's newest version),"stumm":["kalender","einkauf","haus"]}`:
  the household's calendars only, never a person's own or a Google mirror. `POST
  {"tun":"raum","name"}`, `{"tun":"haken","id"}`, `{"tun":"timer","name",
  "sekunden"}`, `{"tun":"pause"|"weiter"|"weg","id"}`, `{"tun":"mehr","id",
  "sekunden"}` answer with the page as it is then. Timers are the room's.
  `GET /napi/anzeige/vorrat` → `{"vorrat":["Milch",…]}` is what was bought before,
  most often first, without what is on the list; `POST {"tun":"drauf","name"}`
  puts one of these back on it, and nothing else.
- **The room's own things** (`anzeige_geraete.go`, owner 2026-12-29): `geraete`
  are the lamps, the blinds and the plugs (`device_class: outlet`) of the
  display's room that answer. `POST {"tun":"schalten","id"}` turns one over, on
  or off, up or down; anything else is 410. Never a door, a gate, a garage, a
  lock, a cover without a class, another room's thing or the plug a display is
  charged by: a display has no person behind it.
- **An oven** (`internal/hausgeraet`, owner 2027-01-02) is one device of its
  room: Home Assistant's local Home Connect integration, its entities found by
  their translation keys. In `/napi/geraete`, the favourites and the stream its
  operation state is the card, with `hausgeraet` {`bild`,`stand`,`prozent`?};
  its sheet says programme, end, temperature, door and water tank and offers
  nothing to start or set. `/napi/anzeige` has `ofen` {`gross`,`klein`,`fertig`}
  while it runs, needs somebody, or for half an hour after it is done.
- **What plays in the display's room** (`anzeige_musik.go`, owner 2026-12-29):
  `laeuft` with `hier: true` is this room's speaker, and only that one can be
  steered: `POST {"tun":"musik","name":"pause"|"weiter"|"vor"|"zurueck"|"lauter"|
  "leiser"}` (`vor`: it has songs after and before; `laut`: its loudness can be
  set), 409 when nothing plays there. `GET /napi/anzeige/cover` is its picture,
  404 without one; `bild` changes when it does. Another room's music is only
  said. `GET /napi/anzeige/hoeren` is what there is to hear: `{"box" (the room's
  speaker, "" without one),"sender":[{"id","text"}],"stumm"}`: the household's stations.
  A display in a shared room is nobody's, so nobody's playlists and no audiobook,
  whose place would be somebody's; what is one child's is the child's player,
  below. A display that belongs to a person with an account has `listen`
  (`[{"id":"playlists"|"buecher"|"podcasts"|"sender","text","dinge":[{"id","text"}]}]`,
  only kinds with something in them, books in the middle first): theirs alone.
  `box` is the room's standard speaker (HA's label „Standard-Lautsprecher“, set
  under the gear), without one the one named like the room, else a Google one;
  `boxen` (`[{"id","text"}]`) is there when the room has several.
  `film: true` on `laeuft` is a television's or another app's and no music.
  `POST {"tun":"umziehen","id"}` takes what plays along to another of `boxen`
  (nothing plays: nothing happens; another app's stays, and `laeuft` says so).
  `POST {"tun":"spielen","id","name"}` starts one of these on
  that speaker, or on `name`, the id of another of `boxen`; until it plays `laeuft` says `wartet: true` with „Startet …“ in
  `von`, and for half a minute why not if it did not.
- **The weather** (`anzeige_wetter.go`, owner 2026-12-29): `wetter` is what a
  weather entity of Home Assistant says (`grad`, `art` its condition, `wort`,
  `heute` and `morgen` as „2 bis 7°, Regen“ from `weather.get_forecasts`). A
  temperature sensor whose room or name is outside (Garten, Terrasse, Balkon,
  Außen…, Wetterstation) gives `grad` instead, `hier: true`; of several the
  coldest. `drinnen` are the degrees in the display's room, from a sensor of
  that room between 10 and 40. No weather entity and no such sensor: no `wetter`. Homes asks no
  service itself; laib's `WETTER` adds Met.no to Home Assistant.
- **A voice device beside a display** (owner 2026-12-29): the room pairs them
  (`anzeige_stimme.go`). While a device with Home Assistant's `timer_list`
  (2026.12; a Voice PE) stands in the display's room, that list is the room's
  timers: one said aloud is on the display, one set on the display rings there,
  and `stimme: true` on a timer tells the display not to ring as well. `weg`
  on one that rings also ends the ringing, with the device's switch „Timer
  ringing“ (Voice PE 26.12.0; then `stoppt: true`); an older one is silenced only by „Stop“ or its
  button, and `weg` says so with 409. A timer the
  display set before stays its own. `stimmen` in `GET /napi/anzeigen` are the
  devices (`{"id","name","raum"}`); `POST {"tun":"stimme","id":<display>,
  "name":<timer_list…>}` puts one, with its speaker, into the display's room in
  Home Assistant.
- **A display that shows only pictures** (owner 2026-12-29: a room copes with a
  Kobo as with a phone or a tablet) gets any page as `bild.png` and answers with
  `tipp`, below: without a child's player it is its room's page, drawn from the
  same answer as the tablet's (`anzeige_raum.go`): the clock and the room's degrees,
  five parts that are always there, and at the bottom, large, the one thing that
  counts (`kinderbild/jetzt.go`, gestaltung ADR 0002 rule 30): the next timer,
  else what plays, else the weather. `laeuft` also says
  `sender` (whose song it is), `box` (a film's speaker, where the room has several) and `stufe` (how loud, 0 to 100). `X-Homes-Wieder` says in how many ms the
  picture is another one (the clock's minute, a timer's next step: minutes, below
  one tens of seconds). The Kobo redraws only what changed, flashes to clear
  ghosts only when nobody has touched it for half a minute, and keeps the
  picture while Homes is silent for up to three minutes.
  „Hören“ is what plays there with its buttons, else the stations;
  it is in front while something plays, else „Termine“. „Einkaufen“ has the list and what is
  often bought, to put on it by a tap; „Menü“ the recipes and the timers. A new display is
  first asked for its room. A recipe is read one step a page, as large as it
  fits. A reader with a key below its screen says so with `X-Homes-Taste` and
  gets a small sign right above it (`kinderbild/schild.go`, owner 2026-12-29);
  `X-Homes-Schild` is where it hangs (left, top, right, bottom), and
  `POST …/tipp {"taste":"kurz"}` does what it says: a ringing timer ends, a
  running one gets a minute, what plays pauses, a recipe goes on, else the
  room's lamps go on or off; `"lang"` leads to the first page. On a child's
  player it pauses and goes on, `"lang"` leads to the covers, and no sign hangs. `X-Homes-Schlaf` is
  after how many seconds without a finger it may turn its radio off; without
  it the page has a clock, or something plays, and it may not. Before that it asks
  (`POST …/tipp {"taste":"ruht"}`, owner 2026-12-30): the answer is the first page
  faded behind a white chequerboard, over it a large moon and „Ich schlafe“ (owner 2026-12-30), and `X-Homes-Ruht` is where the reader writes „Ich wache auf …“ when a
  finger wakes it; without that header it stays on. The finger is sent with
  `"ruhte":true` and only wakes: the moon lay over everything. Its battery, as the display said it in the last half hour (`POST /napi/anzeige {"tun":"akku"}`), stands in the head of a room's page with its number behind the menu, and on a child's pages with the tabs; every change of it is in Homes' log. Asleep and with no alarm set the Kobo turns itself off as a whole, and only its switch or key wakes it; at 5 % without a cable it says „Akku leer“ over the whole page first. The Kobo's program: `kobo/README.md`. After joining the network it says once how long that took (`X-Homes-Wach`: radio, network, address in ms, tries, 1 if the address was kept), for Homes' log. It says which
  it runs with `X-Homes-Programm` (SHA-256) and of which day with `X-Homes-Programm-Vom`, is answered with Homes' own, and fetches
  that at `GET /napi/anzeige/programm` (gzip) when it is another one; the menu says it.
  A tablet that is a child's player finds `bild: true` in `GET /napi/anzeige`
  and shows the same picture.
- **A display as a child's player** (owner 2026-12-28, homes#647: an e-reader in
  the children's room): `GET /napi/anzeige/bild.png` is the finished picture,
  600×800 grey PNG (`internal/kinderbild`), with an `ETag` (`If-None-Match` →
  304), and `POST /napi/anzeige/tipp {"x","y"}` a touch on it, answered with the
  picture after it. The covers, four a page; then what plays: pause, earlier and
  next episode, quieter and louder in five steps. It starts only what a parent
  chose, on their one speaker, never louder than they allow; what somebody else
  plays there is left alone. An admin's phone asks
  `POST /napi/anzeigen {"tun":"auswahl","name"}` for `auswahl{dinge[{art,id,titel,
  unter,gruppe,reihe}], boxen[{id,name,raum}], stumm[]}`: their own podcasts, the
  free series for children (`gruppe` vorschlag, `internal/podcasts/kinder.json`),
  what the directories have for the words in `name` (`gruppe` suche), the shelf's
  series (`art` reihe, `internal/buecher/reihe.go`) and its books (`reihe`: the
  series one is of). A series is one cover the child opens, and a new volume is
  there by itself (owner 2026-12-30). Its picture (`internal/buecher/reihenbild.go`) is `cover.jpg`, `folder.jpg` or
  `reihe.jpg` (or `.png`) beside its volumes, else Deezer's under exactly the series' name (`internal/deezer`, asked once and
  kept in `HOMES_DATA/buchbilder/`; none is asked for again after 30 days), else its first volume's cover. An audiobook
  without a cover gets Deezer's the same way, in the background, only where the series (or author) is the same and the title (umlauts, spaces and hyphens aside), or one title holds the other and the volume's number does not differ. A podcast needs no subscription. It is set
  with `{"tun":"kinder","id","kinder":{"box","laut":%,"dinge":[…]}}`; without
  `kinder` the display is a room's page again. The entries of `anzeigen` carry
  `kinder` the same way.
  Its page has three signs above (owner 2026-12-30): a book (what there is to
  hear), a lamp (the lamps, blinds and plugs of the display's own room, as on
  the room's page) and an alarm clock (a dial, the digits small beside it, the
  next alarm below). What plays shows how far it is, a book in its chapters:
  the arrows go from chapter to chapter, else from episode to episode, and a
  finger on the bar goes to that place in a book or an episode. A
  podcast is a stack like a series (owner 2026-12-30): a finger shows its
  episodes with their own pictures, at the page of the one heard last, and only
  a finger on one of them plays. The sign opposite the house opens the chapters,
  else the episodes or volumes. An episode's chapters (`internal/podcasts/kapitel.go`)
  are its sound's (ID3), else the list its feed names or holds, else the times in
  its words; most have none. Every page behind the signs has the house at the top
  left, which leads to the first page, and every list says its page of how many.
  **The alarm** (`internal/anzeige/wecker.go`, `pages/anzeige_wecker.go`) is
  set only there: time, weekdays, on or off; without a day it rings once. Nothing
  holds before „Fertig“, the house leaves it as it was, and where „Fertig“ was the
  next page has nothing to touch. The
  box's own voice (a `tts.` entity of Home Assistant that is not Google's or a
  cloud's) says good morning on the child's speaker every 12 s, from half as
  loud as the parents allow up to that, until „Ich bin wach“, the key or 15
  minutes; „Noch 5 Minuten“ comes back. Homes starting anew rings late up to
  20 minutes after its time. `X-Homes-Wecken` says in how many ms it
  goes, so that a reader whose Wi-Fi rests turns it on by then; the dial's page
  sends no `X-Homes-Schlaf`, its hands have to go on.
- **`GET /napi/zertifikate`**, admins only (`zertifikate` in `mehr`; ADR 0013): the devices that may reach Immich from anywhere,
  `{"geraete":[{"id","name","seit","bis","gesehen","wartet"}],"adresse"}` (times in ms; `wartet`: its file was not fetched yet).
  `POST {"tun":"neu","name"}` adds `link` and `passwort`, said this once; `{"tun":"sperren","id"}`. `{fehler}` with 400, 403, 409, 410.
  `/napi/zertifikat/<token>` is the page the link opens (no login), its button hands out the `.p12` once; `/napi/zertifikat`
  itself is Caddy's question: 204 or 403 by `X-Homes-Zertifikat`, the certificate's SHA-256.
- **What is new on a display** (a display's key): `GET /napi/anzeige/warten?stand=N`
  answers `{"stand":M}` at once when anything changed since N, else after 25 s;
  Homes follows Home Assistant's timers, players, lamps and who moves for it. Home Assistant's event
  `homes_zeigen {"was":"wetter","raum"}` (Laib's sentence „Wie wird das Wetter?“)
  makes the displays of that room show the weather for 15 s: `zeigen:{"was","rest"}`
  in `GET /napi/anzeige`. `GET /napi/anzeige/wetter` is the outlook:
  `heute`/`morgen` `[{"wann","art","grad","regen"}]`, `tage` `[{"name","art","von","bis"}]`,
  `stumm` when Home Assistant does not say. `GET /napi/anzeige/folge` is what plays
  in parts: `{"art":"kapitel"|"lieder"|"","an","zeilen":[{"id","text","von","lang"}]}`
  (`laeuft.folge` says there is one), and `POST /napi/anzeige {"tun":"springen","id"}`
  goes to one of them, 409 when it is gone; `vor` and `zurueck` step through a
  book's chapters. A timer whose name is a lone article has none.
- **`GET /napi/anzeige/rezepte`** (a display's key) is the household's recipes
  whole, for its „Menü“: `{"rezepte":[{"titel","portionen","zutaten",
  "schritte"}]}`, newest first; no other note.
- **An old e-reader becomes a display** (owner 2026-12-30, `internal/pages/geraet_dazu.go`):
  `/gast/kobo`, at home only and only with a program in the image, is the page for the
  computer it is plugged into: which make (`lesegeraete`, one list for the phone too), the
  Wi-Fi, and `KoboRoot.tgz` and `wlan.txt` put on its drive by Chrome or Edge themselves
  (File System Access; the end of `.kobo/version` says the make, another one is not
  touched) or downloaded and copied by hand. Name and password never leave the browser.
  `/gast/kobo/KoboRoot.tgz` is packed as `kobo/bauen.sh` does, with this Homes' address.
  `modelle: [{id, name, woran, geht?, wort, satz?}]` (`wort`: „Geht“ or „Noch nicht“) and `pc` (the page's address) stand in
  `GET /napi/anzeigen`; all of that again as `displays` in `GET /napi/gaeste`: the app's
  one page for both.
- **`GET /napi/anzeigen`**, admins only (`anzeigen` in `mehr`): `{"anzeigen":[{"id",
  "raum","gesehen"}],"raeume"}`; `POST {"tun":"neu"}` adds `link`, `zahl` (six
  digits that do the same as the code, for a display with fingers but no
  camera; ten wrong ones and none counts until the next code) and
  `seite` (`/gast/display#<code>`, at home only: the page hands a tablet the
  app's newest version, the app then reads the same QR code) for the QR
  code, `{"tun":"raum","id","name"}` moves one, `{"tun":"weg","id"}` ends it.
  `{"tun":"gehoert","id","name"}` says whose it is (owner 2026-12-29): `""`
  everybody's, the asking admin's own login, or `ohne:<name>` for a person
  without an account, a child; never another person with an account, for a
  display shows what is theirs to the whole room. `leute` offers them
  (`[{"id","text"}]`), an entry carries `gehoert` and `wem`, their name.
  **Places** (`internal/player/mitschrift.go`): what a person starts on a
  speaker, from their phone, their display or the child's player that is theirs,
  begins where they stopped, and Homes keeps how far the speaker is every 15
  seconds until something else plays there. Not kept: what was begun by voice,
  and after a restart of Homes the rest of what was playing.
  `{"tun":"dose","id","name":"switch.…"}` names the plug its charger hangs on
  (`dosen` offers them with their `raum`, `""` none; `fragen` on a display:
  its room was chosen and nobody said the plug yet, also after a move, which
  lets the old plug go; `{"tun":"pruefen","name"}` changes nothing and says in
  `vorsicht` when a lamp hangs on it or an automation uses it): the display says its battery (`POST
  /napi/anzeige {"tun":"akku","prozent"}`) and Homes switches the plug on at
  30 %, off at 80 %, and on when it heard nothing for half an hour.
- **`GET /napi/mitbewohner`**, admins only (`mitbewohner` in `mehr`): who
  lives here, `{"leute":[{"login","name","text","zeilen":[{"titel","text"}],
  "beenden":{"wort","frage","weg","bleibt","dazu"},"wartet","warum"}],"stumm",
  "inbox"}`; `zeilen` are the phones and the network drive. One of `beenden`
  (the button and its question), `wartet` (a card waits) or `warum` (oneself,
  the last admin, an older Laib) is there. `POST {"login"}` asks Laib
  (`person_remove`) for the card that ends the access; a human approves it in
  Laib's Inbox. `{fehler}` with 400, 403, 409, 502. A person who is no admin has
  `"kind":{"kind":true|false,"raeume":[…]}` (ADR 0015), the answer's `raeume` are
  the rooms to choose from, and `POST {"login","kind":{"kind","raeume"}}` says
  it, at once and without Laib: Homes keeps it (`kinder.json`).
- **A child** (ADR 0015, `internal/pages/kind.go`): `/napi/kann` says
  `"kind":true` and offers start, geraete, einkauf, hoeren, musik and podcasts;
  lists show only the things of its rooms; every other path answers as one this
  box does not have (404), a page with a sentence (403). All it reaches:
  `cmd/homes/testdata/kind_wege.golden`.
- **`GET /napi/gaeste`** is *Gäste* for the app's own screen „Einladen“,
  admins only (403 for others; `gaeste` in `/napi/kann`'s `mehr` says so
  beforehand): `{"karten":[…as in /napi/fuer-dich, one per open invitation, its
  people in it, the last one, folded, what is over],"raeume":[{"name","wert",
  "alles","dinge":[{"id","name"}]}],"musik":[{"feld","wert","text"}],
  "stumm"}`. `POST {"tun":"neu","name","raum":[],"geraet":[],"musik":[],
  "liste":[],"bis"}` makes one (`bis` empty: until ended), `{"tun","name"}` is a
  button; answered with the new state, `satz`, and `link` when one was made
  (only then), or `{"fehler"}`. Since 2026-12-27 the same as the app draws it:
  `"fragen":[…rows]` who waits for a yes, `"einladungen":[{"id","name","text",
  "darf","dabei":[…rows]}]` the open ones with one state each („Ist dabei · bis
  Sonntag“), who is in with their time, `"vorbei":[…rows]` what is over; who
  was sent out is in none. `karten` is for the app up to 4.1.46. The app's tile
  „Gäste“ opens it (owner 2026-12-28), an admin's; its line says who waits for a
  yes, else who is in. A new account is not made here: that is
  `/box/personen`, behind the login (ADR 0007 §8).
- **`GET /napi/notizen`** is *Notizen* for the app's own screen (owner
  2026-12-26): `{"notizen":[{"name","titel","text","art"}],"suche","hinweis",
  "tags":["kochen"],"weg":[{"id","titel","text"}]}`, the 40 changed last, the tags in
  use and what was deleted in the last 30 days; `?q=#kochen` the notes with that tag, `?q=` what the page's search finds (no model reads along),
  `?art=rezept` one kind. `?name=` is one: `{"name","titel","art","text","html",
  "stand","quelle","tags","fest","rezept":{"portionen","zutaten"}}`, `text` without the
  note's head, `fest` why it cannot be changed here; 410 when it is gone (a 404
  is a Homes without the path). `POST {"tun":"neu","titel","text"}`,
  `{"tun":"speichern","name","text","stand"}` (409 when somebody changed it
  since `stand`; its head stays; both take `tags`, as typed with commas, none sent: unchanged) and `{"tun":"zurueckholen","id"}` answer with
  the note, `{"tun":"loeschen","name","stand"}` with the list and `korb`, the id
  to bring it back with for 30 days; each with `satz`, or `{"fehler"}`.
- **`GET /napi/dokumente`** is *Dokumente* there: `{"dokumente":[{"titel",
  "text","link"}],"suche","hinweis","teile":[{"titel","wahl":[{"wort","feld","wert"}]}],
  "ablegen","scan":{"titel","text","laeuft","tun":[{"wort","tun"}],"eins"}}`, the
  ten filed last; with the page's `q`, `bereich`, `typ`, `person` or `nur` what
  is found, without `teile` and `scan`. A `link` only where Paperless opens.
  `POST {"tun":"start|weiter|abschliessen|verwerfen","fuer","wie","titel"}`
  orders the scanner as the page does; for a start or weiter the answer's `tut`
  and `seit` go with the next questions, so `scan` says what came of it.
- **`GET /napi/kontakte`** is *Kontakte* there (`POST` is the phone's own
  book): `{"teile":[{"titel","kontakte":[{"uid","name","text","seite",
  "zeilen":[{"art":"telefon|mail|adresse","wert","text"}]}],"hinweis",
  "fragen","gaeste"}]}`, the household's book, the person's own
  Handy-Kontakte, for an admin the guests of the open invitations (`gaeste`),
  by name and with all of a contact, so a tap opens it at once. Beside
  `teile` an admin gets `fragen`, `einladungen` and `vorbei` as in
  `/napi/gaeste`: the guests are answered here (owner 2026-12-28). `fragen`: this
  person may ask with `POST /napi/kontakte/fragen` and its `uid`. A nickname
  has the `art` `spitzname`. A household's contact also has its `gruppen` and
  `knoepfe`, `[{"wort","link","tun":"dokumente|nachrichten|fotos"}]`, each only
  where there is something; the part's `gruppen` are those to choose from, for
  an admin. `antwort`, what came back on a link this person sent and is not
  decided: `{"text","hinweise","zeilen":[{"nr","text","vorher","wert","bild",
  "hinweis","an"}],"knoepfe"}`, `an` ticked at first. `POST /napi/kontakte/tun`
  `{"tun":"gruppe-dazu|gruppe-weg","name":<uid>,"wert":<group>}` or
  `{"tun":"auswahl|alle|verwerfen","name":<the answer's id>,"nimm":[<nr>]}` does
  what the contact's page does; answered with the new state and `satz`, or
  `{"fehler"}` (409).
- **`GET /napi/energie?zeitraum=tag|woche|monat|jahr`** is *Energie* there:
  `{"hinweis","jetzt":{"titel","knoten":[{"id","zahl","text","mehr","voll"}],
  "wege":[{"von","nach","teil"}]},"zeitraum","titel","summe":{…,"autarkie"},
  "wahl","balken":[{"kurz","lang","haus","dinge","kwh":{"solar","bezug","einsp"},"geschaetzt",
  "vorjahr"}],"heute","vergleich":[{"titel","text","zeilen":[{"name","zahl",
  "gegen","gut","text"}]}]}`: the page's numbers and words, drawn by the app;
  `wahl` the bar shown first, `haus` and `dinge` what it says, `teil` a way's share of the strongest, `heute` −1 when it is not shown.
  For the drawn page (owner 2026-12-28) also, as numbers: `jetzt` has `satz` (one sentence), `nacht` and each node's `watt`
  (grid and battery: into the house, out of it below 0); a span's `summe` has `eigen` (the share without the grid, 0–100),
  `kwh` (`solar`, `haus`, `bezug`, `einsp`) and `dinge`; a bar has `satz` and `woher`, what it says when touched. `tag` runs
  from midnight to midnight: each bar has `gestern`, yesterday's same hour as `kwh`, and `gestern` beside `summe` is what
  yesterday came to. What a bar has (`kwh`, `gestern`, `geschaetzt`, and `summe.kwh` as their sum; owner 2026-12-28) is
  what the house used: `solar`, `akku` and `bezug` (from the grid into the house) add up to `satz`; `geladen` and `einsp` are
  what went into the battery and the grid. `vorjahr` is that use a year before, without the battery where HA did not count it
  yet. `eigen` counts all of the grid's, also what the battery took of it. Before today's first value there are the bars and no `summe`. `monat` and `jahr` have
  `"gegen":{"jahr","text","zeilen":[{"id","ist","rest","vorjahr","vorjahr_rest","satz","gut","text"}]}`: measured until
  yesterday, the rest estimated, and last year's same days and its rest, left out when HA lacks some of them.
- `POST /schalten` — a family page's button (haus#35): `geraet`, `tun`
  (`light|switch.turn_on|turn_off`, `media_player.media_pause`, Geräte's
  `cover.open_cover|stop_cover|close_cover|set_cover_position` (haus#64),
  `vacuum.start|pause|return_to_base|locate`, `automation.turn_on|turn_off`
  (owner 2026-12-15, below), or
  `alle-lichter-aus`: every lamp *Im Haus* counts), a slider's `wert`
  (0–100, haus#64: `light.turn_on`'s `brightness_pct`, 0 is
  `light.turn_off`; `set_cover_position`'s `position`, which wants one; any
  other `tun` with a `wert` is 400), a colour chip's `farbe` (owner
  2026-12-09; `light.turn_on` alone, without `wert`: `warmweiss`,
  `neutral`, `kaltweiss` as `color_temp_kelvin` 2700, 4000, 6500, `rot`,
  `orange`, `gelb`, `gruen`, `blau`, `lila`, `pink` as `rgb_color`; anything
  else is 400; a lamp's sheet offers them as its `supported_color_modes`
  allow, the one it shows now `aria-pressed`) and `zurueck` (Start or
  a thing's page; anything else is Start). Each call passes the widgets'
  own rule (`internal/schalter`, below); nothing else in the form rides
  along. Who switched is said (haus#82, haus#89): each switch done — here
  and through `/napi/ha/call`, there the person who paired the device —
  is one log line `ha person=<Remote-User> service=<d.s> entity=<id>
  context=<HA's context id>` and the same text as a `laib_note` (kind
  `watch`), so HA's logbook (user „Homes“, the account Laib made for it) and Laib's journal together name
  the person. The note never holds up the switch: a failed one is a
  warning, Laib refusing `note` to the homes hand is logged once. Only for a person on Homes' own page (the
  guard before every page, `internal/pages/proxy.go`), else 403; then 303 back. HA not answering is one plain
  line and the way back. No script: a plain form.
- `POST /raeume/<id>` `stern=an|aus` — the ☆ on a thing's own page pins it
  to the person's *Deine Geräte* or takes it off (`favoriten.json`, their
  own list only, at most 50, the file replaced whole, a file that does not
  read never written over); same guards as `/schalten`, then 303 back.
- `POST /raeume` `raum=<area name>&standard=<entity>|` — a room's
  *Standard-Lautsprecher* (owner 2026-11-12), admins only and from Homes'
  own page (else 403). It is Home Assistant's label „Standard-Lautsprecher“
  (made once, `mdi:speaker`) on a Music Assistant player of that room: one
  in the room, or the Music Assistant twin of a player that is (haus#83);
  the room's other players lose it, their other labels stay, and a Music
  Assistant player without an area is put into the room. Empty
  `standard` (*automatisch*) only takes it off. laib's home-assistant
  template plays music asked for by voice there (its README, „Radio and
  music by voice“). A player that is not one of the room's: 409 with a
  sentence; HA not answering or refusing: 503/502 with a sentence. Then
  Geräte, the room's row saying „Gespeichert“ for a moment. On Geräte it is
  the room card's last row, and only in a room with two or more such
  speakers (one is the room's anyway, owner 2026-11-13): „Musik spielt auf
  [automatisch ▾]“ for an admin, a small select that sends itself (its
  words read „Speichert …“ meanwhile; on a refusal it goes back to what it
  showed; without script a Speichern button); the others read „Musik
  spielt auf <Name>“ there once one is set. Homes itself
  starts no music, so nothing else of Homes plays on it.
- `POST /drucker/pruefen?geraet=<entity_id>` — a printer's connection
  checked (owner 2026-11-14), what its own page's place sends by script
  when the page is opened (not when it is fetched again in place). Only the
  state sensor of an IPP printer (registry platform `ipp`), only from
  Homes' own page (else 404, 403). Home Assistant reloads the printer's
  config entry (`homeassistant.reload_config_entry` with `entity_id`, an
  admin's service; Homes' HA user `homes` is an administrator), Homes
  reads its state for up to 4 s, and says *Drucker erreichbar · bereit*
  with its colours, or *Drucker nicht erreichbar* and what the printer's
  own address answers, never an address from the request: first the host
  its IPP config entry was set up with (HA's diagnostics of that entry,
  `GET /api/diagnostics/config_entry/<id>`, an admin's; HA's
  `config_entries` answers leave the entry's data out; they answer 500
  while the printer is unreachable, so the host they last gave is kept by
  device in `HOMES_DATA/drucker.json` and used then), then its device's
  `configuration_url` (often a `.local` name, which Homes' container
  cannot resolve). No address that resolves: *Die Adresse des Druckers ist
  nicht bekannt.*, never „antwortet nicht“. The answer: a ping over an unprivileged ICMP socket, else
  a TCP connect to 631 or 80, 2 s at most (`internal/erreichbar`). One
  check per printer at a time, its answer kept 10 minutes;
  `GET` only reads it (empty: none). The row's button on Geräte sends the
  same as a form (`geraet`, `zurueck=/raeume#karte-…`) and lands back on
  the card with 303 once the check answered (after 12 s at the latest).
- The family's other pages
  (haus#12), from the same cards, in the family's frame. A page whose
  backend is not set has no tab and, reached anyway, says in one sentence
  what is missing (an admin also reads what to set up), never a silent
  redirect to Start (laib#418); one
  not answering within 4s is Start's plain line where its rows would be,
  once, never its name or error, which go to the log; the page is a 200
  (haus#33). Anything but GET/HEAD is 405, except `POST /raeume` above.
  - *Kalender*: *Heute* (the day's appointments with time and place),
    *Nächste 14 Tage*, *Erinnerungen* (open reminders, overdue said so; one
    due on a day, not at a time, shows the day and is overdue the day after),
    every calendar of the Radicale account, at most 50 rows a card. Each
    reminder links to its own page. Radicale not answering: *Der Kalender
    antwortet gerade nicht.* once, where the appointments would be, or in
    *Erinnerungen* when only the reminders fail. The calendars from outside
    that laib's kalender mirrors (laib#495: each person's `google-*` and
    `abo-*`, read only) are in it, and so are the Bote's *Termine*; a
    calendar *nur für mich* (`<person>/privat-*`) only on that person's
    page. A row names its calendar unless it is the Haushalt, in the colour
    the person chose. Under the title one quiet line says where to edit
    (owner 2026-11-05, „Web zeigt, Handy bearbeitet“): on the phone, through
    the Homes account (`/napi/gemeinsam`), or through the Bote.
  - *Kontakte* (`/kontakte`, a Haushalt pill of the kontakte module; on an
    Android phone *Kontakt teilen* on top, into the app's own screen): the
    household's address book, the same cards as `GET /napi/gemeinsam/kontakte`,
    by name (accents as their letter), one card, or a card per first letter
    from 16 contacts on. Each row leads to the contact's page and carries
    its first number (`tel:`), else its first e-mail (`mailto:`), as a tap
    of its own. The search filters while typing (no button, no `?q=` since
    2026-11-08) by name, number, e-mail, nickname and gamer tag (owner
    2026-11-29), compared as `namen.Plain`; a contact's page shows its
    nicknames and tags (*Steam: tom_88*) as chips under its name. A
    row shows how many things wait about the contact for the viewer (a
    count: the answer to their link, and for the Immich key's owner its
    „Ist das …?“ questions and „Dieselbe Person?“ pairs) and, for an admin,
    a share icon, *Link teilen* (below). Where to edit is folded away at
    the end (*Wie das funktioniert*); Radicale not answering is *Die
    Kontakte lassen sich gerade nicht lesen.*, once. Immich's people are
    never offered as contacts (owner 2026-11-06).
  - *Gruppen* (owner 2026-11-10, ADR 0002, `kontakt_gruppen.go`,
    `haushalt.Gruppen`): the household's own groups („Stammtisch“,
    „Kickermannschaft Renegades“; a person in several) are a shared card's
    vCard `CATEGORIES` (Homes' `Firma` marker is none, kept and unshown).
    Above the list, a chip per group used and *Alle*; `?gruppe=` lists that
    group's contacts alone. A shared card's page shows its groups, each a
    link to that list; for an admin (who corrects a shared card there, as
    *Daten prüfen lassen*) each has its ✕, and *Zu Gruppe hinzufügen* takes
    a name (the names used elsewhere offered, a new one makes a new group).
    Each is one value added to or taken from `CATEGORIES` through
    `caldav.CorrectShared`; every other value and line stays.
  - *Everything on the contact* (owner 2026-11-08: „Sollte alles Button auf
    dem Kontakt … damit weniger Listen“, `kontakt_offen.go`): a contact's
    page (`/kontakte/<uid>`, `/kontakte/privat/<uid>`) has its links
    (*Dokumente*, *Nachrichten*, *Fotos*) and *Link teilen* right under its
    name, its fields, and below them what waits for the viewer about it,
    answered right there (POST to the contact's own address, the page
    coming back with the outcome where it was asked): the answer to their
    *Kontakt prüfen lassen* (*Antwort auf deinen Link*, the review below),
    and for the key's owner *Ist das …?* (its picture) and *Dieselbe
    Person?* (the pairs of which the contact's Immich person is one side).
    There are no list pages of questions or answers. Their tasks on Deine
    Aufgaben keep their addresses, and Kontakte's head has the answers'
    row while one waits for the viewer (homes#362): `/kontakte/antworten` opens the contact
    of the oldest answer waiting (an answer whose contact is gone opens
    that contact's address with its name and the review), and
    `/kontakte/dieselbe` the next contact with a question (Meine Kontakte
    first), and once none is left shows what belongs to no contact (pairs
    of persons no contact has, the first ten).
  - *Familie* (`/familie`, module `familie`, on with `kontakte`, a
    segment of Kontakte beside Haushalt · Meine for whoever is signed in; homes ADR 0005 §2, owner
    2026-11-29): the viewer's family tree, read from her book *Familie*
    and the household's cards' `RELATED` to one another (Homes'
    `X-HOMES-LABEL` first, else the `TYPE`; a line by name is none).
    Generations are rows (Urgroßeltern … Enkel, from her), partners side
    by side, each person a box with what she is for the viewer: a stated
    role, else the way over the plain lines (Mutter/Vater, Kind,
    Partner/in, Geschwister, früher Partner/in) with its German word, or
    the chain „Partner/in von Thomas Roth (Cousin/e) · angeheiratet“
    (`internal/familie/sippe.go`, ported from the archive's
    `verwandt.go`; never stored). Under it the ones tied in elsewhere,
    *Alle Beziehungen (n)*, *Jemanden eintragen* (a card of hers, or
    someone new by name) and *Wer ist wer? Offene Fragen: n*. While she
    has no card of her own, *Welche Karte bist du?* first. Only her own
    book: another person and an admin see theirs. It works without the
    archive. The relation sheet (`/familie/person?k=<key>`, `?neu=<name>`;
    *Beziehung eintragen* on each contact's page) shows what the person
    is for her, the lines with *Entfernen*, and: *Wie steht X zu …* (her,
    by default), a short role list and *Andere Rolle*, under *Genauer*
    früher (Ex-) / Stief- / Halb- (refused where they do not fit, said on
    the page), *und außerdem* a second role, *Andere …* (her own words, at
    most 40 characters, only to her phone), „X ist … von jemand anderem“
    (two rows, each a fact about that pair), *Speichern*, *Weiß ich nicht*
    and *Später* (kept in `familie/<login>.json`). Where a relation goes
    (laib `docs/DATA.md` flow 20): both ends household cards → both
    household cards; otherwise her book *Familie* (a card made for each
    end that has none) and a Relation row on her phone through the
    phone's corrections. Each tap says „Speichert …“ on its button and
    ends on the sheet with where it went; Radicale not answering is said.
    `HOMES_MODULE_AUS=familie` takes the pages away; the book stays.
  - *Wer ist wer?* (`/kontakte/wer-ist-wer`, familie module; homes ADR
    0005 §5, owner 2026-11-29): one person across the household's book,
    the viewer's phone and her own book *Familie*
    (`/<login>/privat-familie/`, an address book „nur für mich“, made the
    first time Homes writes a card there; `privat-familienbuch` where a
    private calendar „Familie“ made before holds the name). Each familie
    card links to that person's cards: `X-HOMES-KARTE:haushalt/<uid>`
    (0–1) and `handy/<uid>` (0–n), her own card `X-HOMES-ICH:TRUE`,
    „verstorben“ as `DEATHDATE`, relations as
    `RELATED;TYPE=…;X-HOMES-ART=<kind>;X-HOMES-MOD=ex|stief|halb;X-HOMES-LABEL=…:urn:uuid:<uid>`
    (`internal/familie`). Each visit links by itself only what is sure: a
    mobile number or an e-mail address on exactly one card, with a
    fitting name (the same last name, or the one's first name among the
    other's words); a landline the family shares links nobody; a phone
    card whose UID changed is found again so. Everything else is a
    question on the page, „Ist Thomas Roth auf deinem Handy derselbe
    Mensch wie Thomas Roth in deiner Familie?“, both cards side by side
    with what tells them apart (a number's last digits, an address), why
    Homes asks, and *Ja, derselbe* / *Nein, zwei Menschen* / *Später*
    (a week); „Bist das du: Anna Roth im Adressbuch der Familie?“ for the
    household card with her `Remote-Email`. *Nein* and *Später* are kept
    in `HOMES_DATA/familie/<login>.json`; never a link by a name alone.
    Only the viewer's own: another person and an admin see theirs. The
    page's link is on *Meine Kontakte*. A private calendar named
    „Familie“ is made at `privat-familie-kalender`, and
    `caldav.DeleteCalendar` refuses an address book (a crafted
    `/kalender/aendern` post cannot delete the book).
  - *Meine Kontakte* (`/kontakte/privat`, kontakte module; owner
    2026-11-06 and 2026-11-08): the viewer's own Handy-Kontakte
    (`/<login>/handy-kontakte/`, read only, never mixed with the household's
    book), as Kontakte lists the household's, with its search, for the
    Immich key's owner and, with *Kontakt prüfen lassen* on the box, for
    anyone; else 303 to `/kontakte`. A name leads to the contact's page
    (`/kontakte/privat/<uid>`, unknown 404): *Link teilen*, and for the
    key's owner *Fotos*, a link (new tab) to the Immich person Homes gave
    the contact, else the one person of its name, else Immich's search.
    The key's owner is the login Homes saw on a page with `Remote-Email`
    equal to the e-mail of the key's Immich account (`GET /api/users/me`).
    When the key lacks a permission (as `GET /api/api-keys/me` lists them,
    or as a call was refused), one line says which to tick in Immich.
    Since 2026-11-29 (owner: Kennengelernt über, bei, Zusatz) the list has
    the groups of one's own contacts as chips (`?gruppe=`), a list's name
    carries its Zusatz (*Thomas Müller (Kita)*, vCard `N`'s fifth part),
    and while names carry what is a Zusatz, *Namen aufräumen (n)*.
  - *Kennengelernt* on one's own contact's page (owner 2026-11-29; only
    the contact's owner, never on a form someone else fills, never in the
    exchange): *Kennengelernt über* a person picked from one's own
    contacts (its name a link to that contact's page, which says *Über
    <Vorname> kennst du: …*), *Kennengelernt bei* the contact's groups as
    chips with ✕ and *Zu Gruppe hinzufügen*, and the *Zusatz* (empty:
    suggested, the first group, else *über <Vorname>*). Read from the
    mirror: `RELATED;TYPE=x-referred-by;VALUE=text` (Android's
    `X-ANDROID-CUSTOM:…/relation;<name>;13` and Apple's
    `X-ABRELATEDNAMES` labelled *referred by* too; `caldav/kennen.go`),
    `CATEGORIES`, `N`'s suffix. Each change is decided where it is made
    and so a correction for the phone (`kontaktantwort.FuersTelefon`,
    `GET /napi/kontakte/korrekturen` with `art` `ueber`, `gruppe`,
    `zusatz`); until the phone wrote it the page says *Dein Telefon trägt
    es ein: …*.
  - A name the phone did not write (Namen-Entwurf 2026-11-30, owner „Ja“,
    decisions 4 and 5; `kontakt_name.go`, `kontaktantwort/konflikt.go`):
    one's own contact's page shows both names, *Auf deinem Telefon steht
    jetzt: A. <Name> hat geschrieben: B.* (Homes' own change: *Eingetragen
    werden sollte: B.*), and one tap each way: *B eintragen* (the change
    goes to the phone again, made against A, the row the phone reported)
    and *A lassen*. Nothing is written by itself; *Trotzdem so eintragen*,
    *Anpassen* and *Name reparieren* are these two buttons now. A name in
    the form before the redesign (field by field, folded, or a Zusatz on
    its own) still waiting is never sent: it comes here too (*… von vor
    dem Umbau der Namen – bitte noch einmal ansehen.*). While names do not
    go to the phone the block has the line to set it by hand instead of
    the buttons. The Zusatz set here (Kennengelernt) is the name's suffix,
    one change of the name 1:1 (`kontaktantwort.ZusatzAenderung`), as is
    a suggestion of Namen aufräumen and Immich's rename.
  - *Namen aufräumen* (`/kontakte/privat/aufraeumen`, owner 2026-11-29):
    one's own contacts whose name carries a Zusatz, conservatively (field
    bug 2026-11-29: surnames were proposed as groups) — a trailing
    parenthesis or bracket (*Alex (Griche Haren)*, *Anna [Yoga]*), what
    follows a separator (*Thomas - Kita*, *Thomas / Kita*, *Thomas, Kita*;
    the comma only on a card with N), or a third or later last word at
    least three contacts end in that is no contact's family name (*Thomas
    Müller Kita*). A surname never is one: a Zusatz equal to N's family or
    first name is left, and *Vorname Nachname* carries no marker. The group
    only when two contacts share the Zusatz or it is a group already — each
    *Name Thomas, Zusatz Kita, Gruppe Kita?* (else *Name Alex, Zusatz
    Griche Haren?*) with *Passt* and *So lassen*,
    *Alle passenden übernehmen* on top. Nothing changes before a tap; a
    row taken is a correction for the phone (the name, the Zusatz, the
    group), *So lassen* keeps it out of the list (`kontakt-aufraeumen.json`
    beside the answers). Each row shows what lands in which field as the
    phone's contact will (owner 2026-11-30): *Vorname*, *Nachname*,
    *Zusatz*, *Gruppe* — unchanged plain, changed or new marked, taken
    away struck through, a new group *Kita (neu)* — and *In der Liste:
    „Alex (Griche Haren)“* (homes-android#311). A row taken folds at once
    to *Übernommen – dein Telefon trägt es ein.* until the phone wrote it,
    then it is gone (field bug 2026-11-30, the Zusatz's newest stand,
    `kontaktantwort.Gesandt`); one the phone could not write is open again
    with *Dein Telefon konnte das nicht eintragen …*. Each person sees only
    their own. A tail that reads like a remark, not a short label (a *?* or
    *!*, more than three words, or longer than 25 characters: *Alexander
    Block, Lasertag OS aber wann?*) is suggested as a *Notiz* (`art`
    `notiz`, appended to the phone's note and the mirror's NOTE), the name
    cleaned, never as a Zusatz (field bug 2026-11-30). The preview shows
    only the groups that change — one she has stays out unless taken away —
    and a phone's own groups (*My Contacts*, *Starred in Android*, the
    *Coworkers*/*Family*/*Friends* defaults, `System Group: …`;
    `haushalt.Systemgruppe`) are never one of hers anywhere in Homes. Each
    row's third action *Anpassen* opens its fields inline, prefilled with
    the suggestion: Vorname, Nachname, Zusatz, the groups as chips with ✕
    and *Gruppe dazu*, Notiz; *In der Liste: …* follows her typing;
    *Übernehmen* sends exactly what she set, the same way as *Passt* (set
    back to the card as it is, it is *So lassen*), a refusal is said in the
    row, open, with what she typed; *Abbrechen* puts it all back. *So
    lassen* rows are listed under *Erledigte anzeigen (n)* at the bottom,
    each with *Doch anpassen*; taken from there it is open again.
  - *Gruppen* (`/kontakte/gruppen`, owner 2026-11-30: „Gruppen sollte man
    auch später anpassen und mergen/splitten können“), linked from Meine
    Kontakte and Namen aufräumen: the groups of one's own contacts
    (`CATEGORIES` in `<person>/handy-kontakte`, a phone's own never), the
    largest first, each with how many are in it. Two or more ticked,
    *Zusammenlegen* asks for the name (one of theirs, the largest first,
    or *Anderer Name*) and previews *3 Gruppen → „Renegades“, 19 Personen
    (2 doppelt)*; everyone ends up in it once. A group's page
    (`?gruppe=`): *Umbenennen* (inline), who is in it (name and Zusatz)
    to tick — *Ausgewählte aus der Gruppe entfernen*, *In neue Gruppe*
    (a name) or *In andere Gruppe* (picked), *aus dieser entfernen* on by
    default —, *Jemanden hinzufügen* (a search among her contacts), and
    *Gruppe löschen* behind a line that says the contacts stay. Each
    change is one correction per card that changes (`art` `gruppe`, one
    taken away or added; `kontaktantwort.Store.Auftrag`, all of one
    action under one `auftrag` id), the page then at `?auftrag=`: *19
    Karten werden geändert – dein Telefon trägt es ein.* with how many it
    wrote (followed live, `KorrekturLive`), *Fertig – …* once it did, and
    the cards it could not change by name with *Noch einmal senden*
    (what is still to do of them). The groups are shown as they will be:
    what waits for the phone applied over the mirror, which the phone's
    report brings along (`kontaktantwort.Spiegeln`). Each person sees and
    changes only their own.
  - *Every contact a person in Immich* (owner 2026-11-06, background, hourly,
    at most 200 calls a run, the rest in the next): each Haushalts-Kontakt
    and each of the key owner's Handy-Kontakte (firm cards aside) gets the
    Immich person of its name. One Immich has of that name (compared as
    `namen.Plain`; `GET /api/search/person?withHidden=true`, which finds
    faceless and hidden ones) is taken as it is; else Homes makes one
    (`POST /api/people` with the name and the birthday when it is a whole
    date). A person Homes made follows its contact's name and birthday
    (`PUT /api/people/{id}`). Homes never deletes, hides or renames any
    other person, and merges only as below; a contact gone loses only its line in the mapping
    (`HOMES_DATA/immich-gesichter.json`, `zuordnung`, by `haushalt/<uid>` or
    `privat/<uid>`). A person without a face is not in Immich's grid
    (`getAllForUser` joins the faces); naming a face with that name in
    Immich offers the merge, and the faces come to it. The household's
    „Fotos“ uses the same mapping. The key needs `person.read`,
    `person.create`, `person.update`, `person.merge` and `user.read`, and
    `asset.upload`, `face.read` and `asset.delete` for the contacts'
    pictures (*Ist das …?*, *Kontaktfotos helfen Immich*), `album.create`,
    `album.read` and `albumAsset.create` for the household's photos' album, `asset.read` for the places and company
    beside a pair's faces, and `asset.view` for the small faces under them;
    `person.statistics` adds the photo counts. Immich's named
    people's faces are asked hourly too, a face once and again when Immich
    changed it or after 7 days.
  - *One name, one person* (owner 2026-11-06, the same hourly run, before
    the contacts are matched): the key owner's named, unhidden persons of
    one name (`namen.Plain`; the list, plus a faceless one Homes made and
    `GET /api/search/person` confirms) are merged into the one with the
    most photos (`GET /api/people/{id}/statistics`; without
    `person.statistics` Immich's own order, which puts the named by faces),
    on a tie the one a contact has (`POST /api/people/merge`, `ids` with
    that one first: its name and birthday stay). Different names, unnamed
    and hidden persons never; at most 50 a run, one German line in the
    log. The contacts' lines follow the merge. Without `person.merge` the
    step is skipped and the missing-permission line names it.
  - *Kontakt prüfen lassen* (owner 2026-11-07, `internal/kontaktantwort`;
    2026-11-08: „nicht Link erstellen und dann teilen, sondern direkt Link
    teilen“): *Link teilen* on one of the person's own Handy-Kontakte or,
    an admin, one of the house's (on its page and as its row's icon) makes
    the link (POST `/kontakte/pruefen`, `buch=privat|haushalt`, `uid`; the
    answer the prepared German sentence as `text/plain`, a refusal one
    plain sentence; a GET goes to `/kontakte`) and opens the phone's share
    sheet with it at once (`navigator.share`); without one, or when it
    fails, the sentence is copied and the button says *Link kopiert*; a
    share sheet the browser refuses as too late leaves *Jetzt teilen* for
    the next tap. The link: 32 random bytes, base64url,
    `https://<domain>/<token>`. Homes keeps only its SHA-256; a new link for the same
    contact retires the open one. The fields (owner 2026-11-07 and
    2026-11-08): the name (since the name redesign, Namen-Entwurf
    2026-11-30, owner „Ja“: a card's name as the phone shows it,
    *So steht dein Name bei <first name of who sent it>: …* — its display
    name when the parts are not it or have half a bracket, else its parts,
    never a split of the display name and never the owner's Zusatz, the
    suffix — and *Ändern*, which opens Vorname and Nachname, and *Titel*
    and *Weitere Vornamen* where the phone has them, filled with the real
    parts, or empty under *Bisher: …* for a name known by its display name
    alone; below them, live, *So steht er danach:*; without the script
    *Ändern* sends the form back with them open. What is sent is one change
    `name` of the whole name 1:1, `vorher_teile` → `nachher_teile`, the
    Zusatz and the phonetic parts kept, the display name left to the phone;
    unchanged fields are none. A new person's form keeps the two fields
    Vorname and Nachname); numbers with their kind (mobil,
    privat, geschäftlich, andere) and the *Haupt-Nummer*; e-mail
    addresses with theirs (privat, geschäftlich, andere) and the
    *Haupt-Adresse* (vCard `PREF=1`, in 3.0 `TYPE=PREF`, both ways);
    postal addresses with street and house number apart (a card's street
    line read in either order, „7 Gartenstraße“ too, and written back as
    the country writes it: Germany „Straße Nr“, the US, UK, France …
    „Nr Straße“); the birthday (day, the month a German select, the year
    optional); company and position; their own photo; a message to the
    sender (≤ 1000 characters) — nothing else in sight. Numbers, e-mail
    addresses and postal addresses are lists (owner 2026-11-30, „Man
    sollte immer die ganze E-Mail-Adresse sehen können“): a row per value
    showing it whole (it wraps, never cut), its kind small beside it, and
    for numbers and e-mail addresses a ★ at its left — filled the main
    one, a tap on ☆ makes that one the main one at once (the radio
    `tel-haupt`/`mail-haupt` of before, hidden; a row without a value or
    marked to go says why on the row instead). A tap on a row opens it in
    place: the field (one that wraps for a number or an address), the
    kind, *Löschen* (asked once: *Wirklich löschen? Ja / Nein*; a card's
    row is then marked to go with *Rückgängig* on its line, a new one
    emptied) and *Fertig* (which checks the fields and stays open with
    the error beside the wrong one). *+ Neu* at a list's head opens an
    empty row, up to 12. Without the script the fields are shown as
    before; the names sent are the same either way. Spitznamen and
    Gamer-Tags & Profile (owner 2026-11-29, „so einfach und wenig
    verwirrend wie möglich“) sit in one closed part at the form's very end,
    *+ Spitzname oder Gamer-Tag (freiwillig)*, opened only by a tap (or
    when something in it is to fix): the nicknames as chips with ✕ and a
    field to add one (Enter or *Hinzufügen*), the tags as rows of a
    platform (a datalist: Discord, Steam, Xbox, PlayStation, Nintendo,
    Epic, Battle.net, Twitch, Instagram, TikTok; any other typed) and the
    name there, *Weiteres Profil* for one more; each at most 40
    characters, no markup or control character, a tag's `. _ #` and
    digits its own. Without the script each of these steps sends the form
    back done, the link unused. Both are sets: the review shows each new
    one and each taken away as a chip, a removal ticked by hand only;
    written as one `NICKNAME` and an `X-SOCIALPROFILE;TYPE=<platform>` per
    tag (`caldav/profil.go`, which reads IMPP too). Each of the card's numbers,
    e-mail and postal addresses can be ticked *entfernen*. Every field
    carries `autocomplete` (given-name, family-name, `mobile|home|work
    tel`, `home|work email`, `section-adr<n> address-line1`,
    postal-code, address-level2, country-name, organization,
    organization-title, bday-day/-month/-year) and its form as an HTML
    `pattern`, `type` and `inputmode`; the page's script says each error
    in German beside its field, sets the PLZ pattern by the country,
    splits an autofilled „Straße Nr“, and makes the photo a JPEG of at
    most 1024 px in the browser (HEIC and WebP where the browser opens
    them). The server holds the same forms for what the contact changed
    or added (`kontaktantwort.Formfehler`: numbers to E.164, DE and
    international; e-mail syntax; the postal code by its country, DE five
    digits, a table of 25 countries, else letters, digits, spaces and
    hyphens; names, streets, house numbers, places; a real birthday, not
    ahead, not over 120 years back) and answers the form again with each
    error beside its field, the link unused. The photo (`kontaktantwort.Foto`):
    ≤ 5 MB, a JPEG or PNG that decodes whole and has at most 40 MP,
    else refused; kept as a new JPEG of at most 512 px made from its
    pixels, so no EXIF or other metadata. The page without a login
    (`pages.KontaktServer`, its own listener `HOMES_KONTAKT_LISTEN`,
    nothing else registered there): `GET /<token>` the form, `POST
    /<token>` the answer (multipart, read in memory: its text ≤ 32 KB,
    the photo ≤ 5 MB; same-origin only), one answer, 14 days; every link
    that is none, used or over gets the same 404 *Link ungültig oder
    abgelaufen*; 10 requests per address and then one every 30 s, 120
    for all, else 429; `no-store`, `no-referrer`, a nonce CSP (images
    `blob:` only, the photo's preview), no frames. The checks before the
    review: the e-mail's domain's MX (else A/AAAA) within 3 s; a German
    PLZ and Ort against each other, offline, by the table shipped with
    Homes (`internal/kontaktantwort/plz-orte.tsv.gz`, 136 KB, 8,163
    postal codes with their places, boroughs and suburbs, from the
    OpenPLZ API's OpenStreetMap streets, ODbL; `tools/plz/plz.py` makes
    it, `PLZ-LIZENZ.md` beside it), flagged, never refused; a name
    changed completely; five changes or more. The review, on the
    contact's page (the starter's only; a task on Für dich while one
    is open, POST `id`, `aktion`, `nimm`): each field before → after with its
    findings, the photo, the message with *An die Notiz des Kontakts
    anhängen*; ticked unless flagged, a removal (*entfernen*) and the
    note never; *Ausgewählte übernehmen*, *Alle übernehmen* (never a
    removal or the note), *Verwerfen* (POST `aktion`, `nimm=<n>`). A
    house contact's taken changes are written into its Radicale card
    over the version read (`caldav.CorrectShared`: only the lines of
    those fields, a kind or main one in its TYPE and PREF, the photo as
    its PHOTO, the message below its NOTE; a field changed meanwhile left
    alone and said so); a Handy-Kontakt's wait for the phone
    (`/napi/kontakte/korrekturen`, and a `korrektur` frame on its
    streams at once: field bug 2026-11-29). Its page then says where they
    stand, also when loaded again (`amHandy`, `kontaktantwort.AmHandy`):
    *Dein Telefon trägt es ein …* while they wait, following the phone's
    report on `/live` (`homes.korrektur.<id>`); *Auf deinem Telefon
    eingetragen ✓* for a day once it wrote one, or that it wrote none. Decided answers go after 30 days,
    unanswered links after their 14.
  - *Kontakte fragen* (owner 2026-11-28, „auffindbar“; `kontakte_fehlt.go`,
    `kontaktantwort.Fehlt`): what a contact lacks of what the link asks
    for, four fields in this order: *Mobilnummer* (a number of kind
    mobil, else a German 015x/016x/017x), *E-Mail*, *Adresse*,
    *Geburtstag*. A firm's card (Homes' `Firma` marker, or a card named as
    its company) lacks nothing. For whoever may have the contact checked
    (an admin for a house contact, the person for their own
    Handy-Kontakt) a contact's page that lacks something has, right under
    its name, *Bei Anna fehlen Adresse und Geburtstag.* (one field: *Bei
    Clara fehlt noch: Mobilnummer.*) and the button *Anna selbst fragen*,
    the same link and share sheet as *Daten prüfen lassen*, which then
    is not shown; a complete contact keeps *Daten prüfen lassen* where it
    was. Kontakte has, for an admin, the chip *Unvollständig (n)* after
    the groups while any lacks something: `?fehlt=1` lists those alone,
    each row with a labelled *Fragen* (named *Anna selbst fragen* for a
    screen reader) instead of the share icon and what it lacks in one
    grey line (*Adresse · Geburtstag*); nobody left: *Bei allen Kontakten
    sind Mobilnummer, E-Mail, Adresse und Geburtstag da.* A family member
    gets neither (the parameter is ignored). The app asks from a shared
    vCard with `POST /napi/kontakte/fragen` (below).
  - *Kontaktdaten eintragen lassen* (owner 2026-11-28: „Wie wir es schon
    für die Verbesserung von Kontaktdaten haben“): for anyone, Kontakte
    has *Jemanden seine Kontaktdaten eintragen lassen* under its heading.
    The answer belongs to who made the link (owner 2026-11-28: „Warum ins
    Haushalt-Telefonbuch und nicht meins?“): for their own Handy-Kontakte
    (`kontaktantwort.Privat`), never the household's; a link made before
    that change keeps the household's review described below.
    It makes a link as *Daten prüfen lassen* does (POST
    `/kontakte/einladen`, the prepared sentence as `text/plain`, a refusal
    one plain sentence, a GET goes to `/kontakte`) and opens the share
    sheet the same way; the app's `POST /napi/kontakte/einladen` (below)
    is the same. The link is for an empty card, works once and for 7 days
    (`kontaktantwort.FristNeu`), and several may be open. Its public page
    is the same form, empty and titled *Trag deine Kontaktdaten ein*
    (*Damit dich <first name of who sent it, else „der Haushalt“> im
    Adressbuch hat …*), without *Stimmt so* and with *Angaben
    senden*; every field is optional except a first or last name (*Trag
    deinen Vor- oder Nachnamen ein.* beside it); the same forms, checks,
    limits and rate brakes apply, except that many fields at once are no
    finding. Then *Danke – <who> sieht deine Angaben und übernimmt sie.*;
    a used or expired link is the one page for every link that is none.
    One the app made for a phone contact no book has (`/napi/kontakte/fragen`'s
    `wo: "neu"`, owner field test 2026-11-29) shows what the phone sent
    instead of an empty form, titled *Stimmen deine Kontaktdaten?*
    (*Damit <who> deine Kontaktdaten richtig hat: prüf, was hier steht …*),
    each value with its trash button; it is a new person's otherwise, and
    all it sends counts as new, kept values too.
    The answer is a task on Für dich like any other answer;
    `/kontakte/antworten` leads to it at `/kontakte/antworten/<id>`, only
    for who made the link: anyone else (another person, an admin who is
    not its owner) and an address that never was get the same 404, *Diese
    Antwort gibt es nicht mehr.* Its owner is also told on Signal (owner
    2026-11-28: one channel for the household's news is Signal; the app
    gets no new notification kind), through bote-notify (`HOMES_NOTIFY_*`, laib#1360), as every
    answer's owner is, in one short line: *<Name> hat sich eingetragen.
    <HOMES_PUBLIC_URL>/kontakte/antworten/<id>* (a card's answer: *<Name>
    hat die Kontaktdaten geprüft. <its contact page>*; without the Bote or
    `HOMES_PUBLIC_URL` nothing is sent, a failure is logged without the
    name; the task stays either way). The address opens in the browser:
    the app's App Links cover only `/tag/homes-…`.
    One's own answer there is the arrival card (owner 2026-11-28: the
    same card as *Kontakt austauschen*'s in the app, one data shape,
    `kontaktantwort.Ankunft`, for both; the head, initials and name, is
    the exchange page's own `karteKopf`): *Neuer Kontakt*, the initials
    and the name, what came as chips (Telefon, E-Mail, Adresse,
    Geburtstag, Firma, Position) and the message; then one big *In meine
    Kontakte*, or, when one of one's own Handy-Kontakte
    (`kontaktantwort.Eigene`, the phone's mirror) may be that person
    (`kontaktantwort.Kandidaten`, the most likely: *gleiche
    Mobilnummer*, *gleiche Telefonnummer*, *gleiche E-Mail*, *ähnlicher
    Name*), *Gehört zu <Name>?* with its reasons, *Zusammenführen* and
    *Neu anlegen*; small *Später* (back to Kontakte, nothing decided) and
    *Verwerfen* (asked first). Each button says *Übernimmt …* while it
    runs; decided, the page goes back to the card (POST, then 303), which
    shows the check and *Übernommen – dein Handy trägt <Name> beim
    nächsten Abgleich ein.* (merged: *… ergänzt <Name> …*), once the
    phone wrote it *<Name> ist in deinen Kontakten.*, discarded
    *Verworfen – nichts kam in deine Kontakte.*; pressed again, *Das ist
    schon erledigt.*; a card to merge into that is no candidate (any
    more): *Diesen Kontakt gibt es in deinen Kontakten nicht mehr. Leg
    ihn neu an.* Before anything came: *Es ist noch nichts angekommen.*
    One's own answer is written by one's phone, never by Homes into
    Radicale: taken, all that came waits as an accepted correction
    (`kontaktantwort.InsHandy`; `GET /napi/kontakte/korrekturen`, a new
    contact with `uid` `""`), as the app's one tap does.
    An older household answer (a link made before the answers went to
    one's own book) keeps its review: *Ist das jemand, den du schon
    hast?* with the household's cards that may be that person, five at
    most, each with its reasons and *Damit zusammenführen*, a link to
    `/kontakte/antworten/<id>?ziel=<uid>`: *Mit <Name> zusammenführen*,
    the answer before → after as against that card (a value over one of
    the card's is not ticked), *<Name> damit ergänzen* and *‹ Doch nicht
    – zurück zur Auswahl*; a `ziel` that is no candidate shows the choice
    again. None: *Im Adressbuch hat niemand dieselbe Nummer, dieselbe
    E-Mail-Adresse oder einen ähnlichen Namen.* Below them each field
    before → after with nothing before, its findings, and *Ins Adressbuch
    übernehmen* (`kontaktantwort.NeuAnlegen`: the name always, the other
    ticked fields) or *Verwerfen*. Nothing reaches an address book
    without this review; the outcome is said on the page, with *Zum
    Kontakt ›* where there is a card.
  - What a stranger sends to the public pages is held to it (owner
    2026-11-28: „Injektionen-Schutz ist gegeben, richtig?“, tested in
    `kontakt_sicher_test.go`): every value is HTML-escaped for its place
    (text, attribute, the message's quote), the live stream sends each
    event as one line of JSON whose HTML parts are escaped before the
    page's script sets them; every value is kept on one line (the
    message keeps its newlines) without control characters and without
    what shows nothing (`namen.Sichtbar`: bidi controls, zero-width and
    other format characters, C1 controls; a line separator is a space),
    at most 200 characters (the message 1000, 12 of each kind, the body
    32 KB, the photo 5 MB, re-encoded); written into a card each value is
    TEXT-escaped (RFC 6350: `\\`, `\;`, `\,`, `\n`) so no field adds a
    property or ends the card; a POST from another site is refused
    (`Sec-Fetch-Site`, else `Origin`), on the public form as on the
    review; tokens are compared in constant time by their hash and never
    logged. Kontakte's links are `tel:` with the number's digits, `+` and
    `*` only, and `mailto:` with the address percent-encoded (a `?` in it
    starts no `cc`).
  - *Kontakt austauschen* (owner 2026-11-28): the page the other phone
    opens when two phones touch or a QR code is shown, `/t/<token>` on
    the same public listener (`pages.Teilen`; the session is the app's,
    `/napi/teilen` below). No login; `Cache-Control: no-store`,
    `Referrer-Policy: no-referrer`, `X-Robots-Tag: noindex, nofollow`, a
    CSP that allows only the page's own inline script and its own origin
    for the live stream; GET and HEAD, and POST to `/t/<token>` for the
    guest's answer; the same per-address rate brakes as the contact form.
    It names the sharer's first name from the start: *<Vorname> möchte
    etwas mit dir teilen …*, and, while nothing is released, *<Vorname>
    wählt gerade aus, was geteilt wird.* beside three quiet pulsing dots.
    Each part is a card that rises in as it appears (no motion under
    `prefers-reduced-motion`) and is there only while released:
    - the card: its initials as an avatar and the released name (else
      the first name) as its heading, then first, as the page's primary
      action, *<Vorname>s Karte speichern* (*Hans’* for a name ending in
      s, ß, x, z, ce) with *Dein Telefon fragt dann, ob sie in die
      Kontakte soll.*, then the released fields as text (Mobil, Telefon,
      E-Mail, Adresse, Geburtstag as *1. April 1980*, Firma, Spitznamen,
      Gamer-Tags & Profile as *Steam: tom_88*). The button
      is `/t/<token>/karte.vcf`: a vCard 3.0 of exactly
      the released fields (`teilen.Karte.VCard`; `FN`/`N` the released
      name, else the first name, as FN needs one; `TEL;TYPE=CELL`,
      `TEL;TYPE=VOICE`, `EMAIL;TYPE=INTERNET`, `ADR` with the address as
      its street, `BDAY`, `ORG`, one `NICKNAME`, an `X-SOCIALPROFILE` per
      tag; every value TEXT-escaped, each line
      folded at 75 octets), `Content-Disposition: attachment` with the
      first name as the file name (`mime.FormatMediaType`, `<Vorname>.vcf`);
      404 while no card is released and once the session is over.
    - *Gast-WLAN*: the network's name and its password, each with
      *Kopieren* (the clipboard, *Kopiert ✓*; without one the text is
      selected, *Markiert – jetzt kopieren*); an open network says
      *Offenes Netz – kein Kennwort nötig.* No `WIFI:` QR code: the guest
      is on this very phone.
    - *Und du?* (a session with `eintragen`): the form of *Kontaktdaten
      eintragen lassen*, as its own page has it, posting to this page
      (`/t/<token>`, the same checks, limits and review for the sharer,
      for the sharer's own Handy-Kontakte; one link per session, made on
      the first such PUT; something to fix shows the form again, still
      posting here; a POST from another site, to a session without the
      form or a second time keeps nothing). Above it
      *Aus deinen Kontakten wählen* (shown only where the browser has the
      Contact Picker, `navigator.contacts.select`, Android's Chrome:
      name, number, e-mail, address of the contact the guest picks) and
      *Visitenkarte (.vcf) wählen* (a file input for iPhones: `N`/`FN`,
      the first `TEL`, `EMAIL` and `ADR`, `BDAY`, `ORG`); either fills the
      empty form and says *Übernommen – schau kurz drüber, dann „Angaben
      senden“.*, a file without a vCard *In der Datei steht keine
      Visitenkarte.* Nothing is sent before *Angaben senden*.
    - The finale (owner 2026-11-28: „hört es irgendwie auf … flüssiger mit
      klarer Ansage“): kept, the page goes to `/t/<token>#fertig` (303, so a
      reload sends nothing twice) and from then on says *Fertig! <Vorname>
      hat deine Daten.* with a check that pops and draws itself (inline
      SVG and CSS, the shared look's `--ok` tokens; still under reduced
      motion), and the card below. At
      `#fertig` the script downloads the card at once, once (the fragment
      is dropped), as the browser's own *Datei speichern* — iOS and Android
      both offer a `.vcf` to the contacts; its button is the way to do it
      again. It stays the finale whatever the sharer switches, until the
      session ends.
    The page follows the app live: `/t/<token>/live` is a Server-Sent
    Events stream (`retry: 5000`, a comment every 25 s, its own read and
    write deadlines past the listener's 20 s); each event is one JSON
    object `{"titel","warten","karte","wlan","du","du_h","vorbei"}` (each
    part's HTML, "" none), sent at once, on every change and at the
    session's end, after which the stream closes. The inline script
    replaces the parts in place; the form only by reloading the page when
    its hash `du_h` changed, so nothing the guest typed is replaced under
    them. Without EventSource the waiting page reloads every 10 s;
    reloading always shows the same. Ended: *<Vorname> hat das Teilen
    beendet.* (*Was geteilt war, ist hier nicht mehr zu sehen. …*); over:
    *Das Teilen ist abgelaufen.* (*<Vorname> hat 30 Minuten lang geteilt,
    die Zeit ist um. …*); both for two hours, then a token never made, an
    unknown one and one long gone get the one page for every link that is
    none. At the foot one card: *Geteilt mit Homes – das Zuhause der
    ganzen Familie, auf eurer eigenen Box statt in fremden Clouds. Mehr
    erfahren →*, linking to the box's teaser (`https://<HOMES_TEASER_HOST>/`,
    reachable from outside, its form only at home), or to
    https://github.com/mdopp/homes on a box without one.
  - *Die Box*, the teaser on the domain itself (owner 2026-11-08: a
    visitor without an account sees what the box is; `www.<domain>` stays
    behind Authelia). The same public listener and address as the contact
    links (owner 2026-12-29, one address less): `/t/…` and a path with a
    link's form are links, all else the teaser's (`HOMES_TEASER_HOST`,
    `pages.Teaser`; unset: no teaser and no Host check; any Host but it
    and `HOMES_KONTAKT_URL`'s is 404): `GET /` the page
    (`internal/pages/teaser.html`, a file of its own so a word is changed
    without code; no script, inline SVG, nothing fetched from elsewhere,
    not even a font (owner 2026-11-12); wrapped by Homes, *Anmelden* to
    `HOMES_PUBLIC_URL`; in pictures more than words (owner 2026-11-12):
    *Was die Box kann* as pictograms with a few words, who reaches what
    from outside, *Was die Box von euch annimmt* (owner 2026-11-13: what
    the family gives the box, in pictures) as one row per way in — what
    comes in, what it becomes, and who sees it as a badge (*nur du*, *die
    Familie*, *nur in deinem Archiv*), each as laib's docs/DATA.md says
    it, the details under *Genauer* — and *Welche Daten wir annehmen* as
    the badge *Keine Cookies, nichts von fremden Servern* and one row per
    public entry, its full sentences under a native *Genauer*; may be
    indexed),
    `GET /robots.txt` allows it and not `/zugang`. *Zugang anfragen* only
    from the house's own network (owner 2026-11-12, after spam): the
    client address Caddy saw (`clientIP`, X-Forwarded-For's last entry,
    which Caddy sets and never takes from a client) private (`fc00::/7`
    too), loopback or link-local; the box's public address counts as
    outside, at home too. Outside the section is one sentence (*Zugang
    fragst du bei uns persönlich an, oder auf dieser Seite, wenn du bei
    uns zuhause bist.*) and `POST /zugang` answers it with 403, nothing
    kept or told. At home `POST /zugang` takes the request (`name` ≤ 80,
    `kontakt` ≤ 120, `nachricht` ≤ 300, the hidden `website` a bot fills:
    thanked and dropped; same-origin only, else 403; a wrong field said
    before the button with the words kept, 422), everything else 404.
    Accepted: one per address an hour, twenty a day for all, else 429 and
    *Gerade geht es nicht, versuch es später noch einmal.* in the form.
    A request is kept in `HOMES_DATA/zugang.json` (`internal/zugang`:
    time, name, contact, message and a salted SHA-256 of the address,
    never the address; the file is the throttle's memory too), told to
    `HOMES_TEASER_PERSON` (box.yml `notify.person`) through Laib's `tell`
    as *Zugangsanfrage von <Name> (<Kontakt>): <Nachricht>*, and the form
    gives way to *Danke, deine Anfrage ist angekommen.* Admins see the
    open ones on *Für dich* (the badge's count) and on `GET /zugang`
    (*Zugangsanfragen*: name, contact, time, message, *Erledigt* and
    *Ablehnen*; `POST id tun=erledigt` ticks one off, `tun=ablehnen`
    (owner 2026-11-28, after spam) does the same for every open request
    from that sender, drops their words from the file and remembers the
    sender in `zugang.json` with when and by whom; each comes back to
    `/zugang?getan=…` with what it did said on top, in place
    (homesScript)). A sender is remembered normalised (`zugang.Normal`):
    trimmed, lower case; an e-mail without a `+tag` in its local part, at
    `gmail.com`/`googlemail.com` (one mailbox) without its dots as well; a
    phone number its digits, a leading `+` kept. A new request from a
    refused sender is answered exactly as any other (the thanks, the same
    throttle: it leaves a trace of time and address hash, nothing else),
    and is not kept, not told, not a task; the log says
    `dropped a request: abgelehnter Absender (<8 hex of a salted hash>)`,
    never the address. At the bottom *Abgelehnt: N* (a closed fold, only
    while someone is refused) lists each sender with when and by whom and
    *Wieder zulassen* (`POST tun=zulassen kontakt`; the fold stays open).
    A POST from a person without `admins` is 403 (*Zugangsanfragen
    beantworten nur Admins.*), a GET goes to Start. Nothing is ever sent
    to the requester. Never a registration: a login is made at the box.
  - *Dieselbe Person?* (on the contact of either person, see above; what
    belongs to no contact at `/kontakte/dieselbe`; the key's owner only;
    there one question at a time under one heading, owner 2026-11-11:
    „Frage 2 von 6 · Nächste Frage · Alle zeigen“, `?ab=<n>` the one
    shown and where an answer comes back to, `?alle=1` all at once):
    pairs of a named person and an unnamed face Immich holds close (two
    named persons never: the owner told them apart, 2026-11-09). The
    hourly run asks, for at most 40 named persons
    not asked for a day, `GET /api/people?closestPersonId=<id>` (Immich
    gives an order, no distance, and puts favourites first: they are read
    past and never offered) and keeps the 3 closest unnamed ones, their
    small faces and photo counts; the page never asks Immich. The closest
    first, skipped ones last. Each pair shows both faces, the name or
    *ohne Namen*, the photo counts, a quiet *Kontakt* under a named face
    whose person a contact has (its page, to correct it there), and *Ja,
    dieselbe Person* (POST: the face merged into the named person), *Nein* (kept in
    `immich-gesichter.json`, `nein`: the pair never comes back) and
    *Überspringen* (last). Only a pair on offer is merged; a pair gone,
    Immich not answering or a missing `person.merge` is said where it was asked.
    A pair is offered only when both faces are kept as JPEGs (Immich
    answers 404 for a person whose face it has no thumbnail of, and a
    closest face is fetched at most 80 a run) and neither person is in no
    photo; until then it waits (owner 2026-11-07). Each face links to its
    person's page in Immich (`/people/<id>`, a new tab), and under it stand
    one grey line each: *Orte* (the three most frequent places of its
    newest 100 photos, the city else the country, and the span of years)
    and *Auch dabei* (the three named persons most often in the same
    photos), read with `POST /api/search/metadata` (`personIds`,
    `withExif`, `withPeople`) once after Homes starts, then daily, kept as
    `umfeld`. In the same daily run each pair's person gets up to three
    small faces from other photos (owner 2026-11-11): of its newest 100
    photos, the 8 with the fewest people (the faces kept first, while their
    photo is among them), its box from `GET /api/faces?id=<photo>`
    (`face.read`) at least a twentieth of the photo's width, cut as a
    square half again the face's size from the photo's preview (`GET
    /api/assets/<id>/thumbnail?size=preview`, `asset.view`), at most
    160 px, kept in `umfeld` (`ausschnitte`). A face that says little —
    mean brightness under 40 of 255, or brightness varying by less than 12
    (a shadow, one colour) — is not kept; Immich's own face that says as
    little is replaced by the first cut one, shown big. The small faces
    (44 px) stand under the big one, each opening its whole photo in
    Immich (`/photos/<id>`, a new tab). Not caught: a crop of the wrong
    thing, a blurred or turned-away face. While any pair or question is
    open, the key's owner has one
    task, „N Personen in Immich prüfen“, on Für dich, Mehr and in
    the app (`/napi/einrichtung`, `immich-pruefen`), gone by itself once
    none is.
  - *Wer ist das?* (owner 2026-11-09; on `/kontakte/dieselbe` above the
    pairs, the key's owner only): at most five unnamed faces to name. The
    hourly run keeps the first 15 unnamed persons in Immich's order (the
    most faces first, „Kenne ich nicht“ left out) with their faces
    (`ohne`), counts their photos and reads their places and company with
    the pairs'. Ranked by photos, then by photos beside a named person,
    then by places of more than one photo. Each shows its face, photos,
    *Orte*, *Auch dabei*, a name field, *Speichern* (`PUT
    /api/people/<id>`, `person.update`; a person of that name already is
    merged into it by the next run) and *Kenne ich nicht* (kept,
    `unbekannt`: never offered again; Homes keeps it, Immich is not
    told) and *Kein Mensch* (owner 2026-11-14: a toy's face; hidden in
    Immich, `PUT /api/people/<id>` with `isHidden` alone, as Immich's own
    „ausblenden“: Immich leaves it out of its people, faces and photos
    stay; kept as `versteckt`, so never offered again; „Ausgeblendet.“
    with *Rückgängig* beside it, `antwort=zurueck`, which shows it in
    Immich again and asks again). Not counted in the task: unnamed
    faces never run out. After a pair's *Nein* (owner 2026-11-11: „bei Nein
    gleich den richtigen Namen“) the answer's page (`/kontakte/dieselbe` or
    the contact's) opens with *Wer ist das dann?*: the pair's unnamed face
    as the same card, posted the same way (`wer`, `name`, `antwort`), with
    the same suggestions; it stays while a name is refused, and is offered
    only for a face of a kept *Nein*, unnamed and not „Kenne ich nicht“
    (`gesichter.Dann`). Typing the named side's own name (`namen.Plain`)
    merges the two after all (`person.merge`), drops the *Nein* and says
    *also doch dieselbe Person*.
  - *Kontaktfotos helfen Immich* (owner 2026-11-11, homes#352; the owner
    accepted that faces of people outside the family then live in
    Immich): the hourly run puts the JPEG `PHOTO` of each Haushalts-Kontakt
    (Homes' own address books only: never a person's Handy-Kontakte or
    archive; firms and a face Homes wrote onto a card aside) into Immich
    once by its hash (`homes-kontaktfoto-<hash>.jpg`, `POST /api/assets`
    with `visibility: archive`, so it is never in the timeline), at most
    ten a run, into one album Homes keeps, *Homes · Kontaktfotos*
    (`POST /api/albums`, `PUT /api/albums/<id>/assets`; made again when
    deleted in Immich). A changed photo replaces its upload; a photo on no
    card any more is deleted (`DELETE /api/assets`, `force`); one deleted in
    Immich is not put there again. Immich's own face detection runs on it,
    and Homes runs no ML. When Immich puts the one face of such a photo
    into an unnamed person (`GET /api/faces`), *Wer ist das?* offers that
    person first, even in fewer than five photos, with „Sieht aus wie
    <Name> aus deinen Kontakten“ and the tap *Ja, das ist <Name>*, which
    names it the way *Speichern* does. A person the photos of two names
    point at gets no suggestion. Nothing is named without the tap. Homes'
    uploads (`homes-kontakt…`) are left out of every search of the family's
    photos (*Orte*, *Auch dabei*, the small faces) and out
    of the photo counts. The key needs `album.create`, `album.read` and
    `albumAsset.create`, as well as `asset.upload`, `face.read` and
    `asset.delete`.
  - *Dein Netzwerk im Archiv ›* (owner 2026-11-11, ADR 0002): who stands
    close to whom lives in the person's archive, not in Homes. Kontakte
    and each contact's page carry this one link to the archive's
    workplace (`<archiv>/tresor?tab=nahe`, *Steht nahe*) for whom has an
    archive; the archive asks for the vault when it is closed. Homes no
    longer reads the photos for it (the page `/kontakte/netz`, *Steht
    nahe* on a contact and `immich-netz-verborgen.json` are gone).
  - *Beziehungen* on a contact's page (owner 2026-11-09; the Immich key's
    owner only): the contact's relations as the phone books say them, one
    line each (the other, the word). They are only shown (owner
    2026-11-29, decision 6: one place to change) until Homes' relation
    sheet lands (ADR 0005 §2: stated facts are changed in Homes, never in
    the archive; there is no link into the archive for them); a change
    posted from an older page changes nothing and says so. Homes' own answers (`immich-netz-antworten.json`) are no
    longer read; what they wrote stays in the cards. After the hourly run,
    at most once a day, `internal/netz` reads the phone books (the
    household's and the owner's Handy-Kontakte, firm cards aside) for the
    relations a phone wrote (`RELATED` with its `X-HOMES-LABEL` before its
    `TYPE`, iOS's `X-ABRELATEDNAMES` with its `X-ABLabel`, Android's
    `X-ANDROID-CUSTOM` relation; by UID or name) into `immich-netz.json`; a
    contact is its Immich person's node (`zuordnung`), a named Immich
    person without a contact a node of its own. The relation questions
    („Wie steht X zu Y?“) live in the person's archive (archiv#27 step 2).
  - *Wem gehört dieser Scan?* (`/dokumente/zuordnen`, admins only; laib
    docs/DATA.md gap 6): what Dokumente's sorting could not give to a
    person or the household stays Dokumente's in Paperless, seen by no one
    in the family. Dokumente posts the list server to server to Homes' own
    port (`POST /intern/zuordnen`, `Authorization: Bearer
    <HOMES_HAUSHALT_TOKEN>`, refused through Caddy; `{"offen": [{"id",
    "zeichen", "absender", "datum", "seiten", "seit"}], "personen":
    [{"login", "name"}]}`), kept in `HOMES_DATA/zuordnen.json`; the answer
    is `{"antworten": [{"id", "zeichen", "an"}]}`, `an` a login or
    `haushalt`, only for a scan still posted with the same `zeichen`
    (Dokumente's mark of what is shown, so an answer counts only for what
    the admin saw). The page shows the sender, the date, the pages and when
    it came, a button per person and *Haushalt*; an answer says *Gemerkt*,
    the scan then *Geht an …, sobald Dokumente das nächste Mal läuft*.
    While any is unanswered, it is a question on the admins' *Deine
    Aufgaben*, and Dokumente's head has *Scans zuordnen (n)* for them
    (homes#362).
  - *Antworten nach Homes übernehmen* (homes ADR 0005 §6, owner
    2026-11-29 decision 5): the archive's one-time move, the same packet
    on the same route with `ziel: "familie"` and `personen` (`{name,
    haushalt?, handy?, hand?, tot?}`); an end may be `hand`, a person she
    made by hand in her archive. Homes writes it into her book *Familie*
    with the relation sheet's writer (`familie.Umzug`): a hand person as a
    familie card whose UID is made from her archive's id, „verstorben“ as
    `DEATHDATE:unbekannt`, each relation not stated yet (two household
    cards → both; else both familie cards and, for a phone card, her
    phone). As often as it comes, each part is written once; the answer is
    `{"ok": true, "neu": n}`. Her own words do not move; without the
    familie module the answer is 501.
  - *Ins Adressbuch übernehmen* (archiv#27 step 2, ADR 0002;
    `POST /intern/uebernahme`, `internal/uebernahme`): no page. A tap on an
    answer in the person's own open archive is their consent (owner
    2026-11-10); the archive posts the line server to server, on Homes' own
    port from the box (`http://host.containers.internal:8650`, laib's archiv
    template `ARCHIV_HOMES_INTERN`), form fields `d`, `s`: HMAC-SHA256 with
    the `HOMES_ARCHIV_SECRET_<PERSON>` of the person `d` names, over
    `archiv-uebernahme-3.` + `d` (`archiv-uebernahme-2.` still taken);
    `am` within two minutes and not before Homes started, each `nonce`
    once, `weg` takes the lines back (the archive's *Rückgängig*). A line
    is `{x, y, art, ex?, stief?, halb?, auch?, label?}` (version 3, owner
    2026-11-29, „Beziehungen, die alles sagen können“): `x` is `art` of
    `y`; `art` one of `netz.Arten` (version 3 adds `pate`, `patenkind`;
    a former partner is `partner` with `ex`), `ex` only for a partner or a
    tie by marriage, `stief` for a parent, child or sibling, `halb` for a
    sibling, `auch` the pair's further roles (decision 1). Both ends with
    a household card → both cards get `RELATED;TYPE=<rfc>;X-HOMES-LABEL="<Homes' word>"`
    with the other's `urn:uuid:` and the roles seen from it (`Ex-Partner/in`:
    `x-ex-partner`, a former in-law `acquaintance`; `Onkel/Tante`, `Cousin/e`, `Pate/Patin`: `kin`;
    several roles joined by „ · “; decision 11); else each end that is the
    person's phone contact gets the relation by name through
    `/napi/kontakte/korrekturen`, with `nachher_label` where Android has no
    type of its own; a household card never gets a name. `art` `andere`
    with `label` (one line, at most 80 characters, no markup) is the
    person's own words: her free text, or `x`'s relation to her derived
    over others (decision 9, „Partner/in von Thomas (Cousin/e)“). It goes
    only to her phone, the same words on each end's phone card, and never
    into the household book, whatever the line carries (decision 2). Every
    type reads back as a German word. Answers JSON `{"ok", "grund"}`: 200 written, 401 not a valid
    packet of that person's archive or out of time, 409 already taken, 403
    anything that came through the public route (`X-Homes-Proxy`,
    `X-Forwarded-*`, `Remote-User`), 502 the book did not take it.
  - *Fürs Telefonbuch* (owner 2026-11-29, laib docs/DATA.md flow 32;
    `POST /intern/telefonbuch`, `internal/uebernahme/telefonbuch.go`): no
    page. What the person took in the archive's Telefonbuch tab for their
    own phone contacts, posted the same way as *Ins Adressbuch übernehmen*
    (Homes' own port, form fields `d`, `s`; HMAC-SHA256 with that person's
    `HOMES_ARCHIV_SECRET_<PERSON>` over `archiv-telefonbuch-1.` + `d`, `am`
    within two minutes and not before Homes started, each `nonce` of at
    least 16 characters once, the body at most 64 KiB). `d` is
    `{"person", "am", "nonce", "zeilen": [{"uid", "name", "art", "vorher",
    "nachher"}]}`, at most 200 lines: `art` `gruppe` (`vorher` "" adds
    `nachher`, `nachher` "" takes `vorher` away), `ueber` or `zusatz`
    (before → after), `uid` a card of that person's own `handy-kontakte`,
    `name` the archive's word only. Each line is judged against that
    person's own cards: `weg` (no such card of theirs: another person's or
    a household card's UID), `ungueltig` (an unknown kind, a group the
    group form refuses or both or neither side set, a Zusatz not of its
    form, an Über naming none of the person's other contacts, a line break
    or markup), `wartet` (a change of that kind, for a group that group,
    waits for the phone), `schon` (the card has it), `geaendert` (`vorher`
    is not the card's), else `angenommen`: one decided correction per card
    for that person's phones (as the contact page's own Speichern, the
    live `korrektur` frame to their devices); Homes writes no book for it.
    *Rückgängig* is the line with `vorher` and `nachher` swapped: the
    reverse of a change Homes sent for that card (waiting, or written by
    the phone) is `angenommen` without the card's check, so the phone
    undoes it after the first (owner 2026-11-29); of one the phone could
    not write it is `schon`. Answers JSON: 200 `{"ok": true, "zeilen":
    [{"uid", "art", "stand"}]}` in the packet's order (`fehler`: not kept,
    try again); else `{"ok": false, "grund"}` with 403 the public route,
    405 not POST, 401 not a valid packet of that person's archive (another
    prefix, out of time, no line), 413 over 200 lines, 409 already taken or
    made before Homes started, 502 the book could not be read.
  - *Automatisch zurück* (owner 2026-11-09): a person renamed in Immich
    renames its Haushalts-Kontakt (N and FN, written as an accepted
    correction is). `zuordnung` notes both names as last seen or written
    (`name`, `immich`), so neither side is written back; both renamed
    since: the later wins, Immich's `updatedAt` against the card's `REV`.
    The owner's own Handy-Kontakte are the phone's mirror: Homes asks the
    phone through the app's corrections instead (see `/napi/kontakte/korrekturen`),
    and a person newly named in Immich that no contact has becomes a new
    contact there.
  - *Ist das …?* (owner 2026-11-06: a contact's picture is a suggestion,
    never an answer; on the contact's page, before the pairs): the hourly run
    uploads, at most 10 a run, the picture (vCard PHOTO, a JPEG) of each of
    the key owner's own Handy-Kontakte whose person has no face, archived
    (`POST /api/assets`, `visibility=archive`: out of the timeline, its
    face still found; *hidden* skips the face detection, *locked* needs
    the PIN), the same bytes once (Immich's *duplicate* is someone's photo
    and never touched). The next runs read its faces (`GET
    /api/faces?id=`): Immich gives the face of an archived photo to a
    person close enough on its own, never starts one for it. That person
    is the question, beside the picture (the picture links to Homes' upload
    in Immich, `/photos/<asset>`, the person to its page; asked only when
    both pictures are kept as JPEGs): *Ja, das ist …* (POST
    `kontakt`, `b`, `antwort=ja`: the contact's person is merged into it,
    `POST /api/people/merge`, that person first; the contact's line
    follows), *Nein* (Homes' upload is deleted, `DELETE /api/assets` with
    `force`, as Immich has no way to take one face from a person; that
    person is never asked again for the contact) and *Kein Foto von …*
    (deleted; that picture is never uploaded again). Without a question
    Homes deletes its upload when Immich found no face in a day (a
    drawing), more than one (a group), or put it in a hidden or a refused
    person, and when the contact's person got a face meanwhile, the
    contact or its picture went; a face without a person waits. Kept in
    `immich-gesichter.json`, `kontaktbilder`. Nothing is merged or named
    without the Ja.
  - *Deine Kalender* (`/kalender/verwalten`, haus#66), linked from
    Kalender: every calendar with where it comes from (*aus Google, nur
    lesen · verbunden seit … · zuletzt abgeglichen vor 5 min*, laib's
    problem when there is one), a colour and *Ausblenden* (the person's own
    view, `ansicht.json` in Homes' data folder; Radicale and the phones are
    untouched), *Trennen* for a subscription, *Löschen* for a calendar
    Homes made, and *Adresse fürs Telefon* (the CalDAV address from
    `HOMES_RADICALE_PUBLIC_URL`, with the DAVx⁵/iPhone sentence; the same
    for the address book). *Kalender hinzufügen* has three ways: *Google-
    Kalender verbinden* (Google's *Geheime Adresse im iCal-Format*, handed
    to laib once as `laib_calendar`'s stdin and never shown again),
    *Öffentlichen Kalender abonnieren* (Feiertage or Schulferien of a
    Bundesland from openholidaysapi.org, or any ICS address), *Neuen
    Kalender anlegen* (`haus/familie-<name>` für die Familie,
    `<person>/privat-<name>` nur für mich). *In Radicale öffnen* is the
    page's *Weiter in <App>*. How often a connected calendar is mirrored
    (haus#96, laib#619): *Wie oft abgleichen?* when it is added (alle 15
    Minuten · täglich · wöchentlich · monatlich; Google suggests every run,
    a public calendar monthly), said in its row, and *Abstand ändern* there
    (`laib_calendar every`, the address untouched).
  - A note's head (haus#116): front matter `art` (notiz, rezept, album,
    reise, liste), `tags` (lower case, words joined by `-`) and `quelle`;
    every other line of an older head is kept. *Notizen* filters by tag
    (`?tag=…`, several combine, each a pill with its count), lists kind
    and tags at each note; *Neue Notiz* and *Bearbeiten* set them in fields
    (offered tags to tick, others typed), the note's page shows them with
    links. The assistant: `notiz_anlegen` takes `art` and `tags`, `notizen_mit_tag`
    lists by tag or says which tags there are, `notizen_suchen` names them.
  - *Aus Link merken* (haus#117, `internal/merken`): a link — on Notizen
    (`POST /notizen/merken`: `link`, `hinweis`) or sent to the assistant
    (`notiz_aus_link`) — becomes a note. Homes fetches the page itself, only
    public addresses (no home network by address or name, every redirect
    checked), 3 MB, 20 s. The page's JSON-LD makes a recipe (portions,
    time, ingredients, steps), an album (band, album, year, rating, the
    review), a trip (place, provider, price); else the house model's core
    and tags (`judge.Summarize`), else the page's description. Kind, tags
    (the hint's #words too) and `quelle` in the head; the link and the
    page's text at the end. A link kept once opens its note again; a page
    that answers but cannot be read keeps link and title, said so.
  - *Rezepte* (`GET /rezepte`, module `notizen`, owner 2026-11-27;
    Einkauf's second tab since 2026-12-23, linked from Notizen only without
    the list): the household's recipe notes
    (art `rezept`), the newest first, each to its note's page; a search
    (`?q=`, the notes' own word search, recipes only); *Für den Einkauf
    auswählen* into Einkauf's recipe choice (`/einkauf/rezepte`, with
    Einkauf). None yet: *Noch kein Rezept. Teile eine Rezeptseite mit der
    Homes-App oder schick den Link an <Assistent>.* The recipes are the
    household's, the same for everyone. A recipe shared with the app
    answers `POST /napi/merken` with `"art":"rezept"` and `"notiz"` its
    page, the first time and again.
  - *Notizen* says where notes come from (the house's „Merk dir …“, Neue
    Notiz, a file in `notes` on the share) and lets a person write them
    (owner, 2026-10-24): *Neue Notiz* (`POST /notizen`: `titel`, `text`;
    `notes.Dir.Create`, never overwriting) and, on a note's page,
    *Bearbeiten* (`?bearbeiten=1`: the whole file in a field;
    `POST /notizen/<name>`: `text`, `stand` = the file's time as read).
    A note changed since is not overwritten (409): what is saved now and
    the person's own text are both on the page. Only from Homes' own page,
    who wrote what in the log; a note longer than a page shows is read-only
    here. Then a search field (`GET /notizen?q=…`, the memory library
    below: 20 hits, by meaning) and the ten newest notes. When the library
    answers but no note is close to the question, the page says *Keine
    Notiz passt wirklich zu deiner Frage.* and shows what the words find
    under *Notizen mit Wörtern aus deiner Frage* (nothing more when they
    find nothing). When the library is not set, does not answer, or is
    still indexing, the field searches
    by words (the notes search above, its caps) and says so in one line
    above the hits: *Die Suche nach Bedeutung geht gerade nicht; gesucht
    wird nur nach den Wörtern.* By words, a sentence needs only one of its
    meaningful words (common and short words left out), the notes with
    more of them first; nothing found says *Nichts gefunden. Versuch es
    mit einem anderen Wort, das in der Notiz stehen könnte.*, without an
    example word (every word of the query has just failed). A hit's lines
    are plain text: a table row as each value after its column's header
    (`Datum 31.12.2024 · Strom 41.230`; a column without one, the value
    alone), no header row, pipes, list dashes or heading hashes, here and
    in the Haushalt's answers. With the documents in the library (below)
    the field says *Notizen und Dokumente durchsuchen* and finds both: the
    notes under *Notizen zu „…“*, the documents under *Dokumente zu „…“*,
    each with its date, sender and the passage that matched, leading to
    its page `/dokumente/<id>` (only with Paperless's public address); a
    search only documents answer shows no empty notes card. Nothing close
    is then *Keine Notiz und kein Dokument passt wirklich zu deiner
    Frage.* Paperless not answering is one line, *Die Dokumente antworten
    gerade nicht.*, and the notes are found as ever. `/notizen/<file>` (the
    note's file name, e.g. `einkaufsliste.md`; a slug or title works too)
    shows the note as text: paragraphs and line breaks, no Markdown
    rendering, never markup from the file. Outside the folder, hidden or
    missing is a 404. A folder that cannot be read: *Die Notizen lassen
    sich gerade nicht lesen.*, for the list, a search and a note alike.
  - *Dokumente* (`/dokumente`, a tile on Start; haus#68): the ways into
    Paperless, each only when its config is set. *Per E-Mail ablegen*, a
    `mailto:` to `HOMES_DOCUMENTS_MAIL` (one plain address, else no button)
    with the hint that the attachments are filed and the subject becomes
    the title (Paperless fetches that mailbox itself, laib#521); before it
    the viewer's own address `<login>+doc@<that address's domain>`
    (laib's paperless template makes a rule per person: what arrives there
    is theirs). *Dokument ablegen*, a file or the phone's camera and an
    optional title, stored into `HOMES_UPLOAD_DIR/von-<login>/` (the
    signed-in person's; Paperless makes the folder a tag and Dokumente
    gives the document to them, laib docs/DATA.md gap 6) exactly as the
    app's `/napi/upload` (same
    types, caps, all-or-nothing staging; `napi.Uploads`), then back to the
    page with *Liegt in Paperless* or the reason in words. *In Paperless
    öffnen* to `HOMES_PAPERLESS_PUBLIC_URL` (*Weiter in*); with
    `HOMES_PAPERLESS_LAN_ONLY=true` the line says *Nur zu Hause im WLAN.*,
    and from outside the house (the client address Caddy forwards is not
    private) a sentence replaces the dead link. Last, one line on what
    happens: OCR, then found under Notizen and by the Bote. None set: the
    page says so. `/dokumente/` without an id leads here.
    *Finden* comes first (owner 2026-11-06), with Paperless's API: one
    search field, the shortcuts *Versicherungen* and *Garantie läuft
    noch*, a tile per Bereich tag with its count, a chip per document type
    and per option of the field *Person*, each a list at `/dokumente/suche`
    (`?q=`, `?bereich=`, `?typ=`, `?person=`, `?nur=versicherungen|garantie`;
    `&teil=1` is the list alone, which the field fetches while typing).
    The words are searched three ways at once and merged
    (`paperless.Finde`): `custom_field_query` with `icontains` on
    Rechnungs-, Vertrags-, Versicherungs-, Kundennummer, Produkte and
    Anbieter; every document with one of those numbers compared without
    spaces and dashes (a typed number with digits); the sender's name; and
    Paperless 3's `text` search over title and OCR text. A row says date,
    sender, type and its key field and opens the document in Paperless
    (`/dokumente/<id>`); answers are kept a minute.
    *Scannen* (haus#76, laib#568) reads Laib's `laib_scan status` (the scan
    service's status file) and says its state in a word: *Bereit*, *Scannt*
    with the page, *Nach Blatt n abgebrochen* with where the rest goes in,
    *Trennt die Dokumente*, *Legt die Dokumente ab*, *Fertig*, or the
    service's own sentence after an error; a stack running or waiting puts
    the section first, and while it moves on by itself the page reloads
    every 5 s. *Stapel scannen* only with a SANE scanner (`scanner: true`)
    and nothing running; after a jam *Weiter*, *Abschließen*, *Verwerfen*.
    Each button is `POST /scannen`, one `laib_scan` order for the person who
    pressed it (#35's rule), then back; a `GET /scannen` (a link to it) leads
    to `/dokumente#scannen`, and while the section is not on top a
    *Scannen* button at the page's head jumps there (homes#362). Below, the inbox folder for a
    scanner that scans to the network drive
    (`\\<HOMES_SAMBA_HOST>\data\scan-eingang`) and the last five stacks,
    each one folded line (haus#197: when, who, „nur für“ whom, pages, how
    many documents or what came of it; the newest open, what a viewer opens
    or closes kept in their browser). Opened, its documents as Paperless has
    them now by the custom field `Stapel` = the stack id (Dokumente writes
    it, mdopp/dokumente#15; laib#909 makes the field): each a link to the
    document, and *Den ganzen Stapel in Paperless öffnen* as Paperless's own
    list filtered to it; a document deleted there is gone, a split one shows
    its pieces. The scan's status names no document (every agent of the box
    reads it), only ids and doubts: a stack Paperless is still reading says
    how many there are and *Paperless liest sie gerade ein*; one whose
    documents all had an id and of which Homes sees none says *Nichts für
    den Haushalt in Paperless*. The person who scanned it is told more
    (`scannen_meine.go`): Dokumente's `liste` for them gives each document
    with the link of its „Scan fertig“, or why they do not open it (not
    sorted yet, another person's). A „nur für mich“
    stack (ADR 0002) is shown only to its person (admins included, others
    do not see it): its documents only as far as Homes' key sees them
    (shared later), never Dokumente's titles; none seen reads *Nur für
    dich: n Dokumente* with *In Paperless öffnen*, Paperless's list
    filtered to the stack, which shows the person their own. A `start` or
    `weiter` the scan refused (its status `auftrag.angenommen: false`,
    mdopp/dokumente#16) shows the scan's reason where *Startet …* was, at
    once, the button back. *Trennblätter* (haus#161): one line on what they do,
    a number field (5, 1–50) and *Trennblätter drucken*, which opens
    `GET /scannen/trennblatt?anzahl=n` — that many A4 sheets, one per page
    (`@page` A4, a page break after each), each with a Code 128 barcode
    reading exactly `PATCH T` (code set B with its checksum, drawn by
    `internal/code128` as inline SVG: 1.2 mm a module, 13.4 cm plus a 12 mm
    quiet zone each side, 3 cm tall), *PATCH T* under it and *Trennblatt –
    zwischen zwei Dokumente legen. Wiederverwendbar.*; *Drucken* and
    *Zurück* above them, not printed; nothing loaded from elsewhere. Laib's
    scan service (laib#814) and Paperless-ngx split a stack at that sheet.
    A number outside 1–50 is the nearest end, and more than 50 says so.
    With `HOMES_DOKUMENTE_URL` set and the scan service saying it takes it
    (status `kann: ["wie"]`), *Was liegt im Einzug?* asks *Mehrere Dokumente*
    (the default) or *Alles ein Dokument* with an optional title; the last
    choice stays in the person's browser. *Alles ein Dokument* goes to
    Dokumente itself (`POST /stapel`, `internal/stapel`, the Haushalt
    bearer; at home only, as every scan), the other through Laib as before.
    A box without the service shows the family no section;
    a Laib before v0.20.0, or a policy.yml without `scan` for the homes hand,
    tells an admin so.
    *Scanner einrichten* (haus#77, laib#571), admins only, folded unless no
    scanner is set, a search runs or an order just came back: the last
    check (`pruefung`: *Scanner antwortet*, or the service's reason) with
    *Erneut prüfen* and *Probeseite* (orders `pruefen`, `probe`); *Scanner
    suchen* (`suchen`), and while it runs the page reloads, then each find
    of `suche.funde` with *Diesen einrichten*; *Adresse von Hand*
    (`epson2:net:<ip>`, refused unless laib#571 would take it); and for a
    scanner that scans to a folder what goes into its own menu (the share
    `\\<HOMES_SAMBA_HOST>\Gemeinsam`, the folder, a Netzlaufwerk account).
    A setup order is followed where it was pressed (haus#80): the button
    says *Sucht …* at once, the redirect carries `?tut=<order>&seit=<unix>`,
    and the page looks again every 2 s until the result the order writes
    (`suche.at`, `pruefung.at`) is as new as the order — then shows it at
    the button (nothing found: the sentence and the field by hand, focused;
    Laib's `einzelheiten`, the raw error, folded under *Einzelheiten*, haus#88) — or says that no result
    came within 60 s (search), 30 s (check), 2 min (probe).
    Einrichten is `laib_scan einrichten [--geraet]`: one proposal, the
    service with that scanner on a box without it (*Scannen einrichten*),
    its `SCANNER` otherwise; back with a fixed sentence (no device in the
    URL) and the way to the inbox with the proposal's number. Homes decides
    nothing: Laib's dial and the owner do.
  - The item pages (haus#28), what a widget opens on a tap: `/raeume/<entity_id>`
    (a thing: its state in words, since when, its room; a lamp HA can dim
    has its brightness steps, and a colour lamp its colour chips, in sight
    under „Jetzt“, the same posts as its sheet's, owner 2026-12-10; only an entity of
    a card domain, `cards.Domains`, that HA does not hide — a person, a
    tracker, a hidden entity are a 404),
    `/kalender/erinnerung/<uid>` (a reminder: open and due, done, or
    cancelled), `/kontakte/<uid>` (a contact: numbers and email addresses to
    tap, the birthday, the postal addresses, and its fixed links as
    quiet buttons, each only where its backend is on the box: owner
    2026-11-05), `/kontakte/<uid>/dokumente` (a 302 to Paperless's document
    list of that contact: `/documents?correspondent__id__in=<id>` when a
    correspondent has its name or organisation, asked with
    `HOMES_PAPERLESS_TOKEN`; else `/documents?query=<name>`; away from home
    with `HOMES_PAPERLESS_LAN_ONLY`, the Dokumente page's line instead),
    `/kontakte/<uid>/nachrichten` (a 302 to the viewer's own message
    archive, `https://archiv.<domain>/?workspace=everything&mode=full_text&explore={"schemaVersion":2,"query":…}`,
    msgvault's search for the contact's numbers as `+<country>…` and its
    e-mails, quoted, as alternatives ` | `, at most 8, else its name; a
    viewer without an archive in `HOMES_ARCHIV_INTERN`, or away from home,
    gets one plain line), `/kontakte/<uid>/fotos` (a 302 to Immich,
    `HOMES_IMMICH_PUBLIC_URL`, while the module `fotos` is on: the person
    page `/people/<id>` of the one Immich person named as the contact,
    umlauts and case aside, read with `HOMES_IMMICH_KEY`; else, or without
    the key, Immich's search `/search?query={"query":"<name>"}`; the Immich
    3.3 web app's own addresses, `web/src/lib/route.ts`), `/dokumente/<id>` (a 302 to the document's page in
    Paperless, `HOMES_PAPERLESS_PUBLIC_URL`; without it a 404), and a note's
    `/notizen/<file>`.
    Something not there is a 404 that says so, with the way back. A
    backend that does not answer is a 200 with that page's plain line and
    the way back, never "gibt es nicht" (haus#33): HA's line, or Räume's
    while HA's registry is not read yet; the calendar's; *Die Kontakte
    lassen sich gerade nicht lesen.*; the notes'. A document's page reads
    nothing from Paperless, so Paperless's own page answers for it. Their
    paths are `internal/cards/pages.go`, one place for the routes and the
    rows.
- `GET /box` — the admins' page behind Authelia, linked from Start for
  the `admins` group. Homes itself sends anyone whose `Remote-Groups` lacks
  `admins` from `/box` and everything under it (Geräte included) to
  `/start` with 303, since Authelia here only restricts per host. That
  says who sees the admin page; it is not a verdict on anything, and
  `/napi` and `/pair-device` are untouched. It does not repeat Laib's own
  page (haus#157, owner 2026-10-27) and has two tabs (owner 2026-11-06;
  Aufgaben went to *Für dich*; Auslastung
  went to Laib's own page, laib ADR 0035, owner 2026-12-06),
  which fit a 411 px phone without scrolling sideways:
  *Übersicht* (`/box`), „Was braucht mich?“: on top only what needs the
  admin, red before yellow — the services not green by Laib's names
  (haus#156), the red and yellow findings of the last `laib diag` run,
  read with `laib befunde` (laib#1085: it measures nothing and closes no
  Box-Aufgabe; not info, not a service already listed; *Befunde gemessen
  vor 12 min* next to the guarantees; before the first run a quiet line
  says so; a Laib without `befunde` gives the red lines of `laib status`
  and a quiet line saying the yellow ones are missing), a lock, drift, and *Für dich: …* (the
  badge's count and parts, a link to `/fuer-dich`, whose decisions lead to
  `<laib>/inbox#<n>`, the one approval surface, laib ADR 0012) only when
  anything waits. Nothing of that: one calm line, *Alles in Ordnung.*
  with the last backup and the last change (Rückgängig on Laib's page);
  else that line under the list. Then one link to Laib's own page
  (`<laib>/`): what runs the box — the load with its temperatures, the
  Operator and its skills, the morning report, the journal — is there,
  whole, and only there (laib ADR 0035, owner 2026-12-06; Homes asks Laib
  for none of it); below, the Werkstatt's tickets when set.
  *Haushalt* (`/box/haushalt`): one row each with its state — Personen
  (*1 Einladung offen*), Telefone (*3 Telefone gekoppelt*; the paired
  phones, owner 2026-12-06: „Geräte“ are Home Assistant's), Adresse
  (*Adresse gesetzt*), Module (*21 von 24 Modulen an*), Nutzung (*Homes
  zählt seit …*, where counted) — each opening its page
  (`/box/personen`, `/box/geraete`, `/adresse`, `/box/module`,
  `/box/nutzung`), which keep their content and are not in the tab bar.
  It comes at once
  (haus#81): the frame and each part's place with „lädt …“; its script
  fetches every part at the same time from `GET /box/teil?was=<part>`
  (`stand`, `werkstatt`, `haushalt`, `einladen`, `module`, `genutzt`: JSON,
  `{"box-<part>": HTML}`), each within 10 s, a failed one said in its place.
  `?ganz=1`, where `<noscript>` sends, reads all parts at the same time
  and comes whole. *Person einladen* (`POST /box/einladen`, haus#56) takes
  a Signal number too (haus#87, laib#596), offered only once Laib's
  `person_invite` lists `signal` in its `tools/list` schema (kept 5 min):
  typed freely, sent as E.164 (`+49…`), a wrong one refused; after it,
  that the number waits for the owner's approval, with the proposal.
  After it, and by *Code zeigen* (`tun=code`, `benutzer`) beside whoever has
  no password yet, a QR code `cloud.dopp.homes://setup?server=…&code=…&name=…`
  that pairs that person's first phone without a password (ADR 0011 §6);
  `GET /box/einladen?dabei=<user>&seit=<seconds>` says `{"da": bool}`, asked
  every 3 s while the code stands there.
  *Signal-Nummer nachtragen* on the same card (`tun=signal`: `benutzer`,
  `signal`), once Laib has `person_signal`: one proposal for someone who
  already has an account, said the same way.
  Every page request must
  carry `X-Homes-Proxy: <HOMES_PROXY_SECRET>`, which only Caddy adds; the
  loopback port is shared with every host-network container, so without
  the secret nobody is anybody. The guard that checks it for every route
  of the class person or admin (`internal/pages/proxy.go`, `Bewacht`; the
  classes and every route: `cmd/homes/testdata/routen_klassen.golden`)
  sends anyone but an admin from an admins' page to Start, and refuses every change (any
  method but GET and HEAD) without `Remote-User` or not from Homes' own
  origin (`Sec-Fetch-Site: same-origin`, or, from an older browser, an
  `Origin` of Homes' host; neither header is a 403 too, a neighbour under
  the same domain is another site), and sends `frame-ancestors 'self'`,
  `nosniff` and `Referrer-Policy: same-origin` with every page. A page
  checks none of it itself. A request's body has 30 s to arrive, and one
  more per 32 KB it announces (`Lesefrist`); an upload sets its own.
- `GET /napi/box/home` — `{"gut": bool}` (owner 2026-11-27), from `laib
  status`: whether the app's start screen may say *Deinem Zuhause geht es
  gut.*: Laib's readiness `bereit`, no `problems`, every service green
  (yellow is not well; `laib.Gut`, the page's rule too); false, the neutral
  *Dein Zuhause, klar im Blick.*; Laib silent, 502, neutral as well. The
  old Box screen's keys (`services`, `approvals`, `upgrades`, `operate`, the
  403 verdicts) are gone (owner 2026-11-28): 404 as every path Homes does
  not serve. Homes decides nothing (haus#1).

- Pairing: in the app, enter Homes' address, `https://www.<domain>`. The app opens
  `/pair-device?pruefsumme=<SHA-256 of its fresh secret, base64url>` in a
  Custom Tab, Authelia logs the person in, they confirm, and Homes redirects
  to `cloud.dopp.homes://pair#code=…`, a one-time code good for 10 minutes
  (ADR 0011). The app fetches its token with it: `POST /napi/koppeln`
  `{"code","geheimnis"}` → `{"token","id"}`, without a login; refused:
  `{"fehler"}`, a sentence in the phone's language (410 a code that is
  unknown, used, too old or not this secret's; 429 too many tries; 400; 403 a
  browser). An app that names no `pruefsumme` still gets
  `…://pair#token=homes_device_…&id=…` until the old way ends (ADR 0011 §5).
  `GET /box/geraete` lists the devices, revocable, and can make such a code
  for a QR code the app scans (`cloud.dopp.homes://setup?server=…&code=…`),
  bound to no secret. That URI is QR content, not a link: the app only opens
  `…://pair`.
  Tokens live hashed in `HOMES_DATA/devices.json`; `/napi/whoami` answers for
  them. A phone away for 90 days pairs again (its token lapses), and so does
  one of a person who is in neither `family` nor `admins` any more
  (file-share's `samba-accounts/members`): refused at once with the 401 the
  app answers with „neu koppeln“, forgotten at the second hourly look.
  Without that list nobody counts as gone. `/pair-device` lists the
  viewer's own phones, each with *Entfernen*; *Meine Daten* links there. Only a bearer with `homes_device_` is a device (owner 2026-11-28:
  the old Haus app's `haus_device_` and its `GET /napi/app` are gone; the
  box's one paired phone was paired with Homes, 2026-11-08).

- Homes' address is `HOMES_PUBLIC_URL`, `https://www.<domain>` on the box
  (laib ADR 0031 amendment, owner 2026-11-07); every link Homes makes uses
  it. The old names `homes.<domain>` and `haus.<domain>` are gone, with no
  redirect: a phone paired to either pairs again.

- The person's modules and setup tasks, for the app (owner 2026-11-04;
  the app's launcher and its setup list): `GET /napi/einrichtung` with a
  device token → the device's person's modules that are on (not the
  admins' ones), each with an address to open or its own app:

  For the app's start screen (homes-android#290, owner 2026-11-27), additively:
  a task's `aufgabe` may carry `"dringend": true`; since 2026-12-22 none
  does (orange is what waits for a decision, ADR 0010).
  An entry whose feature is new in this release carries `"neu"`, one short
  line (a table in `internal/einrichten`: `ausloeser` „Tags benennen und
  mit Automationen verbinden“, `rezepte` „Rezepte an einem Ort“). And
  `"bereiche"` is the start screen's areas by key, each
  `{"stand"?, "neu"?}`: `ausloeser` „3 Tags · zuletzt heute 23:14“ (HA's
  tags and the newest run any of them started, ADR 0004 §9), `archiv` the
  person's archive's own line (its plugin's `zeile`, „2 Fragen offen“),
  `dokumente` „3 diese Woche“ / „nichts Neues diese Woche“ (what Paperless
  filed in the last 7 days, of the newest 50), `energie` the web's Energie
  tile's line (*Haus 800 W · heute 5,4 kWh erzeugt*, the house's power
  now and the sun's counter today, else the grid's; none with the energie
  module off), `auftraege` the Werkstatt's for an admin only
  (*2 laufen · 1 wartet auf den Start*, *Gerade nichts in Arbeit*: what
  happens there, never what needs him; `brett.Board.Offen`; none with the
  module off), `rezepte` with `neu` only;
  each read within 2 s and left out when its backend does not answer.

  The household's recipes (owner 2026-11-27) are a row of their own right
  after `notizen` while Notizen is on: `name` `rezepte`, `oeffnen` true,
  `web` Homes' `/rezepte`, `anzahl` how many recipe notes there are and
  `stand` the same in words („12 Rezepte“; both left out when the notes do
  not answer within 2 s). No module: nothing to set up, no `aufgabe`.

  ```json
  {
    "version": 1,
    "offen": 1,
    "module": [
      {"name": "fotos", "titel": "Fotos", "icon": "fotos", "oeffnen": false, "web": "https://photos.example.org",
       "app": {"name": "Immich", "paket": "app.alextran.immich",
               "store": "https://play.google.com/store/apps/details?id=app.alextran.immich"},
       "nur_web": false,
       "aufgabe": {"titel": "Fotos auf dem Handy einrichten", "erledigt": false,
                   "einrichten": "https://homes.example.org/einrichten/fotos"}},
      {"name": "filme", "titel": "Filme und Musik", "icon": "filme", "oeffnen": false, "web": "https://media.example.org",
       "app": {"name": "Jellyfin", "paket": "org.jellyfin.mobile",
               "store": "https://play.google.com/store/apps/details?id=org.jellyfin.mobile"},
       "nur_web": false,
       "aufgabe": {"titel": "Filme und Musik auf dem Handy einrichten", "erledigt": true,
                   "am": "2026-11-04", "wie": "app", "einrichten": "https://homes.example.org/einrichten/filme"}},
      {"name": "einkauf", "titel": "Einkauf", "icon": "einkauf", "oeffnen": false, "web": "https://homes.example.org/einkauf", "nur_web": true},
      {"name": "dokumente", "titel": "Dokumente", "icon": "dokumente", "oeffnen": true, "web": "https://homes.example.org/dokumente", "nur_web": true},
      {"name": "rezepte", "titel": "Rezepte", "icon": "rezepte", "oeffnen": true, "web": "https://homes.example.org/rezepte", "nur_web": true,
       "stand": "12 Rezepte", "anzahl": 12},
      {"name": "immich-pruefen", "titel": "3 Personen in Immich prüfen", "icon": "fotos", "oeffnen": false,
       "web": "https://homes.example.org/kontakte/dieselbe", "nur_web": true,
       "aufgabe": {"titel": "3 Personen in Immich prüfen", "erledigt": false,
                   "einrichten": "https://homes.example.org/kontakte/dieselbe"}}
    ],
    "ziele": {
      "einkauf": "https://homes.example.org/einkauf",
      "zeitleiste": "https://reitti.example.org",
      "scannen": "https://homes.example.org/napi/upload"
    }
  }
  ```

  `name` is the module's key (as in `/napi/kann`), `icon` the app's key
  for its picture (an unknown one gets the app's default). Homes sends the
  module's name as its icon unless the module names its own; the keys the
  app knows are the module names `einkauf`, `dokumente`, `kalender`,
  `musik`, `podcasts`, `filme`, `fotos`, `passwoerter`, `sprechen`,
  `netzlaufwerk`, `geraete`, `kontakte`, `notizen`, `werkstatt`, `nutzung`,
  `gesehen`, `energie`, `konto`, `sicherung`, `standort` (homes-android
  `Bilder`); a new key needs the app's picture first. `oeffnen` (owner
  2026-11-07) is `true` for the modules the app lists under „Öffnen“, in
  the answer's order (today `dokumente`, `musik`, `standort`, each while
  on and with a `web`); it replaces the app's own list, and an app that
  does not read it keeps its list. It is for an app that does not read
  `/napi/kann`'s `bereiche` (below): a module whose area in
  `modul.Katalog` is in the app's overview and a tile on the web's Start. `ziel` and `stand` (owner 2026-11-08:
  „direkter bauen“) are per person and only where Homes has something to
  say: `ziel` is what the app's row opens instead of `web` — for
  `standort`, once the person connected Reitti, Reitti itself
  (`HOMES_REITTI_PUBLIC_URL`), so a tap lands in the timeline, not on the
  page with the token form —, `stand` the one line under the title, the
  same line its tile on Start shows (*Zuletzt aufgezeichnet heute 08:40*,
  *Noch nicht verbunden*; for `musik` *2 Dateien nicht übernommen*, *1
  Datei wird einsortiert*, *Alles einsortiert*). Both absent elsewhere; an
  older app ignores them. The open rows of *Wenn du mal Zeit hast*
  (homes#362: the same list as the page, for the same person) are entries
  of their own, each `nur_web` true, `oeffnen` false, with `web` and
  `aufgabe.einrichten` the row's whole address (https only; a Homes page as
  `https://<Homes>/…`, a key's form on Laib's page, the archive, Laib's
  inbox), `aufgabe.erledigt` false and `aufgabe.warum` its line (added for
  homes#362; an app that does not read it shows its own line). Decisions,
  keys and questions come before the modules, the other tasks (Laib's,
  the network drive's password, Discogs) after them; the app lists the
  open tasks in the answer's order, so it shows the page's order unchanged.
  Their `name`s: `entscheiden`, `zugang`, `schluessel-<NAME>`,
  `immich-rechte`, `immich-pruefen` (the Immich key owner's open
  questions, owner 2026-11-07), `scans`, `antworten`, `archiv-schluessel`, `archiv-fragen`,
  `archiv-aufraeumen`, `netzlaufwerk`, `discogs`, `aufgabe-<id>` (a Laib
  task); `icon` a module's key where one fits, else `box`, `archiv` or
  `aufgabe` (the app's default picture). Each counts in `offen`. The
  admins' rows (decisions, keys, the admins' Laib tasks, the scans) go to
  a person the household's list names an admin: file-share's
  `samba-accounts/admins`, read from LLDAP every five minutes (the app sends
  no groups). On a box without it, who was an admin on a page in the last
  14 days (`HOMES_DATA/admins-gesehen.json`).
  Laib is read as Für dich does (its list kept a minute); Laib away,
  the rows Homes knows itself. `web` is the module's page in Homes where it has one, else its
  service's own address; absent when there is none. `app` is absent and
  `nur_web` true for a module without its own app. `aufgabe` is the
  person's task, only for a module with an app: `erledigt`, since `am`,
  and `wie` (`app`: the phone said it is installed, `hand`: ticked on the
  page, `gesehen`: the service saw a device or app login of theirs);
  `einrichten` is
  the page with the module's steps, for the app to open. `offen` is how
  many of these tasks and rows are open.
  `ziele` are the launcher's shortcuts this box has, each only when its
  module is on: `einkauf` the shopping list's page, `zeitleiste` Reitti
  (`HOMES_REITTI_PUBLIC_URL`), `scannen` the camera capture into Paperless
  (`POST /napi/upload`, the same path the share target uses). Fields are
  only ever added; a change that cannot be added is `version: 2`.
  `POST /napi/einrichtung/apps` `{"pakete": ["app.alextran.immich", …]}`
  (at most 64 KB; the Android package ids the phone has, from
  `PackageManager`, for the packages the answer names) ticks each open task
  whose app is among them, `wie: app`, and answers the same as the GET; a
  task is never un-ticked by a package that is missing later. A body that
  is no such JSON is 400 `{"ok":false,"reason":"bad_request"}`; a tick that
  cannot be kept 500 with a German `error`. Both want a paired device
  (401), and are 404 `not_found` on a Homes without them (an older one):
  the app then behaves as before. `GET /napi/kann` (ADR 0001 §2) lists
  the three new modules like any other. A module
  switched off on purpose (`HOMES_MODULE_AUS`, `warum: aus`) is in neither
  answer (ADR 0001 §12): no trace, no „Hier anfordern“, also when its
  service is gone too; only Box → Haushalt → Module shows it.

- The app's newest release:
  `GET /napi/kann` carries `app_version`, the newest fixed release of the
  app („4.1.47“; a guest's too, left out while not known): the box asks
  GitHub's releases of mdopp/homes-android by itself every hour,
  so the first look has it, and nothing about anybody goes out
  (`internal/appversion`, owner 2026-12-27). The app fetches the file itself.
  `app_version_test` beside it is the newest of any kind („4.1.48-dev.1121“,
  asked every quarter of an hour), for a phone that follows the test versions; a
  guest's app is not told.

- The areas, defined once (ADR 0001 §13, owner 2026-12-06):
  `GET /napi/kann` carries `bereiche`, the areas the device's person can
  open on this box, in the one order of `modul.Katalog`
  (`internal/modul/bereich.go`), which the web's tiles on Start are built
  from too:

  ```json
  "bereiche": [
    {"id": "start", "name": "Start", "icon": "start", "pfad": "/start", "app": false, "nur_telefon": false},
    {"id": "energie", "name": "Energie", "icon": "energie", "modul": "energie", "ort": "kachel", "pfad": "/energie", "app": true, "nur_telefon": false},
    {"id": "dokumente", "name": "Dokumente", "icon": "dokumente", "modul": "dokumente", "ort": "kachel", "pfad": "/dokumente", "app": true, "nur_telefon": false},
    {"id": "ausloeser", "name": "Automationen", "icon": "ausloeser", "modul": "geraete", "app": true, "nur_telefon": true},
    {"id": "homes", "name": "Homes", "icon": "homes", "pfad": "/start", "app": true, "nur_telefon": false}
  ]
  ```

  `id` is the area's stable key (never renamed; the key of
  `/napi/einrichtung`'s `bereiche` line and of a module row's `stand` and
  `ziel` where the id is the module's name), `name` its name in the
  phone's language (`internal/texte`), `icon` the picture's key, the same
  on the web and in the app, `modul` the module that brings it (absent:
  the core's, always there), `ort` where the web lists it (`kachel`:
  a tile on Start, the web's and the app's; `hoeren`: a row of Hören &
  Sehen; `zahnrad`: behind the gear, both since 2026-12-23; absent: reached
  from another page), `pfad` its page in Homes under `HOMES_PUBLIC_URL`, `app` whether
  an app before 2026-12-23 shows it as a tile (a newer one draws by `ort`,
  as the web does), and `nur_telefon` a screen
  of the app's own with no page (an app that does not know the id leaves
  it out). An area is in the list while its module is on, an admins'
  (`box`, `auftraege`) only for an admin's device, and one that stands for
  a key of `app.mehr` (`ausloeser`, `archiv`, `auftraege`, `apps`) only while that
  key is there. `apps` (owner 2026-12-09) is Laib's list of the box's
  pages and apps on its own name (laib Ablauf L-164): there while
  `HOMES_APPS_URL` is set, for every paired person; the answer then
  carries `"apps_url": "https://apps.<domain>/"`, which the app opens
  (`pfad` `/apps` leads there too, for an app that does not read it). The ids: `start`, `geraete`, `kalender`, `kontakte`,
  `familie`, `einkauf`, `notizen`, `rezepte`, `dokumente`, `platte`,
  `discogs`, `podcasts`, `gesehen`, `musik`, `energie`, `zusammen`,
  `meine-daten`, `daten-sichern`, `archiv`, `standort`, `sprechen`,
  `netzlaufwerk`, `fotos`, `hoeren`, `aufgaben`, `box`, `ausloeser`, `austausch`,
  `auftraege`, `apps`, `homes`. A Homes without `bereiche` (an older one): the
  app keeps its own list.

- Start's order, defined once (owner 2026-12-06: the web's Start as clean
  as the app's): `GET /napi/start` answers `{"abschnitte": ["jetzt",
  "aufgaben", "geraete", "bereiche"]}` (`modul.Start`), the
  sections of the web's Start in their order — *Jetzt*, *Für dich* (id
  `aufgaben`), *Deine Geräte*, *Alles auf einen Blick* —
  for the app to draw its start screen by; each section shows only while
  it has something to say, and the app adds its own rows after the last.
  An id the app does not know it leaves out; a Homes without the route
  (404) leaves the app with its own order, which is this one. A device
  token as every `/napi` path.

- What matters now, the app's permanent notification and its icon's
  badge (owner 2026-12-07; 2026-12-10: „Da sollte doch auch schon lange
  … etwas anderes stehen“, „es ist kein Kalender!“): `GET /napi/jetzt`
  answers `{"gut", "zeilen": [{art, text, seite?, id?}], "wartet":
  {"anzahl", "satz", "liste", "entscheidungen", "fragen", "inbox"}}`. `zeilen` are at most three,
  ranked, Homes decides: das Wichtigste (`geraet`: the person's own
  favourites whose card says `achtung`, „Drucker: nicht erreichbar“,
  their page; `offen`: the house's windows, doors and gates open,
  „Offen: Fenster Bad“, the one's page or `/raeume`; `box`: each red
  service, „Jellyfin geht gerade nicht“, `/box` for an admin only), then
  the Werkstatt, an admin's only (`wartet`: „Für dich: 2
  Freigaben · 1 Auftrag fragt dich“, `seite`
  `/fuer-dich`, the list of exactly those items; `auftrag`: the newest running card's live
  line, „Qwen 4 arbeitet: liest die Logs“, its `id`), then the house
  (`an`: the lamps on and the players playing, „An: Küche, Wohnzimmer und
  2 weitere“, `/raeume`). Each kind's first line goes before any kind's
  second. No calendar, no waste pickup, no energy: nothing that matters
  is `[]`, and the app says it is calm. `gut` is the claim's
  (`laib.Gut`); `wartet` only for an admin: `anzahl` is the badge's
  number, `internal/warten`'s as every surface says it (`GET
  /napi/wartet` answers its items: `{"anzahl", "satz", "teile": [{art,
  anzahl, text}], "eintraege": [{art, id, titel, warum, link}], "stumm"?}`),
  `satz` its parts (at 0 the source that did not answer, if one did not),
  `liste` the page `/fuer-dich`; `entscheidungen` (the
  Inbox's) and `fragen` (all the rest) add up to `anzahl` for an app that
  sums them. Each
  backend is read side by side within 3 s; a silent one is left out.
  Another person never gets `wartet` nor a card, and the board is not
  asked for her. Hidden entities are left out. A phone whose watch says
  `jetzt: true` gets a `jetzt` frame on the stream when a line may have
  changed (below), and asks again.

- Teilen → Homes → Musik (owner 2026-11-04: songs and ZIPs come from the
  phone by sharing, not by a picker on the page): `POST /napi/musik`,
  multipart, one or more `file` parts (other parts are skipped), each a
  music file (`.mp3`, `.flac`, `.m4a`, `.ogg`, `.opus`, `.wav`) or a
  `.zip`, by its file name's extension, up to 4 GB a file; the request may
  take an hour. Each file becomes one upload at the top of beets' inbox
  (`HOMES_MUSIC_INBOX`), under the phone's name for it without any
  folder, beside one of the same name (`Lied (2).mp3`), never over it:
  written as `._<name>.<n>.part` (the importer skips dot files), the
  device's person's sidecar `._<name>.von` beside it (laib
  templates/beets, "Uploading from Homes": the importer's message goes to
  them), then renamed into place. An album goes as a ZIP: single files are
  sorted in as single songs. `{"ok": true, "dateien": [the names they
  got]}`; a refusal is `{"ok": false, "error": a German sentence,
  "dateien": what arrived before it}` — 400 for what is not music, an
  empty file or no file, 413 over 4 GB, 507 the disk full, 500 a disk
  error. What the importer made of it is the Musik page's (below). It
  wants a paired device (401) and is 404 `not_found` without an inbox;
  `GET /napi/kann` names `musik` under the module's `teilen` then.

- The assistant's name: `GET /napi/assistent` with a device token →
  `{"name":"Homes"}` — `HOMES_ASSISTANT` as Laib sets it from box.yml
  `assistant:`, *Homes* when unset or empty. That is all the app takes
  from the box about the assistant: its colours are fixed in the app, its
  icon is the app's launcher icon.

- The house paths, from Home Assistant (haus#10, set by `HOMES_HA_URL` +
  `HOMES_HA_TOKEN`, a long-lived token; unset, they are 404):
  `POST /napi/ha/call` (`{entity_id, service, data?, confirmed?}`; only
  `light|switch|cover|climate|lock`, `vacuum.start|pause|return_to_base|locate`,
  `automation.turn_on|turn_off` (owner 2026-12-15), and `media_player.media_pause` (haus#35;
  any other player service is 400 `unsupported_service`), else 400; the
  rule is `internal/schalter`, the family's pages' too; the service's domain is the
  entity's; `data` cannot name another target; any `lock`, and on a
  garage/door/gate cover — or one whose `device_class` cannot be read —
  anything but `close_cover`, `stop_cover`, `close_cover_tilt`,
  `stop_cover_tilt`, answers **403 `sensitive_action`** without
  `confirmed:true`; HA refusing the call is 400, HA in trouble is 502
  `ha_unavailable`, HA's detail stays in Homes' log) and
  `GET /napi/portal/{state,energy,active}`. Every one wants
  a paired device. **Acting on the house works only from home** (the house's
  network, WireGuard included; ADR 0009): from outside `ha/call`,
  `ausloeser` and its tags, and `sprechen` answer 409
  `{"ok": false, "grund": "draussen", "error", "fehler", "seite"}` with one
  sentence, and neither Home Assistant nor the Bote is asked; the pages
  switch there, behind the second factor. Reading works from anywhere. The shapes are the ones the app's `data/ApiClient.kt` parses; no JSON `null` goes out
  (Android reads it as `"null"`). Every card names its thing's page
  (`page`, `/raeume/<entity_id>`).
- *Energie* (`GET /energie`, a tile on Start): *Jetzt* as a flow picture
  (Solar, Netz, Akku, Haus as nodes; the ways the power takes, as thick
  as they carry, the sun into the house first; Autarkie and
  Eigenverbrauchsquote under it; a leg HA cannot reach drawn muted, never
  a zero), *Heute* (each counter since midnight, while the history does
  not show today), then the history
  (haus#65) from HA's long-term statistics (WebSocket
  `recorder/statistics_during_period`, `types: [change]`, in kWh):
  `?zeitraum=tag|woche|monat|jahr` — today by the hour, the last seven
  days, this month by day, this year by month — with the span's sums
  as the same flow picture (Solar, Eigenverbrauch = Solar − Einspeisung,
  Bezug, Einspeisung) and a
  bar chart Homes draws itself (SVG, no library; Eigenverbrauch
  and Bezug above the line, Einspeisung below, each bar's numbers on
  hover, a legend, the same as a table; three series colours of its own,
  checked for colour blindness, dark and light; the scale reads the top,
  0 at the line and the bottom negative). In every span a bar is a button (tap,
  or the arrows, Home, End): the line under the chart says what the house
  used in that hour, day or month, named as the bar is (*12–13 Uhr*,
  *Mittwoch, 5. November*, *5. November*, *März 2026*; only what was,
  never the estimate; a bar without values *noch keine Werte*)
  (*12–13 Uhr: 0,9 kWh verbraucht · 0,6 direkt von der Sonne
  · 0,3 aus dem Netz · 0,05 ins Netz*; Verbrauch = Erzeugt − Ins Netz +
  Netzbezug + aus dem Akku − in den Akku), and when HA's energy dashboard
  (`energy/get_prefs`) counts devices, the three that used most and the
  rest (*Wärmepumpe 0,4 kWh · Trockner 0,2 kWh · Rest 0,3 kWh*; a device
  part of another never added). The battery's counters are the
  dashboard's too, read by the hour for Tag and by the day for the
  others (a month the sum of its days). The latest bar HA has values for
  is chosen at first (today's day and this month count, partial); the
  table has a Verbrauch column. Then the comparisons,
  whole days only (today is not over): this month against the same days
  of the last and of the same month last year, the year so far against
  last year's, and the forecast to the year's end, marked *geschätzt*:
  what came so far plus the rest as it came last year, while HA does not
  have last year's days the daily mean so far, drawn in the history's
  own chart: in Jahr the months to come (Monat: the days) hatched in the
  same stacked shape, a heute line, last year as dashed lines (use above
  the zero line, Einspeisung below, gaps where HA lacks the month); the
  year-end figures right under the Jahr chart. The span's flow picture
  stays "bis heute". Each comparison is a headline number with a delta (arrow,
  sign, word) coloured by what it means for the household: more Solar and
  Eigenverbrauch good, more Bezug bad, Einspeisung neutral. A comparison whose earlier
  days HA does not have says *Vergleich ab <Monat Jahr>*, never a zero;
  one with part of them compares the days both have and says from which
  day. The statistic ids are `HOMES_ENERGY_STATS`
  (`bezug=sensor.…,einspeisung=sensor.…,solar=sensor.…`, any subset), else
  the counters below (their fallback names or `HOMES_ENERGY_TOTALS`'
  labels with *Bezug*, *Einspeis…*, *PV* or *Solar*). HA's statistics not
  answering: *Der Verlauf lässt sich gerade nicht lesen.*, Jetzt and Heute
  stay.
- The energy picture reads the entities `HOMES_ENERGY_FLOW`
  (`pv=sensor.…,house=sensor.…,grid=sensor.…,battery=sensor.…`, any subset)
  and `HOMES_ENERGY_TOTALS` (`<Label>=sensor.…,…`, in that order) name;
  every other power sensor is a circuit. Unset, it falls back to matching
  one house's German friendly names (`Aktuell erzeugter PV-Strom`, …).
  Each total carries `today`, the kWh it added since the house's midnight
  (`TZ`'s; the Energie page's Heute rule, `energie.Added`), for the
  app's energy tile; a history that fails or has nothing since
  midnight leaves it out. Since 2026-11-28 (owner) there is no Energie
  widget (`/napi/kann` no longer offers `energie`): the app's tile reads
  its line from `GET /napi/portal/energy`, which stays, and opens the
  Energie page, whose address is the `energie` entry's `web` in `GET
  /napi/einrichtung` (`<HOMES_PUBLIC_URL>/energie`).
- The realtime pair `POST /napi/portal/watch` + `GET /napi/portal/events`.
  watch is Home Assistant's (`geraete`); the stream is the core's (ADR 0001
  H6): it answers on every box, with the house's frames while `geraete` is
  on and the account's `gemeinsam` frames while `konto` is. The stream is SSE and carries state changes only
  (laib ADR 0022 §2): `card_state`, a frame for each entity the device
  watches, the current cards again after every (re)subscribe, a sensor at
  most every 10s; and `active_set` (`{entity_ids}`, haus#28) for a device
  whose watch says `active: true`: at once to each of its streams when it
  opens or the watch turns active (once the set is known), then when the
  set of things that are on or open changes, whichever entity it was, at
  most every 10s, the latest set always, and only to a stream that has
  another. `: ping` every 90s, at
  most three streams per device; watch answers 503 while HA does not.
  `korrektur` (`{id}`, field bug 2026-11-29): to the streams of a
  person's devices only, when a correction of their own contacts waits
  for the phone (taken on the page, „In meine Kontakte“, Homes' own from
  Immich); the app then fetches `GET /napi/kontakte/korrekturen` and
  writes it at once. No data rides along; a frame lost is caught up when
  the stream opens. The app holds it only while the screen is on.
  `karte` (`{uid}`, owner 2026-12-01): to the streams of a person's
  devices only, when they opened that contact's page in Homes; the app
  sends that one card as its export has it now, `POST
  /napi/kontakte/karte`. A frame lost: the page says „Stand vom …“.
  `laeuft` (`{}`, owner 2026-12-28): to each stream whose watch says
  `laeuft: true`, when a speaker plays something else, starts, pauses or
  stops; the phone asks `GET /napi/hoeren/laeuft` again. At most one a
  second, the last always.
  `jetzt` (`{}`, owner 2026-12-10): to each stream whose watch says
  `jetzt: true`, when an entity's say for `GET /napi/jetzt` changed (it
  needs a look or no longer, a window, a door or a gate opened or closed,
  a lamp went on or off, a player started or stopped), or when what waits
  for an admin changed (an approval given or a new one, a card that asks;
  owner 2026-12-24: Homes looks every 5s while an admin's phone listens,
  as Laib tells it nothing), at most every
  10s, the last always; the app then asks `GET /napi/jetzt`. No data
  rides along: each phone gets its own person's lines.
  `version` (`{}`, owner 2026-12-27: „die Box macht es und schickt eine
  Push Nachricht“): to every stream when the box saw a newer release of
  the app; the app then asks `GET /napi/kann` and says it if it is newer
  than itself. Lost, the app hears it when its stream opens.
- `GET /napi/portal/start/addable` is what the device picker and the
  app-icon menu read: the actuators (`light|switch|cover|climate|media_player|lock`;
  the camera widget, its snapshot route and the entity history are gone,
  owner 2026-11-28); `{ok, rooms:[{room, cards:[{entity_id,
  name, domain, state, device_class?}]}], automations:[]}`, rooms by
  name, the room-less last.
- The app's start screen (owner, 2026-11-02): `GET /napi/portal/favorites`
  is `{ok, favorites:[card]}`, the device's person's ☆ things (the same
  `favoriten.json` the pages pin to), in their order; a pinned thing HA
  lost, or one Homes draws no card for, is left out, none is `[]`, and a
  file that does not read is a 500 `favorites_unreadable`.
- A device's card (`/napi/portal/favorites`, `…/state`, `…/active`, the
  stream's `card_state`) carries its state in the family's words, the one
  table Homes' own pages read (`internal/geraetewort`, words in
  `internal/texte`; owner 2026-11-14: „in der App und auf der Webseite
  gleich“, the alignment of 2026-12-06), in the phone's language
  (`Accept-Language`; the stream's in the language its `GET` sent), for
  the app to show instead of the raw `state`: `text`, the line (*an · 60
  %*, *offen · 40 %*, *abgeschlossen*, *21,5 °C · Soll 22 °C*, *spielt*,
  *nicht erreichbar*), and `wort`, the state alone
  (*an*, *offen*, *spielt*), for a line whose level is its own button. An
  IPP printer's state sensor says its own (`internal/drucker`): *druckt ·
  Schwarz 42 %*, *bereit · Papier leer · Schwarz 40 %*; a marker's change
  sends its printer's card again. The words are the app's, short and calm
  (owner 2026-12-06: „Die Webseite sollte genau so clean werden.“), German: a light or switch
  *an*/*aus*; a cover, garage or gate *offen*/*zu*, *öffnet …*,
  *schließt …*, *angehalten*; a lock speaks of its bolt (homes-android#84)
  *abgeschlossen*/*aufgeschlossen*, *entriegelt* (latch pulled),
  *entriegelt …*, *schließt ab …*, *schließt auf …*, *klemmt*; a player its
  state, never its title: *spielt*, *pausiert*, *bereit* (idle, standby,
  on), *aus*, *lädt …*; a heating its reading
  and *Soll*, else its mode (*heizt*, *kühlt*, *automatisch*, *aus*); a
  binary sensor by its class (a door or window *offen*/*zu*,
  motion *Bewegung*/*ruhig*, presence *da*/*weg*, moisture
  *nass*/*trocken*, smoke or gas *Alarm*/*in Ordnung*, else *an*/*aus*); a
  sensor its reading with its unit; HA's `unavailable` *nicht
  erreichbar*, `unknown` *—* (a lock's *unbekannt*: never read as
  *abgeschlossen*).
- The same card carries `"achtung": "<a few words>"`, in the phone's
  language, only
  when it needs a look (homes-android#290): „nicht erreichbar“ (HA's
  `unavailable`), „Batterie fast leer“ (a `battery` sensor under 20 %, a
  `battery` binary sensor on), a printer's own („nicht erreichbar“ after
  a day unavailable — before that its `text` and `wort` say „schläft“ and
  it has no `achtung` —, its
  state reason such as „Papier leer“, „Schwarz fast leer“ under 15 %;
  `drucker.Achtung`); absent otherwise.
- The tool widgets went with the app's (homes-android#306, owner
  2026-11-28: „Ein leeres Widget kann weg.“): `GET /napi/defs/tool`,
  `POST /napi/action-callback` and the rows `/napi/portal/{tasks,contacts}`
  are the JSON 404 like any path Homes does not serve.
- The phone as a trigger (ADR 0004, module `geraete`, Mehr key
  `ausloeser`): `POST /napi/ausloeser` with `{"art":"nfc","tag":id}`
  fires HA's own `tag_scanned` `{tag_id, person}` (HA's tag trigger) and
  answers `{"ok":true,"name"}`, the tag's name in HA's tag registry or ""
  for one HA does not know; `{"art":"laden","zustand":"an"|"aus",
  "ladeart":"kabellos"|"kabel"|"usb"|""}` fires `homes_laden` `{person,
  zustand, ladeart}` and answers `{"ok":true}`. `person` is the device's
  uid; Homes decides nothing and keeps nothing, every condition is the
  automation's in HA. Naming (ADR 0004 §2): `POST /napi/ausloeser/tag
  {"name","tag"?}` without `tag` creates `homes-<12 hex>` in HA's tag
  registry, with it names that id (`tag/create`) or renames it in place
  (`tag/update`), the tag not written again; it answers `{"ok":true,"tag",
  "uri"}`, what the app writes onto a new tag: `<HOMES_PUBLIC_URL>/tag/<id>`
  (ADR 0004 §5, an App Link; `cloud.dopp.homes://tag/<id>` only without
  `HOMES_PUBLIC_URL`). A name is unique among the tags, case aside: 409 „Es gibt schon
  einen Tag „…“ – nimm einen anderen Namen.“ `DELETE
  /napi/ausloeser/tag/{tag}` removes it (`tag/delete`; 404 when HA has no
  such tag). `GET /napi/ausloeser/tags` is `{"ok":true,"tags":[{"tag",
  "name","aktion","automationen":[{"id","name"}]}],"vorschlaege":[…],
  "aktionen":[{"id","titel"}]}` (`automationen`: HA's automations that
  trigger on that tag, read from their configs: a tag trigger with its
  id, or an event trigger on `tag_scanned` with it; `[]` when HA's config
  API does not answer), the suggestions for the name field: the
  house's rooms from HA, sorted, then Tür, Bett, Schreibtisch,
  Ladestation. A refusal is `{"ok":false,"error":"<a German sentence>"}`:
  400 for a body Homes cannot read, an id that is not 1–64 of
  `A-Za-z0-9_-`, a name empty or over 60 characters; 502 when HA does not
  answer or refuses (HA's detail stays in the log). Without HA, 404 as
  every house path. A tag's own action (ADR 0004 §4, §8): `"aktion"` in
  `POST /napi/ausloeser/tag` (`""` HA, `scanner-fragen`, `scanner-ich`,
  `scanner-haushalt`; a file that still holds §4's `scannen-ich`/`scannen-haushalt`
  is rewritten to the new names once at start; absent: unchanged; one this box
  cannot do, 400) is kept in `HOMES_DATA/tag-aktionen.json`; `GET …/tags`
  gives each tag its `aktion` and the box's `aktionen` `[{"id","titel"}]`
  (the app renders these, ids and titles: „Home Assistant melden“,
  „Scanner – fragen, für wen“, „Scanner – direkt für mich“, „Scanner –
  direkt für den Haushalt“; the scanner's only with Laib). Touching a
  scanner tag sends nothing to HA. `scanner-fragen` starts nothing and
  answers `{"ok":true,"name","aktion":"scanner-fragen","text":"Für wen wird
  gescannt?","wahl":[{"id":"scanner-ich","titel":"Für mich"},{"id":
  "scanner-haushalt","titel":"Für den Haushalt"}],"oeffnen":
  "<HOMES_PUBLIC_URL>/scannen"}`: the app asks right there and sends the answer
  as `{"art":"nfc","tag":id,"fuer":<the id>}` (400 for a tag that does not ask);
  an app before `wahl` opens the address. `scanner-ich` and `scanner-haushalt` press the scanner's
  button in HA (§6), found by `unique_id` in HA's entity registry
  (`laib-scan-person-<login>` of the device's person, `laib-scan-haushalt`;
  `button.press`); while HA has no such enabled button they order `laib
  scan start` as the device's person, `fuer` that person for
  `scanner-ich` (the log says which way). 403 for `scanner-ich` from a
  phone whose uid is no login; it answers `{"ok":true,"name","aktion",
  "text":"Der Scanner startet – nur für dich."}` (or „– für den
  Haushalt.“); no scanner 503, Laib or HA silent 502, each in words.
- What came of a touch (ADR 0004 §9, from HA's automation traces, nothing
  stored): `POST /napi/ausloeser` `{"art":"nfc"}` for a tag that reports to
  HA and has automations waits up to 4 s for their runs and adds
  `"ergebnisse":[{"automation":"<config id>","name","lief":bool,"grund":"<German:
  „nur zwischen 23 und 5 Uhr“, a condition's alias, „Bedingung nicht
  erfüllt“, „noch nicht gemeldet“ on the timeout; "" when it ran>"}]` and
  `"text":"Büro: ‚Gute Nacht‘ ausgeführt; ‚Bambi‘ nicht ausgeführt – nur
  zwischen 23 und 5 Uhr"`. A tag without automations answers as before
  (no wait, no `text`). `GET /napi/ausloeser/tags` adds per tag
  `"zuletzt":{"wann":"<RFC 3339, UTC>","person"?:"<login: the raw event's
  person, or the person of the paired phone whose HA device scanned it
  (§7); absent for a device Homes did not register>","text":"‚Gute Nacht‘
  ausgeführt"}`, the newest run of its
  automations that this tag triggered; absent without one. The tag's page
  shows the same line after *Auslösen* (a success only when every
  automation ran) and „Zuletzt 27.11. 23:14 (anna): …“ in its
  Automationen card.
- Each reporting phone a device in Home Assistant (ADR 0004 §7, the
  app's requests unchanged): its first `POST /napi/ausloeser` registers it
  with HA's `mobile_app` (`device_id` `homes-<device id>`, named „Annas
  Pixel 9“), with the sensors „Lädt“ (`binary_sensor`, `laedt`) and
  „Ladeart“ (`sensor`, `ladeart`: kabellos, kabel, usb, keine). Then a tag
  that reports to HA is HA's own `scan_tag` through the registration's
  webhook (HA fires `tag_scanned` with `device_id`; not the raw event
  too), a charger report `update_sensor_states` beside `homes_laden`.
  Without a registration (no mobile_app in HA, HA refusing) the raw
  `tag_scanned {tag_id, person}` as before, asked again after an hour.
  Unpairing a phone deletes its registration's config entry in HA.
- A tag's automations (ADR 0004 §8, module `geraete`): `GET
  /napi/automationen?q=` lists HA's automations,
  by name (without `id`: from HA's files, no tag can be linked to it), `q` a case-blind part of the name: `{"ok":true,
  "automationen":[{"id"?,"entity_id","name","an","zuletzt_ms"?,"weg"?}]}`. `POST
  /napi/ausloeser/tag/{tag}/verbinden {"automation":id,"bestaetigt"?}`,
  `…/loesen {"automation":id,"bestaetigt"?}` and `…/neu
  {"satz","bestaetigt"?}` change them. Without `"bestaetigt":true` nothing
  is written: `{"ok":true,"satz":"Wenn jemand ‚Bürotür‘ berührt, startet
  ‚Gute Nacht‘. …","bestaetigen":true,"freigabe_noetig"?:true}` is the
  sentence to show before saving (`freigabe_noetig` for a person who is no
  admin). Confirmed by an admin (Authelia's admins as Homes last saw the
  person on a page) it is written: `verbinden` adds one `{trigger: tag,
  tag_id}` (`{platform: tag, …}` in a config of the old style) to the
  automation's triggers through HA's config API
  (`/api/config/automation/config/<id>`; HA reloads it) and keeps the
  config before in `HOMES_DATA/tag-verbindungen.json`; `loesen` brings
  exactly that back, or, when the automation was changed in between (or
  was linked in HA itself), takes only the tag's triggers out and says
  so; `neu` passes the sentence with the tag's name and id to the Bote
  as the admin and answers its reply in `"bote"` (its draft, the code it
  asks for; the admin goes on in the Sprechen field). Answer
  `{"ok":true,"satz":"Verbunden: ‚Bürotür‘ startet jetzt ‚Gute Nacht‘."}`.
  Confirmed by anyone else it waits: `{"ok":true,"satz":"Wartet auf
  Freigabe: …","wartet":true,"freigabe":"<id>"}`; every admin is told on
  their chat channel (bote-notify) „Anna möchte ‚Bürotür‘ mit ‚Gute
  Nacht‘ verbinden. Freigeben: <HOMES_PUBLIC_URL>/tag/freigabe/<id>“ and
  has it on *Für dich*; the first admin's answer counts.
  `GET /napi/ausloeser/freigabe/{id}` (the person who asked, or an admin;
  anyone else 404) is `{"ok":true,"stand":"wartet"|"freigegeben"|
  "abgelehnt"|"verfallen","satz","wunsch"}`, for the app to poll;
  `satz` says what came of it („Verbunden: …“, „Michael hat es nicht
  freigegeben.“, „Nach 7 Tagen ohne Antwort verfallen.“); the person is
  told on their chat channel too. Refusals `{"ok":false,"error"}`: 400 a
  body or tag id Homes cannot read, an empty sentence; 404 an automation
  HA does not have; 409 already linked, not linked, one from YAML HA's
  editor cannot change; 502 HA or the Bote silent, 504 the Bote too late;
  503 no Bote for `neu`. This is the household approving a change to its
  own HA automation, not a verdict on the box: Homes decides nothing in
  Laib's inbox (haus#1).
- Share → Homes (haus#120): `POST /napi/merken` with JSON `{"text"}`,
  what the phone shared (a browser's link, often with the page's title
  around it). The first http(s) address is the link, the words around it
  the hint (`#tags` become tags); Homes keeps the page as a note the way
  *Aus Link merken* does. Answer `{"titel", "art", "kurz", "schon",
  "teilweise", "notiz"}` (`notiz`: the note's page on Homes, or "" without
  `HOMES_PUBLIC_URL`); a text without a link or an address at home 400, a
  page that does not answer 502, no notes 404 — each `{"error": "<a
  German sentence>"}`. Up to 75 s (a page, then the house model).
  With `"fragen": true` a podcast is only recognised, not subscribed:
  `{"art":"podcast","link"}`, and the app opens „Podcasts“ to add it with
  that link (owner 2026-12-28).
- The camera capture: `POST /napi/upload` (multipart, `file` parts, an
  optional `filename`) stores into `HOMES_UPLOAD_DIR/von-<login>/`, the
  device's person's folder in the share's folder Paperless consumes (laib
  docs/DATA.md gap 6: Paperless makes the folder a tag, Dokumente gives the
  document to that person; a person name that is no login: the top folder,
  whose documents Dokumente's sorting assigns); unset, 404. JPEG and PDF as the contract
  has them, and PNG, GIF and WebP beyond it (Paperless takes them), each
  only when its first bytes say so (else 415); 25 MB a file (413), 64 MB
  and 20 files a request. The name is the phone's, made plain (no
  folder, no hidden file, letters, digits, umlauts (decomposed ones
  composed), ` ._-`, anything else `_`), plus `-<8 hex>` and the type's
  extension. A file is written aside as `._homes-….part` (Paperless
  ignores `._*`; stale ones are swept at start) and renamed into place
  with `renameat2(RENAME_NOREPLACE)`, which Paperless's inotify consumer
  sees as `MOVED_TO`; without it (kernel, file system) a hard link. Either
  way it appears whole and never replaces another; a request is stored
  all or nothing. `{ok, id}` for one file, `{ok, files:[{ok, id}]}` for
  several, with no `url` (Homes serves no file back). Limits: 507 when the
  share has less than 128 MB free or runs full, 429 while two uploads
  run, 408 when a body stalls past two minutes; a disk error is 500
  `store_failed`, not the phone's fault.
- The phone's message backups (haus#207, laib ADR 0029; the app's side is
  homes-android#194): WhatsApp, Signal, SMS/call log files and, shared to the app's „Ins Archiv“,
  a Facebook or LinkedIn export (`sozial`, age-encrypted on the phone to the
  person's archive like the SMS; Homes never reads it, archiv `sozial.go`) into
  `HOMES_ARCHIV_DIR/<person>/<quelle>/<pfad>`, where that person's archive
  imports them. **Homes takes only what the phone encrypted for the
  person's archive** (archiv#64, the owner: messages live in the person's
  sealed archive): every file of every source is age-encrypted on the phone
  to `GET /napi/sicherung/schluessel` and named `<the phone's name>.age` —
  `Databases/msgstore.db.crypt15.age`, `Media/<pfad>.age`,
  `signal-*.backup.age`, `sms-<zeit>.xml.age`, … A name without `.age`, a
  file shorter than an age header, and a piece whose bytes do not begin as
  age with one X25519 recipient (`age-encryption.org/v1\n-> X25519 `,
  checked as they arrive) are refused: 400 at the name, 415 at the bytes
  (*Homes nimmt nur Sicherungen an, die die Homes-App schon auf dem Handy
  für dein Archiv verschlüsselt hat. Aktualisiere die Homes-App.*). Homes
  never holds a key that opens them. The person is the device's (the uid it was paired with),
  never the request's. `GET /napi/sicherung/stand` → `{quellen:{whatsapp|
  signal|sms|sozial:{zuletzt, dateien, bytes, wartend}}, frei_bytes}`;
  `POST /napi/sicherung/fehlend {quelle, dateien:[{pfad, groesse}]}` (≤ 5000)
  → `{fehlend:[pfad]}`, against Homes' ledger
  (`HOMES_DATA/sicherung/<person>/<quelle>.jsonl`: the size each pfad last
  arrived with; the importer deletes what it took, so the folder cannot
  say; a medium the phone sent as plaintext before archiv#64 counts for its
  `.age` name when the size is that file's as age to one X25519 recipient,
  so the phone does not send it again). The upload resumes: `POST /napi/sicherung/uploads {quelle, pfad,
  groesse}` → 201 `{id, offset}` (the same file again is the same upload,
  where it is), `HEAD …/uploads/{id}` → 204 `Upload-Offset`, `PATCH
  …/uploads/{id}` with `Upload-Offset` and `application/offset+octet-stream`,
  ≤ 16 MB → `{offset, fertig}`. A piece lands in `<person>/.teil/<id>`,
  synced, and is kept when the connection breaks mid-piece; the last one
  renames the file into place (one of that name still waiting is kept
  beside it as `<pfad>.<its mtime>`: WhatsApp's `msgstore.db.crypt15.age`
  keeps its name) and notes it in the ledger. pfad:
  relative, no `..`, nothing empty or hidden, ≤ 512 bytes, through
  `os.Root`; ≤ 20 GB a file. Refusals are `{fehler: <a German sentence>}`:
  400 a bad name or more bytes than declared, 404 an id that is not this
  person's, 409 `{fehler, offset}` a piece at the wrong offset (or while
  another holds the file past 5 s; a phone back from a dropped connection
  stops its own piece still hanging on the box and goes on), 413 a piece over 16 MB, 429 while four pieces arrive,
  507 when the disk lacks the rest of the file plus 1 GB, 503 without
  `HOMES_ARCHIV_DIR` (*Das Archiv ist auf dieser Box nicht
  eingerichtet.*). A piece may stall 45 s; parts untouched for seven days
  go (at start and daily). *Daten sichern* is one page with *Meine Daten*
  since homes#362 (owner 2026-11-12: one tile): `/daten-sichern`
  (the app's link) redirects (301) to *Meine Daten*
  (`/meine-daten`, homes#342, a tile on Start for everyone signed in), which says where each source of the
  signed-in person stands, once: per source a dot and one line — current
  (*zuletzt …* with how much), quiet past its threshold (*still seit …* and
  the next step; the threshold is written under each line: two days for
  the app's nightly WhatsApp, Signal and SMS, one for mail and the
  location; a scan or a share is never quiet), running (a stack of the
  person's in the scan's queue), failed (the archive's or the scan's own
  sentence after *hängt:*) — and below, *So kommt mehr dazu*, the sources
  never set up with their way in and the ways Homes cannot see arrive
  (mail to Dokumente as `<login>+doc@`, Share → Homes, a Takeout location
  history). It reads Homes' ledger, the cards in Handy-Kontakte (a count:
  no time), Reitti's last point, the scan's status (`laib scan`: the last
  stack the person started per scanner and inbox folder) and the archive's
  status for Laib (`laib status archiv-<person>`: `letztes_paket`,
  `letzter_import`, `letzter_fehler` — times and the archive's own
  sentence, never content, ADR 0002); each row only while the box has its
  module. The tiles no longer say a source's state, and the app's
  Standortverlauf row says Meine Daten's words. Below
  the cards, while the box has the inbox, what Daten sichern said: the
  way to the Homes app while there is none, *Schlüssel im Archiv eintragen* opens the archive's `/tresor`
  (`HOMES_ARCHIV_INTERN`'s persons, at home; away or without an archive
  the plain reason instead), *Was nie ins Archiv kommt* and *Handy wechseln*
  folded at
  the end. The sources are `whatsapp`, `signal` and `sms`. Its card *Zum
  Zurückholen* (haus#209) shows what the
  archive keeps in `letzte/` (the same as `/napi/sicherung/letzte`), with
  date and size, and the phone change in three steps.
  The source `sms` is the phone's call log (and its SMS until 2026-12-26:
  Play Protect blocks an app that may read them)
  (`sms-<zeit>.xml.age`, `anrufe-<zeit>.xml.age`), which the app encrypts
  on the phone to the person's archive before sending; Homes keeps them as
  the bytes they are. The key: `GET /napi/sicherung/schluessel` → 200
  `{empfaenger: "age1…"}`, read (through `os.Root`) from
  `HOMES_ARCHIV_DIR/<person>/.briefkasten.pub`, which the archive writes
  (one age X25519 recipient); 404 `{fehler}` until it did (*Dein
  Archiv ist noch nicht eingerichtet. Richte es einmal auf der
  Archiv-Seite ein, …*), 500 when the file holds anything else.
- A new phone gets the newest backup back (haus#209, laib ADR 0029
  amendment 2026-11-01): the person's archive keeps it in
  `HOMES_ARCHIV_DIR/<person>/letzte/` as it came from the phone, encrypted
  to the archive (archiv#64) — `signal/signal-*.backup.age`,
  `whatsapp/Databases/msgstore.db.crypt15.age` and
  `whatsapp/Media/<pfad>.age`; a Signal backup or WhatsApp database kept
  before without `.age` (encrypted by the messenger only) comes straight
  from there.
  `GET /napi/sicherung/letzte` → `{quellen:{signal|whatsapp:[{pfad,
  groesse, geaendert}]}}` (epoch ms; an `.age` file's `pfad` without `.age`,
  its `groesse` the plaintext's, read from the age header). `GET|HEAD
  /napi/sicherung/letzte/<quelle>/<pfad>` gives the file with `Range` and a
  strong `ETag` (send it as `If-Range` when resuming: a backup replaced in
  the meantime comes whole, never mixed). The person is the device's, so
  another person's device gets 404. Every `.age` file comes only from the
  person's open archive, decrypted there to the messenger's own file
  (Signal's backup and WhatsApp's database still encrypted by the
  messenger): Homes asks its `/intern/letzte/<quelle>/<pfad>` with
  `X-Archiv-Homes` and passes Range and the answer on; a closed vault is
  423 (*Öffne dein Archiv, dann kommt deine Sicherung zurück: die
  Nachrichten, Fotos und Sprachnachrichten.*), an archive Homes has no way
  into 503. The ways in: `HOMES_ARCHIV_INTERN="<person>=<url>
  …"` (each archive as Homes' pod reaches it) and
  `HOMES_ARCHIV_SECRET_<PERSON>` (laib's per-person suffix: upper case,
  `-` as `_`), the instance's `ARCHIV_HOMES_SECRET`.
- Kontakt prüfen lassen, for the phone (owner 2026-11-07): `GET
  /napi/kontakte/korrekturen` → `{korrekturen: [{id, uid, name,
  aenderungen: [{nr, art, vorher, nachher, vorher_art, nachher_art,
  vorher_haupt, nachher_haupt, vorher_adresse, nachher_adresse,
  bild}]}]}`, the device's person's accepted changes of their own
  Handy-Kontakte not yet written; `uid` is the lookup key the app sent
  with `POST /napi/kontakte`; `art` is
  `name|telefon|mail|adresse|geburtstag|firma|position|spitzname|profil|ueber|gruppe|zusatz|foto|notiz`
  (`name`: one whole name 1:1 since the name redesign — Namen-Entwurf
  2026-11-30, owner „Ja“ — `vorher_teile` → `nachher_teile`, each the name
  exactly as Android's StructuredName row keeps it (`namen.Name`:
  `{praefix, vorname, weitere, nachname, suffix, anzeige, phon_vorname,
  phon_weitere, phon_nachname, zeile, version}`, nothing folded and nothing
  read out of a display name; `zeile`/`version` the row's `Data._ID` and
  `DATA_VERSION` as the mirror's `X-HOMES-NAMENSZEILE` said; `anzeige` `""`
  after: Android makes the display name of the parts; the Zusatz is the
  `suffix`, no change of its own; `erzwingen` true: written whatever the
  phone has). The app writes only the row it names, all of it or nothing,
  where the row still has that version or the same five parts (trimmed,
  NFC, single spaces). A name in the form before the redesign — field by
  field (`vorname`, `nachname`, `zusatz`) or folded (`vorher_name`) —
  is no longer sent or written anywhere: it comes back to its owner on
  the contact's page (`kontaktantwort/konflikt.go`). Homes' mirror reads
  N's five parts and FN 1:1 (`caldav.Contact.Teile`), the phonetic parts
  as `X-PHONETIC-FIRST-NAME`/`-MIDDLE-NAME`/`-LAST-NAME`; what Android
  stores for a name is measured, `testdata/android-split.json`)
  (paused from 2026-11-30 to 2026-12-01, owner „Ja, alle“, lifted with
  „Leg los“: `HOMES_NAMEN_ANS_TELEFON=aus` holds names again —
  `kontaktantwort.NamenAnsTelefon`, `internal/kontaktantwort/sperre.go` —
  then no `name` is served here or written by the phone's report, a
  review's taken name is kept as `angehalten`, and the page says
  „Namen ändert Homes gerade nicht auf deinem Telefon. Bitte im Telefon
  selbst ändern: <Vorname> / <Nachname>“. A name kept `angehalten` during
  the pause is not sent when it is lifted: it comes back to its owner as a
  conflict, *B eintragen* / *A lassen*. An answer from before the name
  redesign — a name in the old form, or decided before homes#433 went live
  (`kontaktantwort.NamenModellSeit`) — is one line on the contact's page,
  „Ältere Antwort vom 30.11. – erledigt“, its details on a tap; its names
  are never sent nor shown as current)
  (`ueber`, `gruppe`, `zusatz` since 2026-11-29: the person one met them
  through, before → after; one group added or taken away; the Zusatz
  before → after — the owner's own notes, decided on their contact's page)
  (`spitzname` and `profil` since 2026-11-29: one nickname, or one gamer
  tag with its platform in `vorher_art`/`nachher_art`; each added
  (`vorher` `""`) or taken away (`nachher` `""`), never changed in place —
  an older app writes neither and so reports neither written),
  a relation (`art` `beziehung`, homes ADR 0002) its kind in `nachher_art`
  and, since 2026-11-29, in `nachher_label` the German word for a
  Relation row of its own (`TYPE_CUSTOM`; `""`: the kind's own type),
  a number's kind `mobil|privat|geschaeftlich|andere`, an e-mail's
  `privat|geschaeftlich|andere`, `*_haupt` the main one, an address
  `{strasse, plz, ort, land}` with `strasse` the street line, number and
  all (before: the phone's own line), a photo's `bild` a JPEG of at most
  512 px (base64), a note's `nachher` the text to add below the note. `POST /napi/kontakte/korrekturen/<id>` `{geschrieben:
  [nr…], namen?: [{nr, name: {praefix, vorname, weitere, nachname, suffix,
  anzeige, phon_*, zeile, version}}], karte?: "BEGIN:VCARD…"}` (at most 1 MB):
  those written, every other one of it not (404 when nothing of
  it waits); `namen` a name of it not written: its row as the phone has
  it now, 1:1, which the contact's page shows beside the name to be
  written (*B eintragen* / *A lassen*). `karte` is the contact as the app's export has it after the
  run: Homes puts that card into the mirror as the backup would
  (`caldav.Client.MirrorCard`, its hash the card's), so the next backup
  finds it unchanged; without it, what it wrote Homes writes into its mirror card in
  `/<person>/handy-kontakte/` too (field bug 2026-11-30,
  `kontaktantwort.Spiegeln`: the pages read the mirror, and the app's
  backup may never run): every kind, the Über as `RELATED;TYPE=x-referred-by`,
  a relation as `RELATED` with its vCard TYPE; only onto a card that still
  has every value the change was made against, all or none, else it is
  left to the next backup and logged. **Fresh before write** (owner
  2026-12-01, „Leg los“): before the app writes a correction of a contact
  it has, it sends that contact's card as its export has it now, `POST
  /napi/kontakte/korrekturen/<id>/frisch` `{karte: "BEGIN:VCARD…"}` (at
  most 1 MB) → `{korrektur: {id, uid, name, aenderungen}}`, the same shape
  as one of the list's: Homes puts the card into the mirror and checks each
  change again against it (`kontaktantwort.Store.Frisch`, `Passt`) — still
  right when the value it was made against is there, or what it writes is
  there already (a name: the same five parts, or its row's version) — and
  answers what is still to write; the app writes that and reports as
  above. A change no longer right is not in it: it is `uebersprungen`
  with what the phone has (`am_handy_teile`, `am_handy_wert`, never sent
  to the phone) and waits on the contact's page as a conflict, both names
  or both values, one tap each way. 404 when nothing of it waits, 400 for a
  card that is not one readable vCard, 409 for another contact's.
  `POST /napi/kontakte/karte` `{karte}` → `{ok}`: one card as the phone
  has it now, into the mirror (503 without Radicale), sent on the live
  stream's `karte` frame `{uid}`: the owner opened that contact's page while
  a device of theirs listens; the page says „aktualisiert gerade …“ and
  follows the card (`kontaktantwort.KarteLive`), and says „Stand vom
  <time>“ (the last backup or card) when no device listens or nothing came
  within 20 s. Module `kontakte`. Homes' own changes come the same way
  (owner 2026-11-09, „App erweitern“; for the Immich key's owner): a
  contact whose Immich person was renamed gets its name 1:1 (`name`, once;
  `zuordnung.handy`), and `uid` `""` is a **new contact** of a
  person newly named in Immich that no contact has: `name` its name,
  `vorname`, `nachname` (`vorher` empty) and the face as `foto`. The app
  makes it in the owner's phone and reports it like any; the next
  upload brings it, and the hourly run links it. Each person is asked
  for once (`bekannt`; the names given before Homes first looked never).
- Kontakte fragen, for the app (owner 2026-11-28; module `kontakte`, not
  served while it is off): a contact the person shared to the app from
  the phone's contacts (Android's share sheet *Daten erfragen (Homes)*, a
  vCard, or the app's own picker *Kontakt fragen*) is asked for its own
  data as *Anna selbst fragen* does on its page. `POST
  /napi/kontakte/fragen`, `application/json` (≤ 16 KB):
  `{"name": "Anna Beispiel", "telefon": ["0151 23456789", …], "mail":
  ["anna@example.org", …], "uid"?: "…"}` (12 numbers and 12 addresses at
  most; more are ignored; an older app's `"anlegen"` is ignored). Any
  paired person (owner field test 2026-11-29: a person's contacts are
  their own, as since #402). Homes looks in the device person's **own
  Handy-Kontakte first** (the phone's mirror, `/<person>/handy-kontakte/`,
  `kontaktantwort.Eigene`; none when the phone mirrors none), then, for
  an admin only (as Für dich knows
  admins), in the household's shared address book (`HOMES_RADICALE_USER`'s,
  the one Kontakte lists). In each it finds the card by a number first
  (compared as `caldav.Telefon`, so `0151 …`, `+49 151 …` and `0049
  (0)151 …` are one), else by an e-mail address (any case), else by the
  name (`namen.Plain`: case, accents and punctuation aside); several
  found are narrowed by the later of these while some stay. `uid` picks
  the card instead (the answer to a 409), in the same order of books.
  Answers:
  - `200 {"ok": true, "wo": "eigen", "kontakt": "Anna Beispiel",
    "vorname": "Anna", "link": "https://<domain>/<token>", "text":
    "Hallo Anna, ich möchte deine Kontaktdaten … Der Link gilt 14 Tage und
    nur einmal: <link>", "fehlt": ["Adresse", "Geburtstag"], "telefon":
    "+4915123456789", "mail": "anna@example.org", "gueltig_bis":
    "2026-12-13T09:30:00Z"}` — `wo` where the card is: `eigen` (one's own
    Handy-Kontakte), `haushalt` (the household's book) or `neu` (in none,
    below). For a card, `link` is the one *Daten prüfen lassen* makes for
    it (it retires the person's open link for that card); the answer is
    told on Signal with the contact's page and is reviewed there, before
    → after against that card — one's own card's taken changes written by
    the phone (`/napi/kontakte/korrekturen`), a household card's into
    Radicale. `text` is the message the page's share sheet gets, in the
    request's `Accept-Language` (German where a word has no translation),
    `fehlt` what the card lacks as above (`[]` when nothing; the words, in
    this order: Mobilnummer, E-Mail, Adresse, Geburtstag), `telefon` the
    card's mobile number as E.164 with `+` for a WhatsApp
    (`https://wa.me/<digits>`) or SMS (`sms:`) link, `mail` its preferred
    (else first) e-mail address for a `mailto:`, each `""` when it has
    none; `gueltig_bis` when the link ends (RFC 3339, UTC).
  - `wo: "neu"` — in no book Homes may read: no step to add it anywhere
    (owner field test 2026-11-29). The link is made at once, a new
    person's (`kontaktantwort.Vorgefuellt`, 7 days, once) whose public
    form shows what the phone sent (the name as first and last name, one
    word a first name; each number that parses in the household's form,
    `+49 151 23456789`; each e-mail address whose syntax holds) under
    *Stimmen deine Kontaktdaten?*, to check and complete; a name is
    needed. Everything the answer gives counts as new
    (`Frage.Grundlage`), and it arrives as a *Kontaktdaten eintragen
    lassen* answer does: on Signal with its arrival card, for the
    person's own Handy-Kontakte, matched against those
    (`kontaktantwort.Kandidaten`) to merge or add. Nothing is written into
    an address book here. `text` greets the first name (*Hallo Emil, …
    prüfen, ob alles stimmt, und ergänzen, was fehlt? Der Link gilt 7 Tage
    …*), without one it is the new person's message; `kontakt` is the
    name, else the first number or address sent.
  - `409 {"ok": false, "error": "Zu Anna passen mehrere deiner Kontakte.
    Wähle den richtigen.", "kandidaten": [{"kontakt": "Anna Beispiel",
    "uid": "…"}, …]}` — in the household's book *… mehrere Kontakte im
    Haushalts-Adressbuch …*; send the same with the chosen `uid`; a `uid`
    in no book is `404` *Diesen Kontakt gibt es nicht mehr. …*.
  - Refusals, `{"ok": false, "error": <a German sentence>}`: `403` for a
    device without a person; `400` for a body that does not parse, or one
    without name, number and e-mail; `502` when Radicale does not answer
    (*Die Kontakte lassen sich gerade nicht lesen. …*); `503` when the
    box has no public contact page (`HOMES_KONTAKT_URL` unset) or the
    link could not be stored.
- Kontaktdaten eintragen lassen, for the app (owner 2026-11-28, from
  *Teilen per Berührung*; module `kontakte`, not served while it is off):
  a link for a person the household has no card of, where they enter
  their own data. `POST /napi/kontakte/einladen`, no body (one is
  ignored). Answers:
  - `200 {"ok": true, "link": "https://<domain>/<token>",
    "text": "Hallo, magst du mir deine Kontaktdaten geben? Trag sie hier
    ein, dann kommen sie in meine Kontakte. Der Link gilt 7 Tage und nur
    einmal: <link>", "gueltig_bis": "2026-12-05T09:30:00Z"}` — exactly
    these four fields. `link` is a link as *Daten prüfen lassen* makes
    (same token form, same public page), for an empty card; it works once
    and until `gueltig_bis` (RFC 3339, UTC, 7 days from now); several may
    be open at once (a new one retires none). `text` is the message for
    the share sheet, in the request's `Accept-Language` (German where a
    word has no translation), ending in `": " + link`. The answer waits
    for the device's person (Für dich, `/kontakte/antworten/<id>`),
    for their own Handy-Kontakte; nothing is written into an address book
    from here. Any paired person (owner 2026-11-28).
  - Refusals, `{"ok": false, "error": <a German sentence>}`, as
    `/napi/kontakte/fragen`'s: `403` for a device without a person; `503` when the box has no public contact page
    (`HOMES_KONTAKT_URL` unset; *Kontakte fragen geht auf dieser Box noch
    nicht …*) or the link could not be stored.
- Kontakt austauschen, for the app (owner 2026-11-28; module `kontakte`,
  not served while it is off): two phones touch or one shows a QR code;
  the app starts a session, hands its `link` to the other phone at once,
  asks *Was teilen?* and sets what the public page `/t/<token>` (above)
  shows, which follows live. Any paired person; a session belongs to the
  device's person, and another person's answers `404` as one that never
  was. Sessions are held **in memory only** (`internal/teilen`): a restart
  of Homes ends every session (its page then says *Link ungültig oder
  abgelaufen*); the Wi-Fi password never touches a disk or a log line,
  and what was released is wiped the moment a session ends or runs out.
  - `POST /napi/teilen`, body optional `{"vorname": "Michael"}` (the name
    the page shows from the start; none, or over 60 characters: the
    login's first part, capitalized) → `201 {"ok": true, "id": "<16
    characters>", "link": "<HOMES_KONTAKT_URL>/t/<token>", "gueltig_bis":
    "<RFC 3339, UTC>"}`. The token is 32 random bytes, base64url (43
    characters); only its SHA-256 is kept. A session lives 30 minutes from
    its start (`teilen.Dauer`), or until it is ended. At most 5 open per
    person (`429` *Du teilst gerade schon fünfmal. Beende eins davon, dann
    geht es wieder.*) and at most 20 started per person within an hour
    (`429` with `Retry-After: 600`, *Du hast in der letzten Stunde sehr
    oft geteilt. …*).
  - `PUT /napi/teilen/{id}` `{"vorname": "Michael", "karte": {"name",
    "mobil", "telefon", "mail", "adresse", "geburtstag", "firma",
    "spitznamen": ["…"], "profile": [{"plattform", "name"}]} | null,
    "wlan": {"ssid", "kennwort", "offen": false} | null, "eintragen":
    false}` → `200 {"ok": true}`. It sets the whole of what the page shows
    (a part left out or `null` is taken back): the app sends exactly the
    released fields; a field absent or `""` is not shown, a `karte` with
    none is none. `vorname` `""` (or over 60 characters) keeps the name. `geburtstag` is
    `YYYY-MM-DD` or `--MM-DD`; every card field at most 300 bytes, at
    most 12 nicknames and 12 profiles, each value 40 characters; `ssid`
    needed and at most 64 bytes, `kennwort` at most 128 (`400` *Ein Feld
    passt nicht: …*); a body that does not parse (at most 8 KB) is `400`.
    `eintragen: true` is any person's (owner 2026-11-28; it was an
    admin's while answers went to the household's book): the first such
    PUT makes one link of *Kontaktdaten eintragen lassen*
    (`kontaktantwort.Einladen`, for the device's person's own
    Handy-Kontakte, 7 days, once), kept for the session; its answer goes
    to that person's review exactly as that link's does (Für dich,
    `/kontakte/antworten/<id>`), and to the app's arrival card below.
  - `GET /napi/teilen/{id}` → `200 {"ok": true, "geoeffnet": bool,
    "eingetragen": bool, "gueltig_bis": "<RFC 3339>", "eingang"?: {…}}`:
    `geoeffnet` once the page (or its stream or .vcf) was fetched with
    GET, `eingetragen` once the guest sent the form of *Und du?*, and with
    it `eingang`, what came, for the app's arrival card: `{"id": "<the
    answer's id>", "name": "Erika Muster", "initialen": "EM", "felder":
    [{"art": "telefon"|"mail"|"adresse"|"geburtstag"|"firma"|"position"|"spitzname"|"profil",
    "wert": "<one line>"}], "kandidat"?: {"uid": "<the phone's lookup
    key>", "name", "gruende": ["mobil"|"telefon"|"mail"|"spitzname"|"name"]}, "stand":
    "offen"|"wartet"|"fertig"|"verworfen"}` — `kandidat` the most likely
    of the device's person's own Handy-Kontakte (`kontaktantwort.Kandidaten`,
    only while `offen`; none when they cannot be read); `stand` offen (not
    decided), wartet (taken, for the phone to write), fertig (the phone
    said it wrote it, or nothing was new), verworfen (dismissed on the
    review page).
  - `POST /napi/teilen/{id}/uebernehmen` `{"ziel": "<kandidat uid>" | ""}`
    → `200 {"ok": true, "name", "korrektur"?: {"id", "uid", "name",
    "aenderungen": [...]}, "namen"?}`: *In meine Kontakte* (owner 2026-11-28) — the
    answer decided in one tap for the device's person's phone
    (`kontaktantwort.InsHandy`): into their own card `ziel` (only what it
    lacks), or with `""` as a new contact (its name always); every change
    but a removal and the message is taken. `korrektur` is exactly one
    item of `GET /napi/kontakte/korrekturen`, for the app to write into
    the phone's contact at once and report as
    `POST /napi/kontakte/korrekturen/{id}`; none when nothing is new.
    `namen` (since 2026-11-30, while names do not go to the phone): the
    German line to show, the name to set on the phone by hand.
    Asked again while it waits: the same `korrektur` again. Allowed after
    the session ended (the answer outlives it). Refusals: `400` *Es ist
    noch nichts angekommen.* (or a body that does not parse); `409` *Das
    ist schon erledigt.*, and *Diesen Kontakt gibt es in deinen Kontakten
    nicht mehr. Leg ihn neu an.* for a `ziel` not in them; `502`/`503`
    *Deine Kontakte ließen sich gerade nicht lesen. …*; `404` another
    person's session. Nothing reaches an address book without this tap
    or the review page; *Später* in the app leaves it on Für dich.
  - `DELETE /napi/teilen/{id}` → `200 {"ok": true}`: ends the session at
    once; the page says *<Vorname> hat das Teilen beendet.* An ended one
    stays ended (`200` again).
  - Refusals, `{"ok": false, "error": <a German sentence>}`: `403` for a
    device without a person; `404` for an id that is not the device's
    person's (*Dieses Teilen gibt es nicht (mehr).*); `410` for GET and
    PUT once it ended or ran out (*Dieses Teilen ist schon vorbei. Starte
    ein neues.*; two hours later `404`); `503` when the box has no public
    contact page (`HOMES_KONTAKT_URL` unset).
- The phone's contacts (laib ADR 0029; optional in the app, behind
  Android's contacts permission): `POST /napi/kontakte`, `text/vcard`,
  all of the phone's contacts as concatenated vCards (≤ 64 MB, else 413),
  each with a `UID` (the app's Android lookup key; a card without is 400,
  naming it). Homes mirrors them, as its own Radicale account
  (`HOMES_RADICALE_USER`, which may read and write `<person>/handy-kontakte`
  and nothing else of the person's), into the device's person's address
  book `/<person>/handy-kontakte/` ("Handy-Kontakte", made when missing):
  each card at `<sha256(UID)[:32 hex]>.vcf`, written only when its text
  changed (Homes notes a hash of the phone's text on the card as
  `X-HOMES-INHALT`; a card stored under the old `X-HAUS-INHALT` is written
  once more on the next upload), and every card in the book the upload lacks deleted —
  the book is a mirror; an edit there is overwritten by the next upload.
  → 200 `{kontakte, neu, geaendert, entfernt}`. Refusals `{fehler}`: 403 a
  device of nobody, 409 an upload with no cards (a permission taken back
  never empties the mirror), an upload of that person already running, or
  the book changed under Homes (If-Match), 415 not `text/vcard`, 502 when
  Radicale refuses, 503 without Radicale (`HOMES_RADICALE_*`).
- The Homes account on the phones (haus#218; module `konto`, parts
  `kontakte` and `kalender`): the household's shared address books and
  calendars — what is in Homes' own Radicale account's home (the Haushalt
  calendar and address book, `familie-*`, the family's `abo-*`), never a
  person's own — as `GET /napi/gemeinsam/kontakte` (`text/vcard`, every
  card) and `GET /napi/gemeinsam/kalender` (`text/calendar`, one VCALENDAR
  per calendar named by `X-WR-CALNAME`, `X-HAUS-KALENDER` (its id, the last
  part of its path) and `X-HAUS-ART` (names the current app's parser reads:
  a rename goes app first), a month back and a year ahead, series
  expanded, and last `erinnerungen`, the open reminders as entries that
  ring), each with an ETag of its body (`If-None-Match` → 304). Writable
  since the owner's call of 2026-11-05: with `?schreibbar=1` the calendars
  come as stored instead — a series whole (RRULE, EXDATE, its changed
  instances with RECURRENCE-ID), the alarms with it — each VEVENT with
  `X-HOMES-ETAG` (its object's ETag) and each calendar the phone may write
  with `X-HOMES-SCHREIBBAR:TRUE` (not a mirror, `abo-*`, nor
  `erinnerungen`); and each card that can be written back carries
  `X-HOMES-ETAG` (a card sharing its file with others has none: read only).
  Each card with a UID carries the contact's links (owner 2026-11-05), made
  when served and never stored: `homes-dokumente.URL;TYPE=homes:<HOMES_PUBLIC_URL>/kontakte/<uid>/dokumente`
  with `homes-dokumente.X-ABLabel:Dokumente`, the same for `nachrichten`,
  and `fotos`, each only where its backend is on the box. A card without a
  PHOTO gets the face of its Immich person (with `HOMES_IMMICH_KEY`), a
  JPEG of at most 96 px from Homes' cache, as
  `homes-foto.PHOTO;ENCODING=b;TYPE=JPEG;X-HOMES=immich:<base64>` (vCard
  4.0: `…;MEDIATYPE=image/jpeg;X-HOMES=immich:data:image/jpeg;base64,…`).
  A card a phone sends back loses every URL that is one of its UID's links
  (on any host), and the face Homes made: a PHOTO in a `homes-` group,
  with `X-HOMES`, or with exactly the bytes Homes serves for it; the
  person's own URLs stay, and a PHOTO of their own replaces the stored one
  (a card sent without one keeps it).
  `PUT|DELETE /napi/gemeinsam/kalender/{kalender}/{uid}` (`text/calendar`,
  a VCALENDAR with the VEVENT of that UID) and `PUT|DELETE
  /napi/gemeinsam/kontakte/{uid}` (`text/vcard` 3.0, the VCARD of that UID)
  write one, found by its UID (in the calendar `{kalender}`; in any shared
  address book, a new card into the Haushalt's). PUT with `If-None-Match:
  *` makes it (201), with `If-Match: <its X-HOMES-ETAG>` changes it (200):
  `{uid, kalender, etag}` and the `ETag` header, the version the phone
  keeps for its next write. Of what the phone sends Homes takes only what
  a phone shows — an appointment's SUMMARY, LOCATION, DESCRIPTION,
  DTSTART, DTEND, DURATION, RRULE, EXDATE and VALARMs; a card's FN, N,
  TEL, EMAIL, ADR, ORG, TITLE, BDAY, NOTE, URL — in place of the stored
  ones; everything else stored stays (attendees, Homes' `X-HOMES-*`, a
  series' changed instances, a card's photo and IBANs), and Homes writes
  DTSTAMP and LAST-MODIFIED (REV) itself. DELETE with `If-Match` puts it
  into the Papierkorb (30 days; *Rückgängig* under „Gelöscht, noch 30 Tage
  zurückzuholen“ on *Deine Kalender*, for everyone) and removes it (204).
  Another version than the phone's — changed in Homes or on another phone,
  or gone — is 412 with the one Homes has as the body and its `ETag` (an
  empty body: it is gone): the phone drops its own and takes that. Refusals
  `{fehler}`: 428 without exactly one of `If-Match` and `If-None-Match: *`
  (a DELETE: without `If-Match`), 403 a calendar the phone does not write,
  400 a body without that UID's VEVENT or VCARD (or a card that shares its
  file), 502 when Radicale refuses, 503 without Radicale or (DELETE) without
  the Papierkorb. Every write changes Radicale's ctag, so the other phones
  get the `gemeinsam` frame within `SharedEvery`.
- The phone's positions, passed on to Reitti (owner 2026-11-02; optional
  in the app, its own switch and background-location permission): the app
  records where its person was and sends the points in batches to `POST
  /napi/standort {punkte:[{zeit (RFC 3339), breite, laenge, genauigkeit
  (m), hoehe?, tempo? (m/s)}]}` (≤ 1000 points, ≤ 2 MB). Homes passes them
  on, inside the box, to Reitti's Overland ingest (`POST
  <HOMES_REITTI_URL>/api/v1/ingest/overland`, GeoJSON points) with the
  device's person's own Reitti token (`Authorization: Bearer`), and
  answers 200 `{angenommen, verworfen}` only once Reitti said
  `{"result":"ok"}`; a point without a readable time, a place on earth or
  an accuracy is left out and counted (`verworfen`). The app keeps a batch
  on every other answer and sends it again: 409 `{fehler, grund:
  "kein_schluessel"}` before the person connected Reitti, 409 `grund:
  "schluessel_abgelehnt"` when Reitti refuses the token (401/403), 503
  `grund: "reitti_weg"` with `Retry-After: 300` when Reitti does not take
  them (no answer, an error, a redirect, a 2xx without its `ok`), 503
  `grund: "nicht_eingerichtet"` without `HOMES_REITTI_URL`. `GET
  /napi/standort` → `{verbunden, seit?}`, never the token. The token: the
  person pastes it once on the page *Standortverlauf* (`/standort`, under
  Mehr when the box has Reitti); Homes checks it with an empty batch
  (Reitti says yes only to a token it knows with a device attached), keeps
  it in `HOMES_DATA/reitti-konten.json` (0600) for that person alone, never
  logs or shows it. With it Homes keeps the newest point's time of each
  batch Reitti took (`zuletzt`, never past now; an imported history does
  not count). Once connected the page leads with *Zeitleiste öffnen* (into
  Reitti), then one line of state (*Verbunden · zuletzt aufgezeichnet
  heute 17:40*, or *Verbunden seit …* with the step in the app while no
  point has come), and ends with a quiet, asked *Trennen*. No intro
  sentence on either state (owner 2026-11-08: state and one action); the
  app's „Öffnen“ row opens Reitti itself and carries the state line
  (`/napi/einrichtung` `ziel`, `stand`), *Trennen* stays here.
- An old location history, shared to the app (owner 2026-11-03,
  *In den Standortverlauf übernehmen*): Google Maps' on-device export
  (`Timeline.json`, Android `{semanticSegments}` and the iPhone's array),
  Google Takeout's `Records.json` (`{locations}`) and, from older
  Takeouts, the Semantic Location History's monthly files
  (`YYYY/YYYY_MONTH.json`, `{timelineObjects}`: a `placeVisit` is its
  place at start and end, an `activitySegment` its start, its
  `simplifiedRawPath` points with their times or else its waypoints spread
  evenly over its time, and its end), GPX (`<trkpt>`) and GeoJSON (a
  FeatureCollection of Points with a time) — or a ZIP of them, a whole
  Google Takeout (owner 2026-11-04). In a ZIP every `.json`, `.gpx` and
  `.geojson` is looked at, in any folder and known by its content, never by
  the folder's name (Takeout names it in the person's language). A Takeout
  comes in parts (2 GB each by default, up to 50 GB), each file whole in
  one part, and each part is its own import: Homes keeps the hours raw
  points (Records.json, Timeline.json, GPX, GeoJSON) came for, per person
  across imports (`HOMES_DATA/standort-import/<person>/roh.json`, written
  once Reitti took them), and takes the Semantic files' points only for
  hours none did — so where Records and the Semantic Location History
  overlap, in one ZIP or across parts, Records' points come over (a ZIP's
  raw files are read before its Semantic ones; a Semantic part imported
  before its Records part keeps its points beside Records'). Raw points
  always go; Reitti keeps a point it has once. A Takeout part with no
  history ends `fertig`, gently: „In diesem Teil steckt kein
  Standortverlauf – vermutlich im anderen Teil der Google-Sicherung. Teile
  die andere ZIP auch.“ The ZIP is read from the staged file member by
  member, never whole (at most 20,000 members and 40 GB unpacked). Reitti reads the
  Google formats only on its logged-in settings page (`/settings/import/…`,
  session and CSRF; its token filter covers `/api/` only), so Homes reads
  each file itself, point by point as Reitti's own importers do (v5.9.0:
  the same points — a visit is its place at start and end, a path its
  points; the same default accuracies; `rawSignals` and activities are not
  points there either) and hands them in batches of 25,000 to Reitti's
  token import `POST <HOMES_REITTI_URL>/api/v1/geojson/import` (multipart
  `file`, a FeatureCollection) with the person's token. Reitti files them
  into the timeline after its grace time (5 min); a point it has (same
  device, same second) is kept once, so an import sent again adds nothing
  twice. The file comes like a backup: `POST /napi/standort/import {name,
  groesse}` → 201 `{id, offset}` (the same name and size again resume; 409
  `{fehler, grund: "kein_schluessel"}` before the person connected Reitti;
  413 over 50 GB; 507 without room for it and 1 GB beside), `HEAD /napi/standort/import/{id}` →
  `Upload-Offset`, `PATCH /napi/standort/import/{id}` with `Upload-Offset`
  and `application/offset+octet-stream` (≤ 16 MB a piece) → `{offset,
  fertig}`; the piece that makes the file whole starts the import. `GET
  /napi/standort/import/{id}` → `{stand: hochladen|laeuft|fertig|fehler,
  name, groesse, gelesen, format, dateien?, punkte, besuche, von?, bis?,
  text?, fehler?, grund?}`: `format` is `zip` for a ZIP and `dateien` how
  many of its files gave points; `text` is the end in one sentence
  („12.345 Orte von März 2014 bis Dezember 2024 übernommen …“, from a ZIP
  „Aus 3 Dateien 48.210 Orte …“), `fehler` why not (`grund`
  `format` — also a ZIP, no Takeout's, with no history Homes knows, „In der ZIP ist kein
  Standortverlauf, den Homes kennt. Es gehen: …“ —, `keine_orte`, `schluessel_abgelehnt`, `reitti_weg`,
  `kein_schluessel`). One import runs at a time; a Homes restarted
  mid-import goes on at the next GET. The file
  (`HOMES_DATA/standort-import/<person>/<id>.teil`) is deleted when the
  import ends, however; its state is forgotten after seven days.

- The Haushalt MCP source (laib ADR 0017, haus#11): `POST /mcp/haushalt`,
  laib's MCP shape (JSON-RPC over POST: `initialize`, `tools/list`,
  `tools/call`), for the Bote and Claude. Only `Authorization: Bearer
  <HOMES_HAUSHALT_TOKEN>` gets in; without that variable it refuses everyone.
  It is not a page and not behind Caddy: the Bote calls the host port from
  its pod (laib ADR 0012 §4; the template publishes 8650 `lan: false`, the
  firewall keeps the LAN out), so no proxy secret and no Authelia bypass.
  A tool is listed only when its backend is set:
  - `HOMES_RADICALE_URL` + `HOMES_RADICALE_USER` + `HOMES_RADICALE_PASSWORD`
    (CalDAV): `termine(von, bis?)`, `termin_anlegen(titel, beginn, ende?, ort?)`,
    `erinnerungen()`, `erinnerung_anlegen(text, wann)` (a VTODO due then,
    with a display alarm). Reads cover every calendar of the account that
    holds the component (found by PROPFIND). Writes go to one calendar
    only: `HOMES_RADICALE_CALENDAR` (`/<owner>/<collection>/`, read too) when
    set, else the one named `Haushalt`, made on the first write when
    missing. No request goes to a host other than `HOMES_RADICALE_URL`'s.
  - The same Radicale account (CardDAV): `kontakte_suchen(text)` (name,
    nickname, organisation, email, or a number of three digits or more,
    however either side writes it: `0170 …`, `+49 170 …` and `0049 170 …`
    are one number, a `+`/`00` query must match the whole international
    number, any other is a piece of it; the house's calling code is
    `HOMES_PHONE_COUNTRY`, default `49`; ten hits with phone, email and
    birthday),
    `kontakt_lesen(kontakt)` (one contact whole: every number and email,
    ten of a kind, the birthday, the postal addresses (`ADR`, as a letter
    has them) and its page `<HOMES_PUBLIC_URL>/kontakte/<uid>` when
    `HOMES_PUBLIC_URL` is set; found by its UID, else its whole name in any
    case, else the search above; when several match, the answer names ten
    with their UIDs and shows none whole),
    `kontakt_anlegen(name, telefon?, email?, geburtstag?)` (a vCard 4.0
    with a random `urn:uuid` UID; `geburtstag` `JJJJ-MM-TT` or `--MM-TT`),
    `kontakt_ergaenzen(firma, ansprechpartner?, telefon?, email?, iban?,
    bank?, kontoinhaber?, anschrift?)` (`anschrift` an object `{strasse, plz, ort,
    land?}`, `land` default `DE`) (haus#163, for laib's paperless helper: a firm from a
    document). It finds the card by ORG or FN equal to `firma` (case and
    spaces ignored), else the same email, else the same IBAN (`X-IBAN` or
    one in the note); several at one step narrow to the `CATEGORIES:Firma`
    card, else nothing is written (`mehrdeutig`). None: a new card with
    ORG = FN = firma, `CATEGORIES:Firma`, TEL, EMAIL, `ADR;TYPE=WORK`, `X-IBAN` and one NOTE
    (`Ansprechpartner: …`, then the account as a block: `Bank: …`,
    `Kontoinhaber: …`, `IBAN: …` in groups of four). `bank` and
    `kontoinhaber` are the document's words and go only with a valid IBAN
    (else `abgelehnt`); the bank is not looked up from the IBAN. No link to
    the document is written (a `quelle` an older caller sends is ignored):
    the contact page's „Dokumente“ link finds them (#281, owner
    2026-11-05). One: only what is missing is added — a second TEL or
    EMAIL, an empty contact person, IBAN or address (only when the card has
    no ADR), the bank and account holder of the IBAN it has (above its
    `IBAN:` line); a value there is never changed (another address is
    `vorhanden`, the stored one in `gruende`), a different IBAN is never written (`abweichend`, the caller
    marks the document `prüfen`), and a card without `CATEGORIES:Firma`
    (one the family made) gets nothing (`abgelehnt`). The IBAN must pass
    mod 97, a German PLZ five digits; a phone, email, IBAN or address that
    is none is refused for itself.
    The answer is a German line, then one JSON line:
    `{"status": "angelegt|ergaenzt|unveraendert|mehrdeutig", "kontakt":
    "<uid>", "felder": {"firma": …, "telefon": …}, "gruende": {…}}`, each
    given field `angelegt`, `ergaenzt`, `vorhanden`, `abweichend` or
    `abgelehnt`. It writes back only over the ETag it read; a phone's edit
    in between is read again once.
    `firmenkontakte()` and `kontakt_entfernen(kennung)` (owner 2026-11-09,
    for Dokumente's `kontakte_aufraeumen.py`: one firm made twice becomes
    one). `firmenkontakte` answers a German line, then one JSON line
    `{"kontakte": [{"kennung", "name", "org", "telefon", "email", "iban",
    "anschrift": [{strasse, plz, ort, land}], "notiz", "von_hand"}],
    "teilweise"}`, every `CATEGORIES:Firma` card; `von_hand` is a card no
    longer carrying Homes' PRODID (a phone that edits a card writes its
    own). `kontakt_entfernen` deletes one such card over the ETag it read,
    only when it is a firm card and still as Homes wrote it; anything else
    is refused with the reason. The caller carries the values first with
    `kontakt_ergaenzen`.
    `handy_firmen()` (owner approved 2026-11-09, for Dokumente's
    `kontakte_nachlesen.py`: a household firm card's empty phone, e-mail
    and address from the owner's own phone): the same JSON line as
    `firmenkontakte`, over the Immich key owner's own Handy-Kontakte
    (`/<login>/handy-kontakte/`, the login gesichter's `Wessen` names) and
    nobody else's book; only firms (category Firma, an FN that is its ORG,
    or an ORG without a person's N), without their notes; no owner known:
    an empty list. Read only.
    `telefon_vereinheitlichen(apply?)` (owner 2026-11-09): every number of
    the household's cards in one form, DIN 5008 international
    (`+49 541 564890`, `+49 800 41001516`, `+49 151 23456789`), hand-edited
    cards too (household data, not a person's own book); each `TEL` line
    keeps its parameters (`TYPE=CELL`, `WORK`, `FAX`). The area code is set
    apart only where Homes knows it for sure (`haushalt.Telefon`: mobile
    15x–17x, 0180x, 0700/0800/0900, the two- and three-digit areas, four
    digits for any other area outside 03…); an area in 03… is
    `+49 <rest>` unsplit. A number that is not a German one Homes reads for
    sure (another country, no area code, letters, a length no such number
    has) stays as written and is listed under „Unklar“. Without `apply`
    (or `false`) a dry run: a German count, then „Neu:“ lines
    `<Name>: <alt> → <neu>` and „Unklar:“ lines; with `apply: true` the same,
    each card written line by line over the version read, a card that could
    not be written under „Nicht geschrieben:“. `kontakt_anlegen`,
    `kontakt_ergaenzen` and an accepted number of „Kontakt prüfen lassen“
    on a household card write the same form; numbers are compared by their
    digits (`caldav.Telefon`), so a new form never makes a second line.
    No other tool changes a contact: until identity per person (below), the
    Bote writes with one account over every address book it can read, and a
    changed card on someone's phone cannot be taken back the way a new one
    can be deleted; `kontakt_ergaenzen` only adds, and only to the firm
    cards Homes made. Once, at start, Homes takes the `Quelle: <link to a
    Paperless document>` note lines it used to write out of those firm
    cards, every other line kept; each changed card is copied as it was to
    `HOMES_DATA/kontakte-quelle/<uid>.vcf` first (to put back: write it to
    its place in Radicale, or import it on a phone), and
    `HOMES_DATA/kontakte-quelle/fertig` marks it done; the log says how
    many cards changed.
    Once, at start too (owner 2026-11-28, the rename from Haus): the
    cards whose PRODID is still `-//mdopp//Haus Haushalt//DE` get Homes'
    `-//mdopp//Homes Haushalt//DE` over the ETag read, every other line
    kept, so `von_hand` stays as it was; with them `ansicht.json`'s and the
    Papierkorb's `/haus/…` calendar paths become `/<HOMES_RADICALE_USER>/…`
    and usage-metrics' counts under app `haus` are copied to `homes` day by
    day (`cmd/homes/umbenennen.go`; `HOMES_DATA/umbenannt/<step>` marks a
    step done, the log says how much changed; a step that fails is tried
    again with a growing pause, the local ones at the next start).
    Reads cover every address book of the account; writes go to
    `HOMES_RADICALE_ADDRESSBOOK` when set, else the address book named
    `Haushalt`, made on the first write at `/<user>/haushalt-kontakte/`.
    A read stops at 5000 cards, 64 MB per address book or the 15 s
    timeout (after the first card) and says so. No redirect is followed.
  - `HOMES_DOKUMENTE_URL` (Dokumente's listener, the bearer is
    `HOMES_HAUSHALT_TOKEN`): `letzter_scan()`, when the person's last scan
    was, its pages and documents, and `scan_aendern(aktion: ein_dokument |
    wieder_trennen | umbenennen, titel, nummer)`. Dokumente does it, only to
    a stack that person started, and answers in German what is done or only
    under way; a refusal is the tool's error. Who the person is and the
    message they replied to (`person`, `zitat`) are in no schema: the Bote's
    own code (laib's plugin laib-scan) sets them over whatever the model
    said, and without a person Dokumente changes nothing.
  - `HOMES_PAPERLESS_URL` + `HOMES_PAPERLESS_TOKEN` (a Paperless API token;
    what its user may see is what the Bote sees): `dokumente_suchen(text)`,
    without text the ten last added, whatever date is on them, else
    Paperless's own full text search (no index of Homes'), at most 20 hits
    with date, correspondent, title, five tags and, when `HOMES_PUBLIC_URL`
    and `HOMES_PAPERLESS_PUBLIC_URL` are both set, a link to the document's
    page on Homes, `<HOMES_PUBLIC_URL>/dokumente/<id>`, which sends the
    person on to Paperless. Read-only (GET only), no redirect followed, the
    token never in an answer.
    `vertraege_finden(frage)` answers from a contract's Paperless fields
    (Anbieter, Kündigungsfrist, …), always with the document's link. A
    contract is a document whose document type is named in
    `HOMES_VERTRAG_ARTEN` (comma-separated; default `Vertrag,
    Versicherungsschein`, as dokumente's `VERTRAG_TYPEN`), never one by a
    tag: the Bereich tag „Versicherung“ only orders (owner, 2026-11-06).
  A backend that does not answer (refused, timed out) is a plain tool
  error, `Radicale antwortet gerade nicht; später noch einmal versuchen`
  (or Paperless), its detail in Homes' log; any other answer it did not
  expect says the status.
  - `HOMES_NOTES_DIR` (the share's `notes` folder): `notizen_suchen(text)`,
    `notiz_lesen(titel)`, `notiz_anlegen(titel, text)`. A note is
    `<slug>.md`, `# Titel` first, never written over an existing one (`-2`,
    `-3`; a share without hard links is an error); no name reaches outside
    the folder, hidden files and folders are never notes, a search reads at
    most 5000 files and 64 MB and says when it stopped early.
  - The memory library (haus#13), `HOMES_QMD_URL` with the notes folder:
    `notizen_finden(text)`, the notes by meaning, eight at most, each with
    its title, file, a passage and, with `HOMES_PUBLIC_URL`, its page
    `<HOMES_PUBLIC_URL>/notizen/<file>`; the same cut and tidy-up as the
    page (the tidy-up may take 3 s here: the Bote waits anyway), reduced
    to words the same way, and the answer's first line says so. With the
    documents in the library it finds documents too, in the same eight,
    each as `## Dokument: Titel (Datum, Absender)`, a passage and its page
    `<HOMES_PUBLIC_URL>/dokumente/<id>`; Paperless not answering is the
    answer's first line (*Die Dokumente antworten gerade nicht; gesucht
    wurde nur in den Notizen.*), the notes follow.
  Times are local (`TZ`, e.g. `Europe/Berlin`): `JJJJ-MM-TT` or
  `JJJJ-MM-TTTHH:MM`. Homes keeps nothing of it (ADR 0017 §3): a note is a
  file the family syncs, a reminder an entry on their phones; the one
  index is the memory library's, qmd's, and the word search reads the
  files. Identity per person (the
  person's own calendar, laib ADR 0017 §3) comes next.

- The memory library (haus#13, laib ADR 0017 §3): one search by meaning
  over the notes, for the Notizen page and the Haushalt alike. It is qmd
  (github.com/tobi/qmd), which Laib runs in Homes' pod (laib#195) with its
  own small embedding model on the CPU, refreshed by a timer, behind the
  Vermittler (laib#198), a small server on qmd's SDK that adds each hit's
  cosine. Homes reads its address from `HOMES_QMD_URL`
  (`http://127.0.0.1:<port>`: it has no auth, so it must listen on
  127.0.0.1) and the notes' collection from `HOMES_QMD_COLLECTION`
  (default `notizen`). Homes sends only typed searches, words and meaning,
  with rerank off (a plain query pulls in a 1.7B model and the reranker,
  the slow path), and asks `GET /status` whether the vectors are there;
  qmd gets 2.5 s of a search, the word search the rest. A hit is a note
  only when its path is a plain file name inside the notes folder; what
  qmd names elsewhere, hidden, linked out or deleted is left out. Without
  the notes folder there is no library.
  - **The documents.** Paperless has read every document already (its
    OCR); Homes feeds that text into qmd as its own collection,
    `HOMES_QMD_DOCUMENTS` (e.g. `dokumente`, never the notes' own), which
    counts only with Paperless set. `homes export-documents`, a one-shot
    command the refresh timer runs before `qmd update`, mirrors what
    Homes' Paperless user sees into `HOMES_DOCUMENTS_DIR`: one
    `<id>.md` per document, `# Titel`, then `Datum:`, `Von:` and
    `Schlagworte:`, then the text (at most 2 MB). A file whose time is
    the document's last change is not read again; a document deleted in
    Paperless (or no longer shown to Homes' user) is deleted from the
    folder; Paperless failing leaves the folder as it was and is not the
    refresh's failure (only a folder Homes cannot write is). A search asks
    qmd for both collections; every document it names is checked against
    Paperless in one request (`id__in`, at most 1.5 s, the start of its
    text with it): one deleted since is left out and sets no bar, and
    what a hit shows (title, date, sender, its page) is Paperless's as it
    is now. The cut and the tidy-up cover notes and documents together,
    at most the caller's number of hits in all. When the search by
    meaning cannot answer, or nothing is close, the documents come from
    Paperless's own full text search, any meaningful word of the question
    (`Wort OR Wort`). Paperless not answering leaves the documents out and
    says so; the notes' answer stands.
  - **The cut.** qmd ranks some note first for any question, nonsense
    too, so a hit by meaning is shown only when its cosine is at least
    0.30 and at least 0.75 of the best hit's, in qmd's order (measured on
    44 questions and 10 nonsense ones: 42/44 found, 9/10 nonsense
    emptied). Nothing over the cut: the word search, said as "no note
    fits", not as the search being down (page and Haushalt alike).
  - **The tidy-up**, optional and never blocking: with more than one hit
    left and `HOMES_LLM_URL` (the model proxy's OpenAI base, `…/v1`),
    `HOMES_LLM_MODEL` (the house model, `gemma-4-e4b`) and `HOMES_LLM_KEY`
    all set, Homes reads the lease (`GET /api/model-lease`, no key) and
    asks the house model which hits answer — only when the lease says
    that model is ready, or no window is held and it is the default
    (nobody holds the card; not loaded yet only runs out the budget),
    never taking the lease, never naming
    another model, so it never makes the card swap. One call,
    temperature 0, the answer held to `{"ids":[…]}`, each hit as its
    title and about 700 characters of the note; at most 1.2 s on the
    page, 3 s in the Haushalt. A refusal, no answer in time, an answer
    that is not one, or an empty list keeps the cut's hits: the cut
    already let only close notes through, and the model said "none" when
    a passage missed the answer, not when the note did.

- The app's Sprechen tile (owner 2026-12-06: a tap listens at once, the
  answer right there), with the `sprechen` module on (the Bote set; off,
  both paths are `/napi`'s 404), for any paired phone, as its person:
  - `POST /napi/sprechen/hoeren`, a 16-bit mono PCM WAV (≤ 8 MB) →
    `{"text"}`, heard as the Aufträge' dictation hears (the same code,
    `hoeren`): 503 *Zuhören geht auf dieser Box noch nicht: es gibt keine
    Spracherkennung.*, 422 nothing heard, 400 not such a WAV, 413 too
    long, 504 after 90 s, 502 the speech-to-text failed; nothing kept;
  - `POST /napi/sprechen` `{"text"}` (≤ 1000 characters) → `{"antwort",
    "erledigt"?, "wahl"?, "hinweis"?}`. Home Assistant's own intents hear
    it first (`conversation.home_assistant`, within 8 s; field report
    2026-12-07: the light switched at once and the sheet then waited half
    a minute for the model): what HA did or answered is `antwort` at once,
    `erledigt: true` when it switched something; the Bote is not asked.
    Anything HA does not understand, or HA failing, is one sentence to the Bote as the field sends it
    (`bote.Zug`, the same waits: 150 s for the first sign of life — a tool
    call, a thought or a word —, 10 minutes in all; the person's memory scope), `antwort` the reply as it came
    (Markdown; the app renders it), `wahl` its choices when its last line
    was `wahl: ["…", "…"]` (that line taken off), `hinweis` *… ist mit der
    Antwort nicht fertig geworden; hier bricht sie ab.* when it broke off.
    No reply is `{"fehler"}`: 503 *Homes antwortet gerade nicht. …*, 504
    *Homes hat nach zweieinhalb Minuten noch nicht geantwortet. …* (or
    *… hat zehn Minuten daran gearbeitet und ist nicht fertig geworden. …*
    when it worked past the whole wait), 400 empty or too long. Counted as
    the field's `sprechen.senden`, never what was said.
    From outside the house (ADR 0009 §4) nothing here can switch: Home
    Assistant is asked only for its dry run, and a sentence it would switch
    on is 409 `{"grund": "draussen", "fehler", "seite"}` with the device's
    page; everything else goes to the Hermes without a switch (laib's
    `bote-unterwegs`, `HOMES_BOTE_UNTERWEGS_URL` and `HOMES_BOTE_UNTERWEGS_KEY`), and an
    `antwort` that was asked to switch ends with the sentence and carries
    `grund` and `seite` too. Without that Hermes: 409 for every sentence.
  - A followed turn (owner 2026-12-07, 23:40: a research question ran
    minutes and he saw only waiting, „Aber auch eine gewisse Transparenz
    zum User hilft.“): `POST /napi/sprechen` `{"text", "verfolgen": true}`
    from a phone with a person answers HA's sentence as above, and
    otherwise at once 202 `{"zug", "stand": "laeuft"}` (429 *Es laufen
    schon drei Fragen von dir. …* with three running). `GET
    /napi/sprechen/zug/{id}` → `{"zug", "stand": "laeuft"|"fertig"|"fehler",
    "sekunden", "schritt", "jetzt"?, "zuletzt"?, "lang"?}` and at the end
    the fields of the answer above (`antwort`, `wahl`?, `hinweis`?) or
    `fehler`. `jetzt` is the step now in plain German, `schritt` the tool
    calls so far, `zuletzt` the up to three steps before, oldest first;
    `lang`, once it runs half a minute, the sentence the sheet shows: *Das
    ist eine längere Recherche – du kannst die App verlassen, die Antwort
    kommt als Nachricht.* (*… die Antwort erscheint hier, sobald sie da
    ist.* without bote-notify). Only the person who asked (anyone else's,
    or one forgotten after an hour, 404 *Diese Frage kennt Homes nicht
    mehr. …*). When a turn of over half a minute ends and its sheet has
    not asked for 15 s, its answer (or why there is none) goes to the
    person's chat through bote-notify (laib ADR 0022 §3): *Homes zu deiner
    Frage „…“:* and the answer, cut to bote-notify's 1000 characters with
    *… Den Rest liest du in der Homes-App unter Sprechen.* The steps come
    from Hermes' stream (v0.22.2: `event: hermes.tool.progress`, `event:
    hermes.status`, `delta.reasoning_content`; `bote.Verlauf`): *Schaut in
    Home Assistant nach*, *Schaltet in Home Assistant*, *Sucht im Netz:
    „<the search's words>“* (Frage's `query`), *Liest eine Seite* / *Liest
    3 Seiten*, *Schaut in Kalender und Notizen nach*, *Fragt die Box*,
    *Schaut in die Automationen*, *Schaut in sein Gedächtnis*, *Sucht in
    früheren Gesprächen*, *Plant die nächsten Schritte*, *Fasst das
    bisherige Gespräch zusammen*, *Arbeitet daran* (any other tool), then
    *Schreibt die Antwort*; before the Bote's first sign after 4 s *Lädt
    das Sprachmodell (ca. 20 s) …* while laib's lease says the model loads
    (`state: preparing` or `loading`, read with the household model's
    `HOMES_LLM_*`), else *Wartet auf das Sprachmodell …*. Never a tool's
    raw name, its arguments or a status' text.
- The Sprechen field (haus#12, laib ADR 0016; owner 2026-11-07: „Die
  Möglichkeit des Chats soll bleiben!“; 2026-12-06: Start has a *Sprechen*
  tile, *Sag Homes …*, the app the same): on `/sprechen` (one line and one
  round button: the arrow with text, the microphone on an empty field, the
  stop square while it records — the app's input; no explanation before
  the first sentence), while the Bote is set
  (`HOMES_BOTE_URL`, the Bote's OpenAI base `http://host.containers.internal:8642/v1`,
  and `HOMES_BOTE_KEY`, Hermes' `API_SERVER_KEY`; laib renders the key only
  with the Bote installed, laib#215: no key, no field, no word about it).
  One line and the arrow, a plain form post that works without script;
  the page's script (haus#63; owner 2026-12-06 for the rest) sends it in
  the background instead: the sentence shows at once as the person's
  bubble, marked *wird gesendet …*, and the field is empty at once; once
  Homes says it arrived the mark goes and *Homes denkt nach …* (the
  assistant's name) runs with the seconds, then the reply in pieces as it
  comes, then the exchange as a reload would show it — or the plain line,
  never silence. A sentence that never arrived (no answer within 20 s, no
  network, a refusal) keeps its bubble, marked *nicht gesendet*, with
  *Nicht gesendet: Homes hat nicht geantwortet. Deine Nachricht ist noch
  hier.* (*… dieses Gerät ist gerade offline …*) and *Nochmal senden*;
  only then its text goes back into an empty field. A reply that grows
  keeps a reader at the page's end there and leaves one who scrolled up
  where he is. On Start, where Homes can hear, the *Sprechen* tile listens
  at once when tapped (it says *Hört zu … 0:03* and shows the stop square;
  a second tap ends, at most 30 s), the words go as above and the
  exchange appears under the tiles; the first time, before any tap, its
  line says *Tippen, sprechen, noch einmal tippen.* (the browser's
  `localStorage`). Without script, a microphone or speech-to-text it is
  the link to `/sprechen`. `POST /sprechen`
  takes it only from a person on Homes' own page (#35's rule) and sends it
  to the Bote's `/chat/completions` as one chat completion: the person's
  login (`Remote-User`) and, quoted after it without quotes or brackets
  of its own, their name (`Remote-Name`, which a person may set
  themselves) in a system line, because
  Hermes' API server has no per-person field and layers system lines on
  top of the Bote's SOUL, and `X-Hermes-Session-Key: homes:<login>`, the
  person's memory scope. No model named, one sentence at a time: the Bote
  does not see the page's earlier exchange. Homes asks with `stream: true`
  and reads OpenAI's server-sent events (a Bote answering in one piece is
  one piece). A post that accepts `text/event-stream` (the script) gets
  server-sent events back: `{"angekommen":true}` at once, `{"schritt":
  {"jetzt","schritt","zuletzt","lang"?}}` whenever the turn's step changes
  (the same steps as the app's followed turn; the page shows the step and
  its count under *… denkt nach*, the steps before folded as *Letzte
  Schritte*, and past half a minute the `lang` sentence; a page left
  during such a long turn gets its answer in the person's chat), a comment
  beat after 15 s without one, `{"stueck":…}` per piece, and
  `{"fertig":…}`, the exchange's HTML. A plain post gets 303 to
  `/sprechen`, which shows the person's last exchange (in memory, per
  person): their words, the reply under the assistant's name, its Markdown
  rendered as notes are (`internal/markdown`: headings, lists, bold,
  italic, code, links out to http(s) only; HTML in it stays text). A reply
  whose last line is `wahl: ["…", "…"]` (2–5 strings, the Werkstatt's
  agreed form) shows the choices as buttons under it and not the line;
  each posts its words as the person's next message (with script in
  place, then the buttons go). Homes relays and
  decides nothing (haus#1). Leaving the page does not stop the wait: the
  reply is kept for the person's next look. It waits 150 s for the first
  word (the first message after a model reload takes 40–50 s, with a tool
  more), and a reply under way up to 5 minutes in all; then, with the assistant's name, *Homes hat nach zweieinhalb Minuten
  noch nicht geantwortet. Vielleicht passiert es trotzdem noch: schau nach,
  bevor du es noch einmal schickst.* (a reply cut off keeps what came and
  says *… ist mit der Antwort nicht fertig geworden; hier bricht sie ab.*).
  A Bote down, refusing the key or
  failing its run: *Homes antwortet gerade nicht. Versuch es gleich noch
  einmal.*, the error in the log. Over 1000 characters is refused plainly;
  empty sends nothing.
  The microphone beside the field (haus#63), with Home Assistant and
  `HOMES_STT_PROVIDER` set (HA's speech-to-text, e.g. `stt.faster_whisper`,
  Whisper on the box; `HOMES_STT_LANGUAGE` as the provider names it,
  default `de`); without them, no button. The browser records (Web Audio,
  no browser speech service), at most 30 s, as a 16 kHz 16-bit mono WAV,
  and posts it to `POST /sprechen/hoeren` (a person, Homes' own page, at
  most 2 MB); Homes passes it as it is to HA's `POST /api/stt/<provider>`
  (`X-Speech-Content: format=wav; codec=pcm; sample_rate=…; bit_rate=16;
  channel=1; language=…`) and answers `{ok:true, text}`, which the page
  sends like typed words; nothing is kept. No words is one line
  (`{ok:false, says}`): *Nichts verstanden. …*, *Die Spracherkennung
  antwortet gerade nicht. …* (502, HA's detail in the log), *Die Aufnahme
  ließ sich nicht lesen. …* (400), too long (413).

- The Aktivierungswort page (owner 2026-10-30): `GET /aktivierungswort`,
  only with Home Assistant. The word each voice satellite listens for, as
  the device reports it (its wake-word select, a Voice PE's
  *… Aktivierungswort*). Every speaker is to listen for the box's word:
  box.yml `wakeword:` in Laib (laib ADR 0030, amended 2026-12-04;
  `okay_nabu`, `hey_jarvis` or `hey_mycroft`), reaching Homes as
  `HOMES_WAKEWORD` in its spoken form, *„Okay Nabu“* without it (a Voice
  PE's own default; owner 2026-12-04: „Hey Mycroft“ woke the only speaker
  4× in 3 days on its least sensitive setting, all false alarms). Laib
  selects it, nothing is trained. A device on another word gets *„<the
  box's word>“ wird noch ausgewählt*, with the word it hears until then;
  no device in HA, or HA not answering, says the box's word as what is
  set. Sprechen says the word in one line with a link there.

- A tag's page (ADR 0004 §5, §8): `GET /tag/<id>`, only with Home
  Assistant, behind the login as every family page — the address a new
  tag carries; a phone with the Homes app opens the app instead (an App
  Link through `/.well-known/assetlinks.json`, `HOMES_APP_SHA256`; 404
  without it). It shows the tag's name (*Unbekannter Tag* with the way to
  name it in the app), what it does, and one button that does it as the
  signed-in person (`POST tun=ausloesen`, the same path as the app's
  `nfc`: HA's `tag_scanned`, or the scanner): *Auslösen*, *Scannen – für
  mich*, *Scannen – für den Haushalt*; the outcome in place. A GET never
  acts; a `scanner-fragen` tag's GET leads to `/dokumente#scannen`. For a
  tag that reports to HA, the card *Automationen*: those that start on it,
  each with *Lösen*; *Mit einer Automation verbinden* (HA's others) and
  *Neue Automation* (a sentence, with the Bote). Each first shows *So
  wird es* with the sentence of what it would do and *Ja, …* /
  *Abbrechen*; confirmed, an admin's is written, anyone else's waits
  (`?freigabe=<id>`: *Wartet auf Freigabe: …*, fetched again every 10 s,
  then what came of it). `GET /tag/freigabe/<id>` is the wish for the
  person who asked (its state) and for an admin (*Freigeben* /
  *Ablehnen*, the first answer counts; Freigeben writes it as that admin,
  a new automation shows the Bote's reply); anyone else 404. An open wish
  is a row on each admin's Für dich, first among the decisions.

- The Netzlaufwerk page (haus#52, laib#296): `/netzlaufwerk`, linked from
  its tile on Start, and from Für dich while a member has no password. Each person sets their own password for the
  network drive (Samba): what it is for, how to connect (`\\<HOMES_SAMBA_HOST>`,
  `smb://…`), what is there („Meine Dateien“, „Gemeinsam“, the bin; who can
  read them all the same) in the reader's language, that it may equal their family password. An admin sees
  everyone's state, sets a new one for anyone or removes one. Until a person
  sets one they have none. `POST /netzlaufwerk` takes it only from a person on
  Homes' own page (#35's rule), for themselves or, as an admin, for anyone;
  package `samba` writes one line (`set <name> <base64>`, `clear <name>`) into
  file-share's FIFO in `HOMES_SAMBA_DIR` (non-blocking, never into a plain
  file: no reader is "antwortet gerade nicht") and waits for its `status`.
  The password is never logged, stored or echoed. Unset: no page, no link.

Not yet: Start's *Häufig genutzt*; dictation in Notizen, timers in
Kalender.

- The Box page's Werkstatt card (haus#15): the open tickets of the repos in
  `HOMES_WERKSTATT_REPOS` (owner/name, comma-separated), what pi works
  (`pi:ready`) and what waits for Claude (`needs-claude`), read-only and
  linked. Public GitHub API, no token, cached for 5 minutes. Unset: no card.
- **Box → Claude in der Werkstatt** (`/box/claude`, admins only, laib#1561):
  until when the Werkstatt's Claude login runs, or that it ended, on the
  Übersicht and on its page; *Claude neu anmelden* (`POST was=starten`)
  asks the Werkstatt's door (`HOMES_WERKSTATT_ANMELDUNG_URL`, its own bearer
  `HOMES_WERKSTATT_ANMELDUNG_TOKEN`, `/anmeldung` only, never Laib) to start
  `claude auth login` and shows the admin Claude's link; he signs in there
  and types Claude's code (`POST was=code`), which Homes passes through. The
  Werkstatt takes the login only for its own Claude account and restarts its
  sessions; the page then follows them (`?neu=<time>`, every 5 s, three
  minutes at most) until the Claude app reaches them, or says how far they
  came. The link and the code are never stored or logged; the page is
  `no-store` and sends no referrer. Unset: no line, no page.

## Saugroboter und Automationen (owner 2026-12-15)

**The robot vacuum.** A `vacuum.*` entity is a thing like a lamp
(`cards.Domains`). Its other entities are found through HA's device registry
(the entity's `device_id`), never by name, and told apart by their
`translation_key` (`internal/sauger`; the Ecovacs integration's keys:
`stats_area`, `stats_time`, `lifespan_filter|brush|side_brush|unit_care`,
`map`, `water_mop_attached`, `last_job`), with `device_class` and the unit
as a fallback; the battery is the device's `device_class: battery` sensor,
else the vacuum's `battery_level`.

- Its words, one for the tile, the room's row and the app's card:
  „lädt · 46 %“ (docked, under 100 %), „geladen · 100 %“, „saugt · 12 m²“
  (the area of this run), „pausiert · 80 %“, „fährt zur Station … · 70 %“,
  „steckt fest“ (`error`), „nicht erreichbar“.
- **Keine Antwort** (owner 2026-12-17: Robert showed „lädt, 85 %“ while he
  stood in another room, his connection gone, and HA kept his last state).
  His last report is the newest `last_reported` (HA ≥ 2024.3, else
  `last_updated`) of the vacuum and its device's sensors and binary sensors —
  not its map, select, event or buttons, which HA writes without the robot.
  A state that cannot stand still (docked under 100 %, cleaning, driving home)
  counts as silent after 15 minutes without one, a state at rest (idle,
  paused, stuck) after an hour, docked and full never (nothing changes there,
  and HA writes no unchanged state); `unavailable`/`unknown` at once, since
  its `last_changed`. Silent, the tile, the room's row and the page say
  „keine Antwort seit 10:15“ (the date before today) instead of
  the state, grey: no button (not Finden), no joystick, no room, no setting,
  no Gewechselt, no battery or area as now; the page says „Robert meldet sich
  nicht mehr: was hier steht, ist sein letzter Stand, nicht jetzt.“, Jetzt no
  „steckt fest“. The app's card carries `gemeldet_ms`, `stumm_ab_ms` (from
  when it counts as silent without a new report; absent docked and full) and
  `stumm`, so a card the phone does not read again turns by itself.
- A tap on its tile (Start) or its row (Räume) is `vacuum.start`, while it
  cleans `vacuum.return_to_base`; pressed it reads „startet …“ / „fährt heim …“,
  then the tile shows the new state in place; out of reach it has no button.
- Its page (`/raeume/<vacuum>`, a long press): *Jetzt* (the words, since when,
  Saugen, Pause, Zur Station, Finden, each with its pressed words; Akku,
  Fläche dieser Reinigung, Dauer, Wischmopp), *Karte* (`/raeume/<vacuum>/karte`:
  the device's `image` entity through HA's `/api/image_proxy`, served by Homes
  with `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline';
  img-src data:; sandbox` and `nosniff`, as the Ecovacs map is SVG; only an
  image of the vacuum's own device, anything else 404), *Pflege* (a bar per
  part, `role=meter`, „bald tauschen“ under 15 %, and „Gewechselt“ below),
  *Letzte Reinigung* (the `last_job` event's time and how it ended), then the automations.
- **Gewechselt** (owner 2026-12-16; HA shows no reset button for the T9 AIVI,
  as deebot-client has no profile of it). Each of the four known parts has a
  small „Gewechselt“ that opens one question („Neuen Filter eingesetzt?
  Robert zählt dann wieder ab 100 %.“); its yes posts to `/schalten`
  (`tun=vacuum.send_command`, `teil=heap|brush|sideBrush|unitCare`, the part's
  type in deebot-client's `LifeSpan`, by its `translation_key` or else the end
  of its entity id) for everyone who may start the robot. Homes sends
  `vacuum.send_command` `{command: resetLifeSpan, params: {type}}`
  (`schalter.Gewechselt`; exactly these four types) and waits 12 s. Done lands
  on `/raeume/<vacuum>?gewechselt=<type>#pflege`: that part says „gewechselt“
  and „Wird gleich auf 100 % gesetzt: Robert zeigt es an, sobald er seinen
  Stand das nächste Mal meldet.“ until HA shows it at 100 % (HA passes the
  command on as a custom command and does not ask the robot again). HA
  refusing (502) or not answering in time (504) is a sentence; the bar stays.
- `/napi/jetzt`: „Robert steckt fest“ is a line with das Wichtigste (`art`
  `geraet`), „Robert ist fertig“ one for an hour after `last_job` said
  `finished*` (`art` `an`).
- *Für dich* (admins): a care part under 15 % is a row of *Wenn du mal Zeit
  hast*, „Robert: Filter tauschen“, its link the vacuum's page.

**Driving it by hand** (owner 2026-12-15; measured on the box: the
ecovacs integration drives the robot on `vacuum.send_command` with
`command: move`, `params: {act: forward|backward|turnLeft|turnRight|stop}`,
and the robot stops by itself when the commands end). The vacuum's page has
a joystick: four arrows and Stopp. While an arrow is held, the act goes to
`/schalten` (`tun=vacuum.send_command`, `fahrt=<act>`) every 250 ms; the
repeats carry `wieder=1` and are neither counted nor told to Laib. Letting
go sends `stop` at once and again 300 ms later, and the line says „hält an …“
for 2.5 s, then „steht“. Leaving or hiding the page, or the window losing
focus, also stops it. A refusal or no answer within 4 s stops the repeats
and says why. `internal/schalter` allows `send_command` with exactly this
data, so nothing else gets through, from the pages or from `/napi/ha/call`.

**Einstellungen** (owner 2026-12-16). Every device's page has a card
„Einstellungen“ when its device has settings in Home Assistant
(`internal/einstellungen`):
- A robot vacuum's suction power comes first: a chip per entry of its
  `fan_speed_list`, the current `fan_speed` pressed, set with
  `vacuum.set_fan_speed`.
- Then every select, switch and number entity of the same device in HA's
  device registry, by name. A select is chips (`select.select_option`), a
  switch is a switch (`switch.turn_on`/`turn_off`), and a number is a
  field between its min and max with „Setzen“ (`number.set_value`).
- Each is named as HA names it, less the device's name.
- Options HA sends in English (a Deebot's fan speeds and water amounts)
  are said in the reader's words (`texte.Option`); others stay as sent.
- An entity a person hid in HA stays out, and one out of reach says so.
- A chip posts `wahl` to `/schalten`, says „stellt …“ while it runs, and
  lands back with the new one pressed. Package schalter allows these
  services with exactly their one value.
- `/napi/geraet` carries the same list as `einstellungen`.

**A thing's own name.** A thing's page, a vacuum's tile and row, and
`/napi/geraet`'s card are titled with `ha.Registry.Name`: the name a
person gave the entity in HA, else its friendly name less its device's
name in front. On the box, HA's friendly name is „homeassistant@bumper.local
Robert“ (the device is Bumper's account); the page says „Robert“.

**Hauskarte** (`/hauskarte`, module `geraete`): the house map is the
Rundgang's (owner 2026-12-22: „Ich möchte nicht hin und her springen
müssen. Ich möchte an einem Ort alles machen können. Die Karte im
Zentrum.“; ADR 0008, its section of 2026-12-22; `internal/pages/hauskarte.go`).
Homes draws no map any more.
- `GET /hauskarte` answers `302` to `HOMES_APPS_URL` + `/rundgang/`, the
  same for everyone (the owner, another admin, a family member: the
  Rundgang's own login and rules decide what each sees there). A room
  named (`?raum=<HA area>`) is carried as the Rundgang's `?raum=`
  (escaped), the one parameter its map reads (laib-apps
  `apps/rundgang/web/karte.js`: that room's sheet on its floor); nothing
  else is carried (an old `?etage=`, a layer or a sheet: the Rundgang
  opens at its own floor). HEAD the same; any other method 405, a path
  below it 404. The path stays because the app names it (`/napi/geraet`'s
  `sauger.hauskarte`) and opens it in a Custom Tab from a robot's sheet,
  which shares the browser's login; a 302 adds no history entry, so back
  leads to where the tap was.
- Without `HOMES_APPS_URL`, or without the Rundgang on the box (no
  `HOMES_RUNDGANG_TOKEN`), no redirect: a page in the reader's language
  says „Die Hauskarte ist hier noch nicht eingerichtet. Licht und Geräte
  schaltest du in der Liste der Räume.“ with „Zu den Räumen“ (`/raeume`);
  an admin also reads which two settings are missing. The Rundgang down is
  its own page's matter (the owner agreed, 2026-12-22): Räume, Start and
  each device's page still switch.
- Räume links to it („Hauskarte“ beside „Alle Automationen“) and a robot's
  page („Zur Hauskarte“) only while the redirect has a target.
- „Nur einen Raum saugen“ (the robot's page) calls `vacuum.clean_area`
  with that area's id (`raum`).
- Which of the robot's own rooms (HA's segments, `vacuum/get_segments`, an
  administrator's call) is which room of the house, Homes decides where
  the names say it, when an admin looks at the robot's page
  (`sauger_zuordnen.go`; until 2026-12-22 on the Hauskarte), and saves it
  (logged): names compared without case, spaces and signs, ä as ae (Küche
  = Kueche), and by their word (Bad ≈ Badezimmer, Wohnzimmer ≈ Wohnen,
  Schlafzimmer ≈ Schlafen, Kinderzimmer ≈ Kinder, Esszimmer ≈ Essen, Büro ≈
  Arbeitszimmer); a name that fits two rooms or none is asked nowhere (a
  list of „Default“ rows helped nobody, owner 2026-12-20); it stays
  unmatched until it is named in the robot's app. Saving writes HA's own
  mapping, the vacuum's entity registry options `vacuum: {area_mapping,
  last_seen_segments}`, the same place HA's entity settings dialog writes.
  This needs HA with `VacuumEntityFeature.CLEAN_AREA` (16384) on the
  vacuum. The Rundgang's „Hier saugen“ reads the same mapping through the
  relay (below).
- Without CLEAN_AREA the page says that single rooms cannot be cleaned.
- Without a mapping everyone reads that the robot's rooms are matched by
  their names, and to name them in the robot's app as in the house.
- Robert's Wi-Fi (owner 2026-12-16) is measured while he cleans; the bumper
  service's bumper-wlan (mdopp/laib-apps `templates/bumper`,
  `apps/bumper-wlan`) serves it as rectangles of three levels in the frame
  of HA's map picture, one measurement per map (`internal/bumper`,
  `HOMES_BUMPER_URL`, `HOMES_BUMPER_KEY`; laib-apps#63). Homes relays it
  to the Rundgang (`/intern/rundgang/sauger.json`'s `wlan` and
  `wlan_karten`), which lays it on its map.

`/napi/geraet`'s `sauger` adds `kann_raeume`, `raeume: [{area_id, name}]` and `hauskarte`.

**Automations.** A thing's page ends with *Automationen mit diesem Gerät*:
every automation whose trigger, condition or action names the entity or
its device (HA's WebSocket `search/related`, an administrator's call; HA
refusing says so in a sentence), its name, „zuletzt heute 07:30“ (its
`last_triggered`) or „noch nie gelaufen“, and a switch
(`automation.turn_on|turn_off` through `/schalten`, the same states as a
lamp's). `/automationen` (module `geraete`, a link from Räume — on an
Android phone into the app's own screen, with the tags — and from each
thing's automations) lists all of them by room: the automation's own area,
else the one room its devices are in, else „Im ganzen Haus“; an unavailable
one has no switch. Homes edits no automation: the page's last line says to
tell the assistant („Sag Homes …“, a link to Sprechen). Like a thing's page,
both are the same for everyone (Räume shows every person every thing).

**/napi.** A vacuum's card (Start's favourites, `/napi/portal/state`, the
live stream) carries `sauger: {tippen?, batterie?, flaeche?, flaeche_einheit?}`
(`tippen` the service a tap calls, absent when out of reach) and its words in
`text`/`wort`. `GET /napi/geraet?entity_id=<id>` is a thing's sheet:
`{ok, card, automationen: [{entity_id, name, an, zuletzt_ms?, weg?}],
automationen_fehlt?, sauger?}`; `sauger` for a vacuum adds `erreichbar`,
`pflege: [{name, prozent, bald, typ?, frage?}]` (`typ` a part the app may
reset with `vacuum.send_command {command: resetLifeSpan, params: {type: typ}}`
through `/napi/ha/call`, `frage` its question in the reader's language),
`flaeche_text?`, `dauer_text?`, `mopp?`, `letzte?: {zeit_ms, wie?}`, `karte?` (`/napi/geraet/karte?entity_id=<vacuum>&v=<the picture's state>`,
with the device token: the map's bytes as HA serves them, SVG for Ecovacs,
PNG allowed, any other picture 502; `v` changes with every new picture, so
an app that polls the sheet reloads the map only when the path changed, and
the handler ignores it; headers as the web page's map: a sandboxing CSP,
`nosniff`) and `karte_seite` (the web page's map, for an app that draws no SVG). A thing Homes draws no card
for is 400, one HA does not know 404.

## Gäste: ein Link, nur im WLAN (homes ADR 0007, owner 2026-12-18)

- **`/box/gaeste`** (admins; Box → Haushalt → „Gäste“): „Gast einladen“
  — a name (optional, at most 40 characters), per room „Alles in …“ and
  each thing a guest may have (`gast.Geeignet`: lamps, switches, players,
  blinds and shutters), until a day (inclusive) or „Bis ich sie beende“.
  `POST` creates it and answers the page with the link (`<HOMES_PUBLIC_URL>/gast/<token>`,
  „Kopieren“, „Teilen“ where `navigator.share` is, and „Auf NFC-Anhänger
  schreiben“ where `NDEFReader` is: one `url` record, the link only; holding,
  done, refused, failed, 30 s timeout), once; `POST tun=beenden geraet=<id>`
  (after its question) ends one. The list: each invitation's name, until
  when or ended/expired, rooms and things, how often it switched.
  Beside it since 2026-12-26: the music the guest may choose (`musik=radio`, `musik=alles`,
  `musik=podcasts`, offered to an admin who has some,
  `liste=<playlist id>` of the admin's own; needs an invited speaker), the
  link's QR code, under each invitation who signed in (name, since when, how
  often) with „Rauswerfen“ (`tun=hinaus geraet=<id>.<person>`, at once), or who
  waits, with „Reinlassen“ (`tun=herein`) and „Ablehnen“ (`hinaus`), and „Neuer QR-Code“ (`tun=neuer geraet=<id>`).
- The guest's page asks for a name first (`POST name`, a cookie
  `homes_gast_<id>`; without it, and until an admin said yes here or under „Für dich“, no thing
  is shown or switched; the waiting page reloads every 5 s, the inviting admin
  gets a message through bote-notify); a chosen
  station or playlist is `POST geraet tun=musik.sender|musik.liste wert`,
  answered when the speaker plays (502 „Die Musik startet gerade nicht.“);
  one refused or thrown out reads „Du hast hier keinen Zugang.“ (403).
- **`/gast/<token>`** (no login, no proxy secret; laib's route lets it
  past Authelia from the LAN only, `lanBypass`): only from a private,
  loopback or link-local address as Caddy saw it, else 403 „Dieser Link
  funktioniert nur im WLAN des Hauses.“; an unknown, ended or expired
  token, a path behind it or a query: 404 „Diese Einladung ist
  abgelaufen.“ `GET` shows the house's name (HA `location_name`) and the
  invited things by room as Start's tiles, a level with its sheet
  (posting to the same path), fetched again every 15 s. `POST geraet tun`
  (`gast.Darf`) with at most one of `wert` 0–100 (a lamp's level, 0 is off; a
  blind's height) or `farbe` (a chip's name) (ADR 0007 §14), from the page itself: allowed now → 303 back; refused →
  403/400 „Das darfst du hier nicht schalten.“; HA failed → 502; with
  `X-Homes-Skript` the sentence as text, else the page with it. 429 over
  20 switches per invitation or 60 requests per address in a burst.
  With `Accept: application/json` (the app, `gast_app.go`) every answer is 200
  `{stand: name|wartet|drin|zu, titel, text, karten: [as /napi/fuer-dich], fehler}`;
  a button `{wort, tun, name, wert?}` is sent as the form `geraet=name tun wert`.
  In it `raeume` are the things as the app's cards and `musik` is `{boxen, wahl, spielt?}`:
  `spielt` only while a speaker plays what this invitation started
  (`{box, name, tun, wert, lied?, titel, von, bilder, dauer, spielt, springt, sekunden,
  laut}`), steered by `tun=musik.steuern` with `wert` `pause`, `weiter`, `vor`, `zurueck`,
  `springen:<s>` or `laut:<0–1>`. Below the address, for who is in: `bild/<album>`, a cover
  of the invitation's playlists, and `lied/<id>`, the wave and words of a started one (ADR 0007 §10).
  Also below it `napi/…`, for the app's own screens (ADR 0007 §11, `gast_napi.go`): the
  paths in `gastWege` in `/napi`'s shapes, cut to the invitation; the guest's cookie or its
  value as `Authorization: Bearer`; 401 not in (any more), 403 not in the house's network,
  404 anything else, 429 over 400 in a burst per address. The music is the ticked playlists',
  or with `musik=alles` in the invitation every song the inviter's Jellyfin account sees;
  `hoeren/musik/playlist` changes the guest's own playlists, kept in
  `HOMES_DATA/gaeste-listen.json` until the access ends (409: full; ADR 0007 §12).
  `ha/call` takes `data` as `gast.Daten` lists it, anything else 404. `POST geraete`
  `{tun: "stern", entity_id, an}` changes the guest's own favourites, kept in
  `HOMES_DATA/gaeste-favoriten.json` until the access ends (409 `favorites_full`);
  `GET geraete` says of each card whether it is a `stern` (ADR 0007 §14).
  With `musik=podcasts` `GET hoeren/podcasts` names the inviter's podcasts
  (`stellen` always empty), and `hoeren/lautsprecher` also takes an episode of
  them; without it 404 (ADR 0007 §13).

## Der Rundgang fragt Homes (owner 2026-12-19)

The Rundgang (laib-apps `apps/rundgang`, the walk through the house in the
browser) keeps the house model: plans, photos, furniture, Robert's maps,
their floors and the devices' places (ADR 0008). Homes tells it what Home
Assistant says and switches for it (owner 2026-12-19: „Auf der Darstellung
sieht man nichts von den Fotos, also nichts von der Einrichtung. Und damit
auch nichts Echtes, was geschaltet werden kann.“). Service to service, on
Homes' own port, refused through Caddy (`X-Homes-Proxy`, `X-Forwarded-For`,
`Remote-User` → 403), `Authorization: Bearer <HOMES_RUNDGANG_TOKEN>`
(missing or wrong → 401); `internal/pages/rundgang.go`,
`rundgang_sauger.go`. Any other path → 404 `{satz}`.

- `GET /intern/rundgang.json` → `{stand, etagen: [{id, name, geraete: [{id,
  name, art, raum, zustand, an, farbe?, schaltbar, tor?, ha_geraet?}],
  raeume: [{id, name}]}]}`, the floors in HA's order (a house without
  floors: one with id `""`), the rooms its HA areas. Where a device sits,
  the furniture, the plans and the maps are the Rundgang's own; `tor`
  marks a cover that is a garage, a door or a gate.
  - `art` of a device: `licht`, `schalter`, `rollo`, `lautsprecher`,
    `fenster`, `sauger`, `heizung`; what HA hides and sensors are left out.
    `raum` is the HA area's id; `zustand` the device's word (`geraetewort`);
    `farbe` a lamp's `rgb_color`; `schaltbar` what one tap does (below).
  - `ha_geraet`: the physical device its entity belongs to, HA's device
    id, or `zwilling:<identifier>` where devices of several integrations
    share an identifier (`ha.Registry.Twins`: Cast and Music Assistant of
    one speaker); the Rundgang draws one symbol for the entities of one
    (owner 2026-12-21: the TV as media_player.tv, tv_2, wohnzimmer_tv …).
- `POST /intern/rundgang/schalten` `{geraet, person}` → 200 `{satz, geraet}`
  (the device as above, read again) — one tap, for the person the
  Rundgang's login named, the family pages' rule: a lamp or a switch on/off,
  a blind open/closed (`schalter.CoverFree`; a garage, door or gate → 403
  „Tore und Türen schaltest du in Homes, dort fragt es vorher nach.“), a
  player playing/paused, through `pageDoes` and `schalter.Do` unconfirmed,
  the journal's line under the person (`Witness`). No or no valid person →
  403 „Der Rundgang hat nicht gesagt, wer schaltet.“; hidden, a sensor,
  anything else → 403 „Das lässt sich im Rundgang nicht schalten.“; HA
  failed → 502 with the family pages' sentence.
- `GET /intern/rundgang/sauger.json` (owner 2026-12-21, ADR 0008: the
  Rundgang keeps Robert's maps, Homes relays HA and keeps nothing) → `200
  {"sauger": [{id, name, etage, karte, karten, bild, wlan, wlan_karten}]}`, the robots
  HA shows now, by entity id: `name` as on the pages, `etage` the HA floor
  of the robot's own area (`""` none), `karte` the map loaded now as HA
  names it (its „Aktive Karte“ select, `""` none), `karten` every map the
  select lists, `bild` `{typ, stand}` of HA's map picture now
  (`image/svg+xml` or `image/png`, `stand` when HA drew it) or `null`
  (none, or a picture that is no map), `wlan` Robert's newest Wi-Fi
  measurement (below) or `null` (no Bumper, another robot, none yet,
  Bumper not answering), `wlan_karten` every map's measurement, newest
  first, each as `wlan` (`[]` for none). No robot: `[]`; HA failing: 502 `{satz}`.
  - `wlan` (owner 2026-12-21: „Wäre cool, wenn man Roberts
    WLAN-Abdeckung auch beim Haus begehen sieht.“): from Bumper's
    bumper-wlan (`HOMES_BUMPER_URL`, asked at most once a minute), only
    for an Ecovacs robot: `karte` the map it was measured on (bumper-wlan's
    `mid`, HA's name of a map without one), `name` the robot's name of the
    map where it has one (else absent), `gemessen`, `stufen` `{gut, mittel, schwach: [[x, y, w, h]…]}`
    each level's rectangles in the map picture's viewBox. The Rundgang has no key to Bumper; this
    is its only way to it.
- `GET /intern/rundgang/sauger/<vacuum>/bild` → HA's map picture now, the
  robot and his path taken out (`sauger.OhneRoboter`), its
  `Content-Type`, `X-Karte: <the loaded map's name, URL path-escaped>`,
  `nosniff`, `no-store`; `404 {satz}` for a robot HA does not show, no
  picture, a picture that is no map, or one HA drew before the loaded map
  was chosen (`sauger.KarteStand`: it may still show the last map). The
  robot is read before and after the picture; a map changed between is a
  404 too.
- Gone with the cleanup of 2026-12-21 (ADR 0008), each now 404: the
  one-time doors `/intern/rundgang/erkennen-alt.json`, `bilder-alt…` and
  `hausmodell-alt…`, the room photos `/intern/rundgang/foto/…`, the kept
  maps `/intern/rundgang/karte/<floor>`, and in `/intern/rundgang.json`
  the fields `grundriss_px`, `karte`, `roboterkarten`, a floor's `wlan`,
  a device's `plan_px` and `geschaetzt` and a room's `fotos`.

## Messungen: das Telefon misst für die Werkstatt (homes ADR 0006, owner 2026-12-03)

The Werkstatt asks one phone for one measurement with `werkstatt messen
<person-oder-geraet> <art> [<ziel>] [--port N] [--tls] [--kopf] [--zeit
10m]` (its own key `HOMES_MESSEN_TOKEN`, no longer through Laib: ADR 0006's
amendment 2026-12-05, laib#1359); it files it here, the person's phone asks
her, measures and answers, and the Werkstatt reads the result back. The kinds (`ping`, `tcp`, `dns`, `mdns`, `http`, `ipp`,
`netinfo`), the targets (LAN, the box's names and the Internet, one target
and one port at a time, 30 per 10 minutes per phone, no body, no
credentials) and the result's keys are ADR 0006 §2–§3; `internal/messen`
holds them (`Pruefe`, `IstLan`, `Beschreibung`).

- **`/intern/messen`** (Homes' own port, refused through Caddy:
  `X-Homes-Proxy`, `X-Forwarded-*`, `Remote-User`; `Authorization: Bearer
  <HOMES_MESSEN_TOKEN>`):
  - `POST /intern/messen` `{an, art, ziel?, port?, tls?, kopf?, von,
    sekunden}` → 201 `{id, beschreibung, an}`; 400 `{grund}` a rule broken,
    404 `{grund}` nobody with a paired phone by that name (a person's login
    or a device's id), 429 `{grund}` the 31st in 10 minutes;
  - `GET /intern/messen/{id}?warten=<s>` → `{id, status, geraet,
    beschreibung, ergebnis}`, held up to `warten` seconds (at most 60) until
    `status` is `abgelehnt`, `gemessen` or `abgelaufen`.
- **`GET /napi/unterwegs`, `POST /napi/unterwegs`** (the device's bearer;
  ADR 0009 §8): the person's phones that may switch from outside with their
  owner's finger, `{daheim, geraete: [{id, name, seit, dieses?}]}` (`seit` in
  unix seconds). `{kurz, jedes}` (base64, PKIX: the public halves of two
  P-256 keys) switches this phone on, at home only, else 403 `{fehler}`;
  `{aus: id}` locks one of the person's own, from anywhere. Such a phone's
  409 from outside carries `X-Homes-Aufgabe` (one request, two minutes) and
  `X-Homes-Jedes: 1` where `kurz` is not enough; it asks again with
  `X-Homes-Aufgabe` and `X-Homes-Unterschrift`, the signature over
  `homes-unterwegs-1`, the Aufgabe, method, request URI and the body's
  SHA-256 in hex, a line each (`internal/napi/unterwegs.go`).
- **`POST /napi/netzlaufwerk`** (the device's bearer; laib file-share,
  Ablauf L-216) → `{ok, server, benutzer, passwort}`: the phone's own account
  on the network drive, `geraet-<its id>`, which opens what its person opens.
  The app then talks SMB to the box itself, not through Homes. Each ask makes
  a new password; Homes neither keeps nor logs it. From outside 409
  `{grund: "draussen"}` (ADR 0009); 404 `{fehler}` while the box's file-share
  gives phones no account, 503 `{fehler}` when it does not answer. The account
  ends with the phone: removed, away for 90 days, or its person gone, at once
  or within the hour (`cmd/homes/laufwerk.go`).
- **`/napi/messen`** (the device's bearer; the person is the device's):
  - `GET /napi/messen` → `{messungen: [{id, art, ziel, port, tls, kopf,
    beschreibung, von, bis_ms}]}`, what waits for this device;
  - `POST /napi/messen/{id}/antwort` `{erlaubt}` → `{ok}`; 409 `{fehler}`
    another phone took it or it expired, 404 not this device's;
  - `POST /napi/messen/{id}/ergebnis` `{ok, zusammenfassung, ms, fehler?,
    daten}` (at most 16 KB) → `{ok}`, only from the device that said yes;
    `daten.koerper` is dropped unless the target is LAN (`IstLan`).
  - The live stream's `messung` frame `{"id"}` goes to the person's streams
    when a request is filed.
- **Box → Haushalt → Messungen** (`/box/messungen`, admins only): the
  newest 50 — when, whose phone, who asked, the sentence, the state
  (wartet bis …, erlaubt, abgelehnt, gemessen with the summary, failed
  with its reason, abgelaufen).
- **`HOMES_DATA/messungen.json`** (0600): the newest 200 requests of the
  last 30 days with their results.
- **homesdemo:** `/demo/messen?art=…&ziel=…&port=…` files one for anna's
  phone (bearer `demo`), `/demo/messen/<id>` reads it back.

## Werkstatt: the Auftragsbrett in the app (laib ADR 0038 §4, owner 2026-12-04)

The area is called „Werkstatt“ (en Workshop, es Taller, fr Atelier; owner
2026-12-22: „Aufträge“ beside „Für dich“ sounded like something he must
do); a single card stays an „Auftrag“, he gave it. Names in the code, the
routes and `/napi`'s fields stay `auftraege`. What was called „Werkstatt“
on the Box page before is said as what it is: the card *Offene Tickets*,
the module *Claude und Tickets*; *Claude in der Werkstatt* (its login) is
the same Werkstatt.

The app's „Werkstatt“ screen (homes-android, admins only) lists the cards of
the Auftragsbrett (Hermes Kanban, board `haus`) and nothing else (owner
2026-12-06: „Es bleibt getrennt.“: Laib's Box-Aufgaben and open proposals
are on the Box page, which links to Laib's inbox), opens one as a chat, and sends a
message, a choice, an attachment, a sketch or a dictation. Homes reaches
the board **without Laib** (owner 2026-12-04: „Laib muss sicher und stabil
sein“): through the Bote's door `bote-brett` (laib `templates/bote`),
Hermes' own Kanban API with nine routes and nothing else, on the box's
inside only (`HOMES_BRETT_URL`, `http://host.containers.internal:8647`;
`HOMES_BRETT_KEY`, the Bote's generated `BOTE_BRETT_KEY`, as a bearer).
`internal/brett` is the client and turns Hermes' JSON into the contract
(`karte.go`); Homes keeps no state of a card. Module
`auftraege` (ADR 0001 §7; backend `bote`): on when both `HOMES_BRETT_*`
are set; `HOMES_MODULE_AUS=auftraege` switches it off.

- **Who:** an admin's device only (the person behind the bearer was an
  admin when Homes last saw her, `einrichten.Quellen.IstAdmin`); anyone
  else gets 403 `{"fehler":"Die Werkstatt gibt es nur für die Admins der Box."}`
  and Laib is not asked. `GET /napi/kann` puts `auftraege` in `app.mehr`
  for an admin's device only: the app shows the screen and enables its
  share target „An die Werkstatt“ by that key.
- **`/neuer-auftrag?text=…`** (a page, owner 2026-12-09: the model test's
  „Darüber reden“ talks a task over with a model): the field filled with
  `text` (at most 4,000 characters), „Auftrag anlegen“ files it with one tap
  (`POST`, form `text`, from Homes' own page only) as a card in Besprechung
  for the lane `qwen`: the text is its brief's „Was“ and his first line, its
  first line the title (`brett.NeuBesprechung`), and the household model
  answers when the card is opened. Then „In der Homes-App öffnen“ to
  `<HOMES_PUBLIC_URL>/auftraege/<id>`. Not under `/auftraege/`: the app's
  App Link takes that prefix as a card's. A GET files nothing; an empty
  field or the board away says so and keeps the text. Admins only (403),
  404 with the module off.
- **The door's routes** (under `/api/plugins/kanban`, board `haus`
  only; the door sets the author `du` itself): `GET /board`, `GET
  /tasks/{id}`, `POST /tasks` (`title`, `body`, `assignee`, `triage`),
  `PATCH /tasks/{id}` with one field: `{"status":"ready"}` (a blocked or
  triage card), `{"status":"triage"}` (a ready, running or blocked one),
  `{"body"}` (a triage card's brief) or `{"model_override"}`, 409 from
  any other status; `POST /tasks/{id}/comments` (`body`, `author` `du`
  or `hausmodell`, the latter on a triage card only), `GET`/`POST
  /tasks/{id}/attachments`, `GET /attachments/{aid}`. A card id is `[A-Za-z0-9_-]{1,64}`, a file id
  digits; anything else is 404 here and never sent.
- **Besprechung** (laib ADR 0038, amendment „Besprechung als Normalfall“,
  owner 2026-12-05): a new card waits in Hermes' `triage` (`stand`
  `besprechung`), never dispatched, until it goes (below). Meanwhile the household
  model (`HOMES_LLM_URL`, `_MODEL`, `_KEY`, the model proxy: no tools, no
  memory, no lease — it shares the GPU and answers now or says why not)
  talks it through: after each line of the admin's it reads the title,
  the brief, the talk, the newest three pictures (a model without vision
  gets their names) and the other files (a text file under 8 KB with its
  words), answers held to a schema `{antwort, was, fertig_wenn,
  grenzen}`, and Homes writes its line as a comment by `hausmodell` and
  the brief as the card's body („Was: …“ / „Fertig, wenn: …“ /
  „Grenzen: …“). The worker's task after „Los“ is the brief and the
  files; the talk stays for reference. The answer runs after the request
  (up to 120 s); `antwortet` says it is being written (Homes' memory, one
  at a time per card). A card whose last line is the admin's (filed on
  Signal) is answered when the app opens it, and so is a line he wrote
  while an answer was ending. When the model cannot, its
  line says why in German with the next step (no model on the box, the
  GPU held by someone else without room for it — who and until when —,
  no usable answer), so a card never waits for an answer.
  The household model knows three subjects (laib#1564): the house's
  devices, the box (Laib, its services) and the Werkstatt (its workers,
  Claude's sessions); a wish about the box or the Werkstatt is handed no
  devices (its words name none, nor do HA's helpers: `conversation`,
  `ai_task`, `stt`, `tts`, `wake_word`, `update`) and the model is told
  so. It asks at most one round (once it asked and he answered, it is
  told not to ask again) and never repeats itself.
  **Kurz besprechen, dann los** (laib#1567, the owner's choice of
  2026-12-14): the card goes to work by itself, without „Los“, when the
  model judges it clear (`klar`: what the Werkstatt is to do and how one
  sees it is done), or when its answer asks nothing and the brief has its
  „Was“ (the card would wait for nothing), unless his last line asks to
  wait („warte“, „Moment“, „noch nicht“, „nicht jetzt“, „nein“); an
  unclear one gets one short question (an answer with several is cut
  after the first). It goes too
  on his push („Los“, „BAUE ES JETZT“, „mach schon“, „Warum arbeitest du
  nicht …?“, „Worauf wartest du?“, or a line he wrote before, once the
  model has answered; the model is then asked only
  whether the card is heikel, and without a model the push still goes),
  on the model's own `los`, or on an answer it gave before (the same
  words or nine in ten, or „Los“ pointed to a second time). Going is the
  brief the model last wrote, one line „Gut, es geht los …“, then triage →
  ready; a board that refuses gets a second line with „Los“. Before a
  card that is **heikel** — it would change the box, touch a person's
  data, spend money, delete something or hold the GPU long; the model's
  `heikel` (`box`, `daten`, `geld`, `loeschen`, `grafikkarte`) or his own
  words (`heikelWort`: „lösch…“, „bestell…“, „installier…“, „Modelltest“
  …) — it asks once, „Bevor es losgeht: dafür müsste die Werkstatt … Soll
  sie anfangen?“ with the chips „Ja, los“ and „Noch nicht“; a yes after
  that question sends it, after „Noch nicht“ the model's line answers
  (never the same question twice in a row). What the worker later wants to
  change on the box still goes through Laib's Inbox. Every 30 s Homes
  answers the cards in Besprechung whose last line is his though no app
  opened them, so a wish filed on Signal starts by itself once it is clear.
- **Stand** from Hermes' status: triage `besprechung`; running `laeuft`; blocked `rueckfrage`,
  or `blockiert` after the dispatcher's failure or a run that said
  `gescheitert`; review `pruefung`; done `fertig`; archived `archiviert`;
  the rest (todo, scheduled, ready) `bereit`. A `blockiert` card carries
  `grund`, its last run's one sentence (laib's Werkstatt writes it as the
  run's `fehler.satz` when a worker ended without a word, laib Ablauf
  L-158; else a failed run's summary): the app shows it as is under the
  state „Fehler“. `brief` is `{was,
  fertig_wenn, grenzen}` when the card's body is one (its first line
  „Was:“), else `null` (a card filed „sofort“: its body is the first
  line of the `verlauf`); `antwortet` a bool. The gauge (`kontext`) and a question's choices
  (`wahl`) come from the runs' metadata, the last run's word counts;
  a comment whose last line is `wahl: ["…", "…"]` (two to five choices,
  laib's werkstatt lane asks so) has that line taken off its `text` and
  its choices as `wahl`, only while it is the thread's last line and not
  the admin's. `jetzt` is a running card's one live line (laib Ablauf
  L-111): `{text, seit, schritte, lauf_seit}` from the open run's
  `stand`, which laib's laib-kontext overwrites before every tool call of
  the worker — a short German step („liest die Logs von werkstatt“), when
  it began, the run's steps so far, when the run began; one line of at
  most 80 characters; `null` on a card that does not run, before the
  worker's first step and once the run ended. It is never a comment.
  `vor` (only on a waiting card, `bereit`, and only above 0) is how many
  cards of its lane are ahead of it: the one running and those waiting
  since longer (the field report 2026-12-07: the app said „Qwen 4
  arbeitet …“ under a card that waited behind a model test); the card
  asks the board's `GET /board` for it only while it waits.
  `modell_grund` (only when laib's Werkstatt routed the card, laib ADR
  0040) is who works on it and why, one German sentence: the newest run's
  `modellwahl.satz` („An Qwen 4 Q3 übergeben: Recherche – Bonsai 27B kam
  nach 12 Schritten nicht weiter.“), kept while the next model's run has
  none yet; the same sentence is the Werkstatt's comment in the `verlauf`.
  `skills` (only when laib's Werkstatt recorded it, laib Ablauf L-219) is
  `{"gegeben":[titel…], "geoeffnet":[titel…]}`: the Werkstatt's skills this
  order was given and those its workers opened themselves, over all its
  runs, German everyday titles, each once.
- **Routes:**
  - `GET /napi/auftraege` → `GET /board` (plus each open card's detail
    for its gauge and word): `{"karten":[{id, titel, stand, art,
    arbeiter, aktualisiert, kontext, jetzt, modell, modell_name, brief,
    antwortet, vor, grund, modell_grund,
    skills}]}` (`art` always `auftrag`), newest first; done cards
    (`fertig`) and those archived in the last 14 days (`archiviert`, a
    model test's too: the door keeps them, laib Ablauf L-102) come with
    the rest, for the app's „Erledigt (n)“; Laib is not asked;
  - `GET /napi/auftraege/{id}` → the card and its `verlauf` (`von` `du`,
    `arbeiter`, `hausmodell` — `name` the assistant's, *Homes* by
    default —, `bote` or `laib`; `name`, `zeit`, `text`, `anhaenge`,
    `wahl`, and `id`, stable within the card: `w` the wish, `k<id>` a
    comment, `l<id>` a run's summary, `a<id>` a file; the app merges by
    it): the comments, the runs' summaries and the files, oldest
    first, a card without a brief its body first. A run's summary is
    left out when its lane commented on the card while it ran (up to
    60 s after its end), or when a comment has its words (the
    Werkstatt comments a failed run's sentence and blocks with it, field
    bug 2026-12-08): the comments said it already (field test
    2026-12-06: the block's reason and the completed summary repeated
    the worker's last comment). A Besprechung card
    waiting for the household model starts its answer (`antwortet`);
  - `POST /napi/auftraege` `{titel, text, sofort, still}` → a card for `qwen`:
    `{"id"}`. Without `sofort` it is in Besprechung, its brief „Was:
    <text>“ (the title when there is no text), the text the admin's first
    line, and the household model answers at once; `sofort: true` (the
    app's long-press on send) files it ready, the text its body, as
    before. `still: true` (the app's Teilen → Homes, owner 2026-12-08)
    files it in Besprechung with its brief only, no line and no answer
    yet: the app hangs the shared page's files on first, then writes its
    line by `nachricht`, which the household model answers with the files
    at hand. An empty `titel`, one over 200 or a `text` over 20000
    characters is 400;
  - `POST /napi/auftraege/{id}/nachricht` `{text}` or `{wahl}` (a choice
    button) → a comment; in Besprechung the household model answers
    (`antwortet: true`) and no worker wakes — a line written while an
    answer is being written drops that answer and asks again with it, so
    no line of his stays unanswered (field report 2026-12-07) —, otherwise the card goes back
    to its worker if it was blocked: `{"id", "geweckt", "antwortet"}`;
    a line that is only „Stopp“ („Stopp!“, „Hör auf“, „Halt, sofort“;
    not „Halt, mach noch X“) on a card at work or asking is „Anhalten“
    instead (laib#1567): the line on the card, the card back to
    Besprechung, `angehalten: true` (false where nothing runs);
    nothing in it is 400;
  - `POST /napi/auftraege/{id}/los` → Besprechung over: the card to its
    worker (triage → ready): `{"id", "stand": "bereit"}`; a card not in
    Besprechung is 409 „Dieser Auftrag ist nicht mehr in Besprechung …“
    (a question is answered with a line, not with Los);
  - `POST /napi/auftraege/{id}/anhalten` → a ready, running or asking
    card back into Besprechung (→ triage; its run ends, the claim is
    released, the Werkstatt's worker or Claude stops and gives the GPU
    back): `{"id", "stand": "besprechung"}`; a finished or failed card
    is 409;
  - `DELETE /napi/auftraege/{id}` → „Wegräumen“ (owner 2026-12-07, laib
    Ablauf L-154): the card archived on the board, never deleted (it
    stays under „Erledigt“): `{"id", "stand": "archiviert"}`; again is
    the same answer; a running card is 409 „Dieser Auftrag läuft gerade.
    Halte ihn erst an …“. The app hides the card at once and sends this
    only after its few seconds of „Weggeräumt · Rückgängig“: the undo is
    the app's. And the list itself archives a „Besprechen: #n“ card once
    Laib's Inbox entry n is decided (approved, rejected, stale); one
    Laib cannot say now stays until the next list;
  - `POST /napi/auftraege/{id}/brief` `{was, fertig_wenn, grenzen}` → the
    admin's own brief, only in Besprechung: `{"id", "brief"}`; an empty
    `was` or over 20000 characters is 400, a card at work 409 „Den Brief
    kannst du nur in der Besprechung ändern …“;
  - `POST /napi/auftraege/{id}/anhang`, multipart with one file `datei`
    (≤ 25 MB, its type as sent, else sniffed) → `{"id", "name", "typ",
    "groesse"}`; 413 over it;
  - `GET /napi/auftraege/{id}/anhang/{aid}` → the bytes of one of this
    card's files, with its `typ` as `Content-Type` (an SVG stays
    `image/svg+xml`; the app draws it), `nosniff`, not cached; another
    card's file is 404;
  - `GET /napi/auftraege/modelle` → `{"modelle":[{id, name, label,
    zeile, fenster, box}], "hinweis"}`: every model the box's llama lists
    now that a worker can run (a window of at least 64k, Hermes' floor;
    a smaller one is not offered, and `POST …/modell` refuses it in words,
    laib Ablauf L-158) (its proxy's `/v1/models`, laib-lease's catalogue, read with
    `HOMES_LLM_URL`, no key; the household's first), each with its short
    `name` for the chip, its context `fenster` in tokens and one German
    `zeile` („82k Kontext · belegt die Grafikkarte allein — Sprache
    solange langsamer“, from the window its lease opens), then `claude`
    („Verlässt das Haus · über das Abo bei Anthropic“, `box: false`). No
    list of models in Homes or the app (laib ADR 0038, amendment
    2026-12-05). Without llama's answer only `claude`, and `hinweis` says
    why;
  - `POST /napi/auftraege/{id}/modell` `{modell}` → the card's model: one
    of those ids, through the door's `PATCH /tasks/{id}
    {"model_override"}` (which checks llama's list again; `claude` moves
    the card to the Claude lane, a box model back to `qwen`): `{"id",
    "modell", "modell_name", "arbeiter", "message"}`, `message` the
    effect in one sentence. A model llama does not list is 400 (also when
    the door refuses it), 503 while llama is silent (Claude still goes).
    A card's `modell` is `null` until its first run writes the lane's;
    `modell_name` is the catalogue's short name;
  - `POST /napi/auftraege/diktat`, a 16-bit mono PCM WAV (≤ 8 MB, about
    four minutes at 16 kHz) → `{"text"}` through Home Assistant's
    speech-to-text (`HOMES_STT_PROVIDER`, Whisper on the box, as the
    Sprechen field's microphone; `ha.STT`). Neither the recording nor the
    words are kept or counted. 503 without a provider or HA, 422 nothing
    heard, 400 not such a WAV, 413 too long, 504 after 90 s.
- **Skills** (laib ADR 0039 §6; the owner's sketch of 2026-12-06), the
  Aufträge screen's second tab, app only like the Aufträge, admins only,
  in the module `auftraege`. Homes reads Laib's list through the homes
  hand (`laib skill`, one MCP call, `internal/laib/skill.go`) and never
  edits a skill: Bearbeiten, Ausprobieren and Neuer Skill each lay a card
  on the board through the door, ready for `qwen`, and a change reaches
  the box only as a proposal the owner approves in Laib's Inbox.
  - `GET /napi/skills` → `{"skills":[{name, titel, beschreibung, art
    (pflicht|grundsatz|wissen), quelle (laib|box), hand, ausloeser,
    kopf, werkzeuge, text, status (aktiv|ruht|verweigert), zuletzt,
    naechstes}]}`, Pflichten first, then Grundsätze and Wissen, each by
    title. Wissen is the text of the Werkstatt's standing card „Wissen“,
    read from the board (laib#1462); a board that does not answer leaves
    it out. Laib's new fields win where it sends them (`kind`, `source`,
    `hand`, `body`, `trigger_text`, `last_run`, `next_run`); before, every
    skill is a Pflicht of Laib's under `ops` (ADR 0039 §3), its trigger
    said in words (*samstags 10:00*, *täglich 05:30*, *zum
    Morgenbericht*, *bei jedem Durchgang*, *wenn etwas rot wird*; a cron
    line it cannot say plainly as *nach dem Zeitplan „…“*), its prompt
    the text. `kopf` is the detail's line, *Pflicht · samstags 10:00 ·
    Hand: ops*, *Grundsatz · Werkstatt*. 503 without Laib or while Laib
    does not give the homes hand the verb, 502 Laib failing, 504 after 20 s.
    Homes keeps Laib's last list: younger than 30 s it is the answer, up to
    10 minutes old it is the answer and fetched anew behind it, older or
    none it waits for Laib; an error is never kept. `GET /napi/auftraege`
    fetches it behind its own answer, so the Skills tab answers at once;
    a skill route whose name is not in the kept list asks Laib once more;
  - `POST /napi/skills/{name}/bearbeiten` `{probe?}` → `{"id"}`: a card
    „Skill bearbeiten: X“ whose body is the admin's sentence, then `---`,
    `Skill: <name>`, and for the worker: lead him with the guide skill
    `fuehre-mich` (or, where Laib does not list it, one question at a
    time with choices), show each change as before and after, end with
    exactly one proposal; the skill as it is under it. With `probe`, the
    trial's card is named and what its worker wrote comes along (the
    app's „Was davon in den Skill übernehmen?“);
  - `POST /napi/skills/{name}/ausprobieren` → `{"id"}`: a card „Probe: X“
    (`Skill: <name> · Probe`) with the skill loaded, which asks the worker
    to play it through, change nothing and propose nothing, and mark what
    it would propose „(Probe)“. Its metadata carries `{"probe": true}`
    (laib makes a trial's proposals unapprovable); a door that refuses
    the field (422, today's) gets the card without it, logged;
  - `POST /napi/skills/neu` → `{"id"}`: a card „Neuer Skill“ whose worker
    asks the admin what, when, which tools and which hand, ending in one
    proposal: the folder `skills/<name>/` with its `SKILL.md` and the
    binding in `policy.yml` (ADR 0039 §7).

  A skill's card carries `skill` `{name, titel, probe}` in the list and
  the card (read from its body's `Skill:` line, or the metadata's
  `probe`), and its `verlauf`'s first line is only the admin's sentence,
  not the worker's part. 404 for a skill Laib does not list, or a probe
  card the board does not have.
  - `POST /napi/auftraege/besprechen` `{inbox}` → „Mit der Box
    besprechen“ (laib#1429, Ablauf L-110): Laib's Inbox card links
    `<HOMES_PUBLIC_URL>/auftraege/besprechen/<n>`, the app opens it and
    sends `n` here. Homes reads the entry with its `homes` hand (`laib
    inbox <n>`: the card in words, its ways, what it waits for) and files
    a card through the door, ready for `qwen`, with Hermes'
    `idempotency_key` `inbox-<n>`: the same entry gives the same card
    (Hermes leaves its title and body) until it is archived. Its title
    is `Besprechen: #<n> · <headline>`; its brief asks the worker to
    explain for someone who sees it the first time (what is decided, why,
    what each choice leads to), lists the entry under „Was“, ends each
    answer with `[Zur Entscheidung](<LAIB_PUBLIC_URL>/inbox#<n>)` and a
    question, and bounds it: never approve, reject, propose or change
    the box; the skill `fuehre-mich` when the Werkstatt has it. A
    person's values (an entry on `people.*` or `zuhause`) stay in the
    Inbox, and any phone number or mail address is masked. `{"id"}`; 400
    no number, 404 Laib has no such entry, 502/504 Laib silent or slow,
    503 the `homes` hand may not read the Inbox, and the board's errors
    below. Only while Homes has Laib. `GET /auftraege/besprechen/{n}` is
    the browser's landing without the app: the app's deep link
    `cloud.dopp.homes://auftrag/besprechen/<n>` and „Zur Entscheidung“;
    the page files nothing.
- **Errors** are `{"fehler": "<German sentence with the next step>"}`,
  never Hermes' words (those go to the log): 502 the board does not
  answer or fails, 502 the key refused, 503 the board `haus` not made
  yet, 504 after 30 s, 404 a card or file that is gone, 409 the board
  refused the change, 413 a file over 25 MB.
- **Tests:** `internal/brett` maps Hermes' own answers (pinned in
  `internal/brett/brettfake/testdata`, written through the door against
  Hermes v0.22.2); `internal/napi/auftraege_test.go` against `brettfake`
  (the door's routes; any other is recorded as foreign), per
  viewer: the owner, another admin, another person; every failure state,
  and that whatever the app sends, Homes asks only the door's routes;
  `auftraege_besprechung_test.go` against `brettfake` and `proxyfake`:
  the household model's line and brief, an answer when a Signal card is
  opened, the house's devices it is handed and a choice as chips, a line
  written during an answer, every reason it cannot answer, Los, Anhalten and the brief with
  their refusals, per admin. `skills_test.go` against `laibfake` (the
  list as the box answered it on 2026-12-06, and with laib's new fields)
  and `brettfake` (a door with and without metadata): per viewer, each
  card's body and title, every failure in words, the trigger's words.
  their refusals, per admin; `auftraege_inbox_test.go` against
  `brettfake` and `laibfake`: one card per entry for the owner and
  another admin, none for another person, a choice card's ways, no
  person's values, every failure in words.

## Einkauf (haus#118)

`GET /einkauf`, a pill under Haushalt, with Radicale. The household's one
shopping list is a task-only collection in Homes' account, `homes/einkauf`
("Einkauf"), made at start with the Haushalt calendar, so the phones show
it as a task list too (DAVx⁵ with a task app); it is no calendar and its
tasks are no reminders. A line's text is all there is (a phone's edit is
read the same way): Homes reads amounts the German way — g/kg, ml/l, EL, TL,
Prise, Dose, Packung …, fractions, ranges — adds up the same thing in the
same kind of unit (200 g + 0,5 kg Mehl = 700 g; anything else stands side
by side) and keeps the recipes it came from in DESCRIPTION. A tap ticks a
line off (If-Match: a phone's edit in between is read again, never
overwritten); the ticked ones go below, *Abgehakte entfernen* deletes them.
*Zutaten aus Rezepten* (`/einkauf/rezepte?n=…&portionen=…`): recipe notes
(`art: rezept`, a `## Zutaten` list, "Für N Portionen"), added up and
scaled as one buys (grams to 5, whole tins up), each to leave out before
it goes on the list; a recipe note links there. Every change is pushed
over `/live` (`homes.einkauf`) to the other open pages; a phone app's change
shows within a minute. The assistant: `einkaufsliste_dazu(dinge, rezepte,
portionen)` and `einkaufsliste`.

**In the app** (owner 2026-12-24: „Einkaufsliste bitte auch!“; in the shop
the net is often bad), the device's bearer, the person the device's
(`internal/napi/einkauf.go`, `internal/einkauf/nachtrag.go`):

- `GET /napi/einkauf` → `{listen: [{id, name, meine, zeilen: [{id, text,
  herkunft?, erledigt}]}], rezepte?}`: every list the person may see with its
  lines (the household's first, `meine` their own; nobody else's, an admin's
  neither), the open lines first, so the phone has all of them without a net.
  The two wish lists are not among them (owner 2026-12-24): see below.
  `rezepte` is the recipes' page, where the box has them.
- `GET /napi/listen` and `GET /napi/wunsch?name=<uid>` (owner 2026-12-27;
  `internal/pages/einkauf_app.go`) are cards as `GET /napi/fuer-dich` has them,
  `{karten, satz?}`: the lists with *Liste löschen*, the deleted ones with
  *Zurückholen*; one music wish with how far it is, its steps, and where it is
  to be had (`wartet` on its card while Homes still looks). `POST /napi/listen` `{tun: neu, name, wert: mich | haushalt}`,
  `{tun: loeschen | zurueckholen, name}`; `POST /napi/wunsch` `{tun, name}` with
  a button's `tun` → the same. A refusal is `{fehler}`: 400, 410 (gone, or
  somebody else's own), 409, 502 (Discogs), 503.
- `GET /napi/seite?art=&name=` (owner 2026-12-27; `internal/pages/seite_app.go`,
  `seite_familie_app.go`) is every page that asks something, as cards like
  `GET /napi/fuer-dich`: `{titel, karten, satz?}`. `art` is `aufraeumen` (names),
  `gruppen` (`name`: one), `wer-ist-wer`, `gesichter` (the Immich key's owner),
  `telefonbuch` (who has the archive), `scans` (admins), `familie` (`name`: one
  person). A line may carry `bilder` (faces, base64); a card with `dazu` has the
  ways something is added, one button under the thumb. A button opens `seite`
  (with `name`) or `link`, or sends its `mit` with what its `felder` ask for:
  `{name, wort?, wert?, wahl?: [{wert, wort, an?}], viele?, frei?, hinweis?}`, a
  text, one of `wahl` (`frei`: or another, typed), any of them (`viele`); `rueck`
  sent undoes it, `zurueck`: done, the page is no more. `POST /napi/seite`
  `{art, name, mit}` → the same with `satz`. A refusal is `{fehler}`: 400, 409,
  410 (this person has no such page). Kontakte's own part names its pages
  (`wege`) and what a card lacks (`fehlt`), Dokumente the scans that wait
  (`wege`) and the addresses to mail to (`mail`).
- `GET /napi/mix` (owner 2026-12-27; `internal/pages/musik_mix_app.go`) is
  „Musik für dich“, the person's own: `{gefragt, an, lieder, wann?, bands: [{name,
  mag?, bild?}], vorschlaege: [{id, name, text, bild?, da?}], verlauf?, satz?}`;
  `gefragt` false: „Was magst du?“ comes first. `?id=<a suggestion's>` adds `band`
  `{id, name, text, da?, lieder, wunsch?}`. `GET /napi/mix/bild?i=<bild>` is a
  band's picture. `POST /napi/mix` `{tun, name?, id?, lieder?}` → the same:
  `band` (tap `name`), `mehr`, `suchen` (`name`), `mischen`, `aus`, `ja` / `nein`
  (`id`), `wunsch` (`id`, `name` the song), `verlauf` (`lieder: [{Titel, Kanal,
  Mal, Zuletzt}]`, read on the phone out of Google's export), `vergessen`.
  `neuheiten: [{id, name, text, wunsch?}]` are the last two weeks' records of the
  person's bands and those that go with them (`internal/listenbrainz` `Frisch`: the
  whole list is fetched, compared here), `charts` (same shape) the fifty songs heard
  most in Germany (`internal/charts`, Apple's open list); `wunsch` with only their
  `id` wishes one. Both kept half a day, missing while their source is silent.
  A refusal is `{fehler}`: 400, 409, 410 (no longer suggested), 503.
- `GET /napi/rezepte` → `{rezepte: [{titel, portionen?, zutaten: [text], pfad}]}`,
  the newest first (`internal/napi/rezepte.go`). „Auf die Liste“ in the app is
  one `dazu` an ingredient with the recipe's title as `herkunft`, so it works
  without a net and is taken back like any line.
- **The one wish list** of Hören and Sehen (also `wuensche` in `GET /napi/gesehen`; `internal/napi/wuensche.go`): `GET
  /napi/musik` has `wuensche: {arten, zeilen: [{id, liste, titel, text, pfad?}],
  stumm?}`, the open lines of the music's and the films' and books' list
  together; `pfad` is Homes' page of where to get it, `stumm` a list that did not
  answer. `POST /napi/wuensche` `{tun: dazu, titel, art}` or `{tun: haken | offen,
  liste, id}` → `{satz?, wuensche}`; no other list is written that way. 400
  without a title, 503 when the list is not reached.
- `POST /napi/einkauf` `{aenderungen: [{id, liste, was, zeile, text?,
  herkunft?}]}` → the same and `{getan?: [id], abgelehnt?: [{id, fehler}]}`. `was` is `dazu`
  (a new line `zeile` with `text`, at most 200 characters; one deleted and
  taken back comes again under its own `zeile`, with its `herkunft`), `haken`, `offen`
  or `weg`; `id`, and a new line's `zeile`, are made by the phone (letters,
  digits, `-`, 8 to 80). The phone sends a change until it is in `getan` or
  `abgelehnt`.
- `POST /napi/einkauf/gesagt?liste=<id>` (owner 2026-12-28; there when the box has
  speech-to-text, then `gesagt: true` in `GET /napi/einkauf`), a WAV as
  `POST /napi/sprechen/hoeren` takes it → `{zeilen: [text]}`: the house model takes the
  sentence apart (`internal/judge/einkauf.go`) and writes a thing as the list had it when
  it was ticked off before (`HOMES_DATA/einkauf-frueher.json`, per list, 400 things). A
  line with nothing in it that was said is dropped; without the model Homes splits at
  commas and „und“. Nothing is put on the list: the phone sends each as `dazu`. The
  dictation's refusals, 410 a list that is gone or not theirs. Nothing said is kept.
- **Once each.** Homes keeps the `id` of every change done for 90 days
  (`HOMES_DATA/einkauf-getan.json`), so one sent again changes nothing, also
  when the line is ticked otherwise or deleted since; and a new line is
  written under the phone's UID only where none is (`If-None-Match: *`), so a
  Homes stopped between the line and its note of it makes no second one.
- **Two phones at one line**: what reaches Homes last holds; a deleted line
  stays deleted, a tick on it is done with nothing to do. A change names what
  is wanted (`haken`, `offen`), never „the other way round“.
- **In order**: the first change that does not get through ends the request
  with 503 `{fehler, getan?, abgelehnt?}`; it and the later ones come again.
  `abgelehnt` is for good: a list that is gone or not this person's, or a
  change Homes does not understand.
- A line from the app stands as it was written, beside a like one: only the
  page and the assistant add amounts up.

## Musik-Wunschliste (owner 2026-10-25)

A song or an album shared to Homes — the app's share target, *Aus Link
merken* on Notizen, a link sent to the assistant (`notiz_aus_link`) — goes on the
household's list *Musik* (`haus/liste-musik`, made at start) instead of
into a note: "Künstler – Titel", its origin `von <person>, <link>`. A
YouTube video counts when YouTube's oEmbed says it is a music video
(Official Video/Audio, Lyric Video, a VEVO or "- Topic" channel, YouTube
Music); Spotify tracks and albums by their page. Its lines are never read
as amounts. On the list each open wish shows who wished it, shops that sell
music as files (Bandcamp, Qobuz, 7digital) and the link to listen to.
With Jellyfin (`HOMES_JELLYFIN_URL`, `HOMES_JELLYFIN_TOKEN`, laib#695) a song
already in the music is "Hast du schon … auf dem Album …", and every 15
minutes the open wishes are looked up: one that arrived is ticked off and
its wisher told (bote-notify). Nothing is downloaded from YouTube.

Where a wish is to be had comes from MusicBrainz (no key, one request a
second, in the background after the wish and again hourly when it did not
answer): the album a song is on and when it comes out ("Erscheint am …:
vorbestellen"), its label, and the shops the release, the band and the
label name — Bandcamp first (a record there mostly comes with its download
at once), mail order, the band's and the label's pages, known download
shops. Shops are never asked themselves (Bandcamp lets no program in).
Each wish moves through stages kept in `musikwuensche.json` in HOMES_DATA:
*Wunsch* → *Bestellt* (a record with its download, or the file alone) →
*Datei da* (the record on its way; set by hand, or by Jellyfin when the
download is sorted in) → ticked off when all of it is there.

## Discogs: each person's shelf and wantlist, Platte erfassen (owner 2026-10-25/26)

One Discogs account per person (owner: "es muss doch ein Schlüssel pro
User sein"), connected through the household's Discogs app ("Joshua";
its consumer key and secret from laib: `HOMES_DISCOGS_KEY`,
`HOMES_DISCOGS_SECRET`, laib#696). It is made and ended in the app (`/napi/discogs`, below): the person's
browser goes to Discogs, which asks whether the app may use their account,
and back to `/discogs/zurueck`, the one page left, which says how it went;
Homes keeps
their token in `discogs-konten.json` (HOMES_DATA, 0600, never shown) for
them alone, and only for the connection it started for them (OAuth 1.0a,
PLAINTEXT over https). Per person then: a wish already
on their shelf is "Hast du schon auf Vinyl"; *Auf die Discogs-Wantlist*
puts a wish's album on the wantlist of who presses it; a wish whose album
arrives on its wisher's shelf is ticked off and leaves the wantlist.
*Platte erfassen* (the app's; `/napi/platte`): 1–4 photos of a record. The
phone makes them small and reads the barcode; without a barcode the box's model reads catalogue number, label, artist
and title (`HOMES_LLM_VISION_MODEL`, else the house model; only while it has
the card, else who has it). Discogs is searched by barcode (its check digit
checked), then catalogue number and label, then artist and title on vinyl;
the best five show with their cover (through Homes, `/napi/platte/bild`) and why
they match, and only *Das ist sie* adds one to the person's collection.

## Podcasts (haus#123)

The module `podcasts`, heard and subscribed to in the app. Anyone in
the family subscribes by a link — the feed, a website (its
`<link rel=alternate type=application/rss+xml>`), Apple Podcasts (its id
through Apple's lookup), a Spotify show (its name through Apple's
search; a Spotify-only show is said to have no feed) — fetched by
`internal/abruf`'s rules. Homes reads the feeds itself
(`internal/podcasts/feed.go`; owner 2026-12-27: „Homes ist unsere neue
Podcasts App.“) and keeps no episode: the phone and the speakers play the
publisher's. `podcasts.json` in HOMES_DATA keeps who subscribed to what and
up to when the episodes are known. A link kept under Notizen
(*Aus Link merken*) that is a podcast's subscribes too. The assistant: `podcast_abonnieren(link, person)`.
Every hour Homes reads the feeds and tells an episode published since only
to who subscribed, at most three of one podcast at a time; one announced
ahead waits until it is out. For the voice („Spiele den Podcast …“) it
keeps `.podcasts.json` in `HOMES_RADIO_DIR`: `[{name, url}]`, each podcast
of the household and its newest episode's sound, never an address in the
house's own network; Laib's `home-assistant-sender.py` reads it.

### The app's player: `/napi/hoeren/…` (owner 2026-12-24, ADR 0001 §17)

Podcasts and audiobooks in the app. An episode the phone loads from the
publisher, feed and sound; Homes knows only who subscribed and where they
stopped. An audiobook comes from the box, through Homes, at home and away.
All of it is the device's person's alone (a phone that is nobody's: 403),
in the module `podcasts`; an error is `{"fehler": a sentence}`.
`internal/napi/hoeren.go`, `internal/player`, `internal/abs`.

**Finding a podcast by its name** (owner 2026-12-28) asks the directories of
`internal/podcasts/quellen.json` at once: Apple, fyyd, Podverse. An entry says
where a directory is asked and what its JSON calls a hit's feed, name, maker,
picture and episodes; nothing is programmed per directory. A new one is an
entry and a recorded answer in `testdata/quellen/<name>.json`, which
`TestJedeQuelle` reads with it; on a box, a file of the same shape named by
`HOMES_PODCAST_QUELLEN` adds one, replaces one by name or leaves one out
(`"aus": true`). Once a day each is asked its `probe`, and the log says which
one no longer answers as described. A silent one does not stop the others.
Only the typed words go out, from the box, never who asks. What wants a login
or answers no JSON does not fit.

| Route | Body | Answer |
|---|---|---|
| `GET /napi/hoeren/podcasts` | | `{podcasts: [{feed, titel}], stellen: [stelle]}`, last heard first |
| `POST /napi/hoeren/podcasts` | `{link}` | `{titel, satz, schon}` |
| `GET /napi/hoeren/podcasts/suche?q=` | | `{treffer: [{feed, titel, von?, bild?, folgen?, zuletzt?, da?}]}`: podcasts by their name, the fitting ones first, or for a web address the one behind it (400 with a sentence: none); `bild` for the next route, `zuletzt` the day of the newest episode, `da`: subscribed already. Subscribed with `{link: feed}` |
| `GET /napi/hoeren/podcasts/bild?i=` | | the picture of a hit, fetched by Homes |
| `POST /napi/hoeren/podcasts/beenden` | `{feed}` | `{satz}` |
| `POST /napi/hoeren/stelle` | a stelle | `{stelle}`: the one that stands, which may be another phone's later one |
| `GET /napi/hoeren/buecher` | | `{buecher: [{id, titel, autor, dauer, groesse, dazu_ms, stelle?}]}` by title; `dazu_ms`: when its files are from |
| `GET /napi/hoeren/buecher/{id}` | | the same, `dateien: [{id, dauer, groesse}]` in order and `kapitel: [{start, titel}]`, seconds over the whole book, empty without any |
| `GET /napi/hoeren/buecher/{id}/bild` | | the cover, a JPEG at most 800 wide; 404 without one |
| `GET /napi/hoeren/buecher/{id}/datei/{datei}` | | the sound; `Range` and `If-Range` with the `ETag`, so a broken download goes on |
| `GET /napi/hoeren/ueber?band=\|autor=\|sender=` | | `{text?, von?, link?}`: who a band or an author is, what a station of the house plays (`internal/ueber`, owner 2026-12-28); a band by its MusicBrainz id (which Wikidata knows; MusicBrainz itself is too slow to ask), else like the others by a name whose German Wikipedia article is about one of its kind; a station without one by its website's own description. `{}`: nothing certain; `503`: nobody answered now, ask again. Kept for good in `HOMES_DATA/ueber.json` for everyone and answered from there at once; a text older than three days is asked for anew beside the answer. Every band of the music is asked about beforehand, a new one within minutes of being read in; only the name goes out |
| `GET /napi/hoeren/radio` | | `{sender: [{url, name, bild?, text?, strom?, web?}]}` by name, `web` the station's own website as radio-browser.info knows it, `text` „Pop, Rock · Nordrhein-Westfalen“ from the list (`group-title`), else, as a missing `bild`, from radio-browser.info by the station's address or name; the house's (`HOMES_RADIO_DIR`, the share's `radio/*.strm` and `*.m3u`, which Music Assistant and the voice read too); `strom`: the secure address a phone may play, absent when only a speaker can |
| `GET /napi/hoeren/radio/suche?q=` | | the same with `da` (in the list already): found by name in radio-browser.info, which gets only the word, or what a link leads to |
| `POST /napi/hoeren/radio` | `{url, name, bild?, text?}` | `{satz}`; added to `sender.m3u`, for everybody |
| `POST /napi/hoeren/radio/weg` | `{url}` | `{ok}`; out of every list of the folder, for everybody |
| `GET /napi/hoeren/lautsprecher` | | `{lautsprecher: [{entity_id, name, raum, spielt, weg, google}]}`; `weg`: it left the network less than ten seconds ago and is waited for when something is to play there; `google`: a Cast device, which Google shows on the phones itself |
| `POST /napi/hoeren/lautsprecher` | `{entity_id, url, sekunden, titel?, von?, bild?}`; `titel`, `von` and `bild` (an https address) are what a Google speaker shows on the phones; `url`: an episode's, a station's, or `buch:<id>` for an audiobook | `{sprung}`: `ja`, `nein`, `unbekannt`. Stations and books go through Music Assistant's player of the same speaker; a book without one: 404 |
| `POST /napi/hoeren/lautsprecher/holen` | `{entity_id, url}` | `{ok, sekunden?}` |
| `POST /napi/hoeren/lautsprecher/steuern` | `{entity_id, url, was, wert?}`; `was`: `stand`, `pause`, `weiter`, `springen` (`wert` seconds), `laut` (`wert` 0 to 1), `schlaf` (stops in `wert` minutes; 0: not), `schlafbis` (stops when it is at `wert` seconds) | `{da, spielt, springt, sekunden?, laut?, schlaf?}`: read back; `schlaf`: seconds until its sleep timer stops it, -1: at the end of a song or chapter; the timer runs in Homes, a restart ends it; `da` false when it plays something else by now, which is left alone |
| `GET /napi/hoeren/musik` | `If-None-Match` | the household's music as the person has it, whole, packed, 304 when unchanged: `{lieder: [{id, titel, von, band, band_id?, album, album_id, cd?, nr?, jahr?, genre?, dauer, dazu_ms?, mal?, zuletzt_ms?, herz?, db?}], herz_alben: [id], playlists: [{id, name, lieder: [id], eigen}], mix?}`; `herz_alben` are the albums and bands (`band_id`) with a heart; `mix` is „Dein Mix“ among the playlists; `db` is by how much to change a song to be as loud as the others (Jellyfin's measure, -18 LUFS). The songs are read when Homes starts and, beside what is asked, every 30 minutes; hearts, plays and playlists are the person's of now. 503 while the first reading takes longer than 50 seconds. 409 for somebody without an account in Jellyfin. No Jellyfin: 404 |
| `GET /napi/hoeren/musik/lied/{id}` | `?klein=1`, `Range` | the song's file; `klein`: MP3, 128 kbit/s, without ranges. A song outside the music's folders: 404 |
| `GET /napi/hoeren/musik/bild/{id}` | | an album's cover, JPEG |
| `GET /napi/hoeren/musik/welle/{id}` | | `{welle: [120 numbers]}`, the song's loudness over its length, 100 the loudest; measured at the first ask (some seconds), then kept in `HOMES_DATA/wellen` |
| `GET /napi/hoeren/musik/text/{id}` | | `{zeilen: [{ab?, text}]}`: the words the household's files have, else lrclib.net's (`internal/lrclib`: band, title and length go out, only for a song open in the player; kept in `HOMES_DATA/texte/`, none asked again after 60 days), `ab` in seconds; empty without any |
| `GET /napi/hoeren/musik/mix/{id}` | | `{lieder: [id]}`: up to 40 of the collection that go with the song, itself first: its band, those heard along with it (ListenBrainz), its genre |
| `POST /napi/hoeren/musik/herz` | `{id, an}` | `{ok}`: a song or an album, in the person's Jellyfin account |
| `POST /napi/hoeren/musik/gehoert` | `{lieder: [{id, am_ms}]}` | `{genommen}`: how many from the front were counted in Jellyfin; the rest is sent again |
| `POST /napi/hoeren/musik/nicht` | `{id}` | `{ok}`: not in the person's next mixes |
| `POST /napi/hoeren/musik/playlist` | `{was, id?, name?, lied?, lieder?, nach?}`; `was`: `neu`, `dazu`, `raus`, `schieben`, `nennen`, `weg` | `{id}`, a new one after `neu` and `nennen`; only a playlist of the person's own, else 404 |
| `GET /napi/hoeren/musik/lautsprecher` | | Music Assistant's players, as `/napi/hoeren/lautsprecher` |
| `POST /napi/hoeren/musik/lautsprecher` | `{entity_id, lieder, sekunden}` | plays the songs (at most 200) there one after the other; as `steuern`. An order waits up to 12 s for the speaker to play; a newer one to the same speaker (also a station, an episode, a book) ends that wait with 502 |
| `POST /napi/hoeren/musik/lautsprecher/steuern` | `{entity_id, was, wert?}`; `was`: `stand`, `pause`, `weiter`, `vor`, `zurueck`, `springen`, `laut`, `aus`, `schlaf`, `schlafbis` | `{da, spielt, springt, sekunden?, laut?, schlaf?, titel?, von?}` |
| `GET /napi/hoeren/laeuft` | | `{raeume: [{entity_id, name, google, art, titel, von?, bild?, wer?, spielt, springt, sekunden?, dauer?, laut?, schlaf?, seit?, liste, umzug}]}`: what plays or is paused (at most two hours) on the house's speakers, the same for every phone (owner 2026-12-28). `art`: `musik`, `folge`, `radio`, `buch`, `andere` (another app's, which can be paused but neither listed nor moved); `wer`: who laid it on, kept in memory only; `seit`: when somebody last laid something on through Homes, in ms; `liste`: it has a list; `umzug`: it can go on in another room. A phone whose watch says `laeuft: true` gets a `laeuft` frame when any of it changed. These routes answer at home only; `/napi/kann` says `laeuft` in `mehr` |
| `POST /napi/hoeren/laeuft` | `{entity_id, was, wert?}`, `was` as `musik/lautsprecher/steuern` | `{ok}` |
| `POST /napi/hoeren/laeuft/umziehen` | `{entity_id, nach}` | `{ok}`: songs with their whole list (Music Assistant's `transfer_queue`), an episode, a station or a book at its place; what played there ends |
| `GET /napi/hoeren/laeuft/liste` | `?entity_id=` | `{stelle, lieder: [{id, titel, von?, dauer?, wer?}]}`: Music Assistant's own queue of the room, read through Home Assistant (`get_queue`), from 20 songs before the one that plays (`stelle`) |
| `POST /napi/hoeren/laeuft/liste` | `{entity_id, was, id?, um?, lieder?}`; `was`: `dazu`, `danach` (`lieder`, at most 200), `weg`, `schieben` (`id`, by `um` places) | the list as it is then. Home Assistant 2026.12 cannot move or remove one song: the ones after the playing song are laid on anew (`replace_next`). 409 with its sentence: the song is with the speaker already, the list changed, or it is the last one |
| `GET /napi/hoeren/party` | | `{an, bis?, link?}`: the party for guests on Music Assistant (`internal/party`, the box's door beside it); `bis` when it ends by itself (seconds since 1970; missing: the box keeps it open), `link` what a guest's camera opens. An admin's (else 403), at home; `/napi/kann` says `party` in `mehr` |
| `POST /napi/hoeren/party` | `{an}` | opens it, or closes it and throws every guest out; answers as `GET` |

A station that falls silent goes on by itself (`internal/player/wieder.go`, owner
2026-12-30): every ten seconds Homes looks at the speakers that play one. When one
stops, Homes asks the station: if it delivers, a person ended it and it stays off;
if not, it is laid on again on the same speaker as soon as it delivers, for at most
a quarter of an hour. *Pause*, *aus*, another programme there or a television on in
that room ends the waiting.

- **A stelle** is `{feed, folge}` (the episode's guid) or `{buch}`, with
  `titel, sekunden, dauer, fertig, am_ms` (when it was last heard; a time
  ahead counts as now). The later one wins. `hoeren.json` in HOMES_DATA, by
  person, the last 3,000 each. A book's `sekunden` are over the whole book.
- **The audiobooks are a folder** (`HOMES_HOERBUECHER_DIR`, the share's
  `audiobooks`, only read; `internal/buecher`, owner 2026-12-29:
  „wenn wir dadurch das system verschlanken“). A folder with MP3, M4A or M4B
  files in it is a book. Title, authors and chapters come from the
  `metadata.json` in it (Audiobookshelf wrote those), else from the files'
  tags, else from the folders' names (`<author>/<title>`,
  `<series>/<NNN> - <title>`); the cover from a picture beside the files,
  `cover.*` first, else from the first file that carries one. The files are in
  the order of their disc and track numbers when each has its own, else by
  name, 2 before 10. What was read is kept in `HOMES_DATA/buecher.json` and
  read again when a folder's names, sizes or times change; Homes looks at most
  every 30 seconds, when somebody asks.
- **A place in a book is the person's own**, kept by Homes alone, on every
  phone of theirs.
- **A file** is only ever one of that book's audio files, by its id; a link
  out of the folder is not followed.
- **A book on a speaker** is played by Music Assistant, which reads the same
  folder (`filesystem_local`) and knows a book by the path of its first file
  (where it refuses that one as „a later chapter“, because a volume has its own number there: by
  the next files, a book of one file as a single piece);
  its order follows the same rule.
- **A speaker** (Home Assistant's media players that take an address; no
  television, one of two of the same device) plays the publisher's address,
  which must be the internet's (`abruf.Oeffentlich`); then Homes sends
  `media_seek` and reads the position back: `sprung` says whether it went.
  Only at home, as every switch (ADR 0009). `holen` stops it and says how
  far it was; it leaves alone what somebody else started there since. An
  audiobook plays on no speaker: a speaker cannot sign in.

## Musik (haus#107; owner 2026-11-04: „Musik verwalten“)

In the app under Hören, only with laib's music inbox: `HOMES_MUSIC_INBOX`,
else `/musik-eingang` when it is mounted (laib#639's homes template mounts
it there; beets sorts it into the music and Jellyfin). Managing the
household's music, not what is playing, and only its files (owner: „nur
Dateien darstellen, aber nichts Komplexes“; what came in last is the music
app's or Jellyfin's):

- **Hinzufügen**: how music gets in — on the phone, share songs or an
  album as a ZIP to Homes (`POST /napi/musik`); with the network drive
  (`HOMES_SAMBA_DIR`), at home on a computer into `musik-eingang` on the
  share `Gemeinsam`. Under it one list of the files,
  a row each: „wird einsortiert …“ for what is at the inbox's top or in its
  `.in-arbeit/` (the app asks again every 10 s meanwhile, and it says
  after ten minutes that it takes longer and a message follows); „nicht
  übernommen · <when> · von <who>: <reason>“ for what beets kept back
  (`_nicht-importiert/<run>/`; when from the run's name, who from beets'
  status `letzte[].von` where it still says, the reason from `GRUND.txt` —
  a folder's many files with one reason as that reason and their count,
  „keine Musikdatei (1.204 Dateien)“), with „Noch einmal einsortieren“
  (back into the inbox, the person's sidecar beside it) and „Löschen“
  (asked; that one upload only, 30 days in the inbox's hidden
  `.papierkorb`, Rückgängig right after) on its row. Löschen is for who
  uploaded it or an admin (owner 2026-11-05; 403 otherwise), for anyone
  where no one knows who; „fertig: 2 Alben,
  24 Titel in der Musik“ for the last week's uploads from beets' own status
  in laib (`letzte`, at most five).
**In the app** (owner 2026-12-24: „Das bisschen was da ist sollte in die
App.“; `internal/napi/musik.go`, the logic in `internal/musik`), the
device's bearer, the person the device's:

- `GET /napi/musik` → `{dazu: [how music gets in], zeilen: [{stand: wartet |
  nicht | fertig, name, text, lauf?, loeschen?}]}`: the files as above; `loeschen` where this person may.
  It never waits for Laib to measure: beets' status as Laib said it last (`laib.Eigenes`).
- `POST /napi/musik/datei` `{tun: nochmal | loeschen | zurueckholen, lauf?,
  name?, id?}` → the same with `satz`, and after `loeschen` `zurueck`, the id
  for `zurueckholen` (30 days). Who may delete is decided on what Laib says
  now (`EigenesFrisch`); a refusal is `{fehler}` with 400, 403, 409.

Platte erfassen and one's Discogs there too (owner 2026-12-24;
`internal/napi/platte.go`, the logic in `internal/platte`), with the
household's Discogs app only; a phone that is nobody's: 403, everything under
`/napi/platte` without one's own Discogs: 409, a refusal `{fehler}`:

- `GET /napi/discogs` → `{verbunden, name?, seit?}`; `POST /napi/discogs`
  `{tun: verbinden | trennen}` → the same with `weiter` (Discogs' own page to
  say yes on, in the browser; it comes back to `/discogs/zurueck`, which needs
  the same person signed in) or `satz`.
- `POST /napi/platte`, a form: `barcode`, `katalognummer`, up to four `foto` →
  `{notizen?: [what could not be read], gelesen?, treffer: [{release, name,
  kuenstler, titel, text, grund}]}`. The photos are read only without a
  barcode. `GET /napi/platte/bild?r=<release>`: its cover.
- `POST /napi/platte/dazu` `{release, kuenstler, titel}` → `{satz}`.

## Musik für dich (owner 2026-12-25)

`GET /musik-fuer-dich` (`internal/pages/musik_mix.go`, `internal/mix`), a row
of Hören, with the module `gesehen` and both Jellyfin keys
(`HOMES_JELLYFIN_KEY`, `HOMES_JELLYFIN_TOKEN`). Nothing happens before the
person asks. First comes „Was magst du?“ (`internal/pages/musik_wahl.go`,
`internal/mix/geschmack.go`; again with `?bands=1`): a dozen bands, eight of
them what the person hears most, the rest any of the collection, more by
`tun=mehr`, one by its name by `tun=suchen`. A tap (`tun=band`) turns a band on
or off; on, up to four bands others hear along with it follow it, from
ListenBrainz (`internal/listenbrainz`) by the band's MusicBrainz id: from the
file's tags or as Jellyfin found it, else looked up by name (`internal/musicbrainz`).
Jellyfin goes by the name alone and may take a namesake: MusicBrainz is asked once
who is behind such an id (`internal/mix/richten.go`, kept in
`HOMES_DATA/musik-namen.json`); nobody of that name, and the id goes, with the bands
that came along and were not tapped, and an album's cover shows the band. Only the band goes
out, never who asks; the answers are kept two months for everyone in
`HOMES_DATA/musik-aehnlich.json`. One may go on without a choice. „Aus YouTube Music
übernehmen“ (`internal/pages/musik_verlauf.go`, `internal/mix/verlauf.go`) takes
a Google export, the ZIP as it is or the history's JSON: the page's script opens
it on the person's device and sends (`tun=verlauf`) only what was heard in
YouTube Music, each song once with how often and when last; the file never
leaves the device. Spoken word is left out. It is kept per person in
`HOMES_DATA/musik-verlauf.json` (a new one replaces it, `tun=vergessen` deletes
it), its eight most heard bands are tapped for the person to look over, and its
plays count in the mix beside Jellyfin's. With
`tun=mischen` Homes keeps two private playlists in
the person's own Jellyfin account, which any player on it (Symfonium, once it
takes the server's playlists) shows:

The page (`internal/pages/musik_band.go`, the owner's sketch of 2026-12-25)
shows the mix with its bands' pictures (`GET /musik-fuer-dich/bild?i=`, the
artist's in Jellyfin, else an album's; only one of a band of the house; a band
without one has its initials), and two lists of bands others hear along with the
tapped ones, each with the reason: „Habt ihr schon“ and „Neu für dich“. A band's
own page (`?band=<MusicBrainz id>`, only one suggested to that person) has the
five songs people hear most (ListenBrainz' radio, the titles from MusicBrainz),
each with „+ Wunsch“ for the music wish list (`tun=wunsch`), and „Mehr davon“
(`tun=ja`: tapped) and „Nicht meins“ (`tun=nein`: never offered, suggested or
mixed again until searched for).

- „Homes: Dein Mix“: 40 songs of the household's music, at most three by an
  artist: 16 drawn from what the person hears (Jellyfin's play counts, a play
  counting half after 180 days), the rest hardly heard ones by the 20 artists
  that lead: the tapped, those near several of them, the most heard; none of the last mix while there are others. New every Monday
  after 04:00 (looked at hourly) and by „Neu mischen“.
- „Homes: Lange nicht gehört“: up to 40 songs heard three times or more, but
  not for 180 days; made only from ten such songs on.

Homes makes and fills these two and writes nothing else to Jellyfin; it never
deletes: `tun=aus` ends the renewing and the person deletes the playlists in
their player. Which songs, and since when, is in `HOMES_DATA/musik-mix.json`,
per person; the page shows each only their own. The log has counts, no titles.

## Sehen (haus#152)

The app's „Sehen“ (`internal/gesehen`): what the
person signed in watched last in Jellyfin, each their own, an admin too (owner
2026-12-25: „Ich würde "sehen" herauslösen und separat aufführen.“; what they
heard is on Hören); „Was als Nächstes?“ puts a title on the
household's list „Filme & Bücher“, unless the box has it or they saw it.

**In the app** (owner 2026-12-24: „Die Übersichtsseite gesehen & gehört auch in
die App.“; `internal/napi/gesehen.go`), the person the device's:

- `GET /napi/gesehen` → `{karten: [{titel, zeilen: [{titel, text?}], satz?,
  stumm?}], arten?, hinweis?, wunschliste?, wuensche?}`: a card a service, `satz` why it is
  empty, `stumm` when the service did not answer within 6 s; `arten` (Film,
  Serie, Buch), `hinweis` and `wunschliste` (a card too) with the list; `wuensche` every open wish as
  `GET /napi/musik` has it, on a box with a music inbox.
- `POST /napi/gesehen` `{titel, art}` → `{satz, wunschliste}`; the same wish
  again says that it stands there. 400 without a title, 503 `{fehler}` when the
  list is not reached.

## The Homes script

Every family page carries one inline script in its head (`hausScript`,
`internal/pages/skript.go`; owner 2026-10-24: scripts are welcome). A POST
form goes in the background: the pressed switch flips at once, a button
with `data-laeuft` says what runs, the answer goes into the page in place,
the address following a redirect. Only what changed is touched (owner
2026-12-19: „… alles springt.“): the new body is laid over the old one node
by node, matched by `id` or `data-teil`, else by place; a node the same as
before stays, so scroll, focus, open folds and sheets and pictures stay; a
picture with a new address is loaded first, then shown in the same element;
a page fetched again that is the same touches nothing. A
refusal the server says as `text/plain` (`/schalten` does when asked with
`X-Homes-Skript`) is shown at the bottom and the page stays. `data-frage`
asks before a removal, `data-kopieren` copies the field before it, a
`<div hidden data-auffrischen=N>` refreshes the page in place every N
seconds while it is seen and nobody types (Energie 60, Dokumente 2–5
while a scan moves). Pages that show Home Assistant's things are pushed
instead (owner 2026-10-24): with `data-live` the script listens on
`GET /live` (server-sent events, behind Authelia like every page; one
`state_changed` subscription to HA while anyone listens, sensors left
out) and fetches the page in place as soon as a thing on it changes (its
id on the page as a whole word) —
Räume, a thing (`seite`), Start any thing (`alle`); their N=120
is only the fallback and for the Kalender tile's line and Für dich. `data-ganz`
leaves a form to the browser.

## Homes Setup (homes ADR 0016)

With `HOMES_SETUP=on`, Home Assistant and `HOMES_HA_PUBLIC_URL`: `/box/setup/`,
admins behind Homes' own login, and only at home (409 with the sentence).
`GET stand`: `{gefunden:[{id,name}], geraete:[{id,name,modell}], raeume:[{id,name}],
musik:{stand,satz,link?}, satz?, link?}`: what Home Assistant found and nobody
connected, and the devices without a room. `POST tun` (JSON, this page only):
`{"tun":"verbinden|ablehnen|raum|keinraum","id","name","raum","neu"}`, answered
with the same. What needs a password goes on in Home Assistant's own dialog
(`link`). Devices that need no room are kept in `HOMES_DATA/setup.json`.
`GET /napi/kann` names it `homes-setup` in an admin's `mehr`: the app's row behind the gear (owner 2027-01-02).

**What a find is** (`internal/setup/bekannt.go`, owner 2027-01-02). Each find says in everyday words
what it is good for (`dienste`, one line per integration; one that is not there gets Home Assistant's
name). What the house has already stands folded under „Schon da, noch einmal gefunden“: the name it
has here, its room, what it can do today (`da`) and what this way would add (`neu`); „Nichts“ leaves
only „Ausblenden“. Two things are one when they are called the same on two ways, or share a word with
a number („5690“) where a house has one of the kind (`einmal`); a second plug like the first stays new.

The menu's entry opens it at once in the same tab (`Punkt.Direkt`), „back“ leads to where somebody came
from; the sentence and the button stay for a browser that does not go there. The extension reaches a
box with Laib at Home Assistant's next pre-start.

**Appliances by Home Connect** (owner 2027-01-02) are connected without the maker's cloud where Home Assistant has the
extension `homeconnect_ws` (Laib's `ERWEITERUNGEN`): `{"tun":"verbinden"}` on such a find starts its sign-in, `anmelden` in
the answer is the step that is open (`link` to sign in at the maker's, `wahl` of several appliances, `wert` the address to
correct), `{"tun":"anmelden","wert":…}` answers it, `{"tun":"abbrechen"}` ends it. The password is typed only at the maker's.
The maker then sends the browser to `https://app.home-connect.com/auth/prod?…`, which is no page: the person copies it from
the address bar and pastes it here. Without the
extension Home Assistant's own dialog goes on. The step is kept in memory until Homes restarts. While it is open the appliance's own
find is ended in Home Assistant, which else refuses the sign-in (`already_in_progress`), and shown by Homes
(`internal/setup/platz.go`). The address
is the one the appliance announces (`ha.Adresse`), typed only when that fails; the maker's cloud is not offered beside
the direct way. Each way it fails has
its own sentence (`internal/setup/grund.go`) and one word with the status in the log, `setup: home connect: …`.

## Homes in Home Assistant's menu (homes ADR 0014)

With `HOMES_HA_BRUECKE_LISTEN` and `HOMES_HA_BRUECKE_KEY` (at least 20
characters) Homes opens a door for its extension of Home Assistant
(`custom_components/homes`); every request there shows the key in
`X-Homes-Schluessel`.

- `GET /bereit`: `{"menue":[{pfad,name,bild,teile|link,text?,admin?}]}`, the
  entries this house has: Zuhause (the rooms), Einkauf & Rezepte, Hören, Notizen & Dokumente,
  Kontakte with their parts; Sehen (Jellyfin), Fotos, Wo ich war, Archiv, and for admins Homes Setup
  (`/box/setup/` with `HOMES_SETUP=on`, else `/box/haushalt`) and Laib as a link. The extension
  asks every two minutes and follows.
- `GET /integration.tar.gz`: the extension itself, for who installs it there.
- Everything else is for the person behind `X-Remote-User-Id`: the page
  (`?teile=…&name=…&aussehen=dark|light#<part>`), a podcast's episodes
  (`/folgen?feed=…`) and the `/napi` paths in `haNapi` (`cmd/homes/haneben.go`).
  No admin. `/raeume` lists lamps, blinds and sockets by room and switches one
  (`{"id","tun","data"}`), at home only; no door, garage or lock.
- The extension's choice „aufraeumen“ takes Home Assistant's own „Medien“,
  „To-do-Listen“, „Verlauf“ and „Logbuch“ out of the menu, once; what an admin
  shows again stays, and all are back when the extension goes.
- Who that is, the household's sign-in says: the extension sends the number it
  gave the person in Home Assistant (`X-Remote-User-Nummer`, the `sub` of the
  provider `auth_oidc`), and `HOMES_HA_KENNUNGEN` names the login behind it.
- Without that number or that file the person says it once: `GET /` of somebody unknown links to
  `/ha-verbinden?code=…` behind Homes' own login, whose yes (`POST`, the code
  ten minutes, once) keeps the two in `HOMES_DATA/ha-verbunden.json`;
  `/ha-verbinden` without a code ends it (`tun=trennen`), and then
  the number does not count either until they say yes again.

## Plugins (homes ADR 0003 §3, homes#375)

A plugin is a program of its own (layer 2: the archive first) that Laib
registers with Homes; Homes names none of them. Laib's homes template
wires each with `instances:` into the environment:
`HOMES_PLUGIN_<NAME>="<person>=<url> …"` for a plugin installed per person
(each instance seen by its person only) or one `<url>` for everyone, and
its key `HOMES_PLUGINKEY_<NAME>_<PERSON>` (or `HOMES_PLUGINKEY_<NAME>`).
Removing the plugin removes its entry, and Homes drops what it kept of it
at the next start.

**Contract 1** (`internal/plugin`, example `internal/plugin/testdata/vertrag-v1.json`):
`GET <url>/homes/v1?person=<login>` with the key in `X-Homes-Plugin-Key`
answers JSON: `vertrag` (1), `name`, `link` (https), and optionally
`icon` (a Homes icon name), `zeile` (its tile's line on Start), `start`
(`{titel, zeile, link}`, its `zeile` the tile's line before `zeile`), `aufgaben` (at most 20 of
`{id, titel, warum, link, art}`, `art` `frage`, `schluessel` or
`einrichten`; `id` a word, never a name) and `widgets` (at most 8 of
`{name, titel, wert, link}`, for the app; no page shows them yet).
`aufgaben` absent means „cannot say now“: Homes keeps the ones handed over
last, with their text, in `HOMES_DATA/plugins.json` (laib docs/DATA.md),
and shows them with *Stand: <day>*; an empty list clears them. Homes asks
on Für dich, Start's row and the app's list, and every 5 minutes
for each person's own plugins, so the tasks arrive while the plugin is
open even when nobody looks. A plugin that never answered, or answers 404
(no contract), leaves no trace; one that answered before and is silent
now, or answers outside the contract, keeps its entry and tasks and
shows one quiet line, *<name> antwortet gerade nicht.* The archive's
*Fürs Telefonbuch* is one such task, a count only (`telefonbuch`,
*Fürs Telefonbuch: N Vorschläge im Archiv*, its link the archive's
Telefonbuch tab; owner 2026-11-29: no name in it).

**Contract 2** (homes ADR 0005 §3, §4, §7, §8; `internal/plugin/v2.go`,
example `testdata/vertrag-v2.json`): Homes asks `GET <url>/homes/v2`
first and falls back to `/homes/v1` on 404. The answer is contract 1 plus
`bericht` — `{version, stand, offen, offen_bis?, zeilen: [{id, zahl |
datum, text, link?, stand}]}`, at most 20 rows of counts, dates and fixed
texts, each dated — and `zeichen`, base64url(HMAC-SHA256(key,
`archiv-bericht-1.` + the bytes of `bericht` as sent)). A report whose
sign does not hold, or with a row outside this, is no answer. Homes keeps
the newest report with its proof in `plugins.json`, and the last one made
while open, whose rows the newest lacks are shown with their date; and the
counts the person saw last (*seit dem letzten Mal*). Live, never kept:
`GET <url>/homes/v2/vorschlaege?person=&art=beziehung|karte|telefonbuch|naehe`
(at most 50 rows; `423` closed or not granted), and her decisions back,
`POST <url>/homes/v2/entscheiden` (form `d`, `s`: HMAC over
`archiv-entscheid-1.` + d; ja, nein, spaeter, weissnicht). A nein is kept
in `plugins.json` as the row's opaque id only, so it is never shown again,
and sent again while the plugin could not take it.

- *Dein Archiv* (`/meine-daten/archiv`, and its card on Meine Daten; only
  the person whose archive it is). Closed: *Abgeschlossen · Stand: …*,
  *Was dein Archiv für dich getan hat* (the report's rows, *+N seit dem
  letzten Mal*, a row the newest report lacks with *Stand: <day>*; a row
  naming one of her phone contacts is refused), *Nur wenn das Archiv
  offen ist* (Nachrichten durchsuchen, Vorschläge aus Nachrichten · N
  warten, Steht nahe und Lange nichts gehört, Vorschläge fürs
  Telefonbuch), *Geht immer, auch ohne Archiv* (Familie, Wer ist wer?,
  Kontakte aufräumen) and *Archiv öffnen*: a GET to the archive's
  `/tresor?zurueck=<this page>`, which opens with the passkey first and
  comes back. Open: *Offen bis 23:40 · schließen* (the archive's page) and,
  after the page (`/meine-daten/archiv/live`, *Archiv wird gefragt …*),
  *Steht dir nahe* (name and step, at most 12), *Lange nichts gehört*
  (name and *seit Jahren*), the waiting suggestions' counts with their
  links; or *Das Archiv ist noch zu …* or *Dein Archiv antwortet nicht.*
  Every page and part with live rows is `Cache-Control: no-store`.
- *Vorschläge aus deinem Archiv* on *Wer ist wer?* (after the page,
  `/kontakte/wer-ist-wer/archiv`): one at a time, *Vorschlag aus deinem
  Archiv · aus euren Nachrichten*, *Ist X Partner/in von Y?*, Ja (Homes
  writes it with the relation sheet's writer, then tells the archive), Nein,
  Später, Weiß ich nicht, and *Warum? Im Archiv ansehen ›*. Closed: *N
  Vorschläge warten in deinem Archiv (Stand …)* and *Archiv öffnen*.
- *Fürs Telefonbuch* (`/kontakte/telefonbuch`): the archive's group,
  *Kennengelernt über* and Zusatz lines, live, ticks, *Übernehmen* (kept as
  corrections for her phone, as `/intern/telefonbuch` keeps them, then
  told to the archive) and *Nicht vorschlagen*. Each tap is said on the page.
