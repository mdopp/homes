# ADR 0008 — The house model is its own service; Homes collects and shows

Applies when you touch how the house becomes a 3D model: floor plans, room
photos, furniture recognition, linking furniture to devices, positions in
metres, walls from the robot's maps, floors and stairs, the Rundgang. Also
before you add geometry, a vision model or a 3D library to Homes.

- **Status:** Accepted, 2026-12-19. The plan; the steps below are done in
  order, starting once the open Hauskarte work has settled (owner: „wenn
  wir halbwegs durch sind, dann einfach angehen“).
- **Deciders:** the owner (mdopp), 2026-12-19: „Wäre dies nicht eine
  Fähigkeit, die man auslagern könnte? Also das ganze Grundriss, andere
  Daten, Bilder … zu einem 3D-Haus zusammenführen, bei dem man evtl. sogar
  Treppen nutzen kann, und in Homes wird es nur dargestellt?“ — „bitte
  aufschreiben und wenn wir halbwegs durch sind, dann einfach angehen.“
- **Relates to:** ADR 0001 (modules), 0002 (household boundary), laib
  ADR 0014 (three programs), laib `docs/DATA.md` (flows), laib-apps
  `apps/rundgang`.

## Context

In December 2026 the house became walkable in three days, in pieces that
grew where there was room:

- **Homes** stores the floor plans and room photos, aligns a plan to the
  robot's map, runs furniture recognition (Inkling 2 Mini + Qwen 3.6, the
  GPU lease, retries, merging two models' lists), links seen furniture to
  Home Assistant devices, converts positions, and serves all of it to the
  Rundgang (`/intern/rundgang.json`, `/intern/rundgang/schalten`,
  `/intern/rundgang/foto/…`). That grew Homes by well over a thousand lines
  in one week; its caps were raised five times.
- **The Rundgang** (laib-apps) draws the house with three.js and lets one
  walk and switch.
- **The walls, doors and stairs** of this house were traced once by hand
  (by Claude) from the owner's plans into `haus.json`; nothing on the box
  can do that yet, so another household gets no house.

Homes' rule is no framework, one page per file, small. Geometry, vision
models and 3D are not that; and the whole capability only helps others if
it runs without Claude.

## Decision

1. **A service „Hausmodell“ owns the model.** It grows out of
   `apps/rundgang` (same repo, same route `apps.<domain>/rundgang/`, a new
   name only if the owner wants one). It builds the house from its inputs
   and keeps it: floors with walls, doors, windows and stairs; rooms with
   their outline and the HA area; furniture with kind, size, place and
   sure/vermutet; devices placed and linked to furniture. It serves the
   walkable house and the model as JSON.
2. **It builds without Claude:**
   - walls from the robot's maps (obstacle and wall pixels → wall lines,
     scaled by the robot's own resolution), for every floor the robot has
     cleaned;
   - a floor plan, where one exists, aligned on the robot's map (in Homes by hand, the plan dragged, turned,
     scaled and perhaps mirrored over the map; owner 2026-12-20) and traced
     guided by the person (corners snap to the robot's walls; each room
     checked against the area printed on the plan), the plan's room names
     and areas read by a box vision model as a proposal;
   - furniture from the room photos (the recognition moves here, with its
     two models, retries and merge), placed on the robot's obstacle blobs
     of that room, else along the walls;
   - stairs that connect floors and can be walked, half floors included.
   The hand-traced `haus.json` of this house becomes the yardstick: the
   service builds this house from the same inputs, and the difference to
   the trace is measured before anything is promised to others.
3. **Homes collects and shows.** It keeps: taking a photo in a room,
   uploading a floor plan, the 2D Hauskarte with its switches and sheets,
   asking the person when something is ambiguous („Welche Lampe ist die
   Hängeleuchte?“), and the button „Durchs Haus gehen“. Answers and uploads
   go to the service; Homes keeps no geometry, no vision model and no 3D
   code.
4. **Home Assistant stays the source** of devices and their state; switching
   keeps going through Homes' switch path with its per-person rules (the
   service asks Homes to switch, as the Rundgang does today).
5. **Data stays on the box.** Photos and plans go from Homes to the
   service over the box's own network with a key the box generates; laib
   `docs/DATA.md` gets the flow in the PR that adds it. Only family members
   signed in see the house.

## Steps (in order)

1. **Geometry moves.** The service takes the plan-to-metre conversion and
   the device placement now done in Homes (`internal/pages/rundgang.go`),
   and reads the robot's maps itself (through Homes, which has them).
   Homes' `/intern/rundgang.json` shrinks to raw inputs. Nothing changes
   for the family.
