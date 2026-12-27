# ADR 0009 — Geschaltet wird nur daheim oder angemeldet

Applies when you add anything that acts on the house: a call to Home
Assistant that is no reading, a sentence to the Bote, a scan order, a new
`/napi` route, a new way in (`internal/daheim`).

- **Status:** Accepted, 2026-12-22.
- **Decider:** the owner (mdopp), 2026-12-22: „Alle Geräte sollten nur aus
  dem VPN, WLAN oder 2nd Factor geschaltet werden dürfen.“
- **Relates to:** ADR 0004 (the phone as a trigger), ADR 0007 (guests, at
  home only), laib#1131 (the second factor from outside), laib
  `docs/DATA.md`.

## Decision

1. **Every device, no exception.** A lamp, a blind, a player, the heating,
   the robot, an automation, a lock, the garage, the scanner: switched only
   (a) from the house's network, the router's WireGuard included, or (b) by
   a signed-in person on a page, whom Authelia asks for a second factor from
   outside. A phone's token alone switches nothing from outside. Reading a
   state stays possible from anywhere.
2. **One gate, where the house is told.** `daheim.Pruefen` stands in the
   Home Assistant client before every REST call that is no `GET` and every
   WebSocket command that changes something, in the Bote's client and before
   a scan order. The permission travels in the request's context; a path
   that has none is refused, so forgetting it is safe.
   `TestWerSchaltenDarf` lists the places that give it.
3. **Home is Caddy's word.** The last entry of the one `X-Forwarded-For`
   header, which Caddy sets to the address it sees (it trusts no proxy), in
   the ranges of Caddy's own LAN rule. No header, two, or an unreadable one
   is outside; no other header counts. A phone at home that takes the public
   way, or comes with its public IPv6 address, is outside too and reads the
   sentence.
4. **The Bote counts as a switch.** It switches when a sentence asks it to,
   and Homes cannot tell such a sentence from another. From outside the
   app's Sprechen therefore never reaches it: a second Hermes answers
   there, one that has nothing to switch with (laib's `bote-unterwegs`: no
   plugin, no Automat, of Home Assistant only the state, an address and a
   key of its own; `bote.Client.Unterwegs`). It answers, and writes on the
   list, a reminder, a note or an appointment: the rule is about devices.
   That holds by its tools, not by its prompt; laib's
   `templates/bote/tests/test_unterwegs.py` calls every switch against
   the real program. Home Assistant is asked only for its dry run
   (`ha.WillSchalten`): a sentence it would switch on is refused with the
   device's page; one only the model understood ends in the same offer
   (`grund`, `seite`), and only those words hang on the prompt. Without
   that Hermes the app's Sprechen is refused from outside whole. The page's
   Sprechen works there as at home, behind the second factor.
5. **What the phone reports is an act** (`tag_scanned`, `homes_laden`): it
   starts automations. From outside it is refused; so are the tags' names and
   links to automations.
6. **The answer** is 409, not the 403 an app takes for „wirklich öffnen?“:
   `{"ok": false, "grund": "draussen", "error", "fehler": the sentence in the
   reader's language, "seite": "/raeume"}`, the same for every route
   (`internal/napi/draussen.go`).
7. **The phone's access to the network drive is handed out at home only**
   (2026-12-22, `POST /napi/netzlaufwerk`): the same gate, though nothing is
   switched. The drive itself is open only there.

8. **A phone may act from outside with its owner's finger** (owner
   2026-12-27: „Weg 3“, „Go“; `internal/napi/unterwegs.go`,
   `daheim.Unterwegs`). Switched on per phone in the app's gear, at home
   only: the phone makes two P-256 keys in its keystore and hands Homes the
   public halves (`devices.Unterwegs`). A refused request from outside
   carries an *Aufgabe* (`X-Homes-Aufgabe`, good for one request, two
   minutes); the phone signs it with the method, the path and the body and
   asks again (`X-Homes-Unterschrift`). The first key opens with the
   screen lock or a finger and stays open five minutes: it does what is
   marked everyday (`daheim.Alltag`: what `schalter` does not call
   sensitive, and the speakers). The second wants the finger each time: it does
   everything, a door, the garage, an automation's change. What nobody
   marked wants the second (`X-Homes-Jedes`). Two factors, then: the phone
   that holds the key, and its owner's finger. The token alone still
   switches nothing. A person locks each of their phones from anywhere; a
   removed phone loses its keys. The network drive's access stays at home only.

## Consequences

- `TestNoDeviceSwitchesTheHouseFromOutside` asks every `/napi` route there is
  from outside and fails when Home Assistant or the Bote hears anything;
  `TestNoMethodActsWithoutThePermission` calls every method of the client.
- Homes cannot see which factor a page's session has: (b) rests on laib's
  route (`outside: two_factor`), tested there on the real Authelia.
- Whoever is on the box itself and holds a device's token could claim an
  address at home: the port is closed to the network, not to other
  containers.
- Not covered, as it does not pass through Homes: the Bote on Signal, the
  voice at home, Home Assistant's own app and automations.
