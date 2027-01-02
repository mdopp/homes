# Running Homes

On a Laib box the `homes` template does all of this; this page is for running it by hand and for knowing what each variable does. Which variable belongs to which area: [ADR 0001 §7](adr/0001-modules.md).

```
LAIB_URL=http://host.containers.internal:5900 LAIB_TOKEN=<the homes hand's token, minted on laib add homes> \
HOMES_PROXY_SECRET=<what Caddy sends as X-Homes-Proxy> LAIB_PUBLIC_URL=https://laib.<domain> \
HOMES_LISTEN=0.0.0.0:8650 HOMES_ASSISTANT=Homes HOMES_WAKEWORD="Okay Nabu" \
HOMES_KONTAKT_LISTEN=0.0.0.0:8652 HOMES_KONTAKT_URL=https://<domain> \
HOMES_TEASER_HOST=<domain> HOMES_TEASER_PERSON=<box.yml notify.person> \
HOMES_APP_SHA256=<the Homes app's signing certificate SHA-256, AB:CD:…; comma-separated for several> \
HOMES_HA_URL=http://host.containers.internal:8123 HOMES_HA_TOKEN=<a long-lived HA token> \
HOMES_ENERGY_FLOW=pv=sensor.…,house=sensor.…,grid=sensor.…,battery=sensor.… HOMES_ENERGY_TOTALS=PV-Erzeugung=sensor.…,… \
HOMES_ENERGY_STATS=bezug=sensor.…,einspeisung=sensor.…,solar=sensor.… \
HOMES_HA_PUBLIC_URL=https://home.<domain> HOMES_COVER_INVERTED=cover.…,… HOMES_RADICALE_PUBLIC_URL=https://caldav.<domain> \
HOMES_HAUSHALT_TOKEN=<the Bote's bearer> HOMES_MESSEN_TOKEN=<the Werkstatt's bearer for /intern/messen> TZ=Europe/Berlin \
HOMES_RADICALE_URL=http://host.containers.internal:5232 HOMES_RADICALE_USER=<service account> HOMES_RADICALE_PASSWORD=<its password> \
HOMES_PAPERLESS_URL=http://host.containers.internal:8000 HOMES_PAPERLESS_TOKEN=<a Paperless API token> \
HOMES_DOKUMENTE_URL=http://host.containers.internal:8720 \
HOMES_PAPERLESS_PUBLIC_URL=https://paperless.<domain> HOMES_PAPERLESS_LAN_ONLY=true HOMES_DOCUMENTS_MAIL=dokumente@<domain> HOMES_NOTES_DIR=/notes \
HOMES_QMD_URL=http://127.0.0.1:8181 HOMES_QMD_DOCUMENTS=dokumente HOMES_DOCUMENTS_DIR=/dokumente HOMES_UPLOAD_DIR=/consume \
HOMES_LLM_URL=http://host.containers.internal:11435/v1 HOMES_LLM_MODEL=gemma-4-e4b HOMES_LLM_KEY=<the model key> \
HOMES_BOTE_URL=http://host.containers.internal:8642/v1 HOMES_BOTE_KEY=<the Bote's API_SERVER_KEY> \
HOMES_NOTIFY_URL=http://host.containers.internal:8645 HOMES_NOTIFY_KEY=<the Bote's BOTE_NOTIFY_TOKEN> \
HOMES_BRETT_URL=http://host.containers.internal:8647 HOMES_BRETT_KEY=<the Bote's BOTE_BRETT_KEY, the Auftragsbrett's door> \
HOMES_BUMPER_URL=http://host.containers.internal:18743 HOMES_BUMPER_KEY=<bumper's BUMPER_WLAN_KEY: the robot's Wi-Fi, relayed to the Rundgang> \
HOMES_PARTY_URL=http://host.containers.internal:8793 HOMES_PARTY_KEY=<music-assistant's MA_PARTY_KEY: the button „Party“> \
HOMES_STT_PROVIDER=stt.faster_whisper HOMES_STT_LANGUAGE=de \
HOMES_SAMBA_DIR=/samba-accounts HOMES_SAMBA_HOST=<the box's LAN address> \
HOMES_ARCHIV_DIR=/archiv-eingang \
HOMES_REITTI_URL=http://host.containers.internal:<Reitti's host port> HOMES_REITTI_PUBLIC_URL=https://reitti.<domain> \
HOMES_FOTOS_TUER=<https://photos.<domain>: Immich from anywhere for devices with a certificate Homes made, ADR 0013; empty: off> HOMES_IMMICH_URL=http://host.containers.internal:2283 HOMES_IMMICH_KEY=<an API key of the owner's Immich account: person.read, person.create, person.update, person.merge, user.read; asset.upload, face.read, asset.delete for the contacts' pictures; album.create, album.read, albumAsset.create for the household's contact photos' album; asset.read, asset.view for a pair's places and small faces; person.statistics for photo counts> HOMES_IMMICH_PUBLIC_URL=https://photos.<domain> \

HOMES_USAGE_URL=http://host.containers.internal:8094 HOMES_USAGE_TOKEN=<usage-metrics' USAGE_METRICS_TOKEN> ./homes
```