2. **Walls from the robot's maps.** Every floor the robot knows gets walls
   automatically; this house is measured against the hand trace.
3. **Recognition moves.** Inkling + Qwen 3.6, retries, merge and the device
   linking move to the service; Homes' room sheet shows the service's
   result and sends the person's verdicts back. Homes loses the GPU lease.
   *Done 2026-12-20:* laib-apps `apps/rundgang` (`erkennen/`, `ki/`,
   `erkennung.go`) runs it and fetches the photos from Homes at 1024 px
   (pulled, not pushed: the Rundgang already reads Homes' photos, Homes'
   button answers at once, and Homes needs no address of the photos'
   way); Homes' sheet shows `GET /intern/erkennen` and sends the words,
   now with a rename (owner 2026-12-20). Homes' `erkennen.json` went to the
   Rundgang once (`/intern/rundgang/erkennen-alt.json`, deleted in Homes
   when the Rundgang has it); the door goes in a later PR.
4. **Guided plan tracing** for households without a trace.
5. **Walkable stairs**, the half floor to Kind II first.
6. **Openings checked against the photos.** A box vision model reads each
   room's photos for doors and windows to the outside and their kind
   (sliding glass front, swing door, window, roof window); where that
   disagrees with the plan or the trace, the service says so and asks
   instead of building it silently wrong (owner, 2026-12-19: „Das solltest
   du auch im Foto sehen“). Outside rooms (terrace, balcony, roof terrace)
   are open: a parapet, no ceiling, no wall beyond.

Each step is its own PR pair (service, Homes), shipped behind the same
cards as today; Homes stays usable after every step.

## 2026-12-21: the house's setup moves to the Rundgang

The owner, 2026-12-21: „Ja, dann mach weiter.“ — to moving all of the
house's setup out of Homes. This changes decision 3: Homes no longer
takes the photos and the plans.

- **What moved.** The Rundgang's top view has a mode „Einrichten“ with the
  tabs Grundriss, Räume, Möbel & Geräte and Ebenen (laib-apps
  `apps/rundgang`). It keeps the plan pictures and the room photos itself,
  takes the plan's upload and lays it on the robot's map by hand, names
  the rooms and their HA area, takes and deletes photos, and runs „Möbel
  erkennen“ with „stimmt“ / „stimmt nicht“ / „Umbenennen“ and the
  devices' links. Homes loses its own plan upload, the alignment by
  gesture, the plan as a layer of the Hauskarte, the room sheet's photos
  and „Foto machen“, „Möbel erkennen“ and „Was davon schaltbar ist“
  (`hauskarte_bilder.go`, `hauskarte_erkennen.go`,
  `hauskarte_verbinden.go`, `internal/rundgang`, `/hauskarte/daten`). In
  their place an admin has links: the room sheet's „Im Haus einrichten“
  (`<apps>/rundgang/?einrichten=raeume&raum=<area>`) and the edit mode's
  „Grundriss im Haus einrichten“ (`?einrichten=grundriss`).
- **The door.** What Homes took before goes to the Rundgang once, pulled
  as „Möbel erkennen“'s results were (`erkennen-alt`):
  `GET /intern/rundgang/bilder-alt.json` lists each floor's plan size and
  each room's photo ids, `GET /intern/rundgang/bilder-alt/grundriss/<floor>.jpg`
  and the existing `/intern/rundgang/foto/<area>/<id>.jpg` serve the
  files, and `DELETE` once the Rundgang has every file deletes them in
  Homes (plans, their alignment, photos), logged; then `410`. The
  Rundgang asks every minute until it gets `410`.
- **The order.** The Rundgang first (it asks for `bilder-alt` and copes
  with `410` from a Homes that has none or not yet the door), then this
  Homes, then, once the box has moved, a cleanup PR that removes the
  doors (`erkennen-alt`, `bilder-alt`) and what only they read. Until the
  `DELETE`, `/intern/rundgang.json` keeps `grundriss_px`, `karte` and the
  devices' `plan_px` exactly as before, so the Rundgang can convert them
  to its own plan first; after it there is no plan in Homes and they
  simply are absent.
- **What stays in Homes, and why.** The Hauskarte (`/hauskarte`) for
  switching floor by floor, everyone's, which the Android app opens from
  a robot's sheet; Robert's maps and the kept pictures of them
  (`karten/`), the floors they lie on (`etagen.json`,
  `kartenstand.json`), the devices' places on them (`plaetze.json`) and
  the Wi-Fi layer: they are made from Home Assistant and the robot, which
  Homes already speaks to, and they serve the family's switching, not the
  3D model. The Rundgang keeps reading them through
  `/intern/rundgang.json` and `/intern/rundgang/karte/<floor>`.
  *Changed the same day* (below): the maps, their floors and the places
  moved to the Rundgang too; the Hauskarte and the Wi-Fi relay stay.

