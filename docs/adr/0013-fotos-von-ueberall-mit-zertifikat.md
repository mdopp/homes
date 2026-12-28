# ADR 0013 — Immich ist von überall erreichbar, aber nur für Geräte mit einem Zertifikat von Homes

Applies when you touch `internal/zertifikat`, `internal/pages/zertifikat.go`
or the route field `certified` in laib.

- **Status:** Accepted, 2026-12-28 (owner, on a drawing of it: „Ja. Lass uns
  das als Option rein bringen.“). Off until he switches it on.
- **Relates to:** laib ADR 0007 (Immich's own name is only at home).

## Context

Somebody who does not live here shall save their phone's pictures at the
house and look at them on a Windows PC at home, without a program to learn. A
VPN would put them into the house's network, where devices may be switched.
A login in front of Immich breaks its app. Immich open to the internet leaves
its own login as the only wall.

## Decision

1. **One address, `photos.<domain>`**: at home as ever; from outside only for
   a device that shows a client certificate Homes made (laib's route field
   `certified`, Immich's value `VON_UEBERALL`). First built as a third name;
   the owner asked why, and one address needs no new DNS record and no second
   server in Immich's app („Mach es so“, 2026-12-28).
2. **Caddy asks, Homes answers.** The TLS handshake proves that the device
   holds the certificate's private key; Caddy hands its SHA-256 to
   `GET /napi/zertifikat` (forward_auth) before each request, and Homes says 204
   or 403 from its list. So there is no authority whose key could leak, no
   file Caddy needs at start, and a device locked out is out at its next
   request. Caddy replaces a client's own `X-Homes-Zertifikat`.
3. **One certificate per device**, made in the app by an admin: RSA 2048,
   five years, `.p12`. The link to fetch it is good for a day and one download,
   and only the page's button uses it up, not a messenger's preview. The
   password is shown once to the admin, never kept, and not on that page.
4. **Immich still asks for its own login**: the certificate opens the door,
   the account decides whose pictures.
5. **When Homes is down, the door is closed**; at home nothing changes.

## Not proven yet

Whether Immich's Android app saves in the background with a certificate:
there were reports against it. The owner's own phone tries it first.
