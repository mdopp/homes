# ADR 0007 — Gäste schalten mit einem Link, nur im WLAN

Applies when you change what a guest may see or switch, the invitations
(`internal/gast`, `HOMES_DATA/gaeste.json`), the guest's page
(`/gast/<token>`, `internal/pages/gast.go`), Box → Haushalt → „Gäste“
(`/box/gaeste`, `internal/pages/box_gaeste.go`), or the route that lets
`/gast/` past the login (laib `templates/homes`, `lanBypass`).

- **Status:** Proposed, 2026-12-18. Built in Homes; the box side (laib's
  `lanBypass` and the homes template's route) waits for the owner's yes in
  the Inbox. Until then `/gast/` is behind the login like every page.
- **Deciders:** the owner (mdopp), 2026-12-18: „Zugriff auf grundlegende
  Funktionen des Hauses für Gäste über einen Einladungslink. Nichts ändern
  lassen. Aber Licht schalten, und solche Dinge.“ Asked where the link
  works: „Nur im WLAN“.
- **Relates to:** ADR 0001 (module `geraete`: the guest's pages are its),
  laib ADR 0012 §3 (the proxy secret), laib `docs/DATA.md` (flow 44,
  `gaeste.json`), package `schalter` (the one rule for every switch, haus#35).

## Context

A guest in the house (grandparents for a weekend, a babysitter) asks
where the light switch is, or how the blinds go up. The family has Homes
and the app; a guest has neither and should not get an account: an
account is a person in LLDAP, with a calendar, contacts, documents and a
second factor from outside. What a guest needs is a handful of switches,
for a few days, in this house.

Homes already has pages without a login: Kontakt prüfen lassen and
Kontakt austauschen, each on Homes' public listener with a 256-bit token
as the capability. A guest's page differs in two ways: it acts on the
house, and it should work only where the guest is — inside.

## Decision

1. **An invitation is an admin's.** Box → Haushalt → „Gäste“ (admins
   only): a name (optional, „Oma“), the rooms and things the guest may
   switch, and how long — until a day (inclusive, in the house's time
   zone) or until ended. A room means everything suitable in it, as it is
   when the guest switches (a lamp added later is included); a thing means
   that entity. At most 30 open invitations. „Beenden“ ends one at once.
   Homes decides nothing about the box (haus#1): this is the house's
   switches, the same Homes already switches for the family.

2. **What a guest can do is a fixed list** (`gast.Darf`, `gast.Geeignet`):
   a lamp or a switch on and off; a blind or shutter (a cover whose class
   is named and is not a garage, a door or a gate) up, down and stopped; since
   2026-12-27 a lamp's level and colour and a blind's height (§14); a
   player paused, going on, a step louder or quieter. Every call still
   passes package `schalter`'s rule, unconfirmed. **A guest can never**:
   open, unlock or arm anything (locks, alarm, garage, door or gate covers,
   which want a confirmation a guest never gives), run or switch an automation, drive a robot,
   change a setting, see a camera, a calendar, a contact, a document, a
   note, Start or any family page; see what a player plays (only its
   state); see more than the house's name (Home Assistant's
   `location_name`) and the invited things' names, rooms and states.

3. **Only in the house's network** („Nur im WLAN“). Two walls:
   - **Laib (Caddy):** the homes route lists `lanBypass: [/gast/]`. From
     Caddy's `private_ranges` (the LAN, WireGuard) the path goes past
     Authelia straight to Homes, without the proxy secret and without
     `Remote-User`; from anywhere else Caddy answers the „Nur zu Hause“
     page and Homes never sees the request.
   - **Homes:** the address Caddy saw (`X-Forwarded-For`, which Caddy sets
     and never takes from a client; Homes takes its last entry) must be
     private, loopback or link-local, checked before the token is even
     looked up: outside, the page only says „Dieser Link funktioniert nur
     im WLAN des Hauses.“ (403) and nothing about the link. This is the
     same notion of „zu Hause“ as the teaser's access requests (`zuhause`).
   A phone in the Wi-Fi that asks a foreign DNS („Privates DNS“) reaches
   the box from outside and is refused; the page says how to fix it.

4. **The token.** 32 random bytes, base64url (43 characters) in the path.
   Homes keeps only its SHA-256 and compares in constant time; the link is
   shown once, right after the invitation is made, to copy, share or write
   on an NFC tag. Lost, the admin makes a new one. Ended, expired or unknown all answer the same page: „Diese
   Einladung ist abgelaufen.“ The page sends `Referrer-Policy:
   no-referrer`, `Cache-Control: no-store`, `noindex`, and a CSP with a
   nonce for Homes' own inline script. A switch is a POST from the page
   itself (`Sec-Fetch-Site`), checked server-side against the invitation
   at the moment of the switch — never against what the page showed.

5. **An NFC tag instead of a QR code** (owner 2026-12-18: „Statt QR Code
   nehmen wir einfach NFC“). On the link's view, „Auf NFC-Anhänger
   schreiben“ writes one record, type `url`, the link and nothing else, with
   Web NFC (`NDEFReader.write`, Homes' inline script; only Chrome on Android
   has it, elsewhere a sentence says so and „Teilen“ hands the link to the
   phone). A guest holds the phone to the tag and the page opens. **The tag
   is the key**: whoever touches it inside the house switches what the
   invitation names, so where it hangs matters (the guest room, not the
   front door); „Beenden“ or the invitation's last day makes the tag
   worthless, and a new invitation needs the tag written again.

6. **Logged and limited.** Each switch: one line in Homes' log with the
   invitation's id and name, the switch, the entity; a note in Laib's
   journal (`watch`) through the witness with the id only
   (`person=gast-<id>`), so no name a person typed reaches Laib; the
   invitation counts it (Box → Gäste: „3× geschaltet, zuletzt …“). At most
   20 switches in a burst per invitation, then one every 3 s; at most 60
   requests in a burst per address, then one a second; over it, a
   sentence and `Retry-After`.

7. **Music, a name, one guest at a time** (owner 2026-12-26: „Auch die
   Musik sollte gehen“; „nach einem Namen fragen und die Anmeldezeit
   merken … einzelne Gäste raus schmeißen“; „Und ich brauche es als qr
   Code“).
   - **Music:** an invitation may name the house's stations and playlists
     of the admin who invites, each picked by hand, played only on speakers
     it names. The guest sees those names, never the collection; an
     invitation from before has none.
   - **A name:** the link shows and switches nothing until the guest said a
     name. The browser then holds a token of its own (cookie `homes_gast_<id>`,
     HttpOnly, Secure, `/gast/`, until the invitation's day); Homes keeps
     its SHA-256, the name, when they signed in, how often they switched and
     when last. At most 50 people an invitation, 6 sign-ins in a burst per
     address. The name is what the guest typed: it says who, it proves nothing.
   - **An admin's yes** (owner, the same day: „jeder sich anmelden kann,
     aber von mir/einem Admin freigegeben werden muss“): who said a name
     waits, sees and switches nothing. The question stands under „Für dich“
     (page and app) and on Box → Gäste, „Reinlassen“ or „Ablehnen“, the first
     admin's answer counts; the admin who invited is also told through
     bote-notify. At most 10 wait per invitation, each for a day. So a link
     that is passed on, or a QR code on the wall, lets nobody in by itself.
   - **Thrown out:** „Rauswerfen“ works at once; with the link one can only
     ask again. „Neuer QR-Code“ replaces the link (the old one asks nobody
     any more); who is in stays in, and a browser that was thrown out may
     ask again with the new one (field report 2026-12-26).
   - **The QR code** stands beside the link and the NFC tag (this replaces
     the decision of 2026-12-18 to have none); drawn in the page
     (`rsc.io/qr`), so the link goes to nobody.
   - **The app** is offered on an Android phone, with the sentence that
     only the household can sign in to it.

8. **„Einladen“ in the app, for guests only** (owner 2026-12-26). `/napi/gaeste`
   offers an admin's phone the page's form and buttons with the same
   functions, so the rules are one. The admin is who the device's token
   belongs to, never what the phone says. **A new account stays on
   `/box/personen`**: `/napi/` is reachable from outside with the token
   alone, the page asks for the login and, from outside, the second factor;
   a lost phone must not be able to make an account. A guest's link works
   only in the house's network (§3), so the same phone gains little by it.

9. **The app is one more way to the same page** (owner 2026-12-26: „ja“ to
   the app for guests). It scans the same QR code and asks the same address
   with `Accept: application/json`; the walls (§3), the name, the admin's yes
   and the list (§2) are the same code. The app keeps the link and the
   guest's cookie, encrypted; it holds no device token and sees no `/napi`.
   One who signed in in the browser is a new guest in the app, and waits for
   a yes again.
   It looks like the family's app (owner, the same day: „eher wie das
   Original“): `raeume` are the invited things as the app's device cards
   (`napi.GastKarte`: no page, nothing of what plays; levels and colours only
   in §11's screens, §14),
   `musik` the stations and playlists of the invitation with the stations'
   pictures, and the speakers it names. Nothing in them is more than the
   rows (`karten`) say.

10. **The app's player, for what the guest started** (owner, the same day:
   „Auf jeden Fall soll der Player 1:1 sein“). Homes remembers which
   invitation started which station or playlist on which speaker, and asks
   the speaker whether it still plays that. Only then `musik.spielt` says the
   song, its cover, where it is and how loud, and `musik.steuern` takes
   pause, on, next, back, a place and the volume. What the family plays is
   neither said nor steered here; after a restart of Homes nothing is
   remembered, and the speaker's own tile is what is left. The covers come
   from below the guest's own address (`bild/<album>`), only of albums in the
   invitation's playlists; a song's wave and words (`lied/<id>`) only of a
   playlist the guest started.

11. **The app's own screens, not look-alikes** (owner, the same day: „sie
   soll die gleiche sein“). Below the guest's address the app asks what it
   asks for the family, `/gast/<token>/napi/…`, and is answered in the same
   shapes. So Start, „Alle Geräte“, Hören and the player are the app's, with
   less in them; what a screen shows is decided here.
   - **A list of what is there, everything else is not** (`gastWege`,
     `pages/gast_napi.go`): the name of the assistant, Start's order,
     `kann`, an empty `jetzt`, the claim's `box/home` (never how the box is),
     the favourites, the devices, one state, a tap, the stations, the music,
     the speakers. Any other `/napi` route answers 404; a test walks all of
     `/napi`'s routes and fails when one more answers a guest.
   - **Each request is checked anew:** the house's network (§3), who it is
     (the cookie, or the same value as `Authorization: Bearer`, which the
     app sends as it sends a device's token), the admin's yes; 401 for who is
     not in or no longer, 403 outside.
   - **Each answer is cut to the invitation:** the favourites are the
     inviter's in the inviter's order, only the invited ones (none pinned:
     all invited), until the guest changes them (§14); a tap goes through
     §2's rule, never with a confirmation; `kann` names „Hören“ with the parts the invitation has and
     nothing else; the music is the ticked playlists', read as nobody's:
     without hearts, plays or a mix. The speakers are the invited ones, and
     what plays there is said and steered only while this invitation started
     it (§10).
   - **On the guest's own phone too** (owner, the same day): the sound of a
     song of the ticked playlists, `hoeren/musik/lied/<id>`, of no other. The
     app loads nothing down for a guest and drops what it kept when the
     access ends.
   - The page's JSON answer (§9, §10) stays for the app before this one, and
     for the name and the waiting.

12. **The whole collection, and playlists of the guest's own** (owner, the
   same day).
   - **„Ganze Musiksammlung“ is a tick of its own in the invitation**
     (`Musik.Alles`), off by default and off in every invitation made before
     it; like all of the invitation only an admin sets it. With it the guest
     finds and hears every song the inviter's own Jellyfin account sees, no
     more, on the invited speakers and on their own phone. It means the songs
     only: a playlist of the inviter's still needs its own tick, and hearts,
     plays, the mix, wishes, audiobooks and podcasts stay out (§11). Without
     it the music is the ticked playlists' and stations, as before.
   - **A guest makes playlists in the app's own screens**
     (`POST …/napi/hoeren/musik/playlist`, the family's change). Homes keeps
     them with that guest (`HOMES_DATA/gaeste-listen.json`), in nobody's
     Jellyfin account: 20 of 500 songs each, names as the family's. Only that
     guest reads or changes them, and only with songs they may hear; a song
     they may hear no longer is left out when the list is read.
   - **They go with the guest:** sent out or the invitation ended, at once;
     expired, within the hour (`Pflegen`). Every request still asks §11's
     questions, so the music itself ends at once in each case.
   - A guest's hearts and plays are not kept at all: `herz`, `gehoert` and
     `nicht` are no ways of a guest's.

13. **Podcasts** (owner, the same day).
   - **„Deine Podcasts“ is a tick of its own** (`Musik.Podcasts`), off by
     default and off in every invitation made before it, offered to an admin
     who subscribed to some. §11 and §12 left podcasts out; with this tick,
     and only with it, they are in. Audiobooks stay out.
   - The guest sees the inviter's subscriptions as they are now, and the app
     reads the feeds itself, as it does for the family. So the guest's phone
     learns the feeds' addresses: a paid feed whose address is its key is
     handed over too; the tick says so.
   - On an invited speaker only an episode that is in one of these feeds is
     played (`podcasts.HatFolge`, asked of the feeds), never an address
     the guest makes up.
   - The inviter's positions are not in the answer (`stellen` is empty), and
     subscribing, ending a subscription and telling a position are no ways of
     a guest's. How far a guest heard stays on their phone and goes with the
     access.

14. **Levels, colours, favourites, one look** (owner 2026-12-27, before the
   guest's tablet: „Warum hat Bambi keine % Helligkeit und keine Farben? …
   Warum kann ich keine Favoriten markieren?“ and, of the page in the
   browser, „Warum sehen die unterschiedlich aus?“). §2 had left levels and
   colours out to keep the list short, not for a danger; they are in.
   - **What may come with a tap is a fixed list too** (`gast.Daten`): with a
     lamp turned on exactly one of `brightness_pct` 1–100, `color_temp_kelvin`
     1500–9000 or `rgb_color`, three whole numbers 0–255; with
     `cover.set_cover_position` a `position` 0–100. Any other key, a second one,
     a value out of its range and data with anything else are refused. The
     things are §2's: a garage, a door, a gate, a lock never, whatever comes with it.
   - **The cards say what the tile needs**: a lamp's level, colour and kinds
     of colour, a blind's height. Of a player still nothing.
   - **Favourites of the guest's own.** The start begins as the inviter's
     (§11). The first change copies it for that guest
     (`HOMES_DATA/gaeste-favoriten.json`, at most 50, only invited things);
     from then on it is theirs, an emptied one too. The inviter's are never
     touched. They go with the guest, as the playlists do (§12).
   - **The same list as the family's**: no Jellyfin session, no group unless
     the invitation names it, a room's things in the family's order.
   - **The page in the browser wears the household's look**: the head of
     gestaltung ADR 0002 without a way back, Start's tiles, a level's sheet
     with steps and colours, a player's buttons on its tile. It has no
     favourites: it is one page with everything on it.

## Consequences

- Amended by ADR 0012 (2026-12-28): an invitation made for a friend opens
  from anywhere, without anything of the house while away.
- A guest needs no account, no app and no password, and loses access the
  moment the day ends or an admin ends it. Outside the house the link is
  worth nothing.
- Anyone in the house's Wi-Fi who holds the link can switch what it
  names: the link is the key; share it with the guest only. The guest
  Wi-Fi is the house's LAN on most boxes; a separate guest network that
  is not in `private_ranges` would refuse the link.
- Laib gains one route field (`lanBypass`, Caddy and Authelia) and the
  homes template uses it; that change is the owner's in the Inbox.
- Not built: a guest's own speaker volume beyond steps, scenes, a
  per-guest schedule.
