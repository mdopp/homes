# ADR 0016: Homes Setup on a box with Laib

**Status: accepted** (owner, 2027-01-02: „Das mit dem Setup find Ich gut.“, and
„Geht alles drei“ to the menu it is reached from; homes#702).

## Decision

1. Homes Setup is where an admin connects what is new in the house: what Home
   Assistant found gets a yes, a device without a room gets its name and its
   room. Finding, installing and connecting stay Home Assistant's.
2. On a box with Laib it is a page of Homes (`/box/setup/`), behind Homes' own
   login, for admins, and at home only. No program, door or key of its own: it
   asks Home Assistant with the key Homes has. Not through Home Assistant's
   menu, where nobody is an admin of Homes (ADR 0014 §4): the entry there opens
   the page in a tab.
3. Which services the house has is Laib's and the owner's decision. Setup
   offers no service here, only says that the music runs (`Fest`). Where there
   is no Laib, a program of its own does both (the experiment, homes#702).
4. Off unless `HOMES_SETUP=on`.

## What follows

An admin's login can now connect an integration Home Assistant found and change
a device's name and room. Both were possible in Home Assistant for its admins;
new is that Homes' key is used for it.