## 2026-12-21: Homes holds no house model

The owner, 2026-12-21, asked whether as much as possible moves out of
Homes, not just the setup's pages. So Robert's kept maps (`karten/`), which
floor each lies on (`etagen.json`, `kartenstand.json`) and the devices'
places on them (`plaetze.json`) are the Rundgang's now; Homes keeps no
house model. This changes the paragraph „What stays in Homes“ above.

- **What Homes keeps, and why.** The Home Assistant connection (its token;
  devices, their states and switching, HA's floors and areas, the robot's
  live map picture) and the Wi-Fi relay from Bumper: the Rundgang holds
  neither key, and the family's switching goes through Homes' per-person
  rules. And the Hauskarte, `/hauskarte`, everyone's, which the Android
  app opens: it draws what the Rundgang serves.
- **The relay.** Homes tells the Rundgang what HA says now and stores
  nothing: `GET /intern/rundgang/sauger.json` (each robot: name, its
  area's floor, the map loaded, every map, its picture's type and age,
  its Wi-Fi) and `GET /intern/rundgang/sauger/<vacuum>/bild` (the picture,
  the robot taken out, `X-Karte` the map it shows). The Rundgang keeps a
  map's picture when it is newer than its own.
- **The Hauskarte reads the Rundgang** (`HOMES_RUNDGANG_URL`, the same
  token, `internal/rundgang`): `GET /intern/hauskarte.json` gives each
  floor's maps and the devices' places as fractions of a map's picture,
  `GET /intern/hauskarte/karte/<vacuum>/<hex>` a kept picture, which
  Homes passes on at `/hauskarte/karte/…`. A map Robert has loaded is
  drawn live from HA, with the Rundgang's places on it. The Rundgang down
  or slower than 4 s: one sentence and the floor's devices as a list, to
  switch. Homes' edit mode, its device placing, the floor assignment and
  its matching of maps to floors, the kept maps' tiles and „Karte
  löschen …“ go; an admin has links into the Rundgang's „Einrichten“
  (`?einrichten=ebenen`, `?einrichten=moebel`, `?einrichten=grundriss`).
- **The door.** `GET /intern/rundgang/hausmodell-alt.json` lists the
  three files as they are and the kept pictures, `GET
  /intern/rundgang/hausmodell-alt/karte/<vacuum>/<hex>` serves one,
  `DELETE` deletes all of it, logged; then `410`. Same token and same
  Caddy refusal as `bilder-alt`.
- **The order.** The Rundgang first (laib-apps `feat/rundgang-hausmodell`:
  it serves `/intern/hauskarte.json`, takes the door and copes with a
  Homes without it), then this Homes, then the cleanup PR: the doors, and
  `/intern/rundgang.json`'s `plan_px`, `karte`, `roboterkarten`, floor
  `wlan` and `/intern/rundgang/karte/<floor>`, which stay until then and
  are simply empty once the files are gone.

## 2026-12-21: the cleanup

The box has moved (the Rundgang took everything; Homes' data path no
longer holds `raumfotos/`, `grundrisse/`, `karten/`, `kartenstand.json`,
`plaetze.json`, `etagen.json`, `erkennen.json`), and no other box exists.
The owner, 2026-12-21: „Mach weiter mit dem Aufräumen.“ After laib-apps'
Rundgang stopped reading them, Homes removed:

- the one-time doors `erkennen-alt`, `bilder-alt` and `hausmodell-alt`,
  and `internal/plaetze`, which only they still read;
- from `/intern/rundgang.json` everything made from the old house data:
  `grundriss_px`, `karte`, `roboterkarten`, a floor's `wlan`, a device's
  `plan_px` and `geschaetzt`, a room's `fotos`; and the routes
  `/intern/rundgang/foto/…` and `/intern/rundgang/karte/<floor>`;
- the Hauskarte's four links under the map. In their place one row: „Im
  Haus ansehen“ for everyone, and for an admin „Einrichten“ (the
  Rundgang's mode at its first tab); the room sheet keeps an admin's „Im
  Haus einrichten“ at that room.

**What Homes holds for the house now.** The Home Assistant connection:
devices with their live state, colour, kind, room and physical device,
HA's floors and areas, switching under the per-person rules
(`/intern/rundgang.json`, `/intern/rundgang/schalten`). The relay of the
robots and Robert's Wi-Fi from Bumper (`/intern/rundgang/sauger.json`,
`/intern/rundgang/sauger/<vacuum>/bild`), because the Rundgang holds
neither key. And the Hauskarte, `/hauskarte`, which reads the Rundgang's
maps and places (`internal/rundgang`, `/intern/hauskarte.json`). No
geometry, no pictures of its own, no house files.

