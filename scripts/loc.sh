#!/usr/bin/env sh
# One budget per area of Homes, as laib's scripts/loc.sh has one per program
# (owner, 2026-11-03: "Code sollte immer möglichst sauber sein"). Production
# lines only (not *_test.go), counted as gofmt writes them; tests are not
# capped. Each cap was set at the area's size that day plus 5 %.
#
# Crossing a cap means raising it in the same PR, with its reason next to the
# number and the owner's approval; at 98 % this warns (95 % would warn from
# the first day, the caps being 5 % above it). Every package under
# internal/ is in exactly one area: a new package names its area here.
#
# The areas, and who may import whom (production imports, `go list`):
# - connectors: a client of one other service. It imports only shared
#   packages: it knows its service, nothing of the household.
# - shared: the small shapes everyone uses (the card, Markdown, the app's
#   names, the guarded web fetch, a name compared). It imports no Homes
#   package.
# - household: the household's own logic, on top of connectors and shared.
# - napi: the app's API; pages: the family's pages; cmd: the wiring.
#   Only cmd imports pages; only cmd and pages import napi.
# - A fake (a package whose directory ends in "fake") is for the tests and
#   cmd/homesdemo only.
set -e
cd "$(dirname "$0")/.."
bad=0
p() { for x in "$@"; do printf 'internal/%s ' "$x"; done; }
connectors=$(p abs bote brett bumper caldav discogs ha immich jellyfin judge laib musicbrainz notify paperless plugin qmd reitti samba werkstatt)
shared=$(p abruf app assistent cards code128 erreichbar jsonfile markdown mcpserver modul namen texte)
household=$(p ansicht automationen devices dokumente drucker einkauf einrichten einstellungen energie familie favoriten geraetewort gesehen gesichter haushalt kontaktantwort library merken messen musik netz notes papierkorb plaetze podcasts sauger schalter tagaktion takeout teilen telefon uebernahme usage warten zugang)

