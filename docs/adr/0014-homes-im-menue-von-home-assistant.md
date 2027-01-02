# ADR 0014: Homes in Home Assistant's own menu

**Status: accepted** (owner, 2027-01-02: „warum wollen wir nicht auch ha auf
unserer Box zum ganzen umwandeln? Dann hätten wir Seiten ohne die App“;
homes#702).

## Decision

1. Homes carries an extension of Home Assistant (`custom_components/homes`),
   which puts Homes' everyday pages into its menu: Einkauf & Rezepte, Hören,
   Notizen & Dokumente, Kontakte. Homes says which (`/bereit`): only what the
   house has. Home Assistant may wear Homes' look; that is a choice.
2. The extension asks at a door of its own (`HOMES_HA_BRUECKE_LISTEN`), with a
   key both hold (`HOMES_HA_BRUECKE_KEY`). Without the two there is no door and
   no page. Behind it are these pages and the `/napi` paths they ask
   (`haNapi`), nothing else.
3. **Nobody is taken by a name.** Home Assistant's names are its own, and its
   admins can give any. Who signed in there with the household's own account is
   known by the number that sign-in gives each person, the same for every
   service, and the sign-in's own list says whose it is (owner, 2027-01-02:
   „warum soll sich jeder in ha authentifizieren? … Home Assistent kann doch bis
   LDAP oder authelia die gleichen User nutzen“). Anybody else says once, signed in to Homes itself (from
   outside with the second factor), that the user there is them
   (`/ha-verbinden`); the code for it lasts ten minutes and works once. They end
   it on the same page; an account removed from the household ends it too.
4. Nobody is an admin by this way: „Homes Setup“ is a link to Homes' own page,
   behind Homes' own login. „Zuhause“ switches lamps, blinds and sockets by room
   (owner, 2027-01-02: „Ja baue es und mach weiter mit den anderen Punkten“),
   what a guest may be given and nothing else: no door, garage or lock. At home
   only, by the address Home Assistant saw: its sign-in has no second factor.
5. The archive and Laib are entries that open their own page in a new tab.
   Their second factor stays theirs; nothing of them passes through Home
   Assistant. Laib's is shown to Home Assistant's admins only.
6. The browser holds a cookie of the extension, good for these pages only, not
   readable by a script, over with the sign-in it came from.

## What follows

Whoever runs Home Assistant, or is its admin, can act there as any of its
users, and so reach what these pages show of a person who connected. That is
told on the card that switches it on. With the sign-in's list that holds for
everybody of the household who uses Home Assistant; each can end it for themselves.
