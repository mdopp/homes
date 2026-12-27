# ADR 0011 — Gekoppelt wird mit einem Code, den nur die App einlöst

Applies when you touch the pairing (`internal/pages/pair.go`,
`internal/devices/koppeln.go`), hand the app anything through a link, or add
a route without a login.

- **Status:** Accepted, 2026-12-22 (a finding of the security review the owner
  asked to have closed).
- **Relates to:** laib ADR 0022 (the app's contract), ADR 0009 (what a token
  may do); the app's side: homes-android `docs/CONTRACT.md` (a).

## Context

The pairing handed the app its device token in the link
`cloud.dopp.homes://pair#token=…`. Any app may register a scheme: one on the
same phone could catch the link and with it a token that is good until 90
days without use.

## Decision

1. **The link carries a one-time code, worth nothing alone** (as PKCE, RFC
   7636). The app makes a fresh random secret for each pairing and opens
   `/pair-device?pruefsumme=<SHA-256 of it, base64url>`. The signed-in person
   confirms, as before; Homes redirects to `…://pair#code=…`. The app shows
   code and secret at `POST /napi/koppeln` over HTTPS and gets its token.
2. **A code** is bound to the fingerprint and to the person who confirmed,
   lasts 10 minutes, works once, and is gone after three wrong secrets. Five
   at most are open per person. It lives in memory, as its hash; a restart
   forgets it. The device exists only once its phone has fetched it.
3. **`POST /napi/koppeln` has no login** (class `offen`): the phone has
   nothing else to show yet. A browser is refused, whatever page it is on
   (`Sec-Fetch-Site`, `Origin`); an address has ten tries, then one every six
   seconds. Unknown, used, too old and wrong secret are one answer. The log
   says that a code was shown without its secret, never which, whose or what.
4. **The QR code** (Box → Telefone) carries such a code too, but bound to no
   secret: the page is on another device and knows no phone yet, and a login
   on the phone instead would cost the person more taps. It is read by the
   app's own scanner, not handed over as a link. What is left: who photographs
   the screen within the 10 minutes, or scans it with another app than Homes,
   can be first. The phone then paired is in the list and can be removed, and
   the real one is told that its code is no longer valid.
5. **The old way ends by a change of its own.** An app from before the code
   names no `pruefsumme` and still gets its token in the link; the log says
   each time „paired the old way“. A broken `pruefsumme` is refused, never
   paired the old way, and the app that knows the code takes no token from a
   link. Proposed: end it on 2027-01-31, or earlier once every phone's app is
   updated; the page then says to update the app. Phones already paired are
   not touched by any of it.

6. **Somebody new gets in with such a code and no password** (owner,
   2026-12-27: „Ja, gleich anmelden“; gestaltung ADR 0003 §1). After „Person
   einladen“, and by „Code zeigen“ beside whoever has no password yet, the
   admins' page draws a code for that person's first phone. Homes asks Laib
   each time who has no password: an account in use gets no code, so an admin
   cannot get into somebody's things this way. The page says when a phone came
   in, and the code leaves the screen. What §4 leaves open holds here too. The
   list of the household's members is read every five minutes only, so a phone
   paired this way is served for 15 minutes without being on it.

## Consequences

A caught link opens nothing. What the code cannot prevent: another app opening
the pairing page itself, under its own secret; there the person's „Koppeln“
on the page is the gate, as it always was. While the old way is open, an app
could ask for it that way too.
