# ADR 0015: A child has an access of its own

**Status: accepted** (owner, 2027-01-02, to the picture of it: „Kind passt
erst einmal so“; the rights table of homes#702).

## Decision

1. Somebody of the household is an admin, family, or a **child**. An admin says
   it once, under Mitbewohner, with the rooms the child switches. An admin is
   never a child; who nobody said anything about is family, as before.
2. A child has three things, in the app and in Home Assistant's menu: its
   rooms, the shopping list, and what it hears itself. Everything else answers
   as if it were not there.
3. In its rooms it switches what a guest invited there may (ADR 0007): lamps,
   blinds, sockets, speakers; a door, a garage and a lock never. Only at home:
   no finger and no second factor changes that (unlike ADR 0009 §8).
4. **One guard, closed by default.** Every request of a person or a phone
   passes `pages.KindWache`. What a child may ask is one list; a new route is
   not in it. The limit on things sits where Homes speaks to Home Assistant
   (`daheim.Kind`), so a page that forgets it shows and switches nothing more.
5. The list is Homes' own (`kinder.json`). While it cannot be read, only admins
   come in: a limit forgotten would open the house.

## What follows

- It holds on the way through Homes. A child's account still signs in to Home
  Assistant, Jellyfin and the network drive themselves, with what those give it.
- Home Assistant shows its menu entries to everybody; one that is not a child's
  says so when opened.
- `TestEinKindHatNurDieseWege` walks every route as a child and compares with
  `testdata/kind_wege.golden`: what becomes open is seen in the pull request.
