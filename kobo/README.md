# A Kobo Touch as a Homes display

An old Kobo Touch (N905, the make of 2011, software 4.38) shows the picture
Homes draws for it and says where it was touched: a room's page, or a child's
player (homes#647). It decides nothing and stores nothing of the household.

## Putting it on

On a computer at home, `https://www.<domain>/gast/kobo` does it (Chrome or Edge;
others hand out the files). By hand:

1. `sh bauen.sh https://www.<domain> KoboRoot.tgz`
2. Copy `KoboRoot.tgz` into `.kobo` on the Kobo's drive, and beside `.kobo` a
   file `wlan.txt`: the network's name in the first line, its password in the
   second (WPA2, 2.4 GHz). Eject.
3. The Kobo restarts and asks for six digits: in Homes, „Gäste &
   Displays“, plus, „Ein alter E-Reader“.

`wlan.txt` is deleted once read. What stays is the key WPA2 derives from it and
the display's own key, in `/etc/homes`, a part of the Kobo no computer sees.
Homes can send the display away at any time.

## A newer program

Homes' image holds the program built with it. With every picture Homes names
its sum; a Kobo that runs another one fetches it when nobody has touched it for
half a minute and the battery is above 20 %, checks the sum and starts again.
The one before stays until the new one has shown a picture; a new one that does
not start gives way to it and is not tried again (`neu.go`, `wurzel/…/lauf`).
What lies beside the program (`lauf`, `start`, `wlan`) changes only by cable.

## The key below the screen

The sign above it says what it does now; pressed, the sign turns over at once.
Held for more than half a second it leads to the first page.

## Taking it off

- Once: the switch at the top, „Zum normalen Kobo“. The next start is Homes again.
- For good: an empty file `aus` in `.adds/homes` on its drive.
- A program that ends badly three times starts the Kobo's own one.

## What this make needs

- Linux 2.6.35, so Go 1.23 at the newest, and `syscall`, not Go's poller, for
  the touch panel.
- After a rest it goes on with the address it had, for half the time the router lent it, if Homes answers over it (`adresse.go`).
- The radio (AR6003) joins only with `ap_scan=2`; asked to scan first it stays
  busy, which is also why the Kobo's own program does not get in.
- The panel's X runs down and its Y from the right (`aufSchirm`).
- At rest a player sleeps as a whole (`schlaf.go`): only a key wakes it, no finger. With an alarm set only the radio rests, for whether its clock can wake it is not known.
- At 5 % and without a cable it says „Akku leer“ over the whole page and sleeps until it is charged and its switch is pressed.
- It has no loudspeaker: a timer that is over is black, and does not ring.
- `homes-log.txt` on its drive says what went wrong, no names and no passwords.