budget() { # budget <name> <cap> <dir…>
  name=$1 cap=$2; shift 2
  prod=$(find "$@" -name '*.go' ! -name '*_test.go' -exec cat {} + 2>/dev/null | wc -l)
  test=$(find "$@" -name '*_test.go' -exec cat {} + 2>/dev/null | wc -l)
  echo "$name production: $prod  tests: $test  (cap $cap)"
  [ "$prod" -lt "$cap" ] || { echo "$name over $cap lines"; bad=1; }
  [ "$((prod * 100))" -lt "$((cap * 98))" ] || [ "$prod" -ge "$cap" ] || echo "warning: $name at $prod of $cap lines, 98 % or more"
}
# area       cap    dirs              reason (2026-11-03: the size that day, plus 5 %)
# 2026-11-05, owner 2026-11-05: contact jump links (15,415 -> 15,626): /kontakte/<uid>/dokumente and
# /nachrichten to Paperless and the viewer's archive, the contact page's buttons, the phone book's URLs
# 2026-11-05, owner 2026-11-05: So hängt alles zusammen (15,626 -> 15,740): the family's page under
# Mehr, the web of what links their data and the „Das geht“ moments, each shown while its modules are on
# 2026-11-05, owner 2026-11-05 yes: Immich for the contacts (15,740 -> 15,949): the
# „Fotos“ link and the face in the phones' cards (kontakt_sprung.go), the suggestions on Kontakte with anlegen
# and ausblenden (kontakte_immich.go), Fotos in „So hängt alles zusammen“
# 2026-11-06, owner approved 2026-11-06: Box → Auslastung (15,949 -> 16,090): the tab, its bars,
# rings and temperatures, its values fetched again in place every 5 s (box_auslastung.go, laib#1076)
# 2026-11-06, owner approved 2026-11-06: Dokumente-Suche (16,089 -> 16,371): Finden on Dokumente and /dokumente/suche (dokumente_suche.go): the search field fetched
# while typing, the Bereich tiles, type and person chips, Versicherungen and Garantie läuft noch, the rows
# 2026-11-06, owner approved 2026-11-06: Dieselbe Person: „Dieselbe Person?“ (16,341 -> 16,497):
# /kontakte/dieselbe (kontakte_dieselbe.go): pairs of faces, ten a page, Ja/Nein/Überspringen, the outcome on the page, the quiet links
# 2026-11-06, owner approved 2026-11-06: Kontaktfotos: „Ist das …?“ (16,497 -> 16,555):
# a contact's picture beside the person Immich gave its face, Ja/Nein/Kein Foto (kontakte_ist.go), on „Dieselbe Person?“
# 2026-11-07, owner approved 2026-11-07: Befunde in der Box-Übersicht (16,555 -> 16,574): laib befunde
# (laib#1085) instead of diag, „Befunde gemessen vor X min“ (seit), the line before diag's first run
# 2026-11-07, owner approved 2026-11-07: Dieselbe Person – Kontext und Aufgabe (16,574 -> 16,579): each face a
# link into Immich, a grey line for its places and its company, the questions as one task on Deine Aufgaben
# 2026-11-07, owner approved 2026-11-07: Kontakt prüfen lassen (16,579 -> 17,411): the start and the link
# with its share sheet (kontakt_pruefen.go), the review before → after, and the page without a login on its own listener (kontakt_frage.go)
# 2026-11-08, owner approved 2026-11-08: Kontakt-Formular v2 (17,404 -> 17,655): the public form's
# patterns, autofill and German errors beside each field, street and number apart, kinds and the main one, „entfernen“, the photo and
# the message, the multipart read in memory (kontakt_frage.go); the review's removal, photo and note (kontakt_pruefen.go)
# 2026-11-08, owner approved 2026-11-08: Kontakt-Formular Mülleimer (17,655 -> 17,709): a trash button per
# existing number, e-mail and address with „Rückgängig“, its no-JS fallback (kontakt_frage.go)
# 2026-11-08, owner approved 2026-11-08: Kontakte-Navigation (17,709 -> 17,761): the area's segments
# Haushalt · Meine · Fragen n · Antworten n and the path back on every Kontakte page (kontakte_nav.go), the actions at the top
# 2026-11-09, owner approved 2026-11-09: the teaser on the apex host and Zugang anfragen (pages 17,753 -> 18,023): the public
# page on the shared listener told apart by Host, the request's form, throttle and Danke, the admins' /zugang and the rows on Start (teaser.go)
# 2026-11-09, owner approved 2026-11-09: Wer steht wem nahe (pages 18,100 -> 18,350; 18,315 used): kontakte_netz.go,
# „Steht nahe“ on the contact page, the link on Kontakte
# 2026-11-09, owner approved 2026-11-09: Beziehungen klären (pages 18,350 -> 18,480; 18,446 used): the questions on
# /kontakte/netz and on the contact page
# 2026-11-10, owner approved 2026-11-09: Beziehungen änderbar, aufs Handy, in Deine Aufgaben und im Kontaktformular (homes#330) (18,480 -> 18,600): edit/remove on the contact page, the form's Beziehungen section and its review
# 2026-11-10, owner approved 2026-11-10: Beziehungen als eine Zeile je Person, beim Wählen gespeichert, und Handy-Kontakte als Namensvorschläge bei Wer ist das? (pages 18,600 -> 18,620; 18,613 used); shrinks when the questions move to the archive (archiv#27)
# 2026-11-11, owner approved 2026-11-11: Dieselbe Person – drei Gesichter je Seite (pages 18,620 -> 18,640; 18,627 used): the
# small faces under each face of a pair, each a link to its photo in Immich (kontakte_dieselbe.go)
# 2026-11-11, owner asked 2026-11-11: Dieselbe Person – bei Nein gleich den richtigen Namen (pages 18,640 -> 18,680; 18,671 used):
# „Wer ist das dann?“ after a pair's Nein, the same card as „Wer ist das?“ (kontakte_wer.go)
# 2026-11-11, owner approved 2026-11-11 („den Rest“): Meine Daten (pages 18,680 -> 18,900; 18,896 used): every source of a
# person on one page with its last arrival, state and threshold (meine_daten.go, homes#342); Daten sichern's and Mehr's own state lines go
# 2026-11-11, owner decided 2026-11-11 (the needed raise OK'd): Kontaktfotos helfen Immich (pages 18,900 -> 18,910; 18,904 used):
# „Sieht aus wie … aus deinen Kontakten“ with its one tap on „Wer ist das?“ (kontakte_wer.go, homes#352)
# 2026-11-11, owner OK'd the needed raise 2026-11-11: a „nur für mich“ stack on Letzte Stapel (pages 18,910 -> 18,990; 18,980 used):
#   the owner's own reads „Nur für dich“ with the way into Paperless instead of „Nichts mehr in Paperless“, another person's is not shown.
# 2026-11-11, owner OK'd needed raises for the UX pass 2026-11-11: Dieselbe Person – eine Frage auf einmal (pages 18,990 -> 19,030; 19,012 used):
# one card under one heading, „Frage 2 von 6 · Nächste Frage · Alle zeigen“ (kontakte_dieselbe.go)
# 2026-11-11, owner decided 2026-11-11 (ADR 0002): the net into the archive (pages 19,030 -> 18,844, ratcheted down by the
# 186 lines removed: kontakte_netz.go, „Steht nahe“; one link „Dein Netzwerk im Archiv ›“ instead), and one tap first on the faces
# 2026-11-11, owner OK'd the needed raise 2026-11-11: Energie – what the chosen hour used (pages 18,844 -> 19,110; 19,097 used): energie_stunde.go, the line under
# the Tag chart for the tapped hour, its devices, the Verbrauch column, the script choosing an hour; the scale's 0 and its negative bottom
# 2026-11-11, owner's wish 2026-11-11 „Das sollte bei jedem stehen“ (pages 19,110 -> 19,118; 19,117 used): the chosen bar's line,
# its devices and the Verbrauch column on Woche, Monat and Jahr too, from the daily statistics
# 2026-11-12, owner's request homes#362 (needed raise OK'd with it): Deine Aufgaben, the one list (pages 19,118 -> 19,220; 19,217 used;
# +99 net after the page Medien, the Box tab Aufgaben and Daten sichern's own page went, -190): the list per viewer in the owner's order
# (decisions, keys and permissions, questions, setup), the keys' and the archive's rows, the Box filter, AppListe for /napi/einrichtung,
# Scannen and Scans zuordnen on Dokumente, the answers' row on Kontakte
# 2026-11-12, owner's request homes#362 with archiv#60 (the count is the archive's owner's only, not in Laib's status): the archive's
# counts from the viewer's own archive (pages 19,220 -> 19,257; 19,256 used, the minimum): GET /intern/aufgaben with X-Archiv-Homes,
# the missing key's row, the clean-up's own link, „Stand: <Tag>“ while the vault is closed; the laib-status fields went (-4)
# 2026-11-12, owner's request (after contact-form spam): Zugang anfragen only at home (pages 19,257 -> 19,274; 19,273 used, the
# minimum): zuhause (the address Caddy saw, private or link-local), the sentence outside in the section's place, POST 403 (teaser.go)
# 2026-11-12, owner's wish 2026-11-12 („ein Ausgabegerät in einem Raum zum Standard erheben … konfigurierbar im System“, the needed
# raise OK'd with it): Standard-Lautsprecher per room on Geräte (pages 19,274 -> 19,414; 19,413 used, the minimum): standard.go, the
# room's Music Assistant players, the admins' choice and its POST, the family's line; raeume.go's page split for the answer
# 2026-11-13, owner's request 2026-11-13 („sieht noch nicht harmonisch aus … braucht man die Wahl nur, wenn es mehrere Geräte
# im Raum gibt“, which counts as the OK; pages 19,414 -> 19,425; 19,424 used, the minimum): the standard speaker as the room card's
# quiet last row (its style and pictogram), shown only with two or more speakers; a failed self-sending select goes back (skript.go)
# 2026-11-14, owner's request 2026-11-14 („Können wir ihn [den Epson-Drucker] über Home Assistant überwachen und in der App
# darstellen?“, with „neu verbinden“, „ob ein Ping funktioniert“ and „einen Button auf der Karte … ‚Prüfen und neu verbinden‘“;
# the raise to be OK'd in the PR; pages 19,425 -> 20,075; 20,068 used): the printer's row on its room's card (drucker.go) with
# its button while unreachable, its colours and the connection's check on its own page (drucker_pruefen.go: reload_config_entry,
# the fresh state, the address from the config entry or the configuration_url, the network's answer, kept for the row),
# roomCards' row split out, nachladen by POST, the host HA's diagnostics last gave kept in HOMES_DATA/drucker.json
# 2026-11-14, the same request's follow-up („Wird auch der Status ‚druckt‘ dargestellt?“, „Bitte in der App und auf der Webseite
# gleich“): pages 20,075 -> 19,950, ratcheted down by the printer's reading moved to internal/drucker (household)
# 2026-11-14, owner's request 2026-11-14 („In der Liste hat der Drucker keinen Stern für Favoriten“; pages 19,950 -> 19,970;
# 19,965 used, to be OK'd in the PR): the printer row's ☆ (roomThing.ownRow split from cardRow), Start's tile in its words
# 2026-11-14, owner's request 2026-11-14 („Kein Mensch“ on „Wer ist das?“: a toy's face asked as a person; pages 19,970 -> 19,990;
# 19,984 used, to be OK'd in the PR): the card's third choice and „Ausgeblendet.“ with its Rückgängig (kontakte_wer.go)
# 2026-11-15, owner's request homes#375 (ADR 0003 accepted 2026-11-15, „setze es so um“; pages 19,990 -> 20,035; 20,031 used, the
# minimum, to be OK'd in the PR): the plugin contract on the pages (plugins.go): a plugin's entry, Start card, handed-over tasks with
# „Stand: <Tag>“ and the quiet line; the archive's own counts went (archivZahlen, its rows, its nav entry, -70)
# 2026-11-18, owner's decision 2026-11-18 (Homes in the client's language: „ja, baue es so“; pages 20,035 -> 20,057; 20,056 used, the minimum,
# to be OK'd in the PR): <html lang> and the selection in the reader's language (navWortIn), Start's words and date in it, texte.Von(r) at
# every catalog word a page has its request for
# 2026-11-26, owner approved 2026-11-26, ADR 0004 §5 §8 (pages 20,057 -> 20,420; 20,419 used, the minimum): a tag's own page /tag/<id> (tag.go: the button
# as the signed-in person, the automations with Lösen, linking and a new one, the sentence before saving, the wish followed in place),
# the admins' answer /tag/freigabe/<id> (tag_freigabe.go), /.well-known/assetlinks.json (assetlinks.go), the wish on Deine Aufgaben
# 2026-11-27, owner approved 2026-11-27 („Alles OK. Go ahead“), ADR 0004 §9 (pages 20,420 -> 20,431; 20,430 used, the minimum): the line after Auslösen, „Zuletzt …“ (tag.go)
# 2026-11-27, owner's request 2026-11-27 („Deinem Zuhause geht es gut.“), owner approved 2026-11-27 „Bitte umsetzen“ (pages 20,431 -> 20,439; 20,438 used, the minimum): the claim as Laib says
# all is well, swapped once by StartBoxPath's answer (start.go, start_box.go)
# 2026-11-27, owner's request 2026-11-27 (Rezepte: „werden die mir nicht mehr in der App angezeigt“), owner approved 2026-11-27 („Bau alles“) (pages 20,439 -> 20,525; 20,524 used, the minimum): /rezepte (rezepte.go: the recipes newest
# first, the search, the way into Einkauf's choice, empty and failing in words), the link on Notizen
# 2026-11-28, owner's request 2026-11-28 (Zugangsanfragen ablehnen), owner approved 2026-11-28 „Ja zu allen“ (pages 20,525 -> 20,589; 20,588 used, the minimum):
# /zugang's Ablehnen beside Erledigt, the outcome said on top, „Abgelehnt: N“ folded with Wieder zulassen, 403 for a non-admin's POST (teaser.go)
# 2026-11-28, owner's request 2026-11-28 (Kontakte fragen auffindbar), owner approved 2026-11-28 „Ja zu allen“ (pages 20,589 -> 20,720; 20,719 used, the minimum): kontakte_fehlt.go: what a contact lacks at the top of its page with „Anna selbst fragen“, Kontakte's chip Unvollständig (n) with „Fragen“ and the grey line; pruefenForm shared
# 2026-11-28, owner's request 2026-11-28 (Kontaktdaten eintragen lassen), owner approved 2026-11-28 „Passt“ (pages 20,720 -> 20,956; 20,955 used, the minimum): kontakt_neu.go: Kontakte's „Jemanden seine Kontaktdaten
# eintragen lassen“ and POST /kontakte/einladen, the review of a new person's answer at /kontakte/antworten/<id> (anlegen, „<Name> damit
# ergänzen“, verwerfen); the public form's new-person title, hint, name rule and thanks (kontakt_frage.go); antwortFelder split for it
# 2026-11-28, owner's request 2026-11-28 (Kontakt austauschen), owner approved 2026-11-28 „Passt“ (pages 20,956 -> 21,264; 21,263 used, the minimum): teilen.go: the public page /t/<token> on the kontakt listener,
# its parts (the card's released fields and .vcf, the guest Wi-Fi with Kopieren, „Und du?“ with the Contact Picker and a .vcf file), the SSE stream, ended and over, the card about Homes
# 2026-11-28, owner's request 2026-11-28 (öffentliche Kontaktseiten absichern, Dubletten beim Prüfen), owner approved 2026-11-28 „Mach das bitte“ (pages 21,264 -> 21,367; 21,366 used, the minimum): fixes: the .vcf's Content-Disposition by mime,
# Kontakte's tel:/mailto: links holding only the value, the live stream's frame as one function; the review's „Ist das jemand, den du schon hast?“
# (the candidates with their reasons, „Damit zusammenführen“ before → after against one, the way back), the review message over laib tell
# 2026-11-28, clean-up (owner 2026-11-28: „schau auch mal, ob wir nicht mal wieder Code aufräumen können“), lowered, no approval needed (pages 21,367 -> 21,359; 21,358 used, the minimum): gesehen.go's two cards one function (gesehenKarte), history comments
# 2026-11-28, owner 2026-11-28: „Alles alte kann weg. Keine Rückwärtskompatibilität notwendig.“, lowered, no approval needed (pages 21,359 -> 21,343; 21,342 used, the minimum): the redirects /nachrichten-sichern, /box/dienste, /box/operator, the Aufgaben' befund and haus: fallbacks, the widget names and counted routes no app has
# 2026-11-28, owner 2026-11-28: „Ein leeres Widget kann weg.“ (homes-android#306), lowered, no approval needed (pages 21,343 -> 21,342; 21,341 used, the minimum): the tool widget's source tag and its counted routes in genutzt.go
# 2026-11-28, owner feedback 2026-11-28 (Kontakt austauschen rund machen), owner approved 2026-11-28 „Ja“ (pages 21,342 -> 21,471; 21,470 used, the minimum): the guest's answer posted to /t/<token> and its finale (frageAntworten shared with
# the contact form), the card's avatar and first big button, the check animation, the review of one's own answers (neuInsHandy, neuWort)
# 2026-11-28, owner 2026-11-28 (Ankunft per Signal, eine Karte), owner approved 2026-11-28 „Alles drei OK“ (pages 21,471 -> 21,569; 21,568 used, the minimum): the arrival card of one's own answer at /kontakte/antworten/<id> (kontakt_ankunft.go): initials and name
# (karteKopf, shared with the exchange's card), chips, „In meine Kontakte“ or „Gehört zu X?“ with Zusammenführen and Neu anlegen, Später, Verwerfen, the check; gone for anyone else; the Signal line; the old one's-own review went (-60)
# 2026-11-29, owner field test 2026-11-29 (Daten erfragen leicht und ins eigene Adressbuch), owner approved 2026-11-29 „Beides ja“ (pages 21,569 -> 21,578; 21,577 used, the minimum): the public form of a contact no book has shows what the phone knew (frageTitel, the hint), its answer compared with nothing (Grundlage)
# 2026-11-29, owner 2026-11-29 (Aufgaben zurückstellen), owner approved 2026-11-29 „Ja und ja“ (pages 21,578 -> 21,763; 21,762 used, the minimum): Später on each Laib task of
# Deine Aufgaben (aufgabe_spaeter.go: a week, a month, a day; the row folded with Rückgängig; only the task's own), a task's way its main action (Öffnen →, In Laib öffnen); the script's klappt button (Später opens its choices)
# 2026-11-29, field bug 2026-11-29 (übernommene Korrektur kam nicht aufs Telefon), owner approved 2026-11-29 „Mach das“ (pages 21,763 -> 21,797; 21,796 used, the minimum): kontakt_offen.go amHandy, a Handy-Kontakt's page says where its taken changes stand („Dein Telefon trägt es ein …“, then „Auf deinem Telefon eingetragen ✓“), following the phone on /live, also when loaded again
# 2026-11-29, owner 2026-11-29 (Spitznamen und Gamer-Tags), owner approved 2026-11-29 „Größe passt“ (pages 21,797 -> 21,974; 21,973 used, the minimum): the public form's closed part „+ Spitzname oder Gamer-Tag (freiwillig)“ with chips, add field and tag rows, its steps without the script (kontakt_spitz.go), the review's chips, the contact page's chips under the name, the search by them, the exchange page's fields
# 2026-11-29, owner 2026-11-29 (Kennengelernt über/bei, Zusatz), owner approved 2026-11-29 „Größe passt“ (pages 21,974 -> 22,277; 22,276 used, the minimum): Kennengelernt on one's own contact's page (über with its link and the reverse list, bei as chips, the Zusatz suggested), its POST as a correction for the phone, Namen aufräumen with Passt / So lassen / Alle (kontakt_kennen.go), the groups' chips on Meine Kontakte, the Zusatz in a list's name
# 2026-11-29, owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (pages 22,277 -> 22,372; 22,371 used, the minimum): familie_wer.go, Wer ist wer?: the questions about her book „Familie“'s links, Ja / Nein, zwei Menschen / Später, each said on the page; its link on Meine Kontakte
# 2026-11-29, owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (pages 22,372 -> 22,885; 22,884 used, the minimum): familie.go, Familie: the tree as rows of generations, partners side by side, what each is for her, the lines, Jemanden eintragen; familie_person.go, the relation sheet (roles, früher/Stief-/Halb-, a second role, Andere only to her phone, … von jemand anderem, Weiß ich nicht, Später, Entfernen); Beziehung eintragen on a contact; Familie a segment of Kontakte
# 2026-11-29, owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (pages 22,885 -> 23,369; 23,368 used, the minimum): archiv.go, the archive card on Meine Daten and its page (closed: what it offers, each only while open, the signed report „Was dein Archiv für dich getan hat“ with „seit dem letzten Mal“, what works without it, Archiv öffnen and back; open: offen bis · schließen and the live part, Steht nahe and Lange nichts gehört); archiv_vorschlaege.go, the archive's live suggestions in Wer ist wer? and Fürs Telefonbuch, written by Homes, then told to the archive
# 2026-11-30, field bug 2026-11-30 (Passt übernahm scheinbar nichts), owner approved 2026-11-30 „Passt“ (pages 23,369 -> 23,467; 23,466 used, the minimum): Namen aufräumen: a row taken folds to „Übernommen – dein Telefon trägt es ein“ until the phone wrote it, comes back with why when it could not; each row's fields before → after as the phone's contact shows them and the list's name (vorschau.go, owner 2026-11-30)
# 2026-11-30, onboarding Carola 2026-11-30, owner approved „Ja“ (pages 23,467 -> 23,478; 23,477 used, the minimum): each page counted as itself (genutzt.go): Familie, Rezepte, a tag, Meine Daten, So hängt alles zusammen, the setups and the Kontakte subpages, with the card's words; the review wer-nutzt-was could not say who uses them
# 2026-11-30, owner 2026-11-30 (Kontaktfelder als Liste mit ★), owner approved 2026-11-30 „Großartig ja“ (pages 23,478 -> 23,672; 23,671 used, the minimum): kontakt_zeilen.go, the contact's numbers, e-mail addresses and addresses as lists on kontakt.<domain> and the Teilen page: each value whole on a line that wraps, its kind beside it, ★ the main one, a row opened in place with Löschen (asked once) and Fertig, „+ Neu“; the form's fields moved there from frageForm
# 2026-11-30, field bug 2026-11-30 (Aufräumen: Anpassen statt nur Passt), owner approved 2026-11-30 „Ja“ (pages 23,672 -> 23,876; 23,875 used, the minimum): kontakt_aufraeumen.go, Namen aufräumen moved out of kontakt_kennen.go and each row's „Anpassen“: the fields inline, prefilled, groups as chips with ✕ and an add field, a note, the list's name following her typing, a refusal said in the row; „Erledigte anzeigen“ with „Doch anpassen“; the preview shows only the groups that change and the note (vorschau.go)
# 2026-11-30, owner 2026-11-30 (Gruppen umbenennen, zusammenlegen, aufteilen), owner approved 2026-11-30 „Ja“ (pages 23,876 -> 24,289; 24,288 used, the minimum): kontakte_gruppen.go, /kontakte/gruppen: her own groups by size, ticked ones merged after a preview, a group's page with Umbenennen, its members to take out or move into a new or another group, someone added by a search, Gruppe löschen behind its line; where the phone stands with each change (progress, Fertig, the cards it could not change with Noch einmal senden); the links from Meine Kontakte and Namen aufräumen
# 2026-11-30, field bug 2026-11-30 (Namen halb übernommen), owner approved 2026-11-30 „Ja“ (pages 24,289 -> 24,424; 24,423 used, the minimum): kontakt_name.go: a whole name the phone did not write says what it has, with „Trotzdem so eintragen“ and „Anpassen“; „Name reparieren“ for a broken name, prefilled
# 2026-11-30, Schutz 2026-11-30 (keine Namen ans Telefon bis zum Umbau), owner approved „Ja, alle“ (pages 24,424 -> 24,510; 24,509 used, the minimum): the line where a name would have gone (namenPauseZeile), Namen aufräumen's name rows behind it, no Trotzdem/Anpassen/Name reparieren forms, the guest form's names left empty with „So steht es bei …“
# 2026-11-30, owner 2026-11-30 (Namen: ein Modell für alle Stationen), owner approved 2026-12-01 „Ja“ (pages 24,510 -> 24,549; 24,548 used, the minimum): kontakt_frage.go: the guest form's name as the phone shows it („So steht dein Name bei …“), „Ändern“ opening its fields (Titel and Weitere Vornamen where the phone has them, empty with „Bisher: …“ for a name known by its display name alone), live how it reads, never the owner's Zusatz; kontakt.go: the contact's heading as the phone shows its name, the Zusatz apart; the review's „Name“
# 2026-11-30, owner 2026-11-30 (Namen: ein Modell für alle Stationen), lowered, no approval needed (pages 24,549 -> 24,522; 24,521 used, the minimum): kontakt_name.go, „Trotzdem so eintragen“, „Anpassen“ and „Name reparieren“ are the conflict's two buttons
# 2026-12-01, owner 2026-12-01 (frisch vor dem Schreiben, Sperre aufheben), owner approved 2026-12-01 „Ja“ (pages 24,522 -> 24,630; 24,629 used, the minimum): pages/kontakt_name.go: a value the phone's fresh card no longer had, both values and one tap (wertKonflikt, wertSetzen), the name's and the value's conflict split; kontakt_offen.go: „Ältere Antwort vom … – erledigt“ folded (aelterZeile), how fresh a contact's page is („aktualisiert gerade …“ / „Stand vom …“, kartenZeile)
# 2026-12-03, owner 2026-12-03 (Telefon misst für die Werkstatt), owner approved 2026-12-03 „Ja“ (pages 24,630 -> 24,682; 24,681 used, the minimum): box_messungen.go: Box → Haushalt → „Messungen“, each state of a request; its row on Haushalt and its tab entry (box.go, box_haushalt.go)
# 2026-12-04, laib ADR 0038 stage 1 piece D, lowered, no approval needed (pages 24,682 -> 24,680; 24,679 used, the minimum): the WAV check and STT moved to ha (-55); auftrag.go, a card's link from Signal led to the app (+38)
# 2026-12-04, the access audit (laib#1368; owner 2026-12-04 yes to the fixes), owner approved 2026-12-04 („Ja darfst du für die ganze Aktion“) (pages 24,680 -> 24,740; 24,739 used, the minimum): scannen.go: a waiting „nur für mich“ stack goes on, ends or is dropped by its starter alone (passOn reads whose it is, notYours, the page's sentence instead of the buttons); kalender_verwalten.go: the family account's subscriptions are added, re-timed and disconnected by an admin (mayAbo, aboCall in front of each laib calendar call, the page offers them only so); kontakt_frage.go: the name in a link answer's message cut to 80
# 2026-12-05, owner 2026-12-04 („Laib muss sicher und stabil sein“; yes to moving laib tell out, laib#1360), owner approved 2026-12-04 („Ja darfst du für die ganze Aktion“) (pages 24,740 -> 24,743; 24,742 used, the minimum): StartConfig.Notify, its import, the teaser's and a link answer's message through bote-notify
# 2026-12-06, owner 2026-12-06 (the list of areas defined once), lowered, no approval needed (pages 24,743 -> 24,740; 24,739 used, the minimum): nav.go builds the bar, the pills and Mehr from modul.Katalog, its own tables gone
# 2026-12-06, owner 2026-12-06 (the web's Start as clean as the app's: „Die Webseite sollte genau so clean werden.“), lowered, no approval needed (pages 24,740 -> 24,243; 24,242 used, the minimum): Mehr, the bar and the pills, Braucht dich, Heute and Im Haus went; Start's Jetzt, tiles with their lines and the Aufgaben row came (start_jetzt.go, start_bereiche.go); the lamps' „Alle aus“ moved to Geräte
# 2026-12-06, owner 2026-12-06 (Aufträge field test: Sprechen as clean as the app), owner approved 2026-12-06 („Ja darfst du für die ganze Aktion“) (pages 24,243 -> 24,248; 24,247 used, the minimum, after #458 moved the Bote's turn into internal/bote): sprechen_script.go: the sentence at once with „wird gesendet …“, „Nochmal senden“, one round send/mic/stop button, the Start tile listening in place; sprechen.go: the reply as Markdown, its wahl line as buttons; family.go: the chat's bubbles as the app's
# 2026-12-07, the Skills area (laib ADR 0039 §6, the owner's sketch of 2026-12-06), owner approved the raises for this whole action 2026-12-06 („Ja darfst du für die ganze Aktion“) (pages 24,248 -> 24,296; 24,295 used, the minimum): EnergieKurz in the app's words (owner 2026-12-06: web and app said it differently), the sun's or the grid's today
# 2026-12-07, caps lifted for „Mit der Box besprechen“ (laib#1429, the owner's approved feature): pages 24,296 -> 24,335 (on top of the Skills area), 24,328 used: /auftraege/besprechen/{n}, the browser's way to the app and back to the decision
# 2026-12-07, caps lifted for the owner's report of 2026-12-07 23:40 (a research question through the app ran minutes and he saw only waiting: „Warum dauert das so lange … Aber auch eine gewisse Transparenz zum User hilft.“; he allowed the raises for it): pages 24,335 -> 24,387, 24,386 used, the minimum: Sprechen's stream carries each step of the turn ({"schritt"}), the page shows the step now, its count and the last three folded, and past half a minute that it may be left; a long turn whose page was left is told to the person in their chat
# 2026-12-09, caps lifted for the owner's wish of 2026-12-09 (apps.<domain>/ lists the household's apps „damit niemand Links merken muss“, and the app points to it; the request counts as his yes, as in laib's same raise): pages 24,387 -> 24,393, 24,392 used, the minimum: Start's tile „Apps“ to Laib's list (HOMES_APPS_URL), its icon
# 2026-12-09, caps lifted for the owner's wish of 2026-12-09 („Du hast mir nirgends in der App die Möglichkeit gelassen die Farbe anzupassen.“: Bambi stayed red; the request counts as his yes, as the raises before): pages 24,393 -> 24,575, 24,574 used, the minimum: lampenfarbe.go, a colour lamp's chips (three whites, seven colours) by its supported_color_modes, the one it shows now marked by kelvin or hue; Schalten's farbe as one light.turn_on (pageCall, taken out of Schalten, which lowers its complexity)
# 2026-12-09, caps lifted for the owner's wish of 2026-12-09 (the model test's tasks „mit einem Modell besprechen und weiterentwickeln“, via the Auftragsbrett; the request counts as his yes, as in #478): pages 24,575 -> 24,675, 24,674 used, the minimum: /neuer-auftrag, a link that fills a card's text and files it with one tap in Besprechung
# 2026-12-10, caps lifted for the owner's wish of 2026-12-10 (a long press on Bambi opened its page, which showed no colour and no brightness, so colour „geht nicht“; the request counts as his yes, as the raises before): pages 24,675 -> 24,685, 24,684 used, the minimum: a light's page puts its slider's steps and chips in a row of their own under Jetzt (mitDirekt, out of Ding to keep its complexity)
# 2026-12-11, caps lifted for the owner's wish of 2026-12-11 (the app's badge said 3 things wait, „aber wo und welche … finde ich nirgends … Ein Frontend muss immer konsistent sein!“; the request counts as his yes, as the raises before): pages 24,685 -> 24,743, 24,742 used, the minimum: the page /wartet (each item with why and its one button), Start's row „Wartet auf dich“, the Box line from the one count; Deine Aufgaben without the decisions
# 2026-12-11, caps lifted for the owner's wish of 2026-12-11 („Schau dir alle anderen Aufgaben an. Was fehlt dir, um das meiste selbst zu lösen?“: a setup counts as done once its service saw a device of the person's; the request counts as his yes, as the raises before): pages 24,743 -> 24,763, 24,762 used, the minimum: „Erledigt, gesehen am …“ on Deine Aufgaben and on a module's setup
# 2026-12-11, caps lifted for the owner's wish of 2026-12-11 („Ich sollte auch die Möglichkeit haben, eine Aufgabe zu ‚ignorieren‘ oder abzulehnen.“, laib Ablauf L-169; the request counts as his yes, as the raises before): pages 24,763 -> 24,877, 24,876 used, the minimum: aufgabe_ablehnen.go, „Ablehnen“ beside Später on Deine Aufgaben and on the Box filter, asked once, the row folded „Abgelehnt“, an old Laib said in a sentence; a rejected task among the closed ones
# 2026-12-14, caps lifted for the owner's order of 2026-12-14 (laib#1561 „Werkstatt: log Claude in again from the phone“, laib Ablauf L-173; the request counts as his yes, as the raises before): pages 24,877 -> 25,037, 25,036 used, the minimum: Box → „Claude neu anmelden“ (box_claude.go: the state, the link, the code, the sessions followed back) and its line on the Übersicht
# 2026-12-15, caps lifted for the owner's wish of 2026-12-15 (the robot vacuum „Robert“ and the house's automations in Homes; the request counts as his yes, as the raises before): pages 25,037 -> 25,455, 25,454 used, the minimum: the vacuum's tile, row and page (sauger.go: Jetzt, its four buttons, the map through Homes, the care bars, the last clean), the page Automationen and each thing's automations (automationen.go), Ding split in its parts
# 2026-12-16, caps lifted for the owner's wishes of 2026-12-15 (Robert driven by hand, measured on the box: send_command move; „eine Hauskarte auf Hausebene“ with „nur diesen Raum saugen“; the request counts as his yes, as the raises before): pages 25,455 -> 25,808, 25,807 used, the minimum: the joystick (saugerFahren, its script: hold to drive, stop at once and again, a hidden page stops it), „Nur einen Raum saugen“ (saugerRaeume), the Hauskarte with an admin's mapping (hauskarte.go), /schalten's fahrt and raum
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („die Einstellungen, die HA anbietet: Saugkraft und so“; the request counts as his yes, as the raises before): pages 25,808 -> 25,930, 25,929 used, the minimum: a device's card „Einstellungen“ (einstellungen.go: chips, a switch, a number's field), /schalten's wahl, the vacuum's own name on its tile and row
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16, the devices on the Hauskarte („jedes Gerät einmal auf die Karte ziehen, danach live“; the request counts as his yes, as the raises before): pages 25,930 -> 26,209, 26,208 used, the minimum: hauskarte_geraete.go (the dots live, their tap, the edit mode's tray, its drag-and-drop script, the place's POST), the map's layers and the edit mode in hauskarte.go
# 2026-12-16, caps lifted for the owner's report of 2026-12-16 („Die Karte: diese aktualisiert sich nicht wenn der Sauger sich bewegt oder etwas dazu lernt“; the request counts as his yes, as the raises before): pages 26,209 -> 26,220, 26,219 used, the minimum: the map's address carries its picture's state, a page with a driving vacuum is fetched every 5 s (saugerKarteAlle)
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („Karte löschen“ for Robert, so he maps the home afresh; the request counts as his yes, as the raises before): pages 26,220 -> 26,330, 26,329 used, the minimum: hauskarte_loeschen.go (an admin's button, the confirmation that names what goes, the POST with its states: done, cleaning, map renamed, HA refused, no answer in time, places left)
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 (Robert's tile: „Die Karte hier sollte Knöpfe haben damit man sieht was man auslöst.“, „wenn er saugt ist er aktiv also farblich gehighlighted“; the request counts as his yes, as the raises before): pages 26,330 -> 26,350, 26,349 used, the minimum: the vacuum's tile pill (saugerKnoepfe: ▶ Saugen, ⏸ Pause, ⌂ Zur Station by its state, each its pressed words), the tile's tap opening its page
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („wie sage ich dem System, dass die Filter und Bürsten und co gewechselt sind?“: HA shows no reset button for Robert, a T9 AIVI deebot-client has no profile of; the request counts as his yes, as the raises before): pages 26,350 -> 26,474, 26,473 used, the minimum: sauger_gewechselt.go (a care part's yes through /schalten, its 12 s, its sentences for refused and too late, the page marked at Pflege and fetched every 15 s while the part waits for its 100 %, as a sensor is no push), each part's „Gewechselt“ with its question and „wird gleich auf 100 % gesetzt“, /schalten's teil
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („zu den Hauskarten gehört natürlich auch die Etage“; the request counts as his yes, as the raises before): pages 26,474 -> 26,799, 26,798 used, the minimum: hauskarte_etagen.go (the floor chips, which floor a robot's loaded map is on, a floor without a map and its rooms, an admin's maps-to-floors form and its POST, the hint to make floors in HA), the map, mapping, tray and places of the floor shown
# 2026-12-16, caps lifted for the owner's report of 2026-12-16 („ich kann nicht sagen wohin eine Karte gehört“; the request counts as his yes, as the raises before): pages 26,799 -> 26,804, 26,803 used, the minimum: the floor of a robot's map chosen right under the map, not at the page's end
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 (a printer whose sensors are unavailable „schläft“, calm, for up to a day, then „nicht erreichbar seit …“ as before; the request counts as his yes, as the raises before): pages 26,804 -> 26,813, 26,812 used, the minimum: the printers' row, tile, Jetzt and thing page given the clock and the reader's language
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („WLAN-Abdeckung als Ebene auf der Hauskarte: ja“; the request counts as his yes, as the raises before): pages 26,813 -> 26,970, 26,969 used, the minimum: hauskarte_wlan.go (the chip „WLAN“ as a GET that the page's refresh keeps, the levels over the map in the map picture's own viewBox, the legend and when it was measured, the sentences for no map yet, Bumper failing or too slow, a picture without a viewBox), the layer's slot filled
budget pages 26970 internal/pages     # the family's pages, one per file: 14,684
# 2026-11-05, owner 2026-11-05: writable Homes-Konto (5,033 -> 5,121): PUT and DELETE of one shared
# appointment or card for the phones, the Papierkorb on delete, the feed for a phone that writes back
# 2026-11-07, owner approved 2026-11-07: Kontakt prüfen lassen (5,114 -> 5,224): the phone's accepted
# corrections of its own contacts, GET and POST /napi/kontakte/korrekturen (korrekturen.go)
# 2026-11-14, owner's request 2026-11-14 („Bitte in der App und auf der Webseite gleich“; napi 5,225 -> 5,280; 5,274 used, to be
# OK'd in the PR): a card's text, a printer's words on the favorites, its state and the stream (withText, live.card)
# 2026-11-14, owner's request 2026-11-14 („Build the sealed-archive path for the phone's WhatsApp and Signal backups“,
# archiv#64; napi 5,280 -> 5,340; 5,337 used): only age-encrypted uploads (ageLeser), a medium sent before still counts in
# /fehlend, every .age file of letzte/ back through the open archive (ausArchiv, ageKlar)
# 2026-11-18, owner's decision 2026-11-18 (Homes in the client's language: „ja, baue es so“; napi 5,340 -> 5,342; 5,341 used): /napi/kann's titles in the phone's language
# 2026-11-26, owner approved 2026-11-26 (ADR 0004, the phone as a trigger without HA's app; napi 5,342 -> 5,538; 5,537 used, the
# minimum): POST /napi/ausloeser (an NFC tag as HA's tag_scanned, the charger as homes_laden), /tag, /tags;
# naming (ADR 0004 §2): an existing id named or renamed in place, unique names, DELETE, the name field's suggestions
# 2026-11-26, owner's go 2026-11-26 („Go. Passt alles“, the needed raise with it; ADR 0004 §4, napi 5,538 -> 5,629; 5,628 used, the minimum):
# the scan tag in /napi/ausloeser: „für mich“ the toucher's stack, the action kept and offered (aktionen)
# 2026-11-26, owner approved 2026-11-26, ADR 0004 §5 §8 (napi 5,629 -> 5,670; 5,669 used, the minimum): GET /napi/automationen, POST …/tag/{tag}/verbinden|loesen|neu,
# GET …/freigabe/{id} (ausloeser_automationen.go); the tag's action moved to tagaktion.Dienst (shared with the page)
# 2026-11-26, owner approved 2026-11-26, ADR 0004 §7 (napi 5,670 -> 5,698; 5,697 used, the minimum): the phone behind the bearer as HA's device,
# a tag as its scan_tag, the charger as its sensors (ausloeser.go)
# 2026-11-27, owner approved 2026-11-27 („Alles OK. Go ahead“), ADR 0004 §9 (napi 5,698 -> 5,716; 5,715 used, the minimum): ergebnisse and text after nfc, zuletzt per tag
# 2026-11-27, owner 2026-11-27: Notizen- und Dokumente-Widget ausgebaut (napi 5,716 -> 5,656; 5,655 used): /napi/portal/notes and
# /napi/portal/documents and their catalog entries gone (tools.go)
# 2026-11-27, owner approved the app's start screen 2026-11-27 („Bitte umsetzen“, homes-android#290), owner approved 2026-11-27 („Bau alles“) (napi 5,656 -> 5,682; 5,681 used, the minimum): achtung on a device's card (home.go)
# 2026-11-28, owner's request 2026-11-28 (Kontakte fragen auffindbar), owner approved 2026-11-28 „Ja zu allen“ (napi 5,682 -> 5,828; 5,827 used, the minimum): kontakte_fragen.go: POST /napi/kontakte/fragen, the household's card for a shared vCard (number, e-mail, name), the link and message, 404/409, anlegen
# 2026-11-28, owner's request 2026-11-28 (Kontaktdaten eintragen lassen), owner approved 2026-11-28 „Passt“ (napi 5,828 -> 5,867; 5,866 used, the minimum): kontakte_fragen.go: POST /napi/kontakte/einladen, the admin check shared with /fragen
# 2026-11-28, owner's request 2026-11-28 (Kontakt austauschen), owner approved 2026-11-28 „Passt“ (napi 5,867 -> 6,075; 6,074 used, the minimum): teilen.go: POST, PUT, GET and DELETE /napi/teilen, the refusals in words, eintragen an admin's
# 2026-11-28, clean-up (owner 2026-11-28: „schau auch mal, ob wir nicht mal wieder Code aufräumen können“), lowered, no approval needed (napi 6,075 -> 6,045; 6,044 used, the minimum): personOf for the device's person, sagNein folded into refuse, the energy aliases and wrappers gone
# 2026-11-28, owner 2026-11-28: „Alles alte kann weg. Keine Rückwärtskompatibilität notwendig.“, lowered, no approval needed (napi 6,045 -> 5,828; 5,827 used, the minimum): the old Box screen's keys (services, approvals, upgrades, operate, the 403 verdicts), /napi/app, /napi/persona, the entity history, the camera snapshot, the ._haus- staging
# 2026-11-28, owner 2026-11-28: „Ein leeres Widget kann weg.“ (homes-android#306), lowered, no approval needed (napi 5,828 -> 5,545; 5,544 used, the minimum): tools.go, GET /napi/defs/tool, POST /napi/action-callback, GET /napi/portal/{tasks,contacts}
# 2026-11-28, owner feedback 2026-11-28 (Kontakt austauschen rund machen), owner approved 2026-11-28 „Ja“ (napi 5,545 -> 5,735; 5,734 used, the minimum): teilen.go: eintragen any person's, GET's eingang (what came, the own card it may be),
# POST /napi/teilen/{id}/uebernehmen (one tap, the korrektur for the phone); korrekturVon shared with /napi/kontakte/korrekturen
# 2026-11-28, owner 2026-11-28 (Ankunft per Signal, eine Karte), lowered, no approval needed (napi 5,735 -> 5,683; 5,682 used, the minimum): the arrival card's fields, initials and state moved to kontaktantwort.Ankunft (shared with the page)
# 2026-11-29, owner field test 2026-11-29 (Daten erfragen leicht und ins eigene Adressbuch), owner approved 2026-11-29 „Beides ja“ (napi 5,683 -> 5,722; 5,721 used, the minimum): /napi/kontakte/fragen looks in one's own Handy-Kontakte first, then (an admin's) the household's,
# else the link prefilled at once (no „aufnehmen“); wo, mail and gueltig_bis in its answer; any paired person
# 2026-11-29, field bug 2026-11-29 (übernommene Korrektur kam nicht aufs Telefon), owner approved 2026-11-29 „Mach das“ (napi 5,722 -> 5,753; 5,752 used, the minimum): live.go's korrektur frame {id} to the streams of the person's devices when a correction of their own contacts waits for the phone; sharedOut and it share one out
# 2026-11-30, field bug 2026-11-30 (Passt übernahm scheinbar nichts), owner approved 2026-11-30 „Passt“ (napi 5,753 -> 5,758; 5,757 used, the minimum): the phone's „written“ brings Homes' mirror of its contacts along (kontaktantwort.Spiegeln)
# 2026-11-30, field bug 2026-11-30 (Namen halb übernommen), owner approved 2026-11-30 „Ja“ (napi 5,758 -> 5,776; 5,775 used, the minimum): korrekturen.go: a name changed field by field goes as one (art name), the phone's report of what it has instead (abweichend)
# 2026-11-30, Schutz 2026-11-30 (keine Namen ans Telefon bis zum Umbau), owner approved „Ja, alle“ (napi 5,776 -> 5,785; 5,784 used, the minimum): korrekturen.go serves no held name, teilen.go's „namen“ line
# 2026-11-30, owner 2026-11-30 (Namen: ein Modell für alle Stationen), owner approved 2026-12-01 „Ja“ (napi 5,785 -> 5,801; 5,800 used, the minimum): korrekturen.go: the phone's report takes namen (a name's row as the phone has it, 1:1) and karte (the contact's card after the run), up to 1 MB
# 2026-11-30, owner 2026-11-30 (Namen: ein Modell für alle Stationen), lowered, no approval needed (napi 5,801 -> 5,783; 5,782 used, the minimum): the folded name and the per-field name writers gone (GanzerName, Namensteile, N-GIVEN/N-FAMILY/N-SUFFIX, abweichend)
# 2026-12-01, owner 2026-12-01 (frisch vor dem Schreiben, Sperre aufheben), owner approved 2026-12-01 „Ja“ (napi 5,783 -> 5,893; 5,892 used, the minimum): korrekturen.go: POST /napi/kontakte/korrekturen/{id}/frisch (the card first, what is still right back) and POST /napi/kontakte/karte; live.go: the karte frame (karteOut, out counts its streams); kontakte.go: when the mirror got the backup
# 2026-12-03, owner 2026-12-03 (Telefon misst für die Werkstatt), owner approved 2026-12-03 „Ja“ (napi 5,893 -> 6,017; 6,016 used, the minimum): messen.go: GET /napi/messen, POST /napi/messen/{id}/antwort and /ergebnis for the device's person; live.go's messung frame; the stream knows its person always
# 2026-12-04, laib ADR 0038 stage 1 piece D (owner 2026-12-04: the Aufträge in the Homes app, Homes thin), owner approved 2026-12-04 (all caps lifted for the ADR 0038 build, cleanup afterwards) (napi 6,017 -> 6,295; 6,294 used, the minimum): auftraege.go: /napi/auftraege, one laib_auftrag call per route passed through as the door
# answers it, admins only (403 in words), the attachment up (multipart, 25 MB) and down (its type kept), the dictation through HA's speech-to-text, each failure a German sentence; kann: auftraege for an admin's device
# 2026-12-04, laib ADR 0038 §4 (owner 2026-12-04: „Baue die Verbindung um“, Homes reaches the board without Laib), owner approved 2026-12-04 (all caps lifted for the ADR 0038 build, cleanup afterwards) (napi 6,295 -> 6,444; 6,443 used, the minimum): auftraege.go speaks the Bote's door through internal/brett, every failure in German, the Box-Aufgaben and proposals read from Laib
# 2026-12-05, laib ADR 0038 amendment 2026-12-05 (owner: „ich kann auch andere Modelle, die llama anbietet, auswählen, richtig?“), owner approved the raises for this whole action 2026-12-04 („Ja darfst du für die ganze Aktion“) (napi 6,444 -> 6,632; 6,631 used, the minimum): auftraege_modell.go: GET /napi/auftraege/modelle (llama's catalogue, each model's line in German, Claude) and POST /napi/auftraege/{id}/modell through the door, every refusal in words; the cards carry their model's name
# 2026-12-05, laib ADR 0038 amendment 2026-12-05 „Besprechung als Normalfall“, owner approved the raises for this whole action 2026-12-04 („Ja darfst du für die ganze Aktion“) (napi 6,632 -> 6,913; 6,912 used, the minimum): auftraege_besprechung.go: the household model's answer in the background (its line, the brief, the sentence why not), /los, /anhalten, /brief; /arbeiter gone
# 2026-12-06, owner 2026-12-06: „Es bleibt getrennt.“, lowered, no approval needed (napi 6,913 -> 6,868; 6,867 used, the minimum): auftraege.go's list is the board's cards only, Laib's Box-Aufgaben and proposals and their links gone
# 2026-12-06, owner 2026-12-06 („alle parallel“: the list of areas defined once, sent via /napi), owner approved the raises for this whole action 2026-12-04 („Ja darfst du für die ganze Aktion“) (napi 6,868 -> 6,871; 6,870 used, the minimum): kann.go answers bereiche, the device's person's areas in the phone's language
# 2026-12-06, the device words from the server, owner approved 2026-12-06 („alle parallel“; „Ja darfst du für die ganze Aktion“) (napi 6,871 -> 6,883; 6,882 used, the minimum): worte puts text,
# wort and achtung on every card in the phone's language, the stream's card_state once per language
# 2026-12-06, owner 2026-12-06 (the shared Start: „Die Reihenfolge steht an einer einzigen Stelle in Homes“), owner approved the raises for this whole action 2026-12-04 („Ja darfst du für die ganze Aktion“) (napi 6,883 -> 6,900; 6,899 used, the minimum): start.go answers GET /napi/start, Start's sections in their one order (modul.Start)
# 2026-12-06, the owner's field test of the Aufträge 2026-12-06 (repeated texts, the Sprechen tile listening at once), owner approved the raises for this whole action („Ja darfst du für die ganze Aktion“) (napi 6,900 -> 7,002; 7,001 used, the minimum): sprechen.go: POST /napi/sprechen and /napi/sprechen/hoeren for the app's Sprechen tile, the Bote's turn shared with the web (bote.Zug), the dictation's hearing shared (hoeren)
# 2026-12-07, the Skills area (laib ADR 0039 §6, the owner's sketch of 2026-12-06), owner approved the raises for this whole action 2026-12-06 („Ja darfst du für die ganze Aktion“) (napi 7,002 -> 7,467; 7,466 used, the minimum): skills.go and skills_worte.go: GET /napi/skills (Laib's list in the family's words, the trigger said, the last and next run) and the three cards Bearbeiten, Ausprobieren, Neuer Skill with their worker's part
# 2026-12-07, caps lifted for „Mit der Box besprechen“ (laib#1429, the owner's approved feature): napi 7,467 -> 7,680 (on top of the Skills area), 7,676 used: POST /napi/auftraege/besprechen: the entry read from Laib, its brief, one card per entry
# 2026-12-07, caps lifted for the owner's field report of 2026-12-07 (as connectors): napi 7,680 -> 7,705, 7,704 used, the minimum: /napi/sprechen asks Home Assistant's own intents first and answers at once, erledigt when it switched
# 2026-12-07, caps lifted for the owner's field report of 2026-12-07 on the Aufträge („Wie werde ich alte wieder los?“; the owner asked for the fix): napi 7,705 -> 7,763, 7,762 used, the minimum: DELETE /napi/auftraege/{id} (Wegräumen, laib Ablauf L-154) and the „Besprechen: #n“ cards archived once their Inbox entry is decided
# 2026-12-07, caps lifted for the owner's field report of 2026-12-07 19:31 on the Aufträge („Qwen 4 arbeitet …“ stayed under a card that only waited behind a model test; the owner asked for the fix): napi 7,763 -> 7,771, 7,770 used, the minimum: `vor` on a waiting card, in the list and on the card
# 2026-12-07, caps lifted for the same field report of 2026-12-07 19:31 („Irgendwie scheint er die Geräte von HA nicht zu erkennen“; the owner asked for the fix): napi 7,771 -> 7,847, 7,846 used, the minimum: the Besprechung hands the household model the house's devices its words name (geraete, read from HA), its chips as a `wahl:` line, and a line written during an answer asked again
# 2026-12-07, caps lifted for the owner's report of 2026-12-07 („In der App auf Skills klicken dauert fast 10 Sekunden … Stell sicher dass das UI responsive ist!“; he allowed the raises for it): napi 7,847 -> 7,954, 7,953 used, the minimum: the Skills list kept and fetched behind the answer (skillvorrat.go), warmed when the Aufträge open, asked once more for a skill newer than it, and every /napi answer over 300 ms logged with its route and time
# 2026-12-07, caps lifted for the owner's request of 2026-12-07 (the app's permanent notification „Das kann mehr oder?“; he allowed the raises for this work): napi 7,954 -> 8,267, 8,266 used, the minimum: GET /napi/jetzt (jetzt.go), what is broken, what waits for an admin and today's facts in one answer for the phone's live notification and its badge
# 2026-12-07, caps lifted for the owner's report of 2026-12-07 23:40 (a research question through the app ran minutes and he saw only waiting: „Warum dauert das so lange … Aber auch eine gewisse Transparenz zum User hilft.“; he allowed the raises for it): napi 8,267 -> 8,462, 8,461 used, the minimum: a followed Sprechen turn (POST /napi/sprechen with verfolgen → 202 {zug}, GET /napi/sprechen/zug/{id}: the step, the count, the seconds, the last steps, „lang“, then the answer or the reason), kept an hour in memory, its answer told in the chat when the sheet was left
# 2026-12-08, caps lifted for the owner's field bug of 2026-12-08 00:06 (card t_37ba0950 on Gemma 4 E4B died at every start, „Der Lauf ist mit Fehler 1 zu Ende gegangen …“ twice; the owner asked for the fix: „Und Fehler muss man sauber anzeigen!“): napi 8,462 -> 8,481, 8,480 used, the minimum: a model below a worker's 64k window is not offered and refused in words (laib Ablauf L-158)
# 2026-12-09, caps lifted for the owner's wish of 2026-12-09 (apps.<domain>/ lists the household's apps „damit niemand Links merken muss“, and the app points to it; the request counts as his yes, as in laib's same raise): napi 8,481 -> 8,486, 8,485 used, the minimum: /napi/kann's apps_url and the area „apps“ for every paired person
# 2026-12-10, caps lifted for the owner's wish of 2026-12-10 (the permanent notification „Homes · Widgets live“: „Da sollte doch auch schon lange … etwas anderes stehen“; the request counts as his yes, as the raises before): napi 8,486 -> 8,558, 8,557 used, the minimum: /napi/jetzt as at most three ranked lines (das Wichtigste, the Werkstatt, the house: open windows, what is on), the calendar's lines gone, and the stream's jetzt frame (live.go)
# 2026-12-11, caps lifted for the owner's wish of 2026-12-11 (the app's badge said 3 things wait, „aber wo und welche … finde ich nirgends … Ein Frontend muss immer konsistent sein!“; the request counts as his yes, as the raises before): napi 8,558 -> 8,563, 8,562 used, the minimum: GET /napi/wartet, /napi/jetzt's wartet from internal/warten (anzahl, satz, liste)
# 2026-12-14, caps lifted for the owner's issue laib#1567 („Home: from chat to work without ‚Los‘“, point 4: „Stopp“ in the chat reaches the worker; the part that does not wait for his decision, built at his request, which counts as his yes, as the raises before): napi 8,563 -> 8,589, 8,588 used, the minimum: a line that is only „Stopp“ on a card at work or asking is „Anhalten“, `angehalten` in the answer
# 2026-12-14, caps lifted for the owner's field report of 2026-12-12/13 (laib#1564, „Hausmodell: knows the Box and the Werkstatt, never repeats itself“; he asked for it to be built, the request counts as his yes, as the raises before): napi 8,589 -> 8,730, 8,729 used, the minimum: auftraege_drang.go (his push or repeated line is „Los“, an answer said before, „Los“ pointed to twice or the model's los starts the card with one line, a second round of questions told off), the box's and the Werkstatt's words name no device and HA's helpers are none, and a line he wrote while an answer ended is answered too (it went unanswered)
# 2026-12-14, caps lifted for the owner's decision on laib#1567 („Kurz besprechen, dann los“, 2026-12-14; he asked for it to be built, which counts as his yes, as the raises before): napi 8,730 -> 8,857, 8,856 used, the minimum: a clear card goes to work by itself (the model's klar, or an answer that asks nothing, unless he asks to wait), one question at a time, a heikel one (box, a person's data, money, deleting, the GPU held long; the model's word or his) asks first with „Ja, los“, a push (also „Warum arbeitest du nicht …?“, „Worauf wartest du?“) asks the model only whether it is heikel, and a round every 30 s answers the cards filed on Signal
# 2026-12-14, caps lifted for laib#1564 (the owner asked for it to be finished on 2026-12-14, which counts as his yes, as the raises before): napi 8,857 -> 8,862, 8,861 used, the minimum: a talk about the box or the Werkstatt hands the household model no device of the house unless he names a kind of device (the real card of 2026-12-13 got Backup sensors and „Garagentor Neu starten“ for „die automatischen Antworten“, „Verbindung“, „starte … alle“)
# 2026-12-14, caps lifted for laib#1564 (as above): napi 8,862 -> 8,872, 8,871 used, the minimum: after „Bevor es losgeht … Soll sie anfangen?“ a line that is neither yes nor wait gets a reminder with „Ja, los“ / „Noch nicht“, never the model's „ich übergebe den Auftrag“ on a card that stays (the replay of the real cards, 2026-12-14)
# 2026-12-15, caps lifted for the owner's wish of 2026-12-15 (the robot vacuum „Robert“ and the house's automations in Homes; the request counts as his yes, as the raises before): napi 8,872 -> 9,157, 9,156 used, the minimum: /napi/geraet and /napi/geraet/karte (geraet.go: the sheet's vacuum, its automations), the card's "sauger", the live lines „steckt fest“ and „ist fertig“, the live card of a vacuum
# 2026-12-16, caps lifted for the owner's wishes of 2026-12-15 (Robert driven by hand, measured on the box: send_command move; „eine Hauskarte auf Hausebene“ with „nur diesen Raum saugen“; the request counts as his yes, as the raises before): napi 9,157 -> 9,187, 9,186 used, the minimum: the sheet's raeume, kann_raeume and hauskarte
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („die Einstellungen, die HA anbietet: Saugkraft und so“; the request counts as his yes, as the raises before): napi 9,187 -> 9,226, 9,225 used, the minimum: /napi/geraet's einstellungen, the card's own name
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 (Robert's tile: „Die Karte hier sollte Knöpfe haben damit man sieht was man auslöst.“, „wenn er saugt ist er aktiv also farblich gehighlighted“; the request counts as his yes, as the raises before): napi 9,226 -> 9,230, 9,229 used, the minimum: the card's "knoepfe"
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („wie sage ich dem System, dass die Filter und Bürsten und co gewechselt sind?“: HA shows no reset button for Robert, a T9 AIVI deebot-client has no profile of; the request counts as his yes, as the raises before): napi 9,230 -> 9,237, 9,236 used, the minimum: /napi/geraet's pflege carries each part's typ and frage, so the app's sheet resets it through /napi/ha/call
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 (a printer whose sensors are unavailable „schläft“, calm, for up to a day, then „nicht erreichbar seit …“ as before; the request counts as his yes, as the raises before): napi 9,237 -> 9,251, 9,250 used, the minimum: withText with the phone's language and the clock, the stream's printer words per language with no achtung while asleep
budget napi 9251 internal/napi        # the app's widgets' and share sheet's API: 4,793
# 2026-11-04, homes ADR 0001 step H1 (owner: „ganz durchziehen“): the module catalog,
# cmd/homes/module.go, 1,150 with it; plus 5 %. H3–H6 move the routes out of main.go into it
# 2026-11-04, step H8 (§10, owner: „Keine Funktion soll versteckt werden“): the routes of the traces
# and closing a wish once its module is on, 1,209; plus 5 %
# 2026-11-04, step H3: HOMES_MODULE_AUS switches the leaf modules off, 1,298; plus 5 %
# 2026-11-04, steps H4–H6: HOMES_MODULE_AUS switches every module off (the switches, the
# collections per module, the background work after the list), 1,379; plus 5 %
# 2026-11-04, the owner (the caps count production code only): cmd/homesdemo is the demo on
# fakes for the browser tests and the pictures, never run on a box; it is not counted. The
# cap stays as it was, now for cmd/homes alone
# 2026-11-12, owner's request homes#362: the app's Deine Aufgaben wired to the page's list and the admins seen (1,448 -> 1,452; 1,451 used)
# 2026-11-14, owner's request 2026-11-14 (the printer; 1,452 -> 1,455; 1,452 used): HOMES_DATA handed to the pages, where
# drucker.json keeps each printer's last known address
# 2026-11-15, owner's request homes#375 (1,455 -> 1,460; 1,458 used): the plugins from HOMES_PLUGIN_*, kept in HOMES_DATA, asked every 5 minutes
# 2026-11-18, owner's decision 2026-11-18 (Homes in the client's language: „ja, baue es so“; 1,460 -> 1,462; 1,461 used): Vary: Accept-Language on every answer
# 2026-11-26, owner's go 2026-11-26 („Go. Passt alles“, the needed raise with it; ADR 0004 §4, cmd 1,462 -> 1,474; 1,473 used, the minimum):
# tagAktionen in the wiring, out of main (gocognit)
# 2026-11-26, owner approved 2026-11-26, ADR 0004 §5 §8 (cmd 1,474 -> 1,493; 1,492 used, the minimum): the Dienst wired for the app and the pages, its admins
# and Bote, the daily drop of old wishes, HOMES_APP_SHA256's route
# 2026-11-26, owner approved 2026-11-26, ADR 0004 §7 (cmd 1,493 -> 1,520; 1,519 used, the minimum): telefoneAnschliessen: the registrations, removed on
# unpairing, the hourly look
# 2026-11-27, owner approved 2026-11-27 („Alles OK. Go ahead“), ADR 0004 §9 (cmd 1,520 -> 1,530; 1,529 used, the minimum): whose phone a scan's HA device is, wired
# 2026-11-27, owner's request 2026-11-27 (Rezepte: „werden die mir nicht mehr in der App angezeigt“), owner approved 2026-11-27 („Bau alles“) (cmd 1,530 -> 1,542; 1,541 used, the minimum): the app's Rezepte row after Notizen, with how many;
# the widgets' Angebot gone
# 2026-11-27, owner approved the app's start screen 2026-11-27 („Bitte umsetzen“, homes-android#290), owner approved 2026-11-27 („Bau alles“) (cmd 1,542 -> 1,580; 1,579 used, the minimum): bereiche: the tags, the archive's line, Paperless's week
# 2026-11-28, owner 2026-11-28: Energie-Widget ausgebaut (cmd 1,580 -> 1,579; 1,578 used): the energie module offers no widget
# 2026-11-28, owner's request 2026-11-28 (Kontakt austauschen), owner approved 2026-11-28 „Passt“ (cmd 1,579 -> 1,581; 1,580 used, the minimum): the in-memory sessions, shared by /napi/teilen and the kontakt listener
# 2026-11-28, owner 2026-11-28: „Alles alte kann weg. Keine Rückwärtskompatibilität notwendig.“, RAISED, owner approved 2026-11-28 („Obergrenze passt“) (cmd 1,581 -> 1,748; 1,747 used, the minimum): umbenennen.go, the one-time migration of what is stored under Haus' names (ansicht and Papierkorb paths, the cards' PRODID, usage-metrics' counts); it goes in a follow-up once the box ran it (its markers in HOMES_DATA/umbenannt/), and cmd falls to ~1,585
# 2026-11-28, owner 2026-11-28: „Ein leeres Widget kann weg.“ (homes-android#306), lowered, no approval needed (cmd 1,748 -> 1,747; 1,746 used, the minimum): the kalender and kontakte modules' tool:task and tool:contacts widgets
# 2026-11-29, field bug 2026-11-29 (übernommene Korrektur kam nicht aufs Telefon), owner approved 2026-11-29 „Mach das“ (cmd 1,747 -> 1,750; 1,749 used, the minimum): the answers' store tells the pages' /live when a correction's way to the phone changes
# 2026-11-29, owner 2026-11-29 (Fürs Telefonbuch aus dem Archiv), approved „Passt alles“ (cmd 1,750 -> 1,752; 1,751 used, the minimum): /intern/telefonbuch wired beside /intern/uebernahme
# 2026-11-29, owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (cmd 1,752 -> 1,756; 1,755 used, the minimum): the book „Familie“ wired with kontakte
# 2026-11-29, owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (cmd 1,756 -> 1,760; 1,759 used, the minimum): the module familie, off with HOMES_MODULE_AUS
# 2026-11-29, owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (cmd 1,760 -> 1,762; 1,761 used, the minimum): the archive card's page and its live part
# 2026-11-29, owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (cmd 1,762 -> 1,766; 1,765 used, the minimum): the archive's move wired to her book „Familie“
# 2026-12-01, owner 2026-12-01 (frisch vor dem Schreiben, Sperre aufheben), owner approved 2026-12-01 „Ja“ (cmd 1,766 -> 1,767; 1,766 used, the minimum): main.go: the pages follow a card fresh from the phone (KartenBeobachten → KarteLive)
# 2026-12-03, owner 2026-12-03 (Telefon misst für die Werkstatt), owner approved 2026-12-03 „Ja“ (cmd 1,767 -> 1,815; 1,814 used, the minimum): messen.go: the queue opened with HOMES_MESSEN_TOKEN, /intern/messen mounted, a device's person and id behind a name
# 2026-12-04, laib ADR 0038 stage 1 piece D (owner 2026-12-04: the Aufträge in the Homes app, Homes thin), owner approved 2026-12-04 (all caps lifted for the ADR 0038 build, cleanup afterwards) (cmd 1,815 -> 1,819; 1,818 used, the minimum): the module auftraege, off with HOMES_MODULE_AUS, the dictation's STT and the link page's switch wired
# 2026-12-04, laib ADR 0038 §4 (owner 2026-12-04: „Baue die Verbindung um“), owner approved 2026-12-04 (all caps lifted for the ADR 0038 build, cleanup afterwards) (cmd 1,819 -> 1,821; 1,820 used, the minimum): main.go and module.go: the module auftraege on HOMES_BRETT_URL and HOMES_BRETT_KEY
# 2026-12-05, laib ADR 0038 amendment 2026-12-05, owner approved the raises for this whole action 2026-12-04 („Ja darfst du für die ganze Aktion“) (cmd 1,821 -> 1,823; 1,822 used, the minimum): llama's catalogue wired into napi
# 2026-12-05, laib ADR 0038 amendment 2026-12-05 „Besprechung als Normalfall“, owner approved the raises for this whole action 2026-12-04 („Ja darfst du für die ganze Aktion“) (cmd 1,823 -> 1,824; 1,823 used, the minimum): the household model wired into napi for the Besprechung
# 2026-12-06, owner 2026-12-06 (the list of areas defined once), lowered, no approval needed (cmd 1,824 -> 1,817; 1,816 used, the minimum): module.go's oeffnen list gone, modul.Oeffnen reads the catalog
# 2026-12-07, caps lifted for „Mit der Box besprechen“ (laib#1429, the owner's approved feature): cmd 1,817 -> 1,820, 1,817 used: LAIB_PUBLIC_URL handed to napi for „Zur Entscheidung“
# 2026-12-07, the same request (the app's permanent notification; raises allowed for this work): cmd 1,820 -> 1,833, 1,832 used, the minimum: the Energie tile's line one function (energieKurz), handed to napi for /napi/jetzt too
# 2026-12-07, caps lifted for the owner's report of 2026-12-07 23:40 (a research question through the app ran minutes and he saw only waiting: „Warum dauert das so lange … Aber auch eine gewisse Transparenz zum User hilft.“; he allowed the raises for it): cmd 1,833 -> 1,843, 1,842 used, the minimum: the lease's loading wired into the Bote's turns (mitLease), bote-notify into napi, the demo's /demo/bote?recherche=1
# 2026-12-09, caps lifted for the owner's wish of 2026-12-09 (apps.<domain>/ lists the household's apps „damit niemand Links merken muss“, and the app points to it; the request counts as his yes, as in laib's same raise): cmd 1,843 -> 1,847, 1,846 used, the minimum: HOMES_APPS_URL read, /apps leading to the list for an app that does not read apps_url
# 2026-12-10, lowered, no approval needed: cmd 1,847 -> 1,833, 1,832 used: energieKurz back inline, /napi/jetzt says no energy
# 2026-12-11, caps lifted for the owner's wish of 2026-12-11 (the app's badge said 3 things wait, „aber wo und welche … finde ich nirgends … Ein Frontend muss immer konsistent sein!“; the request counts as his yes, as the raises before): cmd 1,833 -> 1,850, 1,849 used, the minimum: wartenOf, the route /wartet, the Aufträge tile's „wartet auf dich“ from the one count
# 2026-12-11, caps lifted for the owner's wish of 2026-12-11 („Schau dir alle anderen Aufgaben an. Was fehlt dir, um das meiste selbst zu lösen?“: a setup counts as done once its service saw a device of the person's; the request counts as his yes, as the raises before): cmd 1,850 -> 1,867, 1,866 used, the minimum: geraeteGesehen (Jellyfin's and Audiobookshelf's checks) and the start's rewrite of „erkannt“ to „gesehen“
# 2026-12-11, caps lifted for the owner's yes of 2026-12-11 („Homes darf sehen, ob deine Fotos-, Tresor- und Signal-Apps angemeldet sind, und hakt dann selbst ab.“; his yes to the feature counts for the raise, as before): cmd 1,867 -> 1,873, 1,872 used, the minimum: geraeteGesehen asks Laib's checks of Immich, Vaultwarden and the Bote
# 2026-12-14, caps lifted for the owner's order of 2026-12-14 (laib#1561 „Werkstatt: log Claude in again from the phone“, laib Ablauf L-173; the request counts as his yes, as the raises before): cmd 1,873 -> 1,874, 1,873 used, the minimum: the door's client and the route wired
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16, the devices on the Hauskarte („jedes Gerät einmal auf die Karte ziehen, danach live“; the request counts as his yes, as the raises before): cmd 1,874 -> 1,876, 1,875 used: the places' store wired in
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („WLAN-Abdeckung als Ebene auf der Hauskarte: ja“; the request counts as his yes, as the raises before): cmd 1,876 -> 1,877, 1,876 used: bumper-wlan's client wired in
budget cmd 1877 cmd/homes             # homes' wiring: 1,018 with the demo then
# 2026-11-04, the caps moved with the packages, none raised (sum 24,134 as before): abs and
# musicbrainz (1,227 lines, 1,289 of cap) from household to connectors once merken's fetcher
# was internal/abruf (235 lines of merken, 247 of cap, to shared) and jellyfin.Plain
# internal/namen (11 lines, 12 of cap, to shared)
# 2026-11-05, owner 2026-11-05: writable Homes-Konto (13,171 -> 13,467): the logic of that napi raise
# lives in caldav (schreiben.go: find by UID, write over If-Match keeping what the phone does not show,
# delete, put back; the feed of whole series with their ETags), so this part of the budget moved with it
# 2026-11-05, owner 2026-11-05 yes: Immich for the contacts (13,466 -> 13,688):
# internal/immich, the people and their faces with the owner's key, and its fake (immichfake); caldav takes a
# picture the phone sends (sentOnly)
# 2026-11-06, owner approved 2026-11-06: Box → Auslastung (13,670 -> 13,714): laib.Auslastung,
# the shape of laib auslastung's JSON and its call (laib#1076)
# 2026-11-06, owner approved 2026-11-06: Dokumente-Suche (13,714 -> 14,098): paperless.Finde and Ordnung
# (suche.go: Bereiche, types, Person; the number fields by custom_field_query, sender, text, merged and kept a
# minute; Vertraege shares its reading, -64), and paperlessfake's custom_field_query (AND/OR/NOT, icontains, gt,
# exists), text, a sender's name, document counts and a select's options (+95)
# 2026-11-06, owner approved 2026-11-06: Kontakte → Immich, every contact a person in Immich (14,098 -> 14,288): internal/immich
# searches people by name (faceless and hidden too), makes one, sets its name and birthday, says whose
# key it is and which permission it lacks (107 -> 190); immichfake answers all of it, keeping a faceless
# person out of its list as Immich does, with the key's permissions (99 -> 206)
# 2026-11-06, owner approved 2026-11-06: Dieselbe Person: Immich merges (14,288 -> 14,434):
# immich.Zusammenfuehren (POST /api/people/merge), Naechste (closestPersonId), Fotos (statistics), Rechte (api-keys/me), and immichfake's
# 2026-11-06, owner approved 2026-11-06: Kontaktfotos: contacts' pictures (14,434 -> 14,575):
# immich.Hochladen (archived), Funde (GET /api/faces), Entfernen (DELETE /api/assets), multipart and 204; immichfake's
# 2026-11-07, owner approved 2026-11-07: Befunde in der Box-Übersicht (14,575 -> 14,579): laib.Befunde,
# the last diag run's time and findings, in place of laib.Diag
# 2026-11-07, owner approved 2026-11-07: Dieselbe Person – Kontext und Aufgabe (14,579 -> 14,642): immich.Umfeld (POST
# /api/search/metadata with personIds, exif and people) and immichfake's search over a library
# 2026-11-07, owner approved 2026-11-07: Kontakt prüfen lassen (14,642 -> 15,006): a card's taken fields
# written line by line over the version read (caldav/korrektur.go), N, ORG, TITLE and the numbers' kinds read
# 2026-11-08, owner approved 2026-11-08: Kontakt-Formular v2 (15,006 -> 15,120): caldav reads an e-mail's kind and
# the main number and address (PREF=1, 3.0 TYPE=PREF) and writes them as the card's version does, the contact's photo and the note
# 2026-11-09, owner approved 2026-11-09: Firmenkontakte aufräumen (15,120 -> 15,138): a card's PRODID says whether it is
# still as Homes wrote it, and a card removed over the ETag read (carddav.go AsWritten, RemoveCard)
# 2026-11-09, owner approved 2026-11-09: Wer steht wem nahe (connectors 15,140 -> 15,220; 15,202 used): immich.Aufnahmen,
# the photos with their people page by page, and its fake
# 2026-11-10, owner approved 2026-11-09: Beziehungen änderbar, aufs Handy, in Deine Aufgaben und im Kontaktformular (homes#330) (15,220 -> 15,240): the relation in the phone-correction payload
# 2026-11-11, owner approved 2026-11-11: Dieselbe Person – drei Gesichter je Seite (connectors 15,240 -> 15,290; 15,281 used): immich.Vorschau
# (a photo's preview, asset.view), the face's box in Funde, and immichfake's library faces and previews
# 2026-11-11, owner decided 2026-11-11 (the needed raise OK'd): Kontaktfotos helfen Immich (connectors 15,290 -> 15,425; 15,420 used):
# immich.Album and InsAlbum (album.create, album.read, albumAsset.create), Homes' uploads left out of Umfeld and Aufnahmen
# (originalFileName), and immichfake's albums and its search finding the uploads as Immich finds archived photos (homes#352)
# 2026-11-11, owner decided 2026-11-11 (ADR 0002): the net into the archive (connectors 15,425 -> 15,373, ratcheted down by the
# 52 lines removed: immich.Aufnahmen, the photo read only the net used)
# 2026-11-11, owner asked 2026-11-11 („Viele Kontakte haben mehrfach die gleiche Nummer“): one line per number
# (connectors 15,373 -> 15,500; 15,496 used): caldav/doppelt.go, a number compared with its country code (0171 … = +49 171 …),
# the phone's mirror stored with each number once, a correction that never writes one twice, and the counts and
# writes of `homes nummern-bereinigen`
# 2026-11-11, owner OK'd the needed raise 2026-11-11: Energie – what the chosen hour used (connectors 15,500 -> 15,610; 15,597 used): ha.EnergyPrefs (energy/get_prefs:
# the battery's counters and the devices), one command on its own connection, and hafake's energy dashboard
# 2026-11-12, owner's wish 2026-11-12, the needed raise OK'd with it: Standard-Lautsprecher per room (connectors 15,610 -> 15,777;
# 15,776 used, the minimum): ha.SetStandard (HA's label registry, the entity's labels and area), the labels and area ids in the
# registry, and hafake's label registry and entity get/update
# 2026-11-14, owner's request 2026-11-14 (the printer, its address; connectors 15,777 -> 15,830; 15,824 used): the device
# registry's configuration_url (Registry.ConfigURLs), the entity's config entry (Registry.Entries) and its host from
# HA's diagnostics (ha.EntryHost), hafake's diagnostics
# 2026-11-14, owner's request 2026-11-14 („Kein Mensch“ on „Wer ist das?“: a toy's face asked as a person; connectors 15,830 -> 15,850;
# 15,847 used, to be OK'd in the PR): immich.Verstecken (PUT isHidden), immichfake taking isHidden and a field left out
# 2026-11-15, owner's request homes#375 (ADR 0003 §3, connectors 15,850 -> 16,230; 16,224 used, the minimum, to be OK'd in the PR):
# internal/plugin, the contract's client: HOMES_PLUGIN_* as Laib renders them, the answer checked against contract 1, what Homes keeps
# of each plugin per person (plugins.json), the background ask
# 2026-11-26, owner approved 2026-11-26 (ADR 0004; connectors 16,230 -> 16,363; 16,362 used, the minimum): ha.Fire, ha.Tags, ha.CreateTag, ha.UpdateTag, ha.DeleteTag (tags.go) and the fake's events and tag registry
# 2026-11-26, owner approved 2026-11-26, ADR 0004 §5 §8 (connectors 16,363 -> 16,532; 16,531 used, the minimum): ha.Automations, AutomationConfig,
# SetAutomationConfig (automationen.go), the registry's unique_ids; the fakes: hafake's automation config API, laibfake's tell and scan
# 2026-11-26, owner approved 2026-11-26, ADR 0004 §7 (connectors 16,532 -> 16,759; 16,758 used, the minimum): ha.RegisterMobileApp, MobileWebhook,
# MobileAppEntries, DeleteConfigEntry (mobile.go); hafake's registrations, webhooks and config entry delete
# 2026-11-27, owner approved 2026-11-27 („Alles OK. Go ahead“), ADR 0004 §9 (connectors 16,759 -> 16,973; 16,972 used, the minimum): ha.Laeufe, ha.Spur (traces.go), ha.MobileAppDevices;
# hafake's trace/list, trace/get and runs on a scanned tag
# 2026-11-27, owner's request 2026-11-27 („Deinem Zuhause geht es gut.“), owner approved 2026-11-27 „Bitte umsetzen“ (connectors 16,973 -> 16,979; 16,978 used, the minimum): laib.Gut, one rule for the page and the app
# 2026-11-28, field failure 2026-11-28 (HA took the phone's registration without os_version and failed to set it up; a touched tag
# was lost), owner approved 2026-11-28 „Ja zu allen“ (connectors 16,979 -> 17,051; 17,050 used, the minimum): ha.Registrierung's os_version, ha.MobileAppBroken; the fake's failed setup
# 2026-11-28, owner's request 2026-11-28 (öffentliche Kontaktseiten absichern, Dubletten beim Prüfen), owner approved 2026-11-28 „Mach das bitte“ (connectors 17,051 -> 17,054; 17,053 used, the minimum): a fix: caldav.Fold, so teilen's .vcf folds its lines
# 2026-11-28, clean-up (owner 2026-11-28: „schau auch mal, ob wir nicht mal wieder Code aufräumen können“), lowered, no approval needed (connectors 17,054 -> 17,047; 17,046 used, the minimum): discogs' digits and caldav.TelSchluessel's as namen.Ziffern
# 2026-11-28, owner 2026-11-28: „Alles alte kann weg. Keine Rückwärtskompatibilität notwendig.“, lowered, no approval needed (connectors 17,047 -> 16,967; 16,966 used, the minimum): ha.Camera, the fake's camera, laib.Restart, caldav.LegacyAccountPath; caldav.Telefon (from haushalt.International and TelSchluessel) and ProdIDErsetzen (the migration's, +20)
# 2026-11-28, owner 2026-11-28: „Ein leeres Widget kann weg.“ (homes-android#306), lowered, no approval needed (connectors 16,967 -> 16,894; 16,893 used, the minimum): caldav.CompleteTodo, the widget's one row action, and its errors
# 2026-11-29, owner 2026-11-29 (Aufgaben zurückstellen), owner approved 2026-11-29 „Ja und ja“ (connectors 16,894 -> 16,938; 16,937 used, the minimum): laibfake's
# laib_aufgabe list per viewer and zurueckstellen (for the tests and the demo), laib.Aufgabe's weg laib (laib#1236)
# 2026-11-29, owner 2026-11-29 (Spitznamen und Gamer-Tags), owner approved 2026-11-29 „Größe passt“ (connectors 16,938 -> 17,126; 17,125 used, the minimum): caldav/profil.go: NICKNAME as a list (every line, unescaped commas), gamer tags as X-SOCIALPROFILE (IMPP read too), their corrections (korrigiertListe now also CATEGORIES')
# 2026-11-29, owner 2026-11-29 (Kennengelernt über/bei, Zusatz), owner approved 2026-11-29 „Größe passt“ (connectors 17,126 -> 17,194; 17,193 used, the minimum): caldav/kennen.go: Über read from RELATED x-referred-by, Android's X-ANDROID-CUSTOM and Apple's X-ABRELATEDNAMES; N's suffix
# 2026-11-29, owner 2026-11-29 (Beziehungen v3), owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (connectors 17,194 -> 17,200; 17,199 used, the minimum): caldav: RELATED's X-HOMES-LABEL, the German word beside the TYPE (decision 11)
# 2026-11-29, owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (connectors 17,200 -> 17,255; 17,254 used, the minimum): caldav: privat-familie reserved (a private calendar „Familie“ goes elsewhere), DeleteCalendar refuses an address book (IstKalender by its home), WriteCard with its ETag
# 2026-11-29, owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (connectors 17,255 -> 17,598; 17,597 used, the minimum): plugin/v2.go, contract 2: /homes/v2 first, v1 on 404, the signed report kept with its proof (the newest and the last made while open), the counts she saw, the live suggestions never kept, her decisions back signed, a nein kept as its opaque id and sent again
# 2026-11-30, field bug 2026-11-30 (Passt übernahm scheinbar nichts), owner approved 2026-11-30 „Passt“ (connectors 17,598 -> 17,673; 17,672 used, the minimum): caldav: CorrectInBook (a card of a book, all or none, ErrAbweichend; CorrectShared shares its loop), N's suffix and the Über (korrigiertUeber) as corrections
# 2026-11-30, field bug 2026-11-30 (Namen halb übernommen), owner approved 2026-11-30 „Ja“ (connectors 17,673 -> 17,759; 17,758 used, the minimum): caldav: a whole name as one correction (N, Namensteile, korrigiertGanzerName: all parts or none, NFC-compared), N's additional names part of the first name
# 2026-11-30, owner 2026-11-30 (Namen: ein Modell für alle Stationen), owner approved 2026-12-01 „Ja“ (connectors 17,759 -> 17,897; 17,896 used, the minimum): caldav/name.go: a contact's name 1:1 (Contact.Teile: N's five parts unfolded, FN, X-PHONETIC-*, X-HOMES-NAMENSZEILE), a correction of N 1:1 (korrigiertTeile, AnzeigeVon), one card the phone sent into the mirror as the backup would (MirrorCard)
# 2026-11-30, owner 2026-11-30 (Namen: ein Modell für alle Stationen), lowered, no approval needed (connectors 17,897 -> 17,777; 17,776 used, the minimum): the folded name and the per-field name writers gone (GanzerName, Namensteile, N-GIVEN/N-FAMILY/N-SUFFIX, abweichend)
# 2026-12-04, laib ADR 0038 stage 1 piece D (owner 2026-12-04: the Aufträge in the Homes app, Homes thin), owner approved 2026-12-04 (all caps lifted for the ADR 0038 build, cleanup afterwards) (connectors 17,777 -> 18,016; 18,015 used, the minimum): laib/auftrag.go (Client.Auftrag, the door's refusal as AuftragFehler, a 40 MB answer for a 25 MB attachment);
# laibfake/auftrag.go, the board for the tests (cards, thread, attachments, refusals); ha/stt.go, the speech-to-text's settings and the WAV check moved from pages (pages -55) to serve the dictation too
# 2026-12-04, the access audit (laib#1368; owner 2026-12-04 yes to the fixes), owner approved 2026-12-04 („Ja darfst du für die ganze Aktion“) (connectors 18,016 -> 18,018; 18,017 used, the minimum): laib.Scan reads whose the waiting stack is (person, fuer), for scannen.go
# 2026-12-04, laib ADR 0038 §4 (owner 2026-12-04: „Baue die Verbindung um“), owner approved 2026-12-04 (all caps lifted for the ADR 0038 build, cleanup afterwards) (connectors 18,018 -> 18,783; 18,782 used, the minimum): internal/brett, the client of the Bote's door and Hermes' JSON to the app's contract, and brettfake, the door's nine routes on Hermes' own answers; laib's Client.Auftrag and laibfake's board gone
# 2026-12-05, laib ADR 0038 amendment 2026-12-05, owner approved the raises for this whole action 2026-12-04 („Ja darfst du für die ganze Aktion“) (connectors 18,783 -> 18,958; 18,957 used, the minimum): judge/modelle.go reads llama's catalogue (the proxy's /v1/models, no key), proxyfake serves laib-lease's own answer, brett's PATCH for a card's model and brettfake's check against llama's list
# 2026-12-05, laib ADR 0038 amendment 2026-12-05 „Besprechung als Normalfall“, owner approved the raises for this whole action 2026-12-04 („Ja darfst du für die ganze Aktion“) (connectors 18,958 -> 19,247; 19,246 used, the minimum): judge/besprechung.go (the household model's answer held to a schema, the pictures, the lease looked at, never taken), brett's brief, Los, Anhalten and the household model's line, brettfake's triage, brief and author, its Show a copy under the lock
# 2026-12-05, owner 2026-12-04 („Laib muss sicher und stabil sein“; yes to moving laib tell out, laib#1360), owner approved 2026-12-04 („Ja darfst du für die ganze Aktion“) (connectors 19,247 -> 19,414 on top of the Besprechung, the minimum): internal/notify, Homes' own client of bote-notify (person, length, control characters, every answer a German sentence), and notifyfake; laib.Client.Tell gone
# 2026-12-06, owner 2026-12-06 (Aufträge field test: Sprechen as clean as the app), owner approved 2026-12-06 („Ja darfst du für die ganze Aktion“) (connectors 19,414 -> 19,416; 19,415 used, the minimum): botefake.SetReply, the demo's /demo/bote for e2e/sprechen.spec.js
# 2026-12-06, owner 2026-12-06 („das darf aber nicht darin enden, dass ich jetzt 20 Minuten auf einen Zwischenstand warten muss“), owner approved 2026-12-06 („Ja darfst du für die ganze Aktion“) (connectors 19,416 -> 19,494; 19,493 used, the minimum): brett.Jetzt, a running card's live line from the open run's `stand` (laib Ablauf L-111), and brettfake.Arbeitet/Ende
# 2026-12-07, the Skills area (laib ADR 0039 §6, the owner's sketch of 2026-12-06), owner approved the raises for this whole action 2026-12-06 („Ja darfst du für die ganze Aktion“) (connectors 19,494 -> 19,679; 19,678 used, the minimum): laib.Skills (old and new fields, a trigger as one string), brett.Probe (the probe flag, without it on a door that refuses it), a skill card's body and its line read back, laibfake's skill list, brettfake's metadata
# 2026-12-07, caps lifted for „Mit der Box besprechen“ (laib#1429, the owner's approved feature): connectors 19,679 -> 19,815 (on top of the Skills area), 19,810 used: laib.InboxEintrag, brett.Besprechen and their fakes (the idempotency key)
# 2026-12-07, caps lifted for the owner's field report of 2026-12-07 („Schalte das Bürolicht aus.“ switched at once, the sheet then thought on for half a minute and showed „OK [Response transformed after streaming] Licht ausgeschaltet“; the owner asked for the fix): connectors 19,815 -> 19,980, 19,979 used, the minimum: ha.Verstehen (HA's own intents, conversation.home_assistant), bote's reading of a reply rewritten after streaming, hafake's conversation agent, botefake's Rewrite
# 2026-12-07, caps lifted for the owner's field report of 2026-12-07 on the Aufträge („Wie werde ich alte wieder los?“; the owner asked for the fix): connectors 19,980 -> 20,005, 20,004 used, the minimum: brett.Wegraeumen (the door's archive), Task.IdempotencyKey and Inbox (which entry a card talks through), brettfake's archive and key
# 2026-12-07, caps lifted for the same field report of 2026-12-07 19:31 (as napi): connectors 20,005 -> 20,027, 20,026 used, the minimum: brett.Board.Vor (the cards of a waiting card's lane ahead of it) and Karte.Vor
# 2026-12-07, caps lifted for the same field report (as napi): connectors 20,027 -> 20,039, 20,038 used, the minimum: judge's Besprechung with the devices, the chips (wahl) in its schema, and its instructions (du, plain words, „wie vorher“ as scene.create/scene.turn_on)
# 2026-12-07, caps lifted for the owner's report of 2026-12-07 23:40 (a research question through the app ran minutes and he saw only waiting: „Warum dauert das so lange … Aber auch eine gewisse Transparenz zum User hilft.“; he allowed the raises for it): connectors 20,039 -> 20,452, 20,451 used, the minimum: bote.Verlauf (schritte.go): Hermes' hermes.tool.progress, hermes.status and reasoning_content read into short German steps, counted, „Lädt das Sprachmodell“ from the lease; a tool call counts as the first sign of life; Zeitende; judge.Laedt; botefake's tool calls
# 2026-12-08, caps lifted for the same field bug of 2026-12-08 00:06 (as napi): connectors 20,452 -> 20,485, 20,484 used, the minimum: brett's card says a failed run once (a run's summary a comment already says is left out) and carries its sentence as `grund`
# 2026-12-09, caps lifted for the owner's wish of 2026-12-09 („Du hast mir nirgends in der App die Möglichkeit gelassen die Farbe anzupassen.“: Bambi stayed red; the request counts as his yes, as the raises before): connectors 20,485 -> 20,492, 20,491 used, the minimum: hafake keeps a white's color_temp_kelvin and a colour's rgb_color as HA does
# 2026-12-09, caps lifted for the owner's wish of 2026-12-09 (the model test's tasks „mit einem Modell besprechen und weiterentwickeln“, via the Auftragsbrett; the request counts as his yes, as in #478): connectors 20,492 -> 20,508, 20,507 used, the minimum: brett.NeuBesprechung, the card with his wish as its brief and first line
# 2026-12-11, caps lifted for the owner's wish of 2026-12-11 (the app's badge said 3 things wait, „aber wo und welche … finde ich nirgends … Ein Frontend muss immer konsistent sein!“; the request counts as his yes, as the raises before): connectors 20,508 -> 20,522, 20,521 used, the minimum: laib.Proposal's card and Titel, the entry's title on /wartet; Board.Offen takes the count
# 2026-12-11, caps lifted for the owner's wish of 2026-12-11 („Schau dir alle anderen Aufgaben an. Was fehlt dir, um das meiste selbst zu lösen?“: a setup counts as done once its service saw a device of the person's; the request counts as his yes, as the raises before): connectors 20,522 -> 20,579, 20,578 used, the minimum: abs.HatGeraet (a listening session from a phone) and its fake's sessions
# 2026-12-11, caps lifted for the owner's yes of 2026-12-11 („Homes darf sehen, ob deine Fotos-, Tresor- und Signal-Apps angemeldet sind, und hakt dann selbst ab.“; his yes to the feature counts for the raise, as before): connectors 20,579 -> 20,614, 20,613 used, the minimum: laib.Client.Gesehen, a service's „gesehen“ from its status
# 2026-12-11, caps lifted for the owner's wish of 2026-12-11 (a task can be rejected, laib Ablauf L-169; the request counts as his yes, as the raises before): connectors 20,614 -> 20,638, 20,637 used, the minimum: laib.Aufgabe's abgelehnt and Zu, AufgabeAblehnen, and its fake's ablehnen
# 2026-12-11, caps lifted for the owner's report of 2026-12-11 (the standing card „Wissen“ counted as waiting for him while it asked nothing; the request counts as his yes, as the raises before): connectors 20,638 -> 20,675, 20,674 used, the minimum: brett.Show.Steht (the standing card asks only while the Werkstatt's newest line has chips, laib#1558), its fake's Wissen and Schreibt
# 2026-12-14, caps lifted for the owner's order of 2026-12-14 (laib#1561 „Werkstatt: log Claude in again from the phone“, laib Ablauf L-173; the request counts as his yes, as the raises before): connectors 20,675 -> 20,773, 20,772 used, the minimum: werkstatt.Anmeldung, the client of the Werkstatt's door /anmeldung
# 2026-12-14, caps lifted for the same field report (laib#1564, as napi): connectors 20,773 -> 20,792, 20,791 used, the minimum: judge's Besprechung knows the house, the box and the Werkstatt, asks at most one round, never repeats itself, and answers los
# 2026-12-14, caps lifted for the same decision (laib#1567, as napi): connectors 20,792 -> 20,812, 20,811 used, the minimum: judge's Besprechung answers klar and heikel, held to the schema, and is told when he pushes
# 2026-12-15, caps lifted for the owner's wish of 2026-12-15 (the robot vacuum „Robert“ and the house's automations in Homes; the request counts as his yes, as the raises before): connectors 20,812 -> 21,065, 21,064 used, the minimum: ha.Verwandt (search/related) and ha.Bild (the map), the registry's translation keys, the fake's Deebot, image proxy and related search
# 2026-12-16, caps lifted for the owner's wishes of 2026-12-15 (Robert driven by hand, measured on the box: send_command move; „eine Hauskarte auf Hausebene“ with „nur diesen Raum saugen“; the request counts as his yes, as the raises before): connectors 21,065 -> 21,179, 21,178 used, the minimum: ha.Segmente, Raumzuordnung, SetzeRaumzuordnung (HA's vacuum segments and its area mapping), ErrNotSupported, the fake's segments and registry options
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („die Einstellungen, die HA anbietet: Saugkraft und so“; the request counts as his yes, as the raises before): connectors 21,179 -> 21,260, 21,259 used, the minimum: ha.Registry.Name with the registry's and the devices' names (the box's page said „homeassistant@bumper.local Robert“), the fake's Deebot named as on the box, with its settings, which the demo's fake applies
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16, the devices on the Hauskarte („jedes Gerät einmal auf die Karte ziehen, danach live“; the request counts as his yes, as the raises before): connectors 21,260 -> 21,263, 21,262 used: the fake's map drawn as a flat with rooms, for the demo's placing
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („zu den Hauskarten gehört natürlich auch die Etage“; the request counts as his yes, as the raises before): connectors 21,263 -> 21,325, 21,324 used, the minimum: HA's floor registry and each area's floor (ha.Registry.Floors, AreaFloors; an HA before floors has none), the fake's floors
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („WLAN-Abdeckung als Ebene auf der Hauskarte: ja“; the request counts as his yes, as the raises before): connectors 21,325 -> 21,505, 21,504 used, the minimum: internal/bumper, the client of the bumper service's bumper-wlan (the map's levels, not yet measured, its errors), and its fake with the demo's map
budget connectors 21505 $connectors   # one client per service, with its fake: 11,327, 12,543 with abs and musicbrainz
# 2026-11-04, internal/jsonfile (47 lines, 50 of cap) from household's cap to shared's: it
# replaces nine copies of a save, 62 of their lines in household
# 2026-11-05, owner 2026-11-05 yes: Immich for the contacts (9,583 -> 9,874):
# internal/gesichter, a contact matched to its Immich person, the faces fetched in the background, made
# 96 px and kept in HOMES_DATA, the suggestions and who was hidden from them
# 2026-11-06, owner approved 2026-11-06: Kontakte → Immich, every contact a person in Immich (9,874 -> 10,025): internal/gesichter
# matches the Haushalts-Kontakte and the key owner's Handy-Kontakte to Immich's people hourly, makes the
# missing ones, follows the ones it made, keeps the mapping, learns the owner's login (abgleich.go, 139);
# the suggestions and their hidden list go (gesichter.go 291 -> 303)
# 2026-11-06, owner approved 2026-11-06: Dieselbe Person: one name one person, „Dieselbe Person?“
# (10,025 -> 10,510): gesichter/dieselbe.go merges the persons of one name hourly and follows the mapping, asks Immich for the closest
# faces in the background, ranks the pairs, keeps „Nein“; gesichter.go keeps the key's permissions for the missing-permission line
# 2026-11-06, owner approved 2026-11-06: Kontaktfotos: „Ist das …?“ (10,510 -> 10,872):
# gesichter/kontaktbilder.go uploads the owner's contacts' pictures, follows what Immich made of each, asks, merges only on Ja
# 2026-11-07, owner approved 2026-11-07: Dieselbe Person – Kontext und Aufgabe (10,872 -> 11,088):
# a pair or question only with both faces kept as JPEGs and in a photo; gesichter/umfeld.go reads each shown
# person's places, years and companions at start and daily; Offen and einrichten.Fragen make the open
# questions one task; Öffnen and the icon per module in /napi/einrichtung
# 2026-11-07, owner approved 2026-11-07: Kontakt prüfen lassen (11,088 -> 12,059): kontaktantwort, the
# links' hashes and the answers, the comparison field by field and the checks (number, e-mail and its MX, birthday, name)
# 2026-11-08, owner approved 2026-11-08: Kontakt-Formular v2 (12,059 -> 12,516): kontaktantwort's form of each
# field (format.go), street and number and the PLZ by country, the PLZ↔Ort check against the open table shipped with Homes
# (adresse.go), the photo decoded and made again (foto.go), kinds, main ones, removals and the message (felder.go)
# 2026-11-08, owner approved 2026-11-08: the owner's answer wins over a background run that read before it (12,520 -> 12,560): gesichter
# 2026-11-09, owner approved 2026-11-09: the teaser on the apex host and Zugang anfragen (household 12,557 -> 12,741): internal/zugang,
# the requests kept with a salted hash of the address, the file as the throttle's memory (one per address an hour, twenty a day)
# 2026-11-09, owner approved 2026-11-09: Firmenkontakte aufräumen (12,756 -> 12,851): the Haushalt tools firmenkontakte and
# kontakt_entfernen for Dokumente's kontakte_aufraeumen.py (haushalt/firmenkontakte.go)
# 2026-11-09, owner approved 2026-11-09: handy_firmen, firm cards from the key owner's own phone contacts for kontakte_nachlesen
# (household 12,849 -> 12,898): the Haushalt tool handy_firmen (haushalt/firmenkontakte.go), the card shared with firmenkontakte
# 2026-11-09, owner approved 2026-11-09: Telefonnummern einheitlich (household 12,898 -> 13,019): haushalt.Telefon, a number in
# DIN 5008's international form with the German area codes' table, and the Haushalt tool telefon_vereinheitlichen (haushalt/telefon.go)
# 2026-11-09, owner approved 2026-11-09: Immich: no named pairs, Kontakt link, Wer ist das?, renames follow into household
# contacts (household 13,020 -> 13,200; 13,194 used): gesichter/wer.go, abgleich.go folgen, dieselbe.go and umfeld.go
# 2026-11-09, owner approved 2026-11-09: Immich names to the owner's phone (new contact, rename) (household 13,200 -> 13,330):
# gesichter/handy.go (Neuanlegen), folgen asking the phone, kontaktantwort.Store.Handy
# 2026-11-09, owner approved 2026-11-09: Wer steht wem nahe (household 13,330 -> 14,100; 14,036 used): internal/netz,
# the contact net from the key owner's photos and phone books
# 2026-11-09, owner approved 2026-11-09: Beziehungen klären (household 14,100 -> 14,420; 14,374 used): netz's
# suggestions, answers and their RELATED lines
# 2026-11-10, owner approved 2026-11-09: Beziehungen änderbar, aufs Handy, in Deine Aufgaben und im Kontaktformular (homes#330) (14,420 -> 14,620): changing and removing answers, relations to the phone, the task count
# 2026-11-11, owner approved 2026-11-11: Dieselbe Person – drei Gesichter je Seite (household 14,620 -> 14,760; 14,748 used):
# gesichter/ausschnitte.go cuts each pair's person's face from three photos in the daily run, and a face that says little is replaced
# 2026-11-11, owner asked 2026-11-11: Dieselbe Person – bei Nein gleich den richtigen Namen (household 14,760 -> 14,810; 14,807 used):
# gesichter.Dann, Benennen for a Nein's face, the named side's own name a merge after all (wer.go, dieselbe.go zusammen)
# 2026-11-11, owner decided 2026-11-11 (the needed raise OK'd): Kontaktfotos helfen Immich (household 14,810 -> 15,035; 15,029 used):
# gesichter/kontaktfotos.go puts each household photo up once by its hash, archived, into one album, replaces and deletes it, reads its
# face's person and suggests the name on „Wer ist das?“; counts leave Homes' uploads out (homes#352)
# 2026-11-11, owner decided 2026-11-11 (ADR 0002): the net into the archive (household 15,035 -> 14,635, ratcheted down by the
# 400 lines removed: internal/netz's ties from photos, their ranking, hiding and reasons; the relations stay)
# 2026-11-11, owner OK'd the needed raise 2026-11-11: Energie – what the chosen hour used (household 14,635 -> 14,700; 14,695 used): energie.Stunde, what the house used
# in an hour with the battery, and its three devices that used most
# 2026-11-12, owner's request homes#362: einrichten.Admins (who Authelia said is an admin, kept for the app, which has no groups) and
# the page's rows in /napi/einrichtung before and after the modules (household 14,700 -> 14,780; 14,776 used)
# 2026-11-14, owner's request 2026-11-14 („Wird auch der Status ‚druckt‘ dargestellt?“, „… gleich“; household 14,780 -> 15,035;
# 15,030 used, to be OK'd in the PR): internal/drucker, the printers read from HA's IPP sensors (moved from pages, -122 there),
# their state in words, IPP's state reasons in short German, one line for the app
# 2026-11-14, owner's request 2026-11-14 („Kein Mensch“ on „Wer ist das?“: a toy's face asked as a person; household 15,035 -> 15,095;
# 15,092 used, to be OK'd in the PR): gesichter.Ausblenden and Einblenden (Rückgängig), the hidden kept with their faces
# 2026-11-26, owner's go 2026-11-26 („Go. Passt alles“, the needed raise with it; ADR 0004 §4, household 15,095 -> 15,180; 15,179 used, the minimum):
# internal/tagaktion, which tag starts a scan (HOMES_DATA/tag-aktionen.json)
# 2026-11-26, owner approved 2026-11-26, ADR 0004 §5 §8 (household 15,180 -> 16,122; 16,121 used, the minimum): tagaktion's Dienst (the scanner's modes through
# HA's buttons or laib scan, the old names read as new), a tag's automations (found, linked, loosed back to exactly what was, new by the
# Bote) and the wishes waiting for an admin (told, tasked, first answer counts, dropped after 7 days); einrichten.AdminListe
# 2026-11-26, owner approved 2026-11-26, ADR 0004 §7 (household 16,122 -> 16,415; 16,414 used, the minimum): internal/telefon (a reporting phone registered
# with HA's mobile_app, its sensors, scan_tag, removed when unpaired, telefone.json), tagaktion.AusloesenMit, devices' Weg and Gibt
# 2026-11-27, owner approved 2026-11-27 („Alles OK. Go ahead“), ADR 0004 §9 (household 16,415 -> 16,756; 16,755 used, the minimum): tagaktion's ergebnis.go: the runs after a
# touch, waited for, a condition in words, each tag's last run, the traces kept 10 s; telefon.Person: a scan's HA device → its person
# 2026-11-27, owner's request 2026-11-27 (Rezepte: „werden die mir nicht mehr in der App angezeigt“), owner approved 2026-11-27 („Bau alles“) (household 16,756 -> 16,763; 16,762 used, the minimum): einrichten's rows after a module (Nach), anzahl
# 2026-11-27, owner approved the app's start screen 2026-11-27 („Bitte umsetzen“, homes-android#290), owner approved 2026-11-27 („Bau alles“) (household 16,763 -> 16,857; 16,856 used, the minimum): einrichten's bereiche, neu and dringend,
# tagaktion.Stand, drucker.Achtung
# 2026-11-28, field failure 2026-11-28 (HA took the phone's registration without os_version and failed to set it up; a touched tag
# was lost), owner approved 2026-11-28 „Ja zu allen“ (household 16,857 -> 16,885; 16,884 used, the minimum): telefon: a registration whose device HA did not set up counts as none; the failed entry removed first
# 2026-11-28, owner's request 2026-11-28 (Zugangsanfragen ablehnen), owner approved 2026-11-28 „Ja zu allen“ (household 16,885 -> 17,021; 17,020 used, the minimum):
# zugang's refused senders: Normal (an e-mail without +tag, gmail without dots; a phone its digits), Ablehnen, Abgelehnte, Zulassen, a refused sender's request only a throttle trace
# 2026-11-28, owner's request 2026-11-28 (Kontakte fragen auffindbar), owner approved 2026-11-28 „Ja zu allen“ (household 17,021 -> 17,176; 17,175 used, the minimum): kontaktantwort/fragen.go: Fehlt and FehltWorte, Mobil, Finden, Anlegen, Store.Link
# 2026-11-28, owner's request 2026-11-28 (Kontaktdaten eintragen lassen), owner approved 2026-11-28 „Passt“ (household 17,176 -> 17,373; 17,372 used, the minimum): kontaktantwort/neu.go: Store.Einladen (7 days, several open),
# Eingetragen, Treffer (number or e-mail), Ergaenzung/Ergaenzen, NeuAnlegen; Store.EntscheidenNeu, Frage.Neu and its Name, Pruefung.Neu
# 2026-11-28, owner's request 2026-11-28 (Kontakt austauschen), owner approved 2026-11-28 „Passt“ (household 17,373 -> 17,710; 17,709 used, the minimum): internal/teilen: the sessions in memory (30 minutes, 5 open,
# 20 an hour per person, the token's hash), what they release and wipe at the end, the released card as a vCard 3.0
# 2026-11-28, owner's request 2026-11-28 (öffentliche Kontaktseiten absichern, Dubletten beim Prüfen), owner approved 2026-11-28 „Mach das bitte“ (household 17,710 -> 17,818; 17,817 used, the minimum): fixes: teilen's released values without control and
# invisible characters, its token hash compared in constant time, the .vcf folded; kontaktantwort.Kandidaten (same mobile, number, e-mail,
# a similar name; ranked, five at most, with their reasons) instead of Treffer
# 2026-11-28, clean-up (owner 2026-11-28: „schau auch mal, ob wir nicht mal wieder Code aufräumen können“), lowered, no approval needed (household 17,818 -> 17,793; 17,792 used, the minimum): haushalt's, takeout's and zugang's digits as namen.Ziffern, haushalt.Day/DayTime/BirthdayText without wrappers, Freigabe.Satz, kontaktantwort.Mobil by mobilNummer
# 2026-11-28, owner 2026-11-28: „Alles alte kann weg. Keine Rückwärtskompatibilität notwendig.“, RAISED, owner approved 2026-11-28 („Obergrenze passt“) (household 17,793 -> 17,847; 17,846 used, the minimum): the migration's halves in their packages (usage.Umziehen, ansicht.Umschreiben, papierkorb.Umschreiben, tagaktion's rewrite on open, +88) against kontaktantwort's old-shape reads, haushalt.International and devices' old prefix (-35); falls under the old cap with the follow-up that drops the migration
# 2026-11-28, owner 2026-11-28: „Ein leeres Widget kann weg.“ (homes-android#306), lowered, no approval needed (household 17,847 -> 17,829; 17,828 used, the minimum): haushalt.ReminderDone
# 2026-11-28, owner feedback 2026-11-28 (Kontakt austauschen rund machen), owner approved 2026-11-28 „Ja“ (household 17,829 -> 17,875; 17,874 used, the minimum): kontaktantwort: Einladen for one's own Handy-Kontakte, Eigene, InsHandy, mitNamen
# 2026-11-28, owner 2026-11-28 (Ankunft per Signal, eine Karte), owner approved 2026-11-28 „Alles drei OK“ (household 17,875 -> 17,950; 17,949 used, the minimum): kontaktantwort.Ankunft and Initialen, the one arrival card's data for the app and the page (moved from napi, -52 there)
# 2026-11-29, owner field test 2026-11-29 (Daten erfragen leicht und ins eigene Adressbuch), owner approved 2026-11-29 „Beides ja“ (household 17,950 -> 17,993; 17,992 used, the minimum): kontaktantwort.Karte (the phone's contact, nothing written; Anlegen went), Vorgefuellt, Grundlage, ErsteMail
# 2026-11-29, field bug 2026-11-29 (übernommene Korrektur kam nicht aufs Telefon), owner approved 2026-11-29 „Mach das“ (household 17,993 -> 18,036; 18,035 used, the minimum): kontaktantwort.Store.Beobachten (decided, Homes' own for the phone, the phone's report: told after the save) and AmHandy (the contact page's state after a reload)
# 2026-11-29, owner 2026-11-29 (Spitznamen und Gamer-Tags), owner approved 2026-11-29 „Größe passt“ (household 18,036 -> 18,280; 18,279 used, the minimum): kontaktantwort/spitznamen.go: nicknames and profiles in Felder, compared as sets, their forms, the candidates by nickname; teilen.Karte's nicknames and tags with their limits and vCard lines
# 2026-11-29, owner 2026-11-29 (Kennengelernt über/bei, Zusatz), owner approved 2026-11-29 „Größe passt“ (household 18,280 -> 18,510; 18,509 used, the minimum): kontaktantwort/kennen.go: UeberVon, KenntUeber, Zusatzvorschlag, FuersTelefon, Aufraeumen (the patterns) and So lassen
# 2026-11-29, owner 2026-11-29 (Fürs Telefonbuch aus dem Archiv), approved „Passt alles“ (household 18,510 -> 18,741; 18,740 used, the minimum; ~200 approved, under the +250 limit set with it): uebernahme/telefonbuch.go: the archive's phone-book lines judged against the person's own cards (weg, ungueltig, geaendert, schon, wartet) and kept as FuersTelefon corrections, Rückgängig as the reverse line; the packet's check, the route guard and the nonces shared with /intern/uebernahme (echt, abgewiesen, einmal); kontaktantwort.Store.Gesandt
# 2026-11-29, owner 2026-11-29 (Archiv-Durchsicht: Sofort-Korrekturen), owner approved 2026-11-29 „Ja“ (household 18,741 -> 18,744; 18,743 used, the minimum): netz: Ex-Partner/in written as RELATED;TYPE=x-ex-partner, not acquaintance; the types read back as their kinds (x-ex-partner, sweetheart, domestic partner)
# 2026-11-29, owner 2026-11-29 (Beziehungen v3), owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (household 18,744 -> 18,769; 18,768 used, the minimum; Homes' own relation answers and their writer went, -170): /intern/uebernahme version 3 (netz.Rolle: früher, Stief-, Halb-, Pate/Patin, the words; several roles per pair; the person's own words only to her phone), the correction's nachher_label
# 2026-11-29, owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (household 18,769 -> 19,529; 19,528 used, the minimum): internal/familie, her book „Familie“ (privat-familie, made on demand): its cards with X-HOMES-KARTE, X-HOMES-ICH, DEATHDATE and RELATED with kind and modifier; one person across the books, linked only on a unique mobile or e-mail with a fitting name, the rest asked; her decisions in familie/<person>.json
# 2026-11-29, owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (household 19,529 -> 20,291; 20,290 used, the minimum): familie: the tree from her book and the household's lines (sippe: ways, words, the chain „Partner/in von Thomas (Cousin/e) · angeheiratet“, ported from the archive), the sheet's writer by the where-rule (household cards, her book „Familie“ and her phone, her words only to her phone), Weiß ich nicht and Später per pair
# 2026-11-29, owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (household 20,291 -> 20,303; 20,302 used, the minimum): uebernahme.Telefonbuch.Nehmen, the phone-book writer for Homes' own page
# 2026-11-29, owner 2026-11-29 (ADR 0005: Archiv veröffentlicht, Homes übernimmt), approved (household 20,303 -> 20,461; 20,460 used, the minimum): familie/umzug.go, the archive's one-time move into her book „Familie“, idempotent (hand persons by a UID from the archive's id, relations stated once, „verstorben“ as DEATHDATE); uebernahme: the target familie with its persons, the decisions' lock shared by every Familie
# 2026-11-30, field bug 2026-11-30 (Passt übernahm scheinbar nichts), owner approved 2026-11-30 „Passt“ (household 20,461 -> 20,517; 20,516 used, the minimum): kontaktantwort/spiegel.go: what the phone wrote into the mirror card, a relation with its vCard TYPE
# 2026-11-30, field bug 2026-11-30 (Aufräumen: Anpassen statt nur Passt), owner approved 2026-11-30 „Ja“ (household 20,517 -> 20,602; 20,601 used, the minimum): kontaktantwort/kennen.go, a remark after a name suggested as a note (Bemerkung), a suggestion's groups as all of them after (Anpassen) and its change, „So lassen“ undone (Oeffnen); haushalt/gruppen.go, a phone's own groups („My Contacts“) never shown (Systemgruppe)
# 2026-11-30, owner 2026-11-30 (Gruppen umbenennen, zusammenlegen, aufteilen), owner approved 2026-11-30 „Ja“ (household 20,602 -> 20,814; 20,813 used, the minimum): kontaktantwort/gruppen.go, the groups by size and their members, one change per card for a rename, merge, split, delete (Umgruppieren), the merge's counts (Zusammen), what waits applied (MitWartenden), one Auftrag for all cards of an action and its answers (Auftrag, ImAuftrag), what is still to do of those the phone could not write (Nochmal)
# 2026-11-30, field bug 2026-11-30 (Namen halb übernommen), owner approved 2026-11-30 „Ja“ (household 20,814 -> 21,031; 21,030 used, the minimum): kontaktantwort/name.go: GanzerName, the per-field changes merged into one (Namensaenderung), NameFuersTelefon, NameKaputt and NameVorschlag; Korrekturen and VomHandy by whole name
# 2026-11-30, Schutz 2026-11-30 (keine Namen ans Telefon bis zum Umbau), owner approved „Ja, alle“ (household 21,031 -> 21,193; 21,192 used, the minimum): kontaktantwort/sperre.go: NamenAnsTelefon, Angehalten, Gehalten, Ziel, NameGehalten, NamenPause; the store keeps no name for the phone and serves none held; Felder.Anzeige; the Telefonbuch's Zusatz not kept
# 2026-11-30, owner 2026-11-30 (Namen: ein Modell für alle Stationen), owner approved 2026-12-01 „Ja“ (household 21,193 -> 21,201; 21,200 used, the minimum): kontaktantwort: Aenderung.VorherTeile/NachherTeile/AmHandyTeile, VomHandyMit (the phone's row), Spiegeln with the phone's card (into the mirror as it is)
# 2026-11-30, owner 2026-11-30 (Namen: ein Modell für alle Stationen), owner approved 2026-12-01 „Ja“ (household 21,201 -> 21,295; 21,294 used, the minimum): kontaktantwort: the guest's name as one change 1:1 (teileAenderung, NameFeld, Felder.Teile/Weitere/Praefix, TeileVon); the old reading kept where Namen aufräumen, Name reparieren and a new person's merge still need it until PR 7/8 (Gefaltet, FelderGefaltet, GanzVon, MitGanzem)
# 2026-11-30, owner 2026-11-30 (Namen: ein Modell für alle Stationen), owner approved 2026-12-01 „Ja“ (household 21,295 -> 21,376; 21,375 used, the minimum): kontaktantwort/konflikt.go: a name the phone did not write, and one in the form before the redesign, back to its owner (Konflikt, KonfliktNamen, Konflikte, NameNochmal, NameLassen, AltesFormat held, ZusatzAenderung); Namen aufräumen, Immich and Kennengelernt's Zusatz as a name 1:1; NameFuersTelefon, NameKaputt, NameVorschlag gone
# 2026-11-30, owner 2026-11-30 (Namen: ein Modell für alle Stationen), lowered, no approval needed (household 21,376 -> 21,327; 21,326 used, the minimum): the folded name and the per-field name writers gone (GanzerName, Namensteile, N-GIVEN/N-FAMILY/N-SUFFIX, abweichend)
# 2026-12-01, owner 2026-12-01 (frisch vor dem Schreiben, Sperre aufheben), owner approved 2026-12-01 „Ja“ (household 21,327 -> 21,666; 21,665 used, the minimum): kontaktantwort/frisch.go: Store.Frisch and Passt (each change checked against the phone's card before it writes), the pages' asks for a card and the mirror's freshness (Rufen, KarteHolen, Gespiegelt, KarteLive), Frage.Alt; konflikt.go: a value's conflict (WertNochmal, WertLassen), a name held in the pause back to its owner
# 2026-12-03, owner 2026-12-03 (Telefon misst für die Werkstatt), owner approved 2026-12-03 „Ja“ (household 21,666 -> 22,197; 22,196 used, the minimum): internal/messen: the queue (messungen.json, 0600, 200 newest, 30 days), the kinds and target rules of ADR 0006 §2–§3 (Pruefe, IstLan), the sentence per request, first phone takes it, 30 per 10 minutes, expiry, the long poll; /intern/messen for laib-haushalt
# 2026-12-04, the access audit (laib#1368; owner 2026-12-04 yes to the fixes), owner approved 2026-12-04 („Ja darfst du für die ganze Aktion“) (household 22,197 -> 22,208; 22,207 used, the minimum): zugang.Pruefen drops control and invisible characters (lesbar), so what the public teaser's request sends to Signal over laib tell is what was typed
# 2026-12-05, owner 2026-12-04 („Laib muss sicher und stabil sein“; yes to moving laib tell out, laib#1360), owner approved 2026-12-04 („Ja darfst du für die ganze Aktion“) (household 22,208 -> 22,210; 22,209 used, the minimum): tagaktion.Dienst.Notify and its import, a wish told through bote-notify
# 2026-12-06, the device words from the server, owner approved 2026-12-06 („alle parallel“; „Ja darfst du für die ganze Aktion“) (household 22,210 -> 22,403; 22,402 used, the minimum):
# internal/geraetewort, one table of every kind's state words for the pages and /napi (Räume's roomDetail and napi's achtung moved there)
# 2026-12-06, owner 2026-12-06 („Die Webseite sollte genau so clean werden.“), lowered, no approval needed (household 22,403 -> 22,396; 22,395 used, the minimum): geraetewort takes the app's calm words, a player's line without its title
# 2026-12-07, the Skills area (laib ADR 0039 §6, the owner's sketch of 2026-12-06), owner approved the raises for this whole action 2026-12-06 („Ja darfst du für die ganze Aktion“) (household 22,396 -> 22,453; 22,452 used, the minimum): energie.HeuteMerker: a counter's today kept five minutes for the Energie tile, read within 2 s
# 2026-12-11, caps lifted for the owner's wish of 2026-12-11 (the app's badge said 3 things wait, „aber wo und welche … finde ich nirgends … Ein Frontend muss immer konsistent sein!“; the request counts as his yes, as the raises before): household 22,453 -> 22,745, 22,744 used, the minimum: internal/warten: the one count of what waits for a person (the Inbox, the board's questions, failures and reviews, Homes' requests), its parts and items
# 2026-12-11, caps lifted for the owner's wish of 2026-12-11 („Schau dir alle anderen Aufgaben an. Was fehlt dir, um das meiste selbst zu lösen?“: a setup counts as done once its service saw a device of the person's; the request counts as his yes, as the raises before): household 22,745 -> 22,775, 22,774 used, the minimum: einrichten.Gesehen and Haken.Umbenennen, the one-time rewrite of a stored word
# 2026-12-11, caps lifted for the owner's report of 2026-12-11 (the standing card „Wissen“ counted as waiting for him while it asked nothing; the request counts as his yes, as the raises before): household 22,775 -> 22,778, 22,777 used, the minimum: warten leaves the standing card out while it asks nothing
# 2026-12-15, caps lifted for the owner's wish of 2026-12-15 (the robot vacuum „Robert“ and the house's automations in Homes; the request counts as his yes, as the raises before): household 22,778 -> 23,252, 23,251 used, the minimum: internal/sauger (the device's entities by translation key, its words), internal/automationen (which use a thing, their rooms), the vacuum's words, the switches' vacuum and automation services, Wartet's care parts
# 2026-12-16, caps lifted for the owner's wishes of 2026-12-15 (Robert driven by hand, measured on the box: send_command move; „eine Hauskarte auf Hausebene“ with „nur diesen Raum saugen“; the request counts as his yes, as the raises before): household 23,252 -> 23,403, 23,402 used, the minimum: sauger's rooms (KannRaeume, Raeume, ZuordnungLesen, ZuordnungSetzen), schalter's joystick and clean_area with exactly their data
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („die Einstellungen, die HA anbietet: Saugkraft und so“; the request counts as his yes, as the raises before): household 23,403 -> 23,559, 23,558 used, the minimum: package einstellungen (any device's selects, switches, numbers, a vacuum's suction power), schalter's settingData
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16, the devices on the Hauskarte („jedes Gerät einmal auf die Karte ziehen, danach live“; the request counts as his yes, as the raises before): household 23,559 -> 23,698, 23,697 used, the minimum: package plaetze (where each device sits on which map, in Homes' data)
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („Karte löschen“ for Robert; the request counts as his yes, as the raises before): household 23,698 -> 23,753, 23,752 used, the minimum: schalter.KarteLoeschen (send_command setCachedMapInfo del with exactly the map's id, outside Do so the widgets' API can never send it), plaetze' Leeren, sauger's active map and KartenID
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 (Robert's tile: „Die Karte hier sollte Knöpfe haben damit man sieht was man auslöst.“, „wenn er saugt ist er aktiv also farblich gehighlighted“; the request counts as his yes, as the raises before): household 23,753 -> 23,769, 23,768 used, the minimum: sauger.Knoepfe, the tile's buttons by its state, one rule for the page and the app
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („wie sage ich dem System, dass die Filter und Bürsten und co gewechselt sind?“: HA shows no reset button for Robert, a T9 AIVI deebot-client has no profile of; the request counts as his yes, as the raises before): household 23,769 -> 23,816, 23,815 used, the minimum: sauger knows each care part's type for resetLifeSpan and its question (by translation key, else the end of its entity id), schalter.Gewechselt and its allow-list of exactly four types
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („zu den Hauskarten gehört natürlich auch die Etage“; the request counts as his yes, as the raises before): household 23,816 -> 23,912, 23,911 used, the minimum: plaetze' floor of a place, etagen.json (which floor each of a robot's maps is on)
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 (a printer whose sensors are unavailable „schläft“, calm, for up to a day, then „nicht erreichbar seit …“ as before; the request counts as his yes, as the raises before): household 23,912 -> 23,941, 23,940 used, the minimum: drucker.Schlafzeit and Schlaeft, Word and Text in the reader's language
# 2026-12-16, caps lifted for the owner's wish of 2026-12-16 („In der App gibt es keine Karte? Also für Robert“; the request counts as his yes, as the raises before): household 23,941 -> 23,960, 23,959 used, the minimum: sauger.KarteSenden, the one writer of a vacuum's map for the page and /napi (SVG or PNG only, sandboxed, nosniff); pages and napi shrink by 4
budget household 23960 $household   # the household's own logic: 10,638, 9,176 without them and the fetcher
# 2026-11-04, homes ADR 0001 step H1 (owner: „ganz durchziehen“): internal/modul, what an area
# says about itself and the list Homes builds from them, 1,472 with it; plus 5 %
# 2026-11-04, step H8 (§10): the traces and wishes in internal/modul, and internal/texte, the one
# table of the new family words (owner: Homes becomes multilingual), 1,709; plus 5 %
# 2026-11-04, the owner: „Texte aus Übersetzungen sind kein Code. Also raus aus der Grenze.“ The
# text catalog (internal/texte/katalog.go: the family's words by id, and later each language's
# table, de/en/es/fr) is words, not code, and multiplies with every language: not counted. The
# package stays shared for the import rules; its logic (texte.go: T, In, Titel) is counted here
# 2026-11-14, owner's request 2026-11-14 („wird angezeigt, ob ein Ping auf die Adresse funktioniert“; shared 1,795 -> 1,920;
# 1,914 used): internal/erreichbar, a ping over an unprivileged ICMP socket, else a TCP connect to 631 or 80, within 2 s, a
# name that does not resolve said apart; cards.Row.Warn, a detail drawn as a warning; cards.Action's Path and Laeuft
# 2026-11-18, owner's decision 2026-11-18 (Homes in the client's language: „ja, baue es so“; shared 1,920 -> 1,960; 1,959 used): texte.Sprache, Von and Waehle,
# Accept-Language read by its weights (RFC 9110), and In finding the translations
# 2026-11-28, owner's request 2026-11-28 (öffentliche Kontaktseiten absichern, Dubletten beim Prüfen), owner approved 2026-11-28 „Mach das bitte“ (shared 1,960 -> 1,980; 1,979 used, the minimum): a fix: namen.Sichtbar, what shows nothing (bidi, zero-width, C1) dropped
# 2026-11-28, clean-up (owner 2026-11-28: „schau auch mal, ob wir nicht mal wieder Code aufräumen können“), lowered, no approval needed (shared 1,980 -> 1,977; 1,976 used, the minimum): namen.Ziffern (+4), texte.In without the one-language table sprachen, texte's package comment
# 2026-11-28, owner 2026-11-28: „Alles alte kann weg. Keine Rückwärtskompatibilität notwendig.“, lowered, no approval needed (shared 1,977 -> 1,960; 1,959 used, the minimum): cards.Card.MarshalJSON, app.LegacyTokenPrefix
# 2026-11-30, field bug 2026-11-30 (Namen halb übernommen), owner approved 2026-11-30 „Ja“ (shared 1,960 -> 2,027; 2,026 used, the minimum): namen/nfc.go: NFC for the Latin letters of names and Form (the standard library has no normalizer; Homes takes no dependency)
# 2026-11-30, owner 2026-11-30 (Namen: ein Modell für alle Stationen), owner approved 2026-12-01 „Ja“ (shared 2,027 -> 2,142; 2,141 used, the minimum): namen/name.go: Name, one name as Android's StructuredName row keeps it (Teile, NurAnzeige, Text, Gleich, Unpaarig)
# 2026-12-06, owner 2026-12-06 („alle parallel“: the list of areas defined once, sent via /napi), owner approved the raises for this whole action 2026-12-04 („Ja darfst du für die ganze Aktion“) (shared 2,142 -> 2,261; 2,260 used, the minimum): modul/bereich.go: Katalog, every area with its id, word, picture, module, place on the web, who sees it, the app key it stands for and whether the app shows it; Bereiche for /napi/kann, Rang, Oeffnen
# 2026-12-06, owner 2026-12-06 (the shared Start, „wie in der App“), owner approved the raises for this whole action 2026-12-04 („Ja darfst du für die ganze Aktion“) (shared 2,261 -> 2,269; 2,268 used, the minimum): modul.Start, the one order of Start's sections, and the Sprechen tile in Katalog; Ort is Kachel or nowhere
# 2026-12-06, the owner's field test of the Aufträge 2026-12-06 (the Sprechen tile in the app), owner approved the raises for this whole action („Ja darfst du für die ganze Aktion“) (shared 2,269 -> 2,286; 2,285 used, the minimum): assistent.Stumm, Langsam, Abgebrochen, what Homes says when the assistant does not answer, for the web's field and the app's tile alike
# 2026-12-07, caps lifted for the owner's report of 2026-12-07 23:40 (a research question through the app ran minutes and he saw only waiting: „Warum dauert das so lange … Aber auch eine gewisse Transparenz zum User hilft.“; he allowed the raises for it): shared 2,286 -> 2,314, 2,313 used, the minimum: assistent.Lang, Nachgereicht, ZuLange: what the sheet says on a long turn, the message with an answer the person left, and a turn that worked past the whole wait
# 2026-12-09, caps lifted for the owner's wish of 2026-12-09 (apps.<domain>/ lists the household's apps „damit niemand Links merken muss“, and the app points to it; the request counts as his yes, as in laib's same raise): shared 2,314 -> 2,316, 2,315 used, the minimum: the area „apps“ in modul.Katalog and Kann.AppsURL
# 2026-12-09, caps lifted for the owner's wish of 2026-12-09 („Du hast mir nirgends in der App die Möglichkeit gelassen die Farbe anzupassen.“: Bambi stayed red; the request counts as his yes, as the raises before): shared 2,316 -> 2,342, 2,341 used, the minimum: cards.Farbe and the sheet's row of colour chips, each a form with its farbe, aria-pressed on the one shown now
# 2026-12-10, caps lifted for the owner's wish of 2026-12-10 (a long press on Bambi opened its page, which showed no colour and no brightness, so colour „geht nicht“; the request counts as his yes, as the raises before): shared 2,342 -> 2,377, 2,376 used, the minimum: Slider.Direkt (the sheet's steps and chips laid out in place, its CSS), the steps and chips taken out of Sheet to be shared, Row.Direkt
# 2026-12-15, caps lifted for the owner's wish of 2026-12-15 (the robot vacuum „Robert“ and the house's automations in Homes; the request counts as his yes, as the raises before): shared 2,377 -> 2,378, 2,377 used, the minimum: vacuum in cards.Domains
budget shared 2378 $(echo "$shared" | sed 's#internal/texte ##') internal/texte/texte.go # the card, Markdown, the app's names: 1,019; abruf, namen: 1,287; jsonfile: 1,334

# every package in one area
for d in internal/*/; do
  d=${d%/}
  n=0
  for a in $connectors $shared $household internal/pages internal/napi; do [ "$a" = "$d" ] && n=$((n + 1)); done
  [ "$n" = 1 ] || { echo "$d is in $n areas, it belongs in exactly one (scripts/loc.sh)"; bad=1; }
done

# who imports whom
mod=github.com/mdopp/homes/
imports=$(go list -f '{{.ImportPath}} {{join .Imports " "}}' ./... | sed "s#$mod##g")
uses() { # uses <importer-regex> <imported-regex>: the lines that break the rule
  echo "$imports" | awk -v from="^($1)\$" -v to="^($2)\$" '$1 ~ from { for (i = 2; i <= NF; i++) if ($i ~ to) print $1 " imports " $i }'
}
re() { echo "$@" | sed 's/ *$//; s/ \{1,\}/|/g'; }
leaf=$(uses "($(re $shared))(/.*)?" '(internal|cmd)/.*')
[ -z "$leaf" ] || { echo "a shared package imports Homes:"; echo "$leaf"; bad=1; }
conn=$(uses "($(re $connectors))(/.*)?" '(internal|cmd)/.*' | grep -vE " imports ($(re $shared))\$" || true)
[ -z "$conn" ] || { echo "a connector imports more of Homes than shared packages:"; echo "$conn"; bad=1; }
surface=$(uses '.*' 'internal/(pages|napi)' | grep -vE '^cmd/|^internal/pages imports internal/napi$' || true)
[ -z "$surface" ] || { echo "only cmd imports pages, only cmd and pages import napi:"; echo "$surface"; bad=1; }
fakes=$(uses '.*' 'internal/.*fake' | grep -v '^cmd/homesdemo ' || true)
[ -z "$fakes" ] || { echo "a fake is for tests and cmd/homesdemo:"; echo "$fakes"; bad=1; }
exit $bad
