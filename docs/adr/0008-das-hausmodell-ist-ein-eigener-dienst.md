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

## Consequences

- Homes gets smaller again; the caps raised in December come down with
  step 3.
- Another household gets a house from the robot and its photos, without
  Claude; with a plan, a better one.
- One more service on the box, and one more box-internal flow of household
  photos (DATA.md).
- The service needs the GPU lease for recognition, as Homes does today.