## 2026-12-21: one picture of the house

The owner (via the coordinator), seen live on the box: the Hauskarte drew
Robert's raw map while the Rundgang's family top view drew the plan — two
pictures of one house — and stacked sentences above it; the floor chips
differed from the Rundgang's. Now:

- **The Rundgang stores what its top view draws.** One function in its
  browser code turns a floor into a display list (`zeichnung`, in metres:
  rooms, stairs, wall pieces, furniture, devices where the view puts them);
  its canvas paints from it and an admin's page stores it on the Rundgang.
  `/intern/hauskarte.json` carries each floor's `name` and `zeichnung` and
  each laid map's `lage`. Homes draws the list as inline SVG: one drawing,
  two renderers of the same list; no geometry in Homes.
- **Robert's map is a layer** („Roberts Karte“, with „WLAN“ in the same
  frame), no longer the picture; a floor without a stored plan is its
  rooms as a list, without a sentence.
- **The same floors everywhere:** the Rundgang's, bottom up, with its
  names, then „Draußen“ only while something there can be switched.
- **One short line, only when it matters:** „Robert antwortet nicht –
  Stand 17:48“ beside him; the admin's hint and the sentences above the
  map are gone.

## 2026-12-22: one map, the Rundgang's

The owner, 2026-12-22 (via the coordinator): „Ich möchte nicht hin und her
springen müssen. Ich möchte an einem Ort alles machen können. Die Karte im
Zentrum.“ — „Ja. Und es soll die 2D-Karte und alles integrieren.“ The
Rundgang's map (laib-apps `apps/rundgang`, PR #69) is now the one place:
the plan, the devices to switch, the room sheets, Robert, the layers and
the setup. This changes decision 3 again: Homes no longer shows the 2D
Hauskarte.

- **`/hauskarte` leads there.** It answers a `302` to `HOMES_APPS_URL` +
  `/rundgang/`, the same for everyone, carrying a room named
  (`?raum=<HA area>`) as the Rundgang's `?raum=`, the one parameter its
  map reads (`web/karte.js`: that room's sheet on its floor); an old
  `?etage=` is not carried, the Rundgang reads no floor from its address.
  The path stays: the app's `/napi/geraet` names it and a robot's sheet
  opens it in a Custom Tab, which shares the browser's login, and a 302
  adds no history entry, so back works. Räume's link and a robot's „Zur
  Hauskarte“ are the same redirect, shown only while it has a target.
- **Without the Rundgang.** No `HOMES_APPS_URL` or no
  `HOMES_RUNDGANG_TOKEN`: a page says the house map is not set up here and
  leads to the room list. The Rundgang down is its own page's matter; the
  owner agreed that then there is no map, and Homes' lists still switch.
- **What went.** The plan drawn as SVG from the Rundgang's `zeichnung`,
  its layers (Geräte, Roberts Karte, WLAN), the room and robot sheets, the
  floor chips, Robert's short line, the maps' pictures relayed for the
  browser (`/hauskarte/karte/…`), `internal/rundgang` (Homes' client of
  `/intern/hauskarte.json`) with its fake, `HOMES_RUNDGANG_URL`, and the
  words only they used. The Rundgang may now drop `zeichnung` from
  `/intern/hauskarte.json`, its `POST /zeichnung` and `zeichnungen/`.
- **What stays.** The relay the Rundgang uses (`/intern/rundgang.json`,
  `/intern/rundgang/schalten`, `/intern/rundgang/sauger.json`,
  `/intern/rundgang/sauger/<vacuum>/bild`) with Bumper's Wi-Fi, and
  everything a robot's own page has. Matching Robert's rooms to the
  house's by name, which an admin's view of the Hauskarte did, now runs
  when an admin looks at the robot's page; the Rundgang's „Hier saugen“
  reads that mapping through the relay.

## Consequences

- Homes gets smaller again; the caps raised in December come down with
  step 3 and with the one map (2026-12-22: pages 28,626 → 27,481,
  connectors 21,912 → 21,609).
- Another household gets a house from the robot and its photos, without
  Claude; with a plan, a better one.
- One more service on the box, and one more box-internal flow of household
  photos (DATA.md).
- The service needs the GPU lease for recognition, as Homes does today.
