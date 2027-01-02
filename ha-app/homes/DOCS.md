# Homes (Experiment)

Homes macht aus einem alten Tablet, einem E-Reader oder einem Browser ein
Display für einen Raum: Lampen, Timer, Wetter, Einkaufsliste und was gerade
läuft.

**Das ist ein Versuch.** Er kann jederzeit verschwinden oder sich ändern.

## So geht es

1. Starte die App. Beim ersten Mal wird sie auf deinem Gerät gebaut, das dauert.
   Schalte dabei **In der Seitenleiste anzeigen** ein.
2. Öffne links im Menü **Homes** und tippe auf **Neues Display**.
3. Scanne den Code mit dem Gerät, das zum Display werden soll. Oder öffne dort
   die Adresse und schreib die Zahl hinein.
4. Sag in Homes, in welchem Raum es steht. Die Räume sind die Bereiche aus Home
   Assistant.

## Wer darf was

Unter **Personen** sagt ein Admin, was jemand darf. Alles gilt nur zu Hause im
WLAN.

| | schaltet | sieht | richtet ein |
|---|---|---|---|
| Admin (in Home Assistant) | das ganze Haus | alles Gemeinsame und eigene Sachen | ja |
| Familie | das ganze Haus | alles Gemeinsame und eigene Sachen | nein |
| Kind | nur die Räume, die du wählst | Einkaufsliste und eigene Sachen | nein |

- Türen, Tore und Schlösser schaltet Homes nie. Das geht nur in Home Assistant.
- Wer kein Konto in Home Assistant hat, bekommt einen eigenen Link als Code zum
  Scannen. Ein neuer Link macht den alten ungültig.
- Das gilt für den Weg über Homes. Wer ein Konto in Home Assistant hat, kann
  dort weiterhin alles schalten, was Home Assistant zulässt. Gib einem Kind
  deshalb besser einen Link als ein Konto.

## Gut zu wissen

- Die Displays gehen nur zu Hause im WLAN. Port 8650 gehört nicht ins Internet.
- Auf einem Display steht nichts Persönliches. Kalender zeigt es nur, wenn du
  sie in Homes unter „Was jedes Display zeigt“ ankreuzt.
- Displays einrichten können nur Admins.
