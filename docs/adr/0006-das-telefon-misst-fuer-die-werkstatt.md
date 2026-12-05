# ADR 0006 — Das Telefon misst für die Werkstatt

Applies when you change what a phone may measure for Laib's hands, the
queue of measurement requests in Homes, its `/napi/messen` or
`/intern/messen` routes, the `messung` frame, Box → Haushalt →
„Messungen“, or the app's measuring and its consent.

- **Status:** Accepted, 2026-12-03 (the owner: „Baue es, aber nicht nur
  auf die Box, sondern auch das Internet.“)
- **Deciders:** the owner (mdopp), 2026-12-03, after a printer hunt that
  failed for hours because the Werkstatt saw the LAN only from the box,
  never from the phone that could not print.
- **Relates to:** laib ADR 0022 (the app is a widget client; its amendment
  of 2026-12-03 makes this the app's one diagnostic), laib ADR 0026 (the
  verb `messen` behind the door), laib `docs/DATA.md` (flow 36),
  ADR 0003 §1 (this is core: the app's pairing and the Box page, no
  backend), homes-android `docs/CONTRACT.md` (o).

## Context

The Werkstatt (Claude Code, pi) diagnoses the house from the box: `laib
net geraete` reads the box's neighbour table, `erreichbar` pings from
the box. What a phone sees is another network: a different Wi-Fi, a
private DNS, a VPN, mobile data, a printer that answers the box but not
the phone. On 2026-12-03 the family's printer worked from the box and
not from a phone, and hours went by guessing. The phone that fails is
the one instrument that can say why — and the owner wants it to look at
the Internet too, not only the LAN.

## Decision

### 1. One verb, one request, one answer

A Laib hand that may measure asks one phone for one measurement:

```
laib messen <person-oder-geraet> <art> [<ziel>] [--port N] [--tls] [--kopf] [--zeit 10m]
```

laib-haushalt (laib ADR 0026) checks it, files it with Homes, waits for
the phone's answer up to `--zeit` (default and at most 10 minutes) and
answers it: measured (with the phone's result), refused by the person,
expired, or Homes/phone not reachable — never silence. Each request and
its outcome is one journal line each, as the caller (laib's door writes
them); the journal never holds a body.

### 2. The kinds: a fixed list, nothing else

| `art` | `ziel` | What the phone does | Result `daten` |
|---|---|---|---|
| `ping` | host | ICMP echo through the system's `ping` (an unprivileged ICMP datagram socket); where that does not answer or is not there, a TCP connect to `--port`, else 443, then 80. It says which (`weg`: `icmp` or `tcp:<port>`). | `weg`, `adresse`, `ms` |
| `tcp` | host, `--port` required | one TCP connect; with `--tls` a TLS handshake with SNI, its certificate read even when untrusted | `adresse`, `ms`; with TLS `protokoll`, `subjekt`, `aussteller`, `gueltig_bis`, `vertraut`, `vertrauensfehler` |
| `dns` | name | the system resolver (what every app on the phone gets): A and AAAA | `adressen`, `ms`, `server` (the phone's configured resolvers; which one answered Android does not say: `antwortete: "unbekannt"`), `privat_dns` |
| `mdns` | `<name>.local`, or a service type `_ipp._tcp`, `_googlecast._tcp` … | a `.local` name resolved; a type browsed for 5 s with Android's NsdManager and each found resolved | `dienste`: `[{name, host, adressen, port, txt}]`, or `adressen` |
| `http` | `http(s)://…` | one GET (`--kopf`: HEAD), redirects followed by hand up to 5, only to http(s) | `status`, `kette` `[{url, status}]`, `ms`, `server`, `typ`, `koerper` (the first 2 KB, only for a LAN target, §3) |
| `ipp` | `ipp(s)://host[:port]/path` | one IPP Get-Printer-Attributes | `zustand`, `gruende`, `meldung`, `modell`, `marker` `[{name, farbe, stand}]` |
| `netinfo` | — | the phone's own network from ConnectivityManager/LinkProperties | `transport` (wlan, mobil, ethernet, vpn), `ssid` (only with the permission Android asks; else `"nicht erlaubt"`), `adressen`, `gateway`, `dns`, `privat_dns`, `vpn`, `getaktet`, `geprueft` (Android's own Internet check) |

Every result is `{ok, zusammenfassung, ms, fehler?, daten}`: `ok` says the
measurement reached its target; `zusammenfassung` is one German line the
person reads too („verbunden in 12 ms“, „keine Antwort nach 5 s“);
`fehler` is the plain reason when not.

### 3. Targets: the LAN, the box and the Internet — one at a time

The owner, 2026-12-03: „nicht nur auf die Box, sondern auch das
Internet“. So every kind may name a host in a private range, a `*.local`
name, the box's own names, or a public host or URL. What keeps it from
being a scanner:

- **one target, one port per measurement:** a host is one name or one IP
  literal — no list, range, CIDR or wildcard; a port is one number
  1–65535; `ping` without `--port` tries at most 443 then 80;
- **at most 30 measurements per 10 minutes per phone** (Homes counts
  them when they are filed; the 31st is refused with the time to wait);
- **no request body, no credentials:** no URL with `user:pass@`, no
  cookie, no `Authorization`; GET or HEAD only; a redirect is followed
  only to http(s), at most 5;
- **never the phone itself or nothing:** loopback, `0.0.0.0`, multicast
  and broadcast addresses are refused;
- **the body only from the LAN:** an HTTP body (first 2 KB) comes back
  only when the target is a private or link-local address, a `.local` or
  one-label name, or the box's own domain; from a public site only
  status, headers named above and times — the phone does not send it, and
  Homes drops a `koerper` for a target it does not see as LAN.

laib-haushalt checks these before it files a request, Homes checks them
again when it takes it, and the phone checks them again before it
measures. Any of the three refusing is the answer.

### 4. Who may ask

Only Laib's hands that may measure: `claude` (the Werkstatt's session
token is claude's) and `human` (the owner and the admins at Laib's
shell). laib-haushalt refuses every other hand by name — `homes`,
`bote`, `ops`, `pi`, `resident` — although the verb's tier is `read`:
reading a phone's network is not reading the box. A request names a
person or one of their devices; a phone of anyone else is never asked.

