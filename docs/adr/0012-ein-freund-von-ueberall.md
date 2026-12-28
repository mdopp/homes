# ADR 0012 — Ein Freund kommt von überall herein, ins Haus aber nur daheim

Applies when you touch the guest's door (`internal/pages/gast*.go`,
`freund.go`), `internal/gast`, `internal/ablage`, or put anything below
`/napi/gast/` or `/napi/fotos/`.

- **Status:** Accepted, 2026-12-28 (owner: „Wie kann ich einem Benutzer
  zugeben der nicht im Haus wohnt? also nichts schalten darf, aber er soll
  Fotos nutzen und darf auch Dateien ablegen (eigener Ordner) Podcasts hören
  … Aber nichts im Haus machen wenn er nicht gerade im WLAN ist“; the box's
  part goes through the Inbox).
- **Relates to:** ADR 0007 (the guest; amended here), ADR 0009 (what is
  switched from where), laib ADR 0022 (the app's contract).

## Context

ADR 0007's guest is worth nothing outside the house. A friend who lives
elsewhere wants the opposite: podcasts, a folder and a photo backup wherever
they are, and the house only while visiting. An account in the household's
directory would be too much: every application behind the login knows it.

## Decision

1. **A friend is a guest with `Fern`**, not a person of the household: the
   same invitation, name, admin's yes, throwing out and end (ADR 0007 §9 ff.).
   No account, no group, no device token. An invitation without `Fern` stays
   what it was; none becomes a friend's afterwards.
2. **The door from outside is `/napi/gast/<token>`**: `/napi/` is already
   past the login, so Laib gains no route. `/gast/` stays closed from
   outside. At the friends' door a guest's link is answered like an unknown one.
3. **Away from the house nothing of it is left** (`gast.Draussen`, applied in
   one place, `gastHier`): no room, no thing, no speaker, no playlist, no song
   of the collection. Not even their names or states: a lamp that is on says
   who is at home. What stays: the stations and the inviter's podcasts, played
   on the friend's own phone. A switch is asked by address as well
   (`daheim.NachAdresse`), so two walls would have to fall. The finger of ADR
   0009 §8 is for the family; a friend has none.
4. **A folder of their own** (`internal/ablage`, `HOMES_FREUNDE_DIR`), when
   ticked: flat, at most 20 GB and 5,000 files, reached through `os.Root`.
   Files come back as a download only, never as a page. The files stay when
   the invitation ends: they are the friend's, and deleting them is an
   admin's decision.
5. **Photos through Immich's own app**, when ticked and the box says
   `HOMES_FREUNDE_FOTOS=on`: the app's server address is
   `/napi/fotos/<key>`. Behind the key Homes passes on `/.well-known/immich`
   and `/api/…` only, without administration, API keys and the household's
   login; Immich's pages and everyone without a key stay outside.
   - Immich still asks for the friend's own Immich login, ten tries and then
     one a minute. **Homes holds no Immich admin key**, which could open the
     family's photos: an admin makes the account in Immich, with its limit.
   - The key follows from the hash of the friend's token (HMAC), so it is
     kept nowhere, is not the token, and ends with the invitation or with
     throwing the friend out, in the same moment.
   - The address is a key: it is never logged and shown to the friend only.

## Consequences

- Immich's API is reachable from the internet for whoever holds a friend's
  address, and only as far as the friend's own Immich account goes. A hole in
  Immich's API that needs no login would be open to that friend.
- Ending the invitation does not delete the Immich account; an admin does
  that in Immich.
- The family's own Immich stays at home and in the VPN.
