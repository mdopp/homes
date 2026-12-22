# ADR 0010 — One place for what is a person's to do: „Für dich“

Accepted 2026-12-22 (owner: „nur noch eine Stelle“). It replaces the pages
„Wartet auf dich“ (2026-12-11) and „Deine Aufgaben“ (homes#362) and their
two rows on Start, in the web and in the app.

## Context

Two rows, two pages, an app tile and a board each said a number of their
own. On one evening Start said 2 and 16, the tile „nichts offen“ and the
board labelled a card „Fragt dich“ that asked nothing. Sixteen setups in
orange hid the one thing that waited.

## Decision

1. **One entry, one page** (`/fuer-dich`), two parts. „Entscheiden“ is what
   does not go on without the person. „Wenn du mal Zeit hast“ is the rest:
   folded, no number, no urging, three at once, what protects the
   household's data first, the apps' setups last. Nothing moves from the
   second to the first by its age.
2. **One count** (`internal/warten`), and only „Entscheiden“ is it. Orange
   is that number and nothing else. A test compares every surface for the
   same state (`TestEverySurfaceSaysTheOneCount`).
3. **An entry is a sentence and a button that leads exactly there.** A card
   that stopped with a report and no question is said as what it is, stuck,
   with „Weiter versuchen“ and „Beenden“; the report is behind „Mehr“.
   „Erledigt“ is offered only where nothing can measure it.
4. **„Später“ is four weeks, one tap; „Nicht nötig“ puts it away.** Laib's
   tasks keep both in Laib; Homes keeps its own rows' per person.
5. A source that did not answer is said; nobody is told that nothing waits
   over what was not read.

6. **The area beside it is the „Werkstatt“** (owner 2026-12-22, „Ja!“; en
   Workshop, es Taller, fr Atelier): „Aufträge“ sounded like something he
   must do. A card stays an „Auftrag“. Its tile says only what happens there
   („2 laufen · 1 wartet auf den Start“, „Gerade nichts in Arbeit“), no
   number of what needs him. No other module or card is called so.

## Consequences

`/wartet`, `/aufgaben`, `/box/aufgaben` redirect, for notifications a phone
still shows and for the app before this one. `/napi/jetzt`, `/napi/wartet`
and `/napi/einrichtung` keep their shape; no task is `dringend` any more.
A card is taken for a question by its choices or a question mark in its last
line: a question worded without either is shown as stuck, and its report
says the rest.