### 5. Consent, on the phone, every time

Nothing is measured until the phone's person said yes on that phone:

- a `messung` frame wakes the running app (its live stream, only while
  the screen is on, as every frame); the app fetches what waits for it
  and — on its front or as a notification — asks:
  **„Die Werkstatt möchte vom Telefon aus prüfen: <beschreibung> ·
  Erlauben / Ablehnen“**; `beschreibung` is Homes' one German sentence
  for the request („Ist drucker.local auf Port 631 erreichbar?“), the same
  on the phone and on the Box page;
- under it: **„Für 10 Minuten alle Messungen erlauben“** — kept on this
  phone only, never sent; during those 10 minutes a new request is
  measured without asking, and still shown;
- the result is shown to the person too: **„Gemessen: verbunden in
  12 ms“**, or what failed;
- the first phone of the person to answer takes the request; another
  phone of hers then hears it is taken. An app that is not running hears
  nothing; the request expires and the Werkstatt is told so.

Family members are asked exactly like the owner: their phone, their tap.

### 6. Homes: the queue, its routes, its page

- **`internal/messen`** keeps the requests in `HOMES_DATA/messungen.json`
  (0600): the newest 200, none older than 30 days. A request: id, whom
  (`an`, the person), which device took it, who asked (`von`, Laib's
  actor), kind, target, port, TLS/HEAD, its sentence, filed, deadline,
  state (`wartet`, `erlaubt`, `abgelehnt`, `gemessen`, `abgelaufen`),
  and the result as §2/§3 let it be kept.