`HOMES_NOTIFY_URL` and `HOMES_NOTIFY_KEY` are the Bote's bote-notify, its base
and bearer (`BOTE_NOTIFY_TOKEN`; laib#1360): Homes posts one message to one
person of box.yml people itself — a *Zugang anfragen* request, a contact
link's answer, a tag's wish to the admins and its outcome, a new podcast
episode, a music wish that arrived. A text is at most 1000 characters,
control characters are dropped, the person is a login; bote-notify takes her
first reachable channel and limits how many a minute. Unset (no Bote), no
message goes out: the log says so once per kind, and what waited stays on
its page (the admins' Start, Für dich).

`HOMES_ASSISTANT` is the assistant's name and `HOMES_WAKEWORD` the wake word
as the family says it („Okay Nabu“, „Hey Jarvis“ or „Hey Mycroft“), both
from Laib's box.yml (`assistant:`, `wakeword:`; laib ADR 0030); unset, *Homes*
and *Okay Nabu*. The wake word is said on the Aktivierungswort page and in
Sprechen's line on the speakers.

`HOMES_MESSEN_TOKEN` is the bearer the Werkstatt files a measurement with
(`werkstatt messen`, [ADR 0006](adr/0006-das-telefon-misst-fuer-die-werkstatt.md),
its amendment 2026-12-05, laib#1359): only that key is answered;
unset, Homes serves neither `/intern/messen` nor `/napi/messen`, keeps no
`messungen.json`, and Box → Haushalt has no row „Messungen“.

`HOMES_RUNDGANG_TOKEN` is the Rundgang's bearer (laib-apps' `rundgang`
template generates `RUNDGANG_HOMES_TOKEN`, Homes borrows it): only that key
is answered on `/intern/rundgang.json`, `/intern/rundgang/schalten` and
`/intern/rundgang/sauger…`
([REFERENCE](REFERENCE.md#der-rundgang-fragt-homes-owner-2026-12-19));
unset, or without Home Assistant (module `geraete`), Homes serves none of them.
It also says the Rundgang is on the box: with `HOMES_APPS_URL`, `/hauskarte`
answers a 302 to `HOMES_APPS_URL` + `/rundgang/` (ADR 0008, 2026-12-22);
without either, a page says the house map is not set up here.
`HOMES_RUNDGANG_URL` is no longer read (Homes draws no map since 2026-12-22).

`HOMES_APPS_URL` is Laib's list of the box's pages and apps
(`https://apps.<domain>/`, laib's `${APPS_URL}`, Ablauf L-164): Start's tile
„Apps“, `/apps`, `/napi/kann`'s area `apps` with `apps_url`, and with
`HOMES_RUNDGANG_TOKEN` the target of `/hauskarte`. Unset or not an http(s)
address: none of them.

`HOMES_HA_BRUECKE_LISTEN` and `HOMES_HA_BRUECKE_KEY` (module of Home
Assistant) open the door for Homes' entries in Home Assistant's menu (ADR
0014): a listener for that one program, never a public route.
`HOMES_HA_KENNUNGEN` is a file of the household's sign-in, `{"<number>":"<login>"}`:
who signed in to Home Assistant with that account is known by it and confirms nothing.
`HOMES_KONTAKT_LISTEN` and `HOMES_KONTAKT_URL` are Kontakt prüfen lassen's page
without a login (module `kontakte`): a second listener on which Homes serves
that one page and nothing else, behind Laib's route on the domain itself (auth
none, rate and body limited in Caddy); either unset, no listener and no
links. *Kontakt austauschen*'s page (`/t/<token>`, its Server-Sent Events
stream `/t/<token>/live` and `.vcf`) is on the same listener; its sessions
are held in memory, so a restart of Homes ends every one of them (Caddy's
`reverse_proxy` flushes a `text/event-stream` at once; a request-duration
limit on the route would cut the stream, which reconnects after 5 s).

`HOMES_NAMEN_ANS_TELEFON=aus` holds name changes back from the phone again
(module `kontakte`), as during the pause of 2026-11-30: no name goes to
anyone's phone, and the pages say what to change there by hand
(`docs/REFERENCE.md`, `/napi/kontakte/korrekturen`). Unset, the default
since 2026-12-01 (owner „Leg los“), names go 1:1 and are checked against
the phone's fresh card before it writes; a name held during the pause comes
back to its owner as a conflict, never sent by itself.
`HOMES_TEASER_HOST` puts the teaser for visitors without an account
on the same listener and the same address (Laib's route on the domain
itself, auth none): a path with a link's form is a link, every other one the
teaser's, any other Host 404; unset, the listener is Kontakt prüfen lassen's alone, on any
Host. `HOMES_TEASER_PERSON` is whom Homes tells of a *Zugang anfragen*
request (box.yml `notify.person`); unset, nobody, the request still waits
on the admins' Start. `HOMES_APP_SHA256` is the Homes app's signing
certificate fingerprint (SHA-256, with or without colons; several
comma-separated: the release key and Play's app signing key): Homes then
serves `/.well-known/assetlinks.json` for the app's package, so a tag's
`<HOMES_PUBLIC_URL>/tag/<id>` opens the app directly (an Android App Link,
ADR 0004 §5); unset or no valid fingerprint, that path is 404 and a tag
opens the browser's `/tag/<id>` page. Android fetches the file without a
login, so Laib's route needs it in `bypass` as it has `/napi/`.
`HOMES_DATA` also holds `tag-aktionen.json` (what a tag does of Homes' own),
`tag-verbindungen.json` (an automation's config before Homes linked a tag
to it, for „Lösen“) and `tag-freigaben.json` (the wishes waiting for an
admin, dropped after 7 days, decided ones kept 30), ADR 0004 §8.
It also holds `telefone.json` (each reporting phone's registration with
HA's mobile_app: its webhook id, a secret, 0600; ADR 0004 §7).
`HOMES_DATA` (default `/data`) holds `devices.json`, `favoriten.json`
and `kontakt-antworten.json` (the links' hashes and the answers, 0600), and `plugins.json` (each
registered plugin's last answer per person, its handed-over tasks with their text, 0600; `HOMES_PLUGIN_<NAME>`
and `HOMES_PLUGINKEY_<NAME>_<PERSON>` are the plugins Laib registers, docs/REFERENCE.md „Plugins“); `HOMES_PUBLIC_URL` is the
origin the setup link carries (default `https://<Host>`). Homes' Laib token is the `homes` hand: status, inbox, journal, restart —
nothing else (no exec, no write). There are no static device tokens. Image: `ghcr.io/mdopp/homes`. Laib template: `homes` (route `www.<domain>`, the domain itself redirects
there, `bypass: [/napi/]`; the
upload needs the share's consume folder mounted writable at
`HOMES_UPLOAD_DIR`, on a file system with hard links, and Caddy letting a
request of 64 MB through; the message backups need
`${DATA_DIR}/archiv-eingang` mounted writable at `HOMES_ARCHIV_DIR`,
`/archiv-eingang`, and a 16 MB request body).

`homes export-documents` runs once instead of the server and exits (the
refresh timer runs it in Homes' container, `podman exec systemd-homes
/homes export-documents`, before `qmd update`): it reads
`HOMES_PAPERLESS_URL`, `HOMES_PAPERLESS_TOKEN` and `HOMES_DOCUMENTS_DIR`,
does nothing without them, and exits 1 only when the folder fails.

`homes import-takeout [-dry-run] [-skip-calendar Name]… <zip>…` brings
a Google Takeout archive in once (haus#13, laib ADR 0017 §4), with
Homes' own Radicale account and notes folder (`HOMES_RADICALE_*`,
`HOMES_NOTES_DIR`; one not set is left out and said so): the calendars'
entries into the Haushalt calendar, the contacts into the Haushalt
address book (both shared for now, haus#11), the Google Keep notes as
Markdown into the notes folder's `Google Notizen`, their attachments into
`Google Notizen/Anhänge`, where the memory library finds them on its next
refresh. Running it twice adds nothing twice: an entry is named after its
UID (a contact without one, Google's way, after its name and first email
or number; a note after its title and when Keep made it), and a write
never replaces what is there, so what the family changed since stays.
Trashed notes are left out, a series keeps its moved dates, each entry
carries the time zones it names. Radicale not answering or refusing ends
it; it says in German what it wrote, what was there and what not, and
exits 1 when something was not written.

`homes nummern-bereinigen [-apply] [-person <login>]…` (owner
2026-11-11: „Viele Kontakte haben mehrfach die gleiche Nummer“) leaves
each number once on a card: on the Haushalt address books and on each
named person's mirrored phone contacts (`/<login>/handy-kontakte/`).
Numbers are one when their digits with the country code are
(`0171 1234567` = `+49 171 1234567`, `HOMES_PHONE_COUNTRY`); of their
lines the main one stays, else the one with the most kinds, else the
first; every other line of the card stays, a mirrored card's hash too, so
the next sync from the phone leaves it alone. Without `-apply` it only
counts, per book: contacts, contacts with a number more than once, lines
that would go. It names no contact, number or person. Run it in Homes'
container (`laib exec homes -- /homes nummern-bereinigen …`); exit 1 when
a book was not read or a card not written (a second run goes on).