- **`/intern/messen`** (Homes' own port on the box, never through Caddy:
  refused with `X-Homes-Proxy`, `X-Forwarded-*` or `Remote-User`; bearer
  `HOMES_MESSEN_TOKEN`, which only laib-haushalt holds):
  - `POST /intern/messen` `{an, art, ziel?, port?, tls?, kopf?, von,
    sekunden}` → 201 `{id, beschreibung, an}`; 400 `{grund}` (a rule of
    §3), 404 `{grund}` (nobody with a paired phone by that name or
    device), 429 `{grund}` (§3's 30);
  - `GET /intern/messen/{id}?warten=<s>` → `{id, status, geraet, ergebnis?}`,
    held up to `warten` seconds (at most 60) until the state is final.
- **`/napi/messen`** (the device's bearer; the person is the device's):
  - `GET /napi/messen` → `{messungen: [{id, art, ziel, port, tls, kopf,
    beschreibung, von, bis_ms}]}`: what waits for this device, none
    expired, none another phone took;
  - `POST /napi/messen/{id}/antwort` `{erlaubt}` → `{ok}`; 409 `{fehler}`
    when another phone took it or it expired, 404 when it is not this
    person's;
  - `POST /napi/messen/{id}/ergebnis` `{ok, zusammenfassung, ms, fehler?,
    daten}` → `{ok}`; only from the device that said yes, at most 16 KB;
    409 `{fehler}` when it expired.
- **The `messung` frame** `{id}` goes to the person's open streams (or the
  one device's) when a request is filed. Lost, the app asks again when its
  stream opens and when it comes to the front.
- **Box → Haushalt → „Messungen“** (`/box/messungen`, admins only): the
  newest measurements — when, who asked, whose phone, what, the state and
  the summary; a request still waiting says until when.

`/napi/messen` and `/intern/messen` are core (ADR 0003 §1): no backend,
only Homes' pairing and Laib.

### 7. What leaves the phone: results only

What the phone sends is the result of §2 and nothing else: no list of
other devices beyond what an `mdns` browse of the asked type found, no
contacts, no location, no SSID without Android's permission, no body of
a public site. Homes keeps it for the admins' page and hands it to the
asking hand; Laib's journal keeps the request and its one-line outcome.
laib `docs/DATA.md` flow 36.

## Amendment 2026-12-05: the Werkstatt asks Homes itself

The owner, 2026-12-04: „Laib muss sicher und stabil sein“ — what does not
change the box does not belong in Laib. The audit of that day (laib#1368)
found `laib messen` to be a relay: it filed the request with Homes and
read it back, holding a kernel MCP call for up to 12 minutes and
`HOMES_MESSEN_TOKEN` in laib-haushalt. The owner said yes to moving it out
(laib#1359).

- **§1:** the verb is the Werkstatt's own command, `werkstatt messen`,
  with the same arguments and the same answers (`{id, an, status,
  beschreibung, geraet, ergebnis, message}`, exit 0 only when measured).
  It calls `/intern/messen` on Homes' host port itself.
- **§4, §6:** `HOMES_MESSEN_TOKEN` is the Werkstatt's key; Laib renders
  it into the Werkstatt's dev container only, not into laib-haushalt, the
  Bote, Homes' other callers or the Werkstatt's lanes. Who may ask is
  who holds that key; `von` is the Werkstatt's label for who asked there
  (a session's name), shown to the person, never a right. Refused
  without the key or with another (401, „Nur die Werkstatt fragt hier,
  mit ihrem Schlüssel.“), through Caddy (403), past 30 in 10 minutes
  (429).
- **What stays in Homes, unchanged:** §3's rules (checked again here
  whoever asks — one target, no list, range, prefix length or `*`), the
  30 per 10 minutes per phone, the person's yes on her phone every time,
  `messungen.json` and the admins' page. Laib's journal no longer holds
  a line per request; Homes' `messungen.json` and its Box page are the
  record (§7).

## Consequences

- The Werkstatt can ask „what does the phone see?“ directly; the printer
  hunt is one `werkstatt messen michael ipp ipp://drucker.local/ipp/print`
  (`laib messen` until the 2026-12-05 amendment).
- A phone is a measuring instrument for the box only with its person's
  tap each time (or her 10 minutes). Without a running app, nothing.
- The app grows its first diagnostic (laib ADR 0022 amendment): a fourth
  notification (the consent question and its result, channel
  `messung`), no new service, job, alarm or poll.
- Homes keeps a new file, `messungen.json`, and holds a new bearer,
  `HOMES_MESSEN_TOKEN`; laib renders it into the Werkstatt only (laib-haushalt
  until the 2026-12-05 amendment).
- Measuring public hosts from a family phone is allowed by the owner's
  decision. It is bounded by one target per request, 30 per 10 minutes,
  no bodies kept and the person's tap.
