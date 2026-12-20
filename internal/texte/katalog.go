package texte

// The catalog: every word's id and its German (owner 2026-11-04: „Texte
// aus Übersetzungen sind kein Code“). Words only, no logic; the other
// languages come as tables beside it. scripts/loc.sh does not count it.

// The module titles are "modul.<name>"; Titel finds them.
const (
	// Daten sichern (owner 2026-11-08: the one overview; the app keeps only what needs the phone)
	DatenInDerApp      ID = "daten.in-der-app" // a phone source with nothing yet: where to switch it on
	DatenTeilen        ID = "daten.teilen"     // Facebook and LinkedIn with nothing yet: share the export to the app
	DatenMail          ID = "daten.mail"       // E-Mail's line: Homes cannot see the mailbox, so the way
	DatenSchluessel    ID = "daten.schluessel" // the button into the archive's /tresor
	DatenWelche        ID = "daten.welche"     // its quiet line: which keys
	DatenBitwarden     ID = "daten.bitwarden"  // the keys belong in Bitwarden too
	DatenNieTitel      ID = "daten.nie.titel"  // the <details>: what never reaches the archive
	DatenNie           ID = "daten.nie"
	DatenWechsel       ID = "daten.wechsel" // the phone change (haus#209, homes-android#197): three steps, one a line
	DatenWechselMedien ID = "daten.wechsel.medien"
	// Meine Daten (homes#342): every source of a person on one page, with its last arrival
	MeineDatenTitel     ID = "meine-daten.titel"
	MeineDatenMehr      ID = "meine-daten.mehr"     // its line on Mehr
	MeineDatenDa        ID = "meine-daten.da"       // the card of the sources that came
	MeineDatenWege      ID = "meine-daten.wege"     // the card of the sources not set up, and the ways in
	MeineDatenNachTag   ID = "meine-daten.nach"     // a threshold: „still nach %s“
	MeineDatenSelbst    ID = "meine-daten.selbst"   // a source that comes when the person sends it: never quiet
	MeineDatenZahl      ID = "meine-daten.zahl"     // a source Homes only counts
	MeineDatenWartet    ID = "meine-daten.wartet"   // after „n Dateien warten“: the next step
	MeineDatenFehler    ID = "meine-daten.fehler"   // before the archive's own sentence
	MeineDatenStumm     ID = "meine-daten.stumm"    // the archive's status could not be read
	MeineDatenScannen   ID = "meine-daten.scannen"  // the scanner, never used: the way
	MeineDatenOrdner    ID = "meine-daten.ordner"   // the inbox folder: „Dateien in den Ordner „%s“ …“
	MeineDatenMailDok   ID = "meine-daten.mail-dok" // documents by mail: „an %s schicken“
	MeineDatenTeilen    ID = "meine-daten.teilen"   // Share → Homes
	MeineDatenTakeout   ID = "meine-daten.takeout"  // a Google location history
	SpurFehlt           ID = "spur.fehlt"           // the box does not run the module's backend
	SpurAus             ID = "spur.aus"             // the owner switched it off
	SpurAngefordert     ID = "spur.angefordert"     // a wish is open
	SpurWartet          ID = "spur.wartet"          // a proposal for it waits in the owner's Inbox
	SpurAbgelehnt       ID = "spur.abgelehnt"       // the proposal was rejected, or the wish closed without it
	SpurEingerichtet    ID = "spur.eingerichtet"    // the proposal was approved, the module is not on yet
	Anfordern           ID = "anfordern"            // the trace's button
	Anfordernd          ID = "anfordern.laeuft"     // the pressed button
	SpurenTitel         ID = "spuren.titel"         // Mehr's card of traces
	SpurenHinweis       ID = "spuren.hinweis"       // its quiet line
	SpurenStandNicht    ID = "spuren.stand-nicht"
	AnfordernNicht      ID = "anfordern.nicht"        // Laib refused or failed
	AnfordernStumm      ID = "anfordern.stumm"        // Laib did not answer in time
	AnfordernGibtsNicht ID = "anfordern.gibts-nicht"  // no such module, or it is on
	AnfordernKeinLaib   ID = "anfordern.kein-laib"    // this Laib takes no wish yet
	GrundAus            ID = "grund.aus"              // why a module is off: the owner switched it off
	GrundBraucht        ID = "grund.braucht"          // … because the module it needs is off: „%s“ is its title
	ModulSeiteTitel     ID = "modul.seite.titel"      // /module/<name>, admins
	ModulAn             ID = "modul.an"               // a module that is on
	ModulDienst         ID = "modul.dienst"           // the row naming its backend
	ModulStand          ID = "modul.stand"            // the row saying on or off
	ModulWunsch         ID = "modul.wunsch"           // the row with its wish
	WunschVon           ID = "wunsch.von"             // „%s, angefragt von %s seit %s“
	AusVorschlagen      ID = "schalten.aus"           // the admin's button: switch it off
	AnVorschlagen       ID = "schalten.an"            // the admin's button: switch it on again
	Vorschlagend        ID = "schalten.laeuft"        // the pressed button
	Vorgeschlagen       ID = "schalten.vorgeschlagen" // the proposal waits in Laib's Inbox
	ZurInbox            ID = "schalten.inbox"         // the link to it
	VorschlagNicht      ID = "schalten.nicht"         // Laib refused or failed
	VorschlagStumm      ID = "schalten.stumm"         // Laib did not answer in time
	VorschlagKeinLaib   ID = "schalten.kein-laib"     // this Laib takes no such proposal yet
	GrundVorschlagAus   ID = "schalten.grund.aus"     // the proposal's reason, the owner's notification: „%s verschwindet …“
	GrundVorschlagAn    ID = "schalten.grund.an"
	NichtSchaltbar      ID = "schalten.nicht-schaltbar"
	ModuleSeite         ID = "box.module" // the Box pill
	// Start's „Deine Geräte“ as the app's tiles (homes-android#245, owner 2026-11-04)
	Geraete         ID = "geraete.titel"
	GeraeteAlle     ID = "geraete.alle"     // the head's link to Räume
	GeraeteHinweis  ID = "geraete.hinweis"  // what a tap and a long press do
	GeraeteSchaltet ID = "geraete.schaltet" // a tile right after a tap
	BoxWeg          ID = "verbindung.weg"   // the page cannot reach the box
	Stand           ID = "verbindung.stand" // „Stand %s“: since when the values are
	TorOeffnen      ID = "tor.frage"        // „%s öffnen?“, asked before a garage opens
	TorJa           ID = "tor.ja"
	TorNein         ID = "tor.nein"
	// a colour lamp's chips in its sheet (owner 2026-12-09)
	Farbe               ID = "lampe.farbe"
	FarbeWarmweiss      ID = "lampe.warmweiss"
	FarbeNeutral        ID = "lampe.neutral"
	FarbeKaltweiss      ID = "lampe.kaltweiss"
	FarbeRot            ID = "lampe.rot"
	FarbeOrange         ID = "lampe.orange"
	FarbeGelb           ID = "lampe.gelb"
	FarbeGruen          ID = "lampe.gruen"
	FarbeBlau           ID = "lampe.blau"
	FarbeLila           ID = "lampe.lila"
	FarbePink           ID = "lampe.pink"
	StandortOeffnen     ID = "standort.oeffnen"     // the main button, into Reitti
	StandortZuletzt     ID = "standort.zuletzt"     // „… %s“: when the newest point came
	StandortEinschalten ID = "standort.einschalten" // the step while no point has come
	// each module's setup, a task per person (owner 2026-11-04); the steps
	// are the catalog's, "schritt.<…>" with {adresse} and {name}
	Aufgabe       ID = "einrichten.aufgabe" // „%s auf dem Handy einrichten“
	MitApp        ID = "einrichten.mit-app" // the task's line: „Mit der App „%s“.“
	HomesApp      ID = "einrichten.homes"   // the Homes app, in a task's title
	AppLaden      ID = "einrichten.app"     // the first step: „Lade die App „%s“ aufs Handy.“
	Laden         ID = "einrichten.laden"   // its link to the store
	Oeffnen       ID = "einrichten.oeffnen" // the module's address
	Anleitung     ID = "einrichten.anleitung"
	Eingerichtet  ID = "einrichten.fertig"   // the person's tick, where nothing can tell
	Hakt          ID = "einrichten.hakt"     // the pressed tick
	Weiteres      ID = "einrichten.weiteres" // what is left of the block once it is set up
	GesehenAm     ID = "einrichten.gesehen"  // done because the module's service saw a device of the person's: „Erledigt, gesehen am %s“
	HakenNicht    ID = "einrichten.nicht"    // the tick could not be kept
	Offen         ID = "aufgaben.offen"      // the counter's words: „%d offen“
	Hallo         ID = "willkommen.hallo"    // „Hallo %s“
	Benutzername  ID = "willkommen.benutzername"
	Schritte      ID = "willkommen.schritte"
	AllesFertig   ID = "willkommen.alles"
	ZurStartseite ID = "willkommen.weiter"
	GrundDienst   ID = "grund.dienst" // a link module's service is not on the box: „%s“ is its name
	// Musik, managing the music (owner 2026-11-04: „Musik verwalten“, not what is playing)
	MusikDazu             ID = "musik.dazu"              // the section how music gets in
	MusikHandy            ID = "musik.handy"             // from the phone: Teilen → Homes
	MusikComputer         ID = "musik.computer"          // from a computer at home; its word „Netzlaufwerk“ links to the page
	MusikWirdEinsortiert  ID = "musik.wird-einsortiert"  // a file beets has not finished
	MusikDauert           ID = "musik.dauert"            // an upload waits longer than ten minutes
	MusikFertig           ID = "musik.fertig"            // „%s“ what went in
	MusikNicht            ID = "musik.nicht"             // a file beets kept back; its reason after
	MusikPlatten          ID = "musik.platten"           // the records
	MusikPlatteErfassen   ID = "musik.platte-erfassen"   // its button
	MusikWunschliste      ID = "musik.wunschliste"       // the music wish list's link, its open wishes after
	MusikDiscogsVerbunden ID = "musik.discogs-verbunden" // „%s“ the Discogs account
	MusikDiscogsVerbinden ID = "musik.discogs-verbinden" // not connected yet: the quiet way to connect
	MusikDiscogsBringt    ID = "musik.discogs-bringt"    // what connecting brings
	// „Web zeigt, Handy bearbeitet“ (owner 2026-11-05): the calendar and the contacts say where to edit, alike
	KalenderBearbeiten ID = "kalender.bearbeiten"
	KontakteBearbeiten ID = "kontakte.bearbeiten"
	KontakteSuchen     ID = "kontakte.suchen"     // the search field: name, number, e-mail
	KontakteLeer       ID = "kontakte.leer"       // the address book has no card
	KontakteKeiner     ID = "kontakte.keiner"     // „%s“: no card matches the search
	KontakteAdressbuch ID = "kontakte.adressbuch" // the card's title while the list is not grouped by letter
	// the Kontakte area's segments and path (owner 2026-11-08)
	KontakteHaushalt ID = "kontakte.seg.haushalt"
	KontakteMeine    ID = "kontakte.seg.meine"
	KontakteWie      ID = "kontakte.wie"  // the <details> that holds a page's explanation
	KontaktePfad     ID = "kontakte.pfad" // the path's name for a screen reader
	// a contact's two fixed links (owner 2026-11-05): the page's buttons, the phone book's labels, what a link says instead
	KontaktDokumente       ID = "kontakt.dokumente"        // the button to Paperless
	KontaktNachrichten     ID = "kontakt.nachrichten"      // the button to the viewer's archive
	KontaktDokumenteKurz   ID = "kontakt.dokumente-kurz"   // the web address's label in the phone book
	KontaktNachrichtenKurz ID = "kontakt.nachrichten-kurz" // the same
	KontaktKeinPaperless   ID = "kontakt.kein-paperless"   // the box has no Paperless (any more)
	KontaktKeinArchiv      ID = "kontakt.kein-archiv"      // the viewer has no message archive
	KontaktArchivDaheim    ID = "kontakt.archiv-daheim"    // the archive opens at home only, and the viewer is away
	// Immich for the contacts (owner 2026-11-05): the third link, and the Kontakte page's suggestions
	KontaktFotos            ID = "kontakt.fotos"             // the button to the Immich person
	KontaktFotosKurz        ID = "kontakt.fotos-kurz"        // the web address's label in the phone book
	KontaktKeinImmich       ID = "kontakt.kein-immich"       // the box has no Immich (any more)
	KontaktKeineFotos       ID = "kontakt.keine-fotos"       // a firm or nobody Immich knows: no photos to show
	KontaktKeineNachrichten ID = "kontakt.keine-nachrichten" // no number, no e-mail: nothing to search the archive for
	MeineKontakte           ID = "meine-kontakte"            // the page, and its line under Kontakte
	MeineKontakteHinweis    ID = "meine-kontakte.hinweis"    // the page's quiet line
	MeineKontakteLeer       ID = "meine-kontakte.leer"       // the phone sent none yet
	MeineKontakteWeg        ID = "meine-kontakte.weg"        // a uid not in the book
	MeineKontakteRecht      ID = "meine-kontakte.recht"      // the key lacks „%s“ (one or a list)
	Dieselbe                ID = "dieselbe"                  // the page „Dieselbe Person?“ and its link
	DieselbeHinweis         ID = "dieselbe.hinweis"          // the page's quiet line
	DieselbeLeer            ID = "dieselbe.leer"             // no pair to ask about
	DieselbeOhneName        ID = "dieselbe.ohne-name"        // a face without a name
	DieselbeJa              ID = "dieselbe.ja"               // the buttons, and each pressed
	DieselbeJaLaeuft        ID = "dieselbe.ja.laeuft"
	DieselbeNein            ID = "dieselbe.nein"
	DieselbeNeinLaeuft      ID = "dieselbe.nein.laeuft"
	DieselbeSpaeter         ID = "dieselbe.spaeter"
	DieselbeSpaeterLauft    ID = "dieselbe.spaeter.laeuft"
	DieselbeZusammen        ID = "dieselbe.zusammen"    // merged: „%s“ is the name kept
	DieselbeGemerkt         ID = "dieselbe.gemerkt"     // „Nein“ kept
	DieselbeHinten          ID = "dieselbe.hinten"      // skipped
	DieselbeWeg             ID = "dieselbe.weg"         // the pair is no longer offered
	DieselbeWeiter          ID = "dieselbe.weiter"      // back to the list of contacts with a question
	DieselbeNichtGemacht    ID = "dieselbe.nicht"       // Immich merged neither: one is gone
	DieselbeStumm           ID = "dieselbe.stumm"       // Immich did not answer
	DieselbeOrte            ID = "dieselbe.orte"        // under a face: „%s“ the places, then the years
	DieselbeMit             ID = "dieselbe.mit"         // under a face: „%s“ the named persons in the same photos
	DieselbeInImmich        ID = "dieselbe.immich"      // a face's link: „%s“ the name, all its photos in Immich
	DieselbeInImmichOhne    ID = "dieselbe.immich.ohne" // the same for a face without a name
	DieselbeFoto            ID = "dieselbe.foto"        // a small face's link: the whole photo in Immich
	DieselbeAufgabe         ID = "dieselbe.aufgabe"     // the key owner's task: „%s“ how many, „3 Personen“
	DieselbeAufgabeWarum    ID = "dieselbe.aufgabe.warum"
	// „Ist das …?“: a contact's picture beside the person Immich gave its face
	IstDas                ID = "ist-das"             // the section
	IstDasHinweis         ID = "ist-das.hinweis"     // its quiet line
	IstDasFrage           ID = "ist-das.frage"       // „%s“ is the contact's name
	IstDasKontaktbild     ID = "ist-das.kontaktbild" // under the contact's picture
	IstDasJa              ID = "ist-das.ja"          // „%s“ is the contact's name
	IstDasKeinFoto        ID = "ist-das.kein-foto"   // „%s“ is the contact's name
	IstDasKeinFotoLaeuft  ID = "ist-das.kein-foto.laeuft"
	IstDasNeinGemerkt     ID = "ist-das.nein.gemerkt"      // „Nein“ kept
	IstDasKeinFotoGemerkt ID = "ist-das.kein-foto.gemerkt" // „Kein Foto“ kept
	IstDasStumm           ID = "ist-das.stumm"             // Immich did not answer
	// „Wer ist das?“ (owner 2026-11-09): unnamed faces to name, on „Dieselbe Person?“
	WerIstDas          ID = "wer-ist-das"
	WerHinweis         ID = "wer-ist-das.hinweis"
	WerName            ID = "wer-ist-das.name" // the field's label
	WerSpeichern       ID = "wer-ist-das.speichern"
	WerSpeichernLaeuft ID = "wer-ist-das.speichern.laeuft"
	WerUnbekannt       ID = "wer-ist-das.unbekannt" // „Kenne ich nicht“
	WerUnbekanntLauft  ID = "wer-ist-das.unbekannt.laeuft"
	WerKeinMensch      ID = "wer-ist-das.kein-mensch" // „Kein Mensch“: a toy's face, hidden in Immich (owner 2026-11-14)
	WerKeinMenschLauft ID = "wer-ist-das.kein-mensch.laeuft"
	WerAusgeblendet    ID = "wer-ist-das.ausgeblendet" // hidden; Rückgängig beside it
	WerRueckgaengig    ID = "wer-ist-das.rueckgaengig"
	WerRueckLauft      ID = "wer-ist-das.rueckgaengig.laeuft"
	WerWiederDa        ID = "wer-ist-das.wieder-da"    // Rückgängig done
	WerVorschlag       ID = "wer-ist-das.vorschlag"    // a contact's photo suggests the name: „%s“ the name
	WerVorschlagJa     ID = "wer-ist-das.vorschlag.ja" // its one tap: „%s“ the name
	// The contact net (owner 2026-11-09): what is left in Homes, the relations on a contact's page; the net itself is in the person's archive (ADR 0002)
	// a contact's relations, shown (owner 2026-11-09); changed only in the person's archive (owner 2026-11-29, decision 6); the kinds are netz.art.<kind>
	// Familie (homes ADR 0005 §2): the tree and the relation sheet
	FamilieEintragen           ID = "familie.eintragen"            // on a contact's page: to its relation sheet
	FamilieTitel               ID = "familie"                      // the page, its pill
	FamilieVon                 ID = "familie.von"                  // in a chain: „Partner/in von Thomas (Cousin/e)“
	FamilieAngeheiratet        ID = "familie.angeheiratet"         // a partner of a relative by blood
	FamilieEhemalsAngeheiratet ID = "familie.ehemals-angeheiratet" // a former partner of one
	FamilieFragen              ID = "familie.fragen"               // the questions of Wer ist wer?
	FamilieIchFrage            ID = "familie.ich-frage"            // no card of hers yet
	FamilieDasBinIch           ID = "familie.das-bin-ich"          // its button
	FamilieIchGesagt           ID = "familie.ich-gesagt"           // done
	FamilieImHaushalt          ID = "familie.im-haushalt"          // where a card is, in a picker
	FamilieAufDemHandy         ID = "familie.auf-dem-handy"
	FamilieLeer                ID = "familie.leer"        // only she in the tree
	FamilieWeitere             ID = "familie.weitere"     // tied in, but not by a way from her
	FamilieAlleLinien          ID = "familie.alle-linien" // the list, folded
	FamilieIstVon              ID = "familie.ist-von"     // „Anna ist Partner/in von Ben“
	FamilieDu                  ID = "familie.du"
	FamilieGeneration          ID = "familie.generation" // a row without a name
	FamilieDazu                ID = "familie.dazu"
	FamilieOeffnet             ID = "familie.oeffnet" // a GET button pressed
	FamilieWeiter              ID = "familie.weiter"
	FamilieNeuName             ID = "familie.neu-name" // someone without a card
	FamilieNeu                 ID = "familie.neu"
	FamilieWeg                 ID = "familie.weg-person" // a key no card has
	FamilieFuerDich            ID = "familie.fuer-dich"  // what she is for the viewer
	FamilieErstIch             ID = "familie.erst-ich"   // no Ich yet
	FamilieGespeichert         ID = "familie.gespeichert"
	FamilieInsHaushalt         ID = "familie.ins-haushalt"
	FamilieInsFamilie          ID = "familie.ins-familie"
	FamilieAufsHandy           ID = "familie.aufs-handy"
	FamilieEntfernt            ID = "familie.entfernt"
	FamilieWeissNichtGesagt    ID = "familie.weissnicht-gesagt"
	FamilieEntfernen           ID = "familie.entfernen"
	FamilieEntferntLaeuft      ID = "familie.entfernt-laeuft"
	FamilieWieZu               ID = "familie.wie-zu" // the sheet's first line
	FamilieNeuOption           ID = "familie.neu-option"
	FamilieIst                 ID = "familie.ist"
	FamilieAndereRolle         ID = "familie.andere-rolle"
	FamilieGenauer             ID = "familie.genauer"
	FamilieGenauerHinweis      ID = "familie.genauer-hinweis"
	FamilieFrueher             ID = "familie.frueher"
	FamilieStief               ID = "familie.stief"
	FamilieHalb                ID = "familie.halb"
	FamilieAuch                ID = "familie.auch"
	FamilieAndere              ID = "familie.andere"
	FamilieAnderePlatz         ID = "familie.andere-platz"
	FamilieNurHandy            ID = "familie.nur-handy"
	FamilieVonJemand           ID = "familie.von-jemand"
	FamilieRolle               ID = "familie.rolle"
	FamilieVonWem              ID = "familie.von-wem"
	FamilieVonBeispiel         ID = "familie.von-beispiel"
	FamilieSpeichern           ID = "familie.speichern"
	FamilieWeissNicht          ID = "familie.weissnicht"
	FamilieWie                 ID = "familie.wie"
	// Wer ist wer? (homes ADR 0005 §5): one person across the household's book, her phone and her book „Familie“
	WerIstWer                 ID = "wer-ist-wer"                   // the page, and its quiet link on Meine Kontakte
	WerIstWerDieselbe         ID = "wer-ist-wer.dieselbe"          // „Ist %s %s derselbe Mensch wie %s in deiner Familie?“
	WerIstWerIch              ID = "wer-ist-wer.ich"               // „Bist das du: %s %s?“
	WerIstWerImHaushalt       ID = "wer-ist-wer.im-haushalt"       // where a card is: the household's book
	WerIstWerAufDemHandy      ID = "wer-ist-wer.auf-dem-handy"     // her phone
	WerIstWerInFamilie        ID = "wer-ist-wer.in-familie"        // her book „Familie“
	WerIstWerWarum            ID = "wer-ist-wer.warum"             // „Gleich: %s“
	WerIstWerJa               ID = "wer-ist-wer.ja"                // the buttons
	WerIstWerNein             ID = "wer-ist-wer.nein"              // two people
	WerIstWerNichtIch         ID = "wer-ist-wer.nicht-ich"         // „Bist das du?“'s Nein
	WerIstWerSpaeter          ID = "wer-ist-wer.spaeter"           // asked again in a week
	WerIstWerLaeuft           ID = "wer-ist-wer.laeuft"            // on the pressed button
	WerIstWerJaGesagt         ID = "wer-ist-wer.ja-gesagt"         // „%s und %s sind jetzt ein Mensch …“
	WerIstWerIchGesagt        ID = "wer-ist-wer.ich-gesagt"        // „%s ist jetzt deine eigene Karte …“
	WerIstWerNeinGesagt       ID = "wer-ist-wer.nein-gesagt"       // „%s bleibt ein anderer Mensch …“
	WerIstWerSpaeterGesagt    ID = "wer-ist-wer.spaeter-gesagt"    // put off
	WerIstWerWeg              ID = "wer-ist-wer.weg"               // the question was answered meanwhile
	WerIstWerNichtGespeichert ID = "wer-ist-wer.nicht-gespeichert" // Radicale refused or did not answer
	WerIstWerNicht            ID = "wer-ist-wer.nicht"             // the books could not be read
	WerIstWerLeer             ID = "wer-ist-wer.leer"              // nothing to ask
	WerIstWerSelbst           ID = "wer-ist-wer.selbst"            // „%d Karten hat Homes selbst verbunden …“
	WerIstWerWie              ID = "wer-ist-wer.wie"               // the folded explanation
	NetzBeziehungen           ID = "netz.beziehungen"              // the section on a contact's page
	NetzEx                    ID = "netz.ex"                       // a former tie by marriage: „%s“ the kind
	NetzHalb                  ID = "netz.halb"                     // a half-sibling; the step kinds are netz.stief.<kind>
	NetzNurImArchiv           ID = "netz.nur-im-archiv"            // a change posted from an old page
	NetzImArchiv              ID = "netz.im-archiv"                // the one link to the net in the person's archive (ADR 0002)
	// Ins Adressbuch übernehmen (archiv#27 step 2, ADR 0002): an answer from the person's archive, confirmed here
	// Gruppen (owner 2026-11-10, ADR 0002): a contact's own groups, as the card's CATEGORIES
	Gruppen            ID = "gruppen"           // the section on a contact's page, the filter on Kontakte
	GruppenKeine       ID = "gruppen.keine"     // the contact is in none
	GruppenAlle        ID = "gruppen.alle"      // the filter's chip for every contact
	GruppenLeer        ID = "gruppen.leer"      // nobody in the group chosen
	GruppeDazu         ID = "gruppe.dazu"       // the field's label
	GruppeBeispiel     ID = "gruppe.beispiel"   // its placeholder
	GruppeDazuKnopf    ID = "gruppe.dazu.knopf" // and pressed
	GruppeDazuLauf     ID = "gruppe.dazu.laeuft"
	GruppeWeg          ID = "gruppe.weg" // a chip's ✕: „%s“ the group
	GruppeWegLauf      ID = "gruppe.weg.laeuft"
	GruppeDazuGesagt   ID = "gruppe.dazu.gesagt" // „%s“ the group
	GruppeWegGesagt    ID = "gruppe.weg.gesagt"  // „%s“ the group
	GruppeOhneName     ID = "gruppe.ohne-name"
	GruppeZuLang       ID = "gruppe.zu-lang"
	GruppeFirma        ID = "gruppe.firma" // „Firma“ is Homes' marker of a firm's card
	GruppeNurAdmins    ID = "gruppe.nur-admins"
	GruppeFehler       ID = "gruppe.fehler"
	WerGenannt         ID = "wer-ist-das.genannt" // saved: „%s“ is the name
	WerGemerkt         ID = "wer-ist-das.gemerkt" // „Kenne ich nicht“ kept
	WerOhneName        ID = "wer-ist-das.ohne-name"
	WerStumm           ID = "wer-ist-das.stumm"
	WerDann            ID = "wer-ist-das.dann" // after a pair's Nein: its unnamed face to name (owner 2026-11-11)
	WerDannHinweis     ID = "wer-ist-das.dann.hinweis"
	WerDoch            ID = "wer-ist-das.doch"     // the named side's own name typed: merged after all, „%s“ the name
	DieselbeKontakt    ID = "dieselbe.kontakt"     // under a named face: its contact's page
	DieselbeKontaktVon ID = "dieselbe.kontakt.von" // the link's label: „%s“ the name
	DieselbeVon        ID = "dieselbe.von"         // one question at a time (owner 2026-11-11): which of how many
	DieselbeNaechste   ID = "dieselbe.naechste"    // the next one, this one left open
	DieselbeAlle       ID = "dieselbe.alle"        // every question on one page
	// Kontakt prüfen lassen (owner 2026-11-07): the start, the answers' review, the page without a login
	PruefenErstelltLaeuft ID = "pruefen.erstellen.laeuft"
	PruefenText           ID = "pruefen.text"        // the prepared message: the first name, the link
	PruefenTeilen         ID = "pruefen.teilen"      // the contact's button: the link made and shared
	PruefenWozu           ID = "pruefen.wozu"        // under it: what the link does
	PruefenTeilenFuer     ID = "pruefen.teilen-fuer" // a row's icon, for a screen reader: „%s“ the name
	PruefenNochmal        ID = "pruefen.nochmal"     // the link made, the share sheet needs one more tap
	KontaktAntwort        ID = "kontakt.antwort"     // the answer's heading on the contact
	PruefenKopiert        ID = "pruefen.kopiert"
	PruefenWeg            ID = "pruefen.weg"
	PruefenNicht          ID = "pruefen.nicht"
	PruefenNurAdmins      ID = "pruefen.nur-admins"
	// Kontakte fragen auffindbar (owner 2026-11-28): what a contact lacks, and asking them
	FehltMobil            ID = "fehlt.mobil" // the fields, as a sentence names them
	FehltMail             ID = "fehlt.mail"
	FehltAdresse          ID = "fehlt.adresse"
	FehltGeburtstag       ID = "fehlt.geburtstag"
	FehltEines            ID = "fehlt.eines"             // the card on a contact: „%s“ the first name, „%s“ the one field
	FehltMehrere          ID = "fehlt.mehrere"           // „%s“ the first name, „%s“ the fields, „A, B und C“
	FehltFragen           ID = "fehlt.fragen"            // its button: „%s“ the first name
	FehltFragenKurz       ID = "fehlt.fragen.kurz"       // a row's button on Kontakte
	FehltUnvollstaendig   ID = "fehlt.unvollstaendig"    // the chip: „%d“ how many
	FehltAlleVollstaendig ID = "fehlt.alle-vollstaendig" // the chip picked, and nobody lacks anything
	FehltMehrdeutig       ID = "fehlt.mehrdeutig"        // several household cards fit: „%s“ the name
	FehltMehrdeutigEigen  ID = "fehlt.mehrdeutig.eigen"  // several of one's own contacts fit: „%s“ the name
	FehltVorText          ID = "fehlt.vor.text"          // the message for a contact no book has: the first name, the link
	FehltUIDWeg           ID = "fehlt.uid-weg"           // the card the app chose is gone
	FehltOhneAngaben      ID = "fehlt.ohne-angaben"      // the app sent neither a name, nor a number, nor an e-mail
	FehltNichtLesbar      ID = "fehlt.nicht-lesbar"      // Radicale not answering, one's own book or the household's
	FehltAus              ID = "fehlt.aus"               // the app asks, but the box has no public contact page
	AntwortenAufgabe      ID = "antworten.aufgabe"       // the task: „%s“ how many, „2 Kontakt-Antworten“
	AntwortenAufgabeWarum ID = "antworten.aufgabe.warum"
	AntwortWeg            ID = "antwort.weg"
	AntwortVon            ID = "antwort.von" // the date, the book
	BuchHaus              ID = "buch.haus"
	BuchHandy             ID = "buch.handy"
	AntwortNurBestaetigt  ID = "antwort.nur-bestaetigt"
	AntwortNeu            ID = "antwort.neu"
	AntwortEntfernt       ID = "antwort.entfernt"
	AntwortAuswahl        ID = "antwort.auswahl" // the buttons, and pressed
	AntwortAlle           ID = "antwort.alle"
	AntwortLaeuft         ID = "antwort.laeuft"
	AntwortErledigt       ID = "antwort.erledigt"
	AntwortVerwerfen      ID = "antwort.verwerfen"
	AntwortVerwirft       ID = "antwort.verwirft"
	AntwortVerwerfenFrage ID = "antwort.verwerfen.frage"
	AntwortVerworfen      ID = "antwort.verworfen" // what came of it
	AntwortGeschrieben    ID = "antwort.geschrieben"
	AntwortZumHandy       ID = "antwort.zum-handy"
	AntwortUebersprungen  ID = "antwort.uebersprungen"
	AntwortKontaktWeg     ID = "antwort.kontakt-weg"
	AntwortNicht          ID = "antwort.nicht"
	AntwortErledigtGesagt ID = "antwort.erledigt.gesagt"
	StandUebernommen      ID = "stand.uebernommen" // what became of a change
	StandAbgelehnt        ID = "stand.abgelehnt"
	StandUebersprungen    ID = "stand.uebersprungen"
	StandAngenommen       ID = "stand.angenommen"
	HandyTraegtEin        ID = "handy.traegt-ein" // a Handy-Kontakt's taken changes, on their way (field bug 2026-11-29)
	HandyEingetragen      ID = "handy.eingetragen"
	HandyNichts           ID = "handy.nichts"
	ArtName               ID = "art.name" // the fields
	ArtTelefon            ID = "art.telefon"
	ArtMail               ID = "art.mail"
	ArtAdresse            ID = "art.adresse"
	ArtGeburtstag         ID = "art.geburtstag"
	ArtVorname            ID = "art.vorname"
	ArtNachname           ID = "art.nachname"
	ArtFirma              ID = "art.firma"
	ArtPosition           ID = "art.position"
	NummerMobil           ID = "nummer.mobil"
	NummerPrivat          ID = "nummer.privat"
	NummerGeschaeftlich   ID = "nummer.geschaeftlich"
	FrageNummerArt        ID = "frage.nummer-art"
	FrageTag              ID = "frage.tag"
	FrageMonat            ID = "frage.monat"
	FrageJahr             ID = "frage.jahr"
	FrageBeruf            ID = "frage.beruf"
	FrageTitel            ID = "frage" // the page without a login, /k/<token>
	FrageHinweis          ID = "frage.hinweis"
	FrageNummern          ID = "frage.nummern"
	FrageWeitereNummer    ID = "frage.weitere-nummer"
	FrageWeitereMail      ID = "frage.weitere-mail"
	FrageWeitereAdresse   ID = "frage.weitere-adresse"
	FrageStrasse          ID = "frage.strasse"
	FragePLZ              ID = "frage.plz"
	FrageOrt              ID = "frage.ort"
	FrageLand             ID = "frage.land"
	FrageHausnummer       ID = "frage.hausnummer"
	FrageHauptNummer      ID = "frage.haupt-nummer" // the main number, the main e-mail address (vCard PREF)
	FrageHauptMail        ID = "frage.haupt-mail"
	FrageNummerLoeschen   ID = "frage.nummer-loeschen" // a card's row's trash can, its label
	FrageMailLoeschen     ID = "frage.mail-loeschen"
	FrageAdresseLoeschen  ID = "frage.adresse-loeschen"
	FrageRueckgaengig     ID = "frage.rueckgaengig"
	FrageZeileNeu         ID = "frage.zeile.neu" // the lists of numbers, e-mail addresses and addresses (owner 2026-11-30): the head's button for an empty row
	FrageNeueNummer       ID = "frage.zeile.neu.nummer"
	FrageNeueMail         ID = "frage.zeile.neu.mail"
	FrageNeueAdresse      ID = "frage.zeile.neu.adresse"
	FrageFertig           ID = "frage.fertig"
	FrageLoeschen         ID = "frage.loeschen"
	FrageWirklich         ID = "frage.wirklich" // asked once before a row goes
	FrageJa               ID = "frage.ja"
	FrageNein             ID = "frage.nein"
	FrageLeer             ID = "frage.leer"              // a row whose value was emptied
	FrageSternLeerNummer  ID = "frage.stern.leer.nummer" // ★ on a row without a value
	FrageSternLeerMail    ID = "frage.stern.leer.mail"
	FrageSternWegNummer   ID = "frage.stern.weg.nummer" // ★ on a row marked to go
	FrageSternWegMail     ID = "frage.stern.weg.mail"
	FrageFoto             ID = "frage.foto"
	FrageFotoWahl         ID = "frage.foto.wahl"
	FrageFotoKeins        ID = "frage.foto.keins"
	FrageFotoGross        ID = "frage.foto.gross"
	FrageFotoNochmal      ID = "frage.foto.nochmal"
	FrageNachricht        ID = "frage.nachricht"
	FrageNachrichtAn      ID = "frage.nachricht.an" // „%s“ is the first name of who sent the link
	FrageDir              ID = "frage.dir"
	FrageFehler           ID = "frage.fehler" // the form again: what is wrong is said beside each field
	FrageNameForm         ID = "frage.form.name"
	FrageNummerForm       ID = "frage.form.nummer"
	FrageMailForm         ID = "frage.form.mail"
	FrageStrasseForm      ID = "frage.form.strasse"
	FrageHausnummerForm   ID = "frage.form.hausnummer"
	FragePLZForm          ID = "frage.form.plz"
	FrageOrtForm          ID = "frage.form.ort"
	FrageLandForm         ID = "frage.form.land"
	FrageTagForm          ID = "frage.form.tag"
	FrageJahrForm         ID = "frage.form.jahr"
	NummerAndere          ID = "nummer.andere"
	ArtFoto               ID = "art.foto"
	ArtNotiz              ID = "art.notiz"
	AntwortNachricht      ID = "antwort.nachricht" // the message in the review: „%s“ the contact's name
	AntwortNotiz          ID = "antwort.notiz"     // its tick
	FrageSenden           ID = "frage.senden"
	FrageStimmt           ID = "frage.stimmt"
	FrageSendet           ID = "frage.sendet"
	FrageBis              ID = "frage.bis"
	FrageDanke            ID = "frage.danke"
	FrageDankeText        ID = "frage.danke.text"
	FrageUngueltig        ID = "frage.ungueltig" // the one page for every link that is none
	FrageUngueltigText    ID = "frage.ungueltig.text"
	FrageZuViele          ID = "frage.zu-viele"
	FrageZuVieleText      ID = "frage.zu-viele.text"
	FrageZuGross          ID = "frage.zu-gross"
	FrageDatum            ID = "frage.datum"
	FrageNicht            ID = "frage.nicht"
	// Kontaktdaten eintragen lassen (owner 2026-11-28): the same link and form for a new person
	EinladenText         ID = "einladen.text"      // the prepared message: „%s“ the link
	EinladenKnopf        ID = "einladen.knopf"     // Kontakte's button
	EinladenWozu         ID = "einladen.wozu"      // under it
	FrageNeuTitel        ID = "frage.neu"          // the public page of such a link
	FrageNeuHinweis      ID = "frage.neu.hinweis"  // „%s“ who sent it
	FrageVorHinweis      ID = "frage.vor.hinweis"  // a new person's form showing what the phone knew: „%s“ who sent it
	FrageNeuHaushalt     ID = "frage.neu.haushalt" // who, when the link names nobody
	FrageNeuOhneName     ID = "frage.neu.ohne-name"
	FrageNeuSenden       ID = "frage.neu.senden"
	FrageNeuDanke        ID = "frage.neu.danke" // „%s“ who sent it
	FrageNeuDankeText    ID = "frage.neu.danke.text"
	NeuAntwortTitel      ID = "neu.antwort" // its review: the heading
	NeuAntwortWarum      ID = "neu.antwort.warum"
	NeuAnlegen           ID = "neu.anlegen" // the button, pressed, done
	NeuAnlegenLaeuft     ID = "neu.anlegen.laeuft"
	NeuAngelegt          ID = "neu.angelegt"
	NeuNameFest          ID = "neu.name-fest"   // beside the name: a new card always gets it
	NeuWer               ID = "neu.wer"         // the review's first question (owner 2026-11-28): the household cards that may be that person
	NeuWerKeiner         ID = "neu.wer.keiner"  // none may be
	NeuGrundMobil        ID = "neu.grund.mobil" // why a card may be that person (kontaktantwort.Gleiche…)
	NeuGrundNummer       ID = "neu.grund.telefon"
	NeuGrundMail         ID = "neu.grund.mail"
	NeuGrundName         ID = "neu.grund.name"
	NeuZusammen          ID = "neu.zusammen"           // a candidate's button
	NeuZusammenTitel     ID = "neu.zusammen.titel"     // its before → after: „%s“ the card's name
	NeuZurueck           ID = "neu.zurueck"            // back to the candidates
	NeuNeuTitel          ID = "neu.neu"                // the answer as a new card, after the candidates
	NeuNeuKeinerTitel    ID = "neu.neu.keiner"         // the same, when there was none
	AntwortMeldung       ID = "antwort.meldung"        // bote-notify to the link's owner: „%s“ the name, „%s“ the review's address
	AntwortMeldungJemand ID = "antwort.meldung.jemand" // the name when the answer has none
	NeuErgaenzen         ID = "neu.ergaenzen"          // „%s“ its name
	NeuErgaenzt          ID = "neu.ergaenzt"           // „%s“ the name
	NeuNichtsNeues       ID = "neu.nichts-neues"       // the card has all of it already: „%s“ its name
	NeuZumKontakt        ID = "neu.zum-kontakt"
	NeuNichtAngelegt     ID = "neu.nicht-angelegt"
	// Kontakt austauschen (owner 2026-11-28): the app's session and the public page /t/<token> that follows it live
	TeilenAus            ID = "teilen.aus" // the app's refusals
	TeilenWeg            ID = "teilen.weg"
	TeilenVorbei         ID = "teilen.vorbei"
	TeilenFeld           ID = "teilen.feld"
	TeilenZuViele        ID = "teilen.zu-viele"
	TeilenZuOft          ID = "teilen.zu-oft"
	TeilenTitel          ID = "teilen.titel"  // the page's heading: „%s“ the first name
	TeilenWartet         ID = "teilen.wartet" // nothing released yet: „%s“ the first name
	TeilenKarte          ID = "teilen.karte"  // „%s“ the first name's genitive („Michaels“)
	TeilenKarteKnopf     ID = "teilen.karte.knopf"
	TeilenKarteWie       ID = "teilen.karte.wie"
	TeilenMobil          ID = "teilen.mobil"
	TeilenWLAN           ID = "teilen.wlan"
	TeilenWLANName       ID = "teilen.wlan.name"
	TeilenKennwort       ID = "teilen.kennwort"
	TeilenOffen          ID = "teilen.offen"
	TeilenKopieren       ID = "teilen.kopieren"
	TeilenKopiert        ID = "teilen.kopiert"
	TeilenMarkiert       ID = "teilen.markiert" // no clipboard: the text is selected
	TeilenDu             ID = "teilen.du"
	TeilenPicker         ID = "teilen.picker" // the Contact Picker (Android's Chrome)
	TeilenDatei          ID = "teilen.datei"  // a vCard file (iPhones)
	TeilenQuelleWie      ID = "teilen.quelle.wie"
	TeilenUebernommen    ID = "teilen.uebernommen"
	TeilenKeineKarte     ID = "teilen.keine-karte"
	TeilenBeendet        ID = "teilen.beendet" // „%s“ the first name
	TeilenBeendetText    ID = "teilen.beendet.text"
	TeilenAbgelaufen     ID = "teilen.abgelaufen"
	TeilenAbgelaufenText ID = "teilen.abgelaufen.text" // „%[1]s“ the first name
	TeilenWerbung        ID = "teilen.werbung"         // the footer's card about Homes (owner: „Mach übrigens auch gleich Werbung für Homes ;)“)
	TeilenMehr           ID = "teilen.mehr"
	// Kontakt austauschen rund (owner 2026-11-28): the guest's finale, the app's arrival card
	TeilenFertig    ID = "teilen.fertig"     // the finale's heading: „%s“ the first name
	TeilenNichtsDa  ID = "teilen.nichts-da"  // the app's „In meine Kontakte“ before anything came
	TeilenSchon     ID = "teilen.schon"      // decided already
	TeilenZielWeg   ID = "teilen.ziel-weg"   // the card to merge into is gone
	TeilenBuchNicht ID = "teilen.buch-nicht" // the own cards not readable
	// Kontaktdaten eintragen lassen into one's own Handy-Kontakte (owner 2026-11-28): its arrival card
	NeuAnlegenEigen  ID = "neu.anlegen.eigen"
	NeuAngelegtEigen ID = "neu.angelegt.eigen" // „%s“ the name
	NeuErgaenztEigen ID = "neu.ergaenzt.eigen" // „%s“ the name
	// Ankunft per Signal, eine Karte (owner 2026-11-28): the sender's Signal line and the arrival card on the page
	AntwortMeldungNeu ID = "antwort.meldung.neu" // bote-notify to the link's sender: „%s“ the name, „%s“ the arrival card's address
	AnkunftTitel      ID = "ankunft.titel"
	AnkunftGehoert    ID = "ankunft.gehoert" // „%s“ the own card's name
	AnkunftZusammen   ID = "ankunft.zusammen"
	AnkunftNeu        ID = "ankunft.neu"
	AnkunftLaeuft     ID = "ankunft.laeuft"
	AnkunftSpaeter    ID = "ankunft.spaeter"
	AnkunftFertig     ID = "ankunft.fertig" // the phone wrote it: „%s“ the name
	AnkunftVerworfen  ID = "ankunft.verworfen"
	AnkunftWeg        ID = "ankunft.weg"
	// Zugang anfragen (owner 2026-11-08): the public teaser's form on the domain itself
	ZugangOhneName    ID = "zugang.ohne-name"
	ZugangOhneKontakt ID = "zugang.ohne-kontakt"
	ZugangZuLang      ID = "zugang.zu-lang"
	ZugangSpaeter     ID = "zugang.spaeter" // over the limit, or the store did not take it
	ZugangFremd       ID = "zugang.fremd"   // a POST another site sent
	ZugangNichtDa     ID = "zugang.nicht-da"
	ZugangMeldung     ID = "zugang.meldung" // the Signal message to the admin: name, contact, message
	ZugangAnfragen    ID = "zugang.anfragen"
	ZugangAnfrage     ID = "zugang.anfrage" // „Zugangsanfrage von %s“
	ZugangKeine       ID = "zugang.keine"
	ZugangErledigt    ID = "zugang.erledigt"
	ZugangHinweis     ID = "zugang.hinweis"
	// Ablehnen (owner 2026-11-28, after spam): refuse a request and its sender
	ZugangAblehnen        ID = "zugang.ablehnen"
	ZugangZulassen        ID = "zugang.zulassen"
	ZugangAbgelehnt       ID = "zugang.abgelehnt"     // „Abgelehnt: %d“, the fold's summary
	ZugangAbgelehntVon    ID = "zugang.abgelehnt-von" // „%s · von %s“: when, which admin
	ZugangGetanErledigt   ID = "zugang.getan-erledigt"
	ZugangGetanAbgelehnt  ID = "zugang.getan-abgelehnt"
	ZugangGetanZugelassen ID = "zugang.getan-zugelassen"
	ZugangNurAdmins       ID = "zugang.nur-admins"
	// the frame and Start in the reader's language (owner 2026-11-18): the selection, the head, the blocks
	NavStart      ID = "nav.start"
	NavAufgaben   ID = "nav.aufgaben"
	NavAbmelden   ID = "nav.abmelden"
	NavAngemeldet ID = "nav.angemeldet" // before the login: „Angemeldet als anna“
	NavPlatte     ID = "nav.platte"
	StartClaim    ID = "start.claim"   // under the name in Start's head
	StartGut      ID = "start.gut"     // the same place while all is well on the box (owner 2026-11-27)
	StartPinWie   ID = "start.pin-wie" // Deine Geräte without one: how to get one
	// Start as clean as the app's (owner 2026-12-06)
	StartJetzt            ID = "start.jetzt"          // the hints' section, only while one wants attention
	StartAusblenden       ID = "start.ausblenden"     // a hint's ×, for a screen reader
	StartGesichertVor     ID = "start.gesichert-vor"  // a backup part gone quiet: „WhatsApp: zuletzt vor 3 Tagen gesichert“
	StartAufgabeOffen     ID = "start.aufgabe-offen"  // Deine Aufgaben's count, one
	StartAufgabenOffen    ID = "start.aufgaben-offen" // and more: „3 Aufgaben offen“
	StartBereiche         ID = "start.bereiche"       // Alles auf einen Blick
	StartSprechen         ID = "start.sprechen"       // the Sprechen tile's line: „Sag Homes …“
	ImHausNiemand         ID = "im-haus.niemand"
	ImHausDa              ID = "im-haus.da"               // „Anna und Ben da“
	ImHausEineAn          ID = "im-haus.eine-an"          // „Küche an“
	ImHausAn              ID = "im-haus.an"               // „3 Lichter an“
	ImHausAus             ID = "im-haus.aus"              // the button for one lamp
	ImHausAlleAus         ID = "im-haus.alle-aus"         // the button for all of them
	Und                   ID = "und"                      // the last „und“ of a list of names
	ArtSpitzname          ID = "art.spitzname"            // owner 2026-11-29
	ArtProfil             ID = "art.profil"               // owner 2026-11-29
	FrageSpitzMehr        ID = "frage.spitz-mehr"         // owner 2026-11-29: one closed link at the end
	FrageSpitznamen       ID = "frage.spitznamen"         // owner 2026-11-29
	FrageSpitznamenWozu   ID = "frage.spitznamen-wozu"    // owner 2026-11-29
	FrageSpitznameNeu     ID = "frage.spitzname-neu"      // owner 2026-11-29
	FrageHinzufuegen      ID = "frage.hinzufuegen"        // owner 2026-11-29
	FrageSpitznameWeg     ID = "frage.spitzname-weg"      // owner 2026-11-29
	FrageProfile          ID = "frage.profile"            // owner 2026-11-29
	FragePlattform        ID = "frage.plattform"          // owner 2026-11-29
	FrageProfilName       ID = "frage.profil-name"        // owner 2026-11-29
	FrageProfilWeg        ID = "frage.profil-weg"         // owner 2026-11-29
	FrageWeiteresProfil   ID = "frage.weiteres-profil"    // owner 2026-11-29
	FrageSpitzForm        ID = "frage.spitz-form"         // owner 2026-11-29
	FragePlattformForm    ID = "frage.plattform-form"     // owner 2026-11-29
	NeuGrundSpitzname     ID = "neu.grund.spitzname"      // owner 2026-11-29
	KontaktSpitznamen     ID = "kontakt.spitznamen"       // owner 2026-11-29
	TeilenSpitznamen      ID = "teilen.spitznamen"        // owner 2026-11-29
	TeilenProfile         ID = "teilen.profile"           // owner 2026-11-29
	Kennen                ID = "kennen.titel"             // owner 2026-11-29 (Kennengelernt)
	KennenLaeuft          ID = "kennen.laeuft"            // owner 2026-11-29 (Kennengelernt)
	KennenUeber           ID = "kennen.ueber"             // owner 2026-11-29 (Kennengelernt)
	KennenNiemand         ID = "kennen.niemand"           // owner 2026-11-29 (Kennengelernt)
	KennenUeberWahl       ID = "kennen.ueber-wahl"        // owner 2026-11-29 (Kennengelernt)
	KennenSpeichern       ID = "kennen.speichern"         // owner 2026-11-29 (Kennengelernt)
	KennenBei             ID = "kennen.bei"               // owner 2026-11-29 (Kennengelernt)
	KennenBeiBeispiel     ID = "kennen.bei-beispiel"      // owner 2026-11-29 (Kennengelernt)
	KennenVorschlag       ID = "kennen.vorschlag"         // owner 2026-11-29 (Kennengelernt)
	KennenZusatz          ID = "kennen.zusatz"            // owner 2026-11-29 (Kennengelernt)
	KennenZusatzBeispiel  ID = "kennen.zusatz-beispiel"   // owner 2026-11-29 (Kennengelernt)
	KennenUeberDu         ID = "kennen.ueber-du"          // owner 2026-11-29 (Kennengelernt)
	KennenWartet          ID = "kennen.wartet"            // owner 2026-11-29 (Kennengelernt)
	KennenGruppe          ID = "kennen.gruppe"            // owner 2026-11-29 (Kennengelernt)
	KennenOhne            ID = "kennen.ohne"              // owner 2026-11-29 (Kennengelernt)
	KennenNicht           ID = "kennen.nicht"             // owner 2026-11-29 (Kennengelernt)
	KennenZusatzForm      ID = "kennen.zusatz-form"       // owner 2026-11-29 (Kennengelernt)
	KennenSchon           ID = "kennen.schon"             // owner 2026-11-29 (Kennengelernt)
	KennenFehler          ID = "kennen.fehler"            // owner 2026-11-29 (Kennengelernt)
	KennenGesagt          ID = "kennen.gesagt"            // owner 2026-11-29 (Kennengelernt)
	Aufraeumen            ID = "aufraeumen.titel"         // owner 2026-11-29 (Kennengelernt)
	AufraeumenLink        ID = "aufraeumen.link"          // owner 2026-11-29 (Kennengelernt)
	AufraeumenWozu        ID = "aufraeumen.wozu"          // owner 2026-11-29 (Kennengelernt)
	AufraeumenNichts      ID = "aufraeumen.nichts"        // owner 2026-11-29 (Kennengelernt)
	AufraeumenAlle        ID = "aufraeumen.alle"          // owner 2026-11-29 (Kennengelernt)
	AufraeumenZeile       ID = "aufraeumen.zeile"         // owner 2026-11-29 (Kennengelernt)
	AufraeumenZeileGruppe ID = "aufraeumen.zeile-gruppe"  // owner 2026-11-29 (Kennengelernt)
	AufraeumenPasst       ID = "aufraeumen.passt"         // owner 2026-11-29 (Kennengelernt)
	AufraeumenLassen      ID = "aufraeumen.lassen"        // owner 2026-11-29 (Kennengelernt)
	AufraeumenGelassen    ID = "aufraeumen.gelassen"      // owner 2026-11-29 (Kennengelernt)
	AufraeumenGesagt      ID = "aufraeumen.gesagt"        // owner 2026-11-29 (Kennengelernt)
	AufraeumenWartet      ID = "aufraeumen.wartet"        // field bug 2026-11-30
	AufraeumenNicht       ID = "aufraeumen.nicht"         // field bug 2026-11-30
	VorschauNeu           ID = "vorschau.neu"             // owner 2026-11-30: what lands in which field
	VorschauListe         ID = "vorschau.liste"           // owner 2026-11-30: what lands in which field
	AufraeumenAnpassen    ID = "aufraeumen.anpassen"      // field bug 2026-11-30 (Anpassen statt nur Passt)
	AufraeumenUebernehmen ID = "aufraeumen.uebernehmen"   // field bug 2026-11-30 (Anpassen statt nur Passt)
	AufraeumenAbbrechen   ID = "aufraeumen.abbrechen"     // field bug 2026-11-30 (Anpassen statt nur Passt)
	AufraeumenGruppen     ID = "aufraeumen.gruppen"       // field bug 2026-11-30: the chips' legend
	AufraeumenGruppeNeu   ID = "aufraeumen.gruppe-neu"    // field bug 2026-11-30: the add field's label
	AufraeumenNameFehlt   ID = "aufraeumen.name-fehlt"    // field bug 2026-11-30
	AufraeumenNotizForm   ID = "aufraeumen.notiz-form"    // field bug 2026-11-30
	AufraeumenErledigt    ID = "aufraeumen.erledigt"      // field bug 2026-11-30: „So lassen“ can be undone
	AufraeumenDoch        ID = "aufraeumen.doch"          // field bug 2026-11-30: „So lassen“ can be undone
	GruppenTitel          ID = "gruppen-v.titel"          // owner 2026-11-30 (Gruppen verwalten)
	GruppenWozu           ID = "gruppen-v.wozu"           // owner 2026-11-30 (Gruppen verwalten)
	GruppenVKeine         ID = "gruppen-v.keine"          // owner 2026-11-30 (Gruppen verwalten)
	GruppenPerson         ID = "gruppen-v.person"         // owner 2026-11-30 (Gruppen verwalten)
	GruppenPersonen       ID = "gruppen-v.personen"       // owner 2026-11-30 (Gruppen verwalten)
	GruppenAnhaken        ID = "gruppen-v.anhaken"        // owner 2026-11-30 (Gruppen verwalten)
	GruppenLaedt          ID = "gruppen-v.laedt"          // owner 2026-11-30 (Gruppen verwalten)
	GruppenZusammenlegen  ID = "gruppen-v.zusammenlegen"  // owner 2026-11-30 (Gruppen verwalten)
	GruppenZusammenWie    ID = "gruppen-v.zusammen-wie"   // owner 2026-11-30 (Gruppen verwalten)
	GruppenZusammenTitel  ID = "gruppen-v.zusammen-titel" // owner 2026-11-30 (Gruppen verwalten)
	GruppenZweiWaehlen    ID = "gruppen-v.zwei"           // owner 2026-11-30 (Gruppen verwalten)
	GruppenZurueck        ID = "gruppen-v.zurueck"        // owner 2026-11-30 (Gruppen verwalten)
	GruppenNameWaehlen    ID = "gruppen-v.name-waehlen"   // owner 2026-11-30 (Gruppen verwalten)
	GruppenAndererName    ID = "gruppen-v.anderer-name"   // owner 2026-11-30 (Gruppen verwalten)
	GruppenNeuerName      ID = "gruppen-v.neuer-name"     // owner 2026-11-30 (Gruppen verwalten)
	GruppenVorschau       ID = "gruppen-v.vorschau"       // owner 2026-11-30 (Gruppen verwalten)
	GruppenDoppelt        ID = "gruppen-v.doppelt"        // owner 2026-11-30 (Gruppen verwalten)
	GruppenEinmal         ID = "gruppen-v.einmal"         // owner 2026-11-30 (Gruppen verwalten)
	GruppenUmbenennen     ID = "gruppen-v.umbenennen"     // owner 2026-11-30 (Gruppen verwalten)
	GruppenWerDrin        ID = "gruppen-v.wer-drin"       // owner 2026-11-30 (Gruppen verwalten)
	GruppenVLeer          ID = "gruppen-v.leer"           // owner 2026-11-30 (Gruppen verwalten)
	GruppenEntfernen      ID = "gruppen-v.entfernen"      // owner 2026-11-30 (Gruppen verwalten)
	GruppenTeilen         ID = "gruppen-v.teilen"         // owner 2026-11-30 (Gruppen verwalten)
	GruppenNeueName       ID = "gruppen-v.neue-name"      // owner 2026-11-30 (Gruppen verwalten)
	GruppenInNeue         ID = "gruppen-v.in-neue"        // owner 2026-11-30 (Gruppen verwalten)
	GruppenAndereWaehlen  ID = "gruppen-v.andere-waehlen" // owner 2026-11-30 (Gruppen verwalten)
	GruppenInAndere       ID = "gruppen-v.in-andere"      // owner 2026-11-30 (Gruppen verwalten)
	GruppenAusDieser      ID = "gruppen-v.aus-dieser"     // owner 2026-11-30 (Gruppen verwalten)
	GruppenDazuTitel      ID = "gruppen-v.dazu-titel"     // owner 2026-11-30 (Gruppen verwalten)
	GruppenSuche          ID = "gruppen-v.suche"          // owner 2026-11-30 (Gruppen verwalten)
	GruppenKeinTreffer    ID = "gruppen-v.kein-treffer"   // owner 2026-11-30 (Gruppen verwalten)
	GruppenLoeschen       ID = "gruppen-v.loeschen"       // owner 2026-11-30 (Gruppen verwalten)
	GruppenLoeschenFrage  ID = "gruppen-v.loeschen-frage" // owner 2026-11-30 (Gruppen verwalten)
	GruppenLoeschenJa     ID = "gruppen-v.loeschen-ja"    // owner 2026-11-30 (Gruppen verwalten)
	GruppenSystem         ID = "gruppen-v.system"         // owner 2026-11-30 (Gruppen verwalten)
	GruppenGibtsNicht     ID = "gruppen-v.gibts-nicht"    // owner 2026-11-30 (Gruppen verwalten)
	GruppenKeineAuswahl   ID = "gruppen-v.keine-auswahl"  // owner 2026-11-30 (Gruppen verwalten)
	GruppenSchonSo        ID = "gruppen-v.schon-so"       // owner 2026-11-30 (Gruppen verwalten)
	GruppenFehler         ID = "gruppen-v.fehler"         // owner 2026-11-30 (Gruppen verwalten)
	GruppenWirdGeaendert  ID = "gruppen-v.wird-geaendert" // owner 2026-11-30 (Gruppen verwalten)
	GruppenFortschritt    ID = "gruppen-v.fortschritt"    // owner 2026-11-30 (Gruppen verwalten)
	GruppenApp            ID = "gruppen-v.app"            // owner 2026-11-30 (Gruppen verwalten)
	GruppenFertig         ID = "gruppen-v.fertig"         // owner 2026-11-30 (Gruppen verwalten)
	GruppenNicht          ID = "gruppen-v.nicht"          // owner 2026-11-30 (Gruppen verwalten)
	GruppenWirdEine       ID = "gruppen-v.wird-eine"      // owner 2026-11-30 (Gruppen verwalten)
	GruppenKarte          ID = "gruppen-v.karte"          // owner 2026-11-30 (Gruppen verwalten)
	GruppenKarten         ID = "gruppen-v.karten"         // owner 2026-11-30 (Gruppen verwalten)
	GruppenNochmal        ID = "gruppen-v.nochmal"        // owner 2026-11-30 (Gruppen verwalten)
	NameNicht             ID = "name.nicht"               // field bug 2026-11-30
	NameLaeuft            ID = "name.laeuft"              // field bug 2026-11-30
	// Keine Namen ans Telefon (Schutz 2026-11-30, owner „Ja, alle“; kontaktantwort.NamenAnsTelefon)
	NamenPause           ID = "namen.pause"            // then „Vorname / Nachname“
	NamenPauseAufraeumen ID = "namen.pause-aufraeumen" // Namen aufräumen's hidden rows: how many
	NamenSoBei           ID = "namen.so-bei"           // the guest form: the name as the phone shows it, and who has it
	NamenSoBisher        ID = "namen.so-bisher"        // the same, a link without a sender's first name
	// The guest form's name (Namen-Entwurf 2026-11-30, owner „Ja“)
	NameAendern ID = "name.aendern" // opens the name's fields
	NameBisher  ID = "name.bisher"  // above the empty fields of a name known by its display name alone
	NameTitel   ID = "name.titel"   // the prefix's field
	NameWeitere ID = "name.weitere" // the further given names' field
	NameNeuSo   ID = "name.neu-so"  // below the fields: how the name will read
	// A name the phone did not write: both names, one tap each way (Namen-Entwurf 2026-11-30, decisions 4 and 5)
	NameKonfliktJetzt     ID = "name.konflikt-jetzt"     // what the phone has now
	NameKonfliktGast      ID = "name.konflikt-gast"      // who wrote what, a link's answer
	NameKonfliktHomes     ID = "name.konflikt-homes"     // what was to be written, Homes' own
	NameKonfliktEintragen ID = "name.konflikt-eintragen" // the button: B eintragen
	NameKonfliktLassen    ID = "name.konflikt-lassen"    // the button: A lassen
	NameKonfliktGeht      ID = "name.konflikt-geht"      // after B eintragen
	NameKonfliktGelassen  ID = "name.konflikt-gelassen"  // after A lassen
	NameKeiner            ID = "name.keiner"             // a contact without a name
	// Frisch vor dem Schreiben (owner 2026-12-01): a value's conflict, an older answer, how fresh a contact's page is
	KonfliktLeer        ID = "konflikt.leer"         // an empty value in a conflict
	KonfliktEntfernen   ID = "konflikt.entfernen"    // the button: take the phone's value away
	KonfliktLeerLassen  ID = "konflikt.leer-lassen"  // the button: leave the empty field
	AntwortAelter       ID = "antwort.aelter"        // an answer from before the name redesign, decided
	AntwortAelterOffen  ID = "antwort.aelter-offen"  // the same, not decided yet
	KarteAktualisiert   ID = "karte.aktualisiert"    // the phone was asked for the contact's card
	KarteStand          ID = "karte.stand"           // the mirror's card, and when it came
	KarteStandSicherung ID = "karte.stand-sicherung" // the same, its time not known
)

// A device's state (internal/geraetewort): one table for the pages and /napi, the
// app shows what Homes sends (the alignment of 2026-12-06)
const (
	ZustandAn               ID = "zustand.an" // a lamp, a switch, a player on
	ZustandAus              ID = "zustand.aus"
	ZustandOffen            ID = "zustand.offen" // a cover, a garage, a gate; a door's or window's contact
	ZustandZu               ID = "zustand.zu"
	ZustandOeffnet          ID = "zustand.oeffnet" // on its way: ends in „…“
	ZustandSchliesst        ID = "zustand.schliesst"
	ZustandAngehalten       ID = "zustand.angehalten"    // a cover stopped part-way
	ZustandAbgeschlossen    ID = "zustand.abgeschlossen" // a lock: its bolt, never the door (homes-android#84)
	ZustandAufgeschlossen   ID = "zustand.aufgeschlossen"
	ZustandEntriegelt       ID = "zustand.entriegelt" // a lock whose latch was pulled (HA's open), the app's word
	ZustandEntriegeltGerade ID = "zustand.entriegelt.gerade"
	ZustandSchliesstAb      ID = "zustand.schliesstab"
	ZustandSchliesstAuf     ID = "zustand.schliesstauf"
	ZustandKlemmt           ID = "zustand.klemmt"
	ZustandSpielt           ID = "zustand.spielt" // a player
	ZustandPausiert         ID = "zustand.pausiert"
	ZustandBereit           ID = "zustand.bereit" // idle or standby
	ZustandLaedt            ID = "zustand.laedt"
	ZustandHeizt            ID = "zustand.heizt" // a heating's mode
	ZustandKuehlt           ID = "zustand.kuehlt"
	ZustandAutomatisch      ID = "zustand.automatisch"
	ZustandTrocknet         ID = "zustand.trocknet"
	ZustandLueftet          ID = "zustand.lueftet"
	ZustandSoll             ID = "zustand.soll"             // before a heating's set temperature: „Soll 22 °C“
	ZustandNichtErreichbar  ID = "zustand.nichterreichbar"  // HA does not reach it
	ZustandSchlaeft         ID = "zustand.schlaeft"         // a printer HA has not reached for less than a day (drucker.Schlafzeit)
	ZustandUnbekannt        ID = "zustand.unbekannt"        // a lock HA does not know: never read as abgeschlossen; anything else is „—“
	ZustandBatterieFastLeer ID = "zustand.batteriefastleer" // the app's achtung
	ZustandBewegung         ID = "zustand.bewegung"         // a motion or occupancy sensor
	ZustandRuhig            ID = "zustand.ruhig"
	ZustandDa               ID = "zustand.da" // a presence sensor
	ZustandWeg              ID = "zustand.weg"
	ZustandNass             ID = "zustand.nass" // a moisture sensor
	ZustandTrocken          ID = "zustand.trocken"
	ZustandAlarm            ID = "zustand.alarm" // smoke, gas, CO, safety
	ZustandInOrdnung        ID = "zustand.inordnung"
	ZustandProblem          ID = "zustand.problem"
	ZustandBatterieLeer     ID = "zustand.batterieleer" // a battery's binary sensor
	ZustandVerbunden        ID = "zustand.verbunden"
	ZustandGetrennt         ID = "zustand.getrennt"
)

// A robot vacuum (internal/sauger) and the house's automations (pages
// automationen.go): the device page, the tile, the lines.
const (
	ZustandSaugt          ID = "zustand.saugt"       // a robot vacuum at work
	ZustandLaedtAkku      ID = "zustand.laedt-akku"  // a robot vacuum in its station, not full
	ZustandGeladen        ID = "zustand.geladen"     // in its station, full
	ZustandInStation      ID = "zustand.in-station"  // in its station, the battery not known
	ZustandStecktFest     ID = "zustand.steckt-fest" // a robot vacuum's error
	ZustandFaehrtHeim     ID = "zustand.faehrt-heim" // on its way back
	SaugerSaugen          ID = "sauger.saugen"       // the device page's buttons
	SaugerPause           ID = "sauger.pause"
	SaugerZurStation      ID = "sauger.zur-station"
	SaugerFinden          ID = "sauger.finden"
	SaugerStartet         ID = "sauger.startet"    // pressed: Saugen, a tile's tap
	SaugerHaeltAn         ID = "sauger.haelt-an"   // pressed: Pause
	SaugerKommtHeim       ID = "sauger.kommt-heim" // pressed: Zur Station
	SaugerPiept           ID = "sauger.piept"      // pressed: Finden
	SaugerJetzt           ID = "sauger.jetzt"      // the page's first card
	SaugerAkku            ID = "sauger.akku"
	SaugerFlaeche         ID = "sauger.flaeche"
	SaugerDauer           ID = "sauger.dauer"
	SaugerMopp            ID = "sauger.mopp"
	SaugerMoppDran        ID = "sauger.mopp-dran"
	SaugerMoppAb          ID = "sauger.mopp-ab"
	SaugerKarte           ID = "sauger.karte"
	SaugerKarteAlt        ID = "sauger.karte-alt" // the map's alt text
	SaugerKeineKarte      ID = "sauger.keine-karte"
	SaugerPflege          ID = "sauger.pflege"
	SaugerBaldTauschen    ID = "sauger.bald-tauschen" // a care part under 15 %
	SaugerPflegeHinweis   ID = "sauger.pflege-hinweis"
	SaugerFilter          ID = "sauger.filter" // the care parts
	SaugerHauptbuerste    ID = "sauger.hauptbuerste"
	SaugerSeitenbuerste   ID = "sauger.seitenbuerste"
	SaugerPflegeeinheit   ID = "sauger.pflegeeinheit"
	SaugerGewechselt      ID = "sauger.gewechselt" // a care part's button (owner 2026-12-16), its question per part, its yes and its states
	SaugerFrageFilter     ID = "sauger.frage-filter"
	SaugerFrageHaupt      ID = "sauger.frage-hauptbuerste"
	SaugerFrageSeite      ID = "sauger.frage-seitenbuerste"
	SaugerFragePflege     ID = "sauger.frage-pflegeeinheit"
	SaugerGewechseltJa    ID = "sauger.gewechselt-ja"
	SaugerSetztZurueck    ID = "sauger.setzt-zurueck"
	SaugerGleich          ID = "sauger.gleich"
	SaugerGleichHinweis   ID = "sauger.gleich-hinweis"
	SaugerGewechseltNein  ID = "sauger.gewechselt-nein"
	SaugerGewechseltLange ID = "sauger.gewechselt-lange"
	SaugerLetzte          ID = "sauger.letzte"
	SaugerLetzteFertig    ID = "sauger.letzte-fertig" // how the last clean ended
	SaugerLetzteHinweise  ID = "sauger.letzte-hinweise"
	SaugerLetzteVonHand   ID = "sauger.letzte-von-hand"
	SaugerKeineLetzte     ID = "sauger.keine-letzte"
	SaugerNichtErreichbar ID = "sauger.nicht-erreichbar"
	SaugerStummUhr        ID = "sauger.stumm-uhr"         // it says nothing since today's „%s“ (10:15), instead of its state
	SaugerStummTag        ID = "sauger.stumm-tag"         // … since an earlier day's „%s“ (SaugerStummDatum)
	SaugerStummDatum      ID = "sauger.stumm-datum"       // that day as Go's layout: „02.01.“
	SaugerStummHinweis    ID = "sauger.stumm-hinweis"     // its page: what is shown is its last word
	SaugerStecktFestZeile ID = "sauger.steckt-fest-zeile" // the live notification's line
	SaugerFertigZeile     ID = "sauger.fertig-zeile"
	SaugerTauschen        ID = "sauger.tauschen" // „Filter tauschen“ under Wartet auf dich
	SaugerNoch            ID = "sauger.noch"
	AutoTitel             ID = "auto.titel" // the page and the device page's card
	AutoMitGeraet         ID = "auto.mit-geraet"
	AutoKeine             ID = "auto.keine"
	AutoKeineImHaus       ID = "auto.keine-im-haus"
	AutoZuletzt           ID = "auto.zuletzt" // when it last ran: „zuletzt heute 07:30“
	AutoNie               ID = "auto.nie"
	AutoAus               ID = "auto.aus" // an automation that is off
	AutoAlle              ID = "auto.alle"
	AutoHinweis           ID = "auto.hinweis"
	AutoNeu               ID = "auto.neu"
	AutoSagen             ID = "auto.sagen" // the link to Sprechen
	AutoStumm             ID = "auto.stumm"
	AutoGeraetStumm       ID = "auto.geraet-stumm"
	AutoGanzesHaus        ID = "auto.ganzes-haus" // automations of no one room
	AutoSchaltet          ID = "auto.schaltet"
)

// A robot vacuum's joystick and its rooms, the Hauskarte (pages sauger.go,
// hauskarte.go; owner 2026-12-15).
const (
	SaugerFahren          ID = "sauger.fahren" // the joystick's card
	SaugerFahrenHinweis   ID = "sauger.fahren-hinweis"
	SaugerVor             ID = "sauger.vor" // the joystick's buttons, for a screen reader
	SaugerZurueck         ID = "sauger.zurueck"
	SaugerLinks           ID = "sauger.links"
	SaugerRechts          ID = "sauger.rechts"
	SaugerStopp           ID = "sauger.stopp"
	SaugerFaehrtVor       ID = "sauger.faehrt-vor" // while a button is held
	SaugerFaehrtZurueck   ID = "sauger.faehrt-zurueck"
	SaugerDrehtLinks      ID = "sauger.dreht-links"
	SaugerDrehtRechts     ID = "sauger.dreht-rechts"
	SaugerFahrenFehler    ID = "sauger.fahren-fehler"
	SaugerFahrenZuLange   ID = "sauger.fahren-zu-lange"
	SaugerSteht           ID = "sauger.steht"    // after the stop settled
	Hauskarte             ID = "hauskarte.titel" // the page
	HauskarteKeine        ID = "hauskarte.keine"
	HauskarteLink         ID = "hauskarte.link"
	RaeumeTitel           ID = "sauger.raeume"     // the rooms' card
	RaeumeNur             ID = "sauger.raeume-nur" // a room's button
	RaeumeLaeuft          ID = "sauger.raeume-laeuft"
	RaeumeKannNicht       ID = "sauger.raeume-kann-nicht"
	RaeumeOhne            ID = "sauger.raeume-ohne"
	RaeumeAdmin           ID = "sauger.raeume-admin"
	RaeumeZuordnen        ID = "sauger.raeume-zuordnen" // the mapping's card and link
	RaeumeZuordnenHinweis ID = "sauger.raeume-zuordnen-hinweis"
	RaeumeKeiner          ID = "sauger.raeume-keiner" // the mapping's empty choice
	RaeumeSpeichern       ID = "sauger.raeume-speichern"
	RaeumeSpeichert       ID = "sauger.raeume-speichert"
	RaeumeGespeichert     ID = "sauger.raeume-gespeichert"
	RaeumeStumm           ID = "sauger.raeume-stumm"
	RaeumeFehler          ID = "sauger.raeume-fehler"
)

// A device's settings (pages einstellungen.go; owner 2026-12-16).
const (
	EinstTitel     ID = "einst.titel" // a device's settings card (owner 2026-12-16)
	EinstSaugkraft ID = "einst.saugkraft"
	EinstStellt    ID = "einst.stellt" // a chip while its call runs
	EinstSetzen    ID = "einst.setzen" // a number's button
	EinstAus       ID = "einst.aus"    // a switch's state under its name
	EinstAn        ID = "einst.an"
	EinstWeg       ID = "einst.weg"
	EinstHinweis   ID = "einst.hinweis"
	OptLeise       ID = "opt.quiet" // option words: a vacuum's fan speeds, a water amount
	OptNormal      ID = "opt.normal"
	OptStark       ID = "opt.max"
	OptMaximal     ID = "opt.max-plus"
	OptWenig       ID = "opt.low"
	OptMittel      ID = "opt.medium"
	OptViel        ID = "opt.high"
	OptSehrViel    ID = "opt.ultrahigh"
)

// The devices on the Hauskarte (pages hauskarte_geraete.go; owner 2026-12-16).
const (
	HauskarteOrdnenHinweis ID = "hauskarte.ordnen-hinweis"
	HauskarteFertig        ID = "hauskarte.fertig" // leaves the edit mode
	HauskarteAblage        ID = "hauskarte.ablage" // the tray
	HauskarteAlleDa        ID = "hauskarte.alle-da"
	HauskarteSpeichert     ID = "hauskarte.speichert"
	HauskarteGewaehlt      ID = "hauskarte.gewaehlt"
	HauskartePlatzFehler   ID = "hauskarte.platz-fehler"
	HauskarteKeinePlaetze  ID = "hauskarte.keine-plaetze"
	HauskarteOrdnenAdmin   ID = "hauskarte.ordnen-admin"
	HauskarteSchalten      ID = "hauskarte.schalten" // a light's dot, for a screen reader
	HauskarteOeffnen       ID = "hauskarte.oeffnen"  // any other dot
)

// The Wi-Fi coverage on the Hauskarte (pages hauskarte_wlan.go; owner 2026-12-16).
const (
	HauskarteWLAN         ID = "hauskarte.wlan" // the chip
	HauskarteWLANLaedt    ID = "hauskarte.wlan-laedt"
	HauskarteWLANGut      ID = "hauskarte.wlan-gut"
	HauskarteWLANMittel   ID = "hauskarte.wlan-mittel"
	HauskarteWLANSchwach  ID = "hauskarte.wlan-schwach"
	HauskarteWLANGemessen ID = "hauskarte.wlan-gemessen"
	HauskarteWLANNochNie  ID = "hauskarte.wlan-noch-nie"
	HauskarteWLANFehler   ID = "hauskarte.wlan-fehler"
	HauskarteWLANBild     ID = "hauskarte.wlan-bild"
)

// Deleting a robot's map on the Hauskarte, an admin's (pages hauskarte_loeschen.go; owner 2026-12-16).
const (
	KarteLoeschen         ID = "hauskarte.karte-loeschen" // opens the confirmation
	KarteLoeschenWas      ID = "hauskarte.karte-loeschen-was"
	KarteLoeschenKarte    ID = "hauskarte.karte-loeschen-karte"
	KarteLoeschenRaeume   ID = "hauskarte.karte-loeschen-raeume"
	KarteLoeschenPlaetze  ID = "hauskarte.karte-loeschen-plaetze"
	KarteLoeschenDanach   ID = "hauskarte.karte-loeschen-danach"
	KarteLoeschenJa       ID = "hauskarte.karte-loeschen-ja"
	KarteLoeschtGerade    ID = "hauskarte.karte-loescht"
	KarteGeloescht        ID = "hauskarte.karte-geloescht"
	KarteLoeschenSaugt    ID = "hauskarte.karte-loeschen-saugt"
	KarteLoeschenBenannt  ID = "hauskarte.karte-loeschen-benannt"
	KarteLoeschenFehler   ID = "hauskarte.karte-loeschen-fehler"
	KarteLoeschenZuLange  ID = "hauskarte.karte-loeschen-zulange"
	KarteLoeschenPlatzWeg ID = "hauskarte.karte-loeschen-platz-weg"
)

// The Hauskarte's floors (pages hauskarte_etagen.go; owner 2026-12-16: „zu den Hauskarten gehört natürlich auch die Etage“).
const (
	HauskarteEtagen               ID = "hauskarte.etagen" // the chips' name, for a screen reader
	HauskarteEtageOhneKarte       ID = "hauskarte.etage-ohne-karte"
	HauskarteAndereEtage          ID = "hauskarte.andere-etage"
	HauskarteKartenEtagen         ID = "hauskarte.karten-etagen" // an admin's: which map is on which floor
	HauskarteKartenEtagenHinweis  ID = "hauskarte.karten-etagen-hinweis"
	HauskarteKarteName            ID = "hauskarte.karte-name"
	HauskarteKarteGeladen         ID = "hauskarte.karte-geladen"
	HauskarteBewahrt              ID = "hauskarte.bewahrt"
	HauskarteGrundrissAndereKarte ID = "hauskarte.grundriss-andere-karte"
	HauskarteNeuAusrichten        ID = "hauskarte.neu-ausrichten"
	HauskarteKeineEtagen          ID = "hauskarte.keine-etagen"
	HauskarteEtagenAnlegen        ID = "hauskarte.etagen-anlegen"
	HauskarteKarteOhneName        ID = "hauskarte.karte-ohne-name" // a map whose name is only the robot's number (owner 2026-12-19: „Das ist etwas verwirrend“)
	HauskarteZuletzt              ID = "hauskarte.zuletzt"
	HauskarteKeinBild             ID = "hauskarte.kein-bild"
	HauskarteKarte                ID = "hauskarte.karte"
	HauskarteKarten               ID = "hauskarte.karten"
	HauskarteGleicheEtage         ID = "hauskarte.gleiche-etage"
	HauskarteGleicheEtageKeine    ID = "hauskarte.gleiche-etage-keine"
	HauskarteLiegtAuf             ID = "hauskarte.liegt-auf"
)

// The Hauskarte as the control (pages hauskarte_blatt.go, hauskarte_einrichten.go; owner 2026-12-19: „Sehr gut. Ja.“).
const (
	HauskarteBearbeiten     ID = "hauskarte.bearbeiten" // the pencil on the map, the edit mode's title
	HauskarteRundgang       ID = "hauskarte.rundgang"   // the 3D walk through the house
	HauskarteNurHier        ID = "hauskarte.nur-hier"   // a room sheet's clean
	HauskarteGeraeteEbene   ID = "hauskarte.geraete-ebene"
	HauskarteEbenen         ID = "hauskarte.ebenen" // the layers' switch, for a screen reader
	HauskarteSchliessen     ID = "hauskarte.schliessen"
	HauskarteRaumLeer       ID = "hauskarte.raum-leer"
	HauskarteRaumMarke      ID = "hauskarte.raum-marke" // a room in the tray
	HauskarteOffen          ID = "hauskarte.offen"      // „Noch offen: … – jetzt einrichten“
	HauskarteOffenKarte     ID = "hauskarte.offen-karte"
	HauskarteOffenGrundriss ID = "hauskarte.offen-grundriss"
	HauskarteOffenGeraete   ID = "hauskarte.offen-geraete"
	HauskarteOffenRaeumeVon ID = "hauskarte.offen-raeume-von"
)

// The Hauskarte's floor plans and room photos (pages hauskarte_bilder.go; owner 2026-12-18: „Grundriss hinzufügen“, „Foto machen“).
const (
	HauskarteGrundriss            ID = "hauskarte.grundriss"
	HauskarteGrundrissHinzu       ID = "hauskarte.grundriss-hinzu"
	HauskarteGrundrissAendern     ID = "hauskarte.grundriss-aendern"
	HauskarteGrundrissEntfernen   ID = "hauskarte.grundriss-entfernen"
	HauskarteGrundrissFrage       ID = "hauskarte.grundriss-frage"
	HauskarteGrundrissHinweis     ID = "hauskarte.grundriss-hinweis"
	HauskarteGrundrissPDF         ID = "hauskarte.grundriss-pdf"
	HauskarteBildUnlesbar         ID = "hauskarte.bild-unlesbar"
	HauskarteBildGross            ID = "hauskarte.bild-gross"
	HauskarteBildFehler           ID = "hauskarte.bild-fehler"
	HauskarteHochladen            ID = "hauskarte.hochladen"
	HauskarteLaedtHoch            ID = "hauskarte.laedt-hoch"
	HauskarteVerkleinert          ID = "hauskarte.verkleinert"
	HauskarteGrundrissGespeichert ID = "hauskarte.grundriss-gespeichert"
	HauskarteGrundrissEntfernt    ID = "hauskarte.grundriss-entfernt"
	HauskarteGrundrissLiegt       ID = "hauskarte.grundriss-liegt"
	HauskarteGrundrissLose        ID = "hauskarte.grundriss-lose"
	HauskarteGrundrissOhneKarte   ID = "hauskarte.grundriss-ohne-karte"
	HauskarteAusrichten           ID = "hauskarte.ausrichten"
	HauskarteAusrichtenHinweis    ID = "hauskarte.ausrichten-hinweis"
	HauskarteAusrichtenG1         ID = "hauskarte.ausrichten-g1"
	HauskarteAusrichtenG2         ID = "hauskarte.ausrichten-g2"
	HauskarteAusrichtenK1         ID = "hauskarte.ausrichten-k1"
	HauskarteAusrichtenK2         ID = "hauskarte.ausrichten-k2"
	HauskarteAusrichtenFertig     ID = "hauskarte.ausrichten-fertig"
	HauskarteAusrichtenNeu        ID = "hauskarte.ausrichten-neu"
	HauskarteAusrichtenZurueck    ID = "hauskarte.ausrichten-zurueck"
	HauskarteAusrichtenZuNah      ID = "hauskarte.ausrichten-zu-nah"
	HauskarteAusgerichtet         ID = "hauskarte.ausgerichtet"
	HauskarteGrundrissAlt         ID = "hauskarte.grundriss-alt"
	HauskarteRaumFotos            ID = "hauskarte.raum-fotos"
	HauskarteFotoMachen           ID = "hauskarte.foto-machen"
	HauskarteFotosEins            ID = "hauskarte.fotos-eins"
	HauskarteFotosN               ID = "hauskarte.fotos-n"
	HauskarteFotoLoeschen         ID = "hauskarte.foto-loeschen"
	HauskarteFotoFrage            ID = "hauskarte.foto-frage"
	HauskarteFotoGespeichert      ID = "hauskarte.foto-gespeichert"
	HauskarteFotoGeloescht        ID = "hauskarte.foto-geloescht"
	HauskarteFotoVoll             ID = "hauskarte.foto-voll"
	ErkennenKnopf                 ID = "hauskarte.erkennen-knopf"
	ErkennenStartet               ID = "hauskarte.erkennen-startet"
	ErkennenHinweis               ID = "hauskarte.erkennen-hinweis"
	ErkennenLaedt                 ID = "hauskarte.erkennen-laedt"
	ErkennenSchaut                ID = "hauskarte.erkennen-schaut"
	ErkennenSprache               ID = "hauskarte.erkennen-sprache"
	ErkennenLaeuftSchon           ID = "hauskarte.erkennen-laeuft-schon"
	ErkennenHoehe                 ID = "hauskarte.erkennen-hoehe"
	ErkennenTuer                  ID = "hauskarte.erkennen-tuer"
	ErkennenFenster               ID = "hauskarte.erkennen-fenster"
	ErkennenTreppe                ID = "hauskarte.erkennen-treppe"
	ErkennenFehlt                 ID = "hauskarte.erkennen-fehlt"
	ErkennenBesetzt               ID = "hauskarte.erkennen-besetzt"
	ErkennenZeit                  ID = "hauskarte.erkennen-zeit"
	ErkennenKaputt                ID = "hauskarte.erkennen-kaputt"
	ErkennenRoh                   ID = "hauskarte.erkennen-roh"
	ErkennenJa                    ID = "hauskarte.erkennen-ja"
	ErkennenNein                  ID = "hauskarte.erkennen-nein"
	ErkennenDazu                  ID = "hauskarte.erkennen-dazu"
	ErkennenDazuKnopf             ID = "hauskarte.erkennen-dazu-knopf"
	ErkennenNochmal               ID = "hauskarte.erkennen-nochmal"
	ErkennenStartetNoch           ID = "hauskarte.erkennen-startet-noch"
	ErkennenStartNicht            ID = "hauskarte.erkennen-start-nicht"
	ErkennenKeines                ID = "hauskarte.erkennen-keines"
	ErkennenNurEines              ID = "hauskarte.erkennen-nur-eines"
	ErkennenGesehen               ID = "hauskarte.erkennen-gesehen"
	ErkennenGrundListe            ID = "hauskarte.erkennen-grund-liste"
	ErkennenGrundSchleife         ID = "hauskarte.erkennen-grund-schleife"
	ErkennenGrundLang             ID = "hauskarte.erkennen-grund-lang"
	ErkennenUnbrauchbar           ID = "hauskarte.erkennen-unbrauchbar"
	ErkennenSicher                ID = "hauskarte.erkennen-sicher"
	ErkennenErgaenzt              ID = "hauskarte.erkennen-ergaenzt"
	ErkennenVermutet              ID = "hauskarte.erkennen-vermutet"
	VerbindenTitel                ID = "hauskarte.verbinden-titel"
	VerbindenFrageLicht           ID = "hauskarte.verbinden-frage-licht"
	VerbindenFrageRollo           ID = "hauskarte.verbinden-frage-rollo"
	VerbindenFrageMedien          ID = "hauskarte.verbinden-frage-medien"
	VerbindenFrageMehr            ID = "hauskarte.verbinden-frage-mehr"
	VerbindenKeine                ID = "hauskarte.verbinden-keine"
	VerbindenIst                  ID = "hauskarte.verbinden-ist"
	VerbindenSind                 ID = "hauskarte.verbinden-sind"
	VerbindenVonHomes             ID = "hauskarte.verbinden-von-homes"
	VerbindenVonDir               ID = "hauskarte.verbinden-von-dir"
	VerbindenAendern              ID = "hauskarte.verbinden-aendern"
	VerbindenNicht                ID = "hauskarte.verbinden-nicht"
	VerbindenNichtMehr            ID = "hauskarte.verbinden-nicht-mehr"
	VerbindenAusblenden           ID = "hauskarte.verbinden-ausblenden"
	VerbindenVerloren             ID = "hauskarte.verbinden-verloren"
	ErkennenAuch                  ID = "hauskarte.erkennen-auch"
	ErkennenOrdnet                ID = "hauskarte.erkennen-ordnet"
	ErkennenUmbenennen            ID = "hauskarte.erkennen-umbenennen"
	ErkennenNeuerName             ID = "hauskarte.erkennen-neuer-name"
	ErkennenNameFalsch            ID = "hauskarte.erkennen-name-falsch"
	ErkennenKeinModell            ID = "hauskarte.erkennen-kein-modell"
	ErkennenRundgangWeg           ID = "hauskarte.erkennen-rundgang-weg"
	HauskarteFotoAlt              ID = "hauskarte.foto-alt"
	HauskarteBildGeaendert        ID = "hauskarte.bild-geaendert"
	HauskarteLoescht              ID = "hauskarte.loescht"
)

var de = map[ID]string{
	"einladen.text":              "Hallo, magst du mir deine Kontaktdaten geben? Trag sie hier ein, dann kommen sie in meine Kontakte. Der Link gilt 7 Tage und nur einmal: %s",
	"einladen.knopf":             "Jemanden seine Kontaktdaten eintragen lassen",
	"einladen.wozu":              "Die Person bekommt einen Link und trägt Name, Telefon, Adresse und Co. selbst ein. Du siehst es dir an, bevor es in deine Kontakte kommt.",
	"frage.neu":                  "Trag deine Kontaktdaten ein",
	"frage.neu.hinweis":          "Damit dich %s im Adressbuch hat: trag ein, was du teilen magst – nur dein Name ist nötig. Du siehst hier nur, was du selbst einträgst.",
	"frage.vor.hinweis":          "Damit %s deine Kontaktdaten richtig hat: prüf, was hier steht, ändere oder ergänze, was nicht stimmt, und schick es ab – nur dein Name ist nötig.",
	"frage.neu.haushalt":         "der Haushalt",
	"frage.neu.senden":           "Angaben senden",
	"frage.neu.ohne-name":        "Trag deinen Vor- oder Nachnamen ein.",
	"frage.neu.danke":            "Danke – %s sieht deine Angaben und übernimmt sie.",
	"frage.neu.danke.text":       "Du kannst die Seite jetzt schließen.",
	"neu.antwort":                "Neuer Kontakt: %s",
	"neu.antwort.warum":          "Hat seine Kontaktdaten selbst eingetragen. Nichts kommt ins Adressbuch, bevor du es übernimmst.",
	"neu.anlegen":                "Ins Adressbuch übernehmen",
	"neu.anlegen.laeuft":         "Legt an …",
	"neu.angelegt":               "Angelegt: %s ist jetzt im Adressbuch des Haushalts.",
	"neu.name-fest":              "Der Name kommt immer mit.",
	"neu.wer":                    "Ist das jemand, den du schon hast?",
	"neu.wer.keiner":             "Im Adressbuch hat niemand dieselbe Nummer, dieselbe E-Mail-Adresse oder einen ähnlichen Namen.",
	"neu.grund.mobil":            "gleiche Mobilnummer",
	"neu.grund.telefon":          "gleiche Telefonnummer",
	"neu.grund.mail":             "gleiche E-Mail",
	"neu.grund.name":             "ähnlicher Name",
	"neu.zusammen":               "Damit zusammenführen",
	"neu.zusammen.titel":         "Mit %s zusammenführen",
	"neu.zurueck":                "Doch nicht – zurück zur Auswahl",
	"neu.neu":                    "Keiner davon? Dann neu ins Adressbuch",
	"neu.neu.keiner":             "Neu ins Adressbuch",
	"antwort.meldung":            "%s hat die Kontaktdaten geprüft. %s",
	"antwort.meldung.jemand":     "Jemand",
	"neu.ergaenzen":              "%s damit ergänzen",
	"neu.ergaenzt":               "%s ergänzt.",
	"neu.nichts-neues":           "%s hat das alles schon.",
	"neu.zum-kontakt":            "Zum Kontakt",
	"neu.nicht-angelegt":         "Der Kontakt ließ sich gerade nicht anlegen. Versuch es gleich noch einmal.",
	"teilen.aus":                 "Teilen ist auf dieser Box gerade nicht eingerichtet: es fehlt die öffentliche Kontaktseite.",
	"teilen.weg":                 "Dieses Teilen gibt es nicht (mehr).",
	"teilen.vorbei":              "Dieses Teilen ist schon vorbei. Starte ein neues.",
	"teilen.feld":                "Ein Feld passt nicht: der Geburtstag als JJJJ-MM-TT, jedes Feld höchstens 300 Zeichen, beim WLAN der Name.",
	"teilen.zu-viele":            "Du teilst gerade schon fünfmal. Beende eins davon, dann geht es wieder.",
	"teilen.zu-oft":              "Du hast in der letzten Stunde sehr oft geteilt. Versuch es in ein paar Minuten noch einmal.",
	HauskarteWLANBild:            "Die WLAN-Karte lässt sich gerade nicht über die Karte legen, weil Home Assistant kein passendes Bild der Karte liefert. Versuch es in ein paar Minuten noch einmal.",
	"teilen.titel":               "%s möchte etwas mit dir teilen …",
	"teilen.wartet":              "%s wählt gerade aus, was geteilt wird.",
	"teilen.karte":               "%s Kontakt speichern",
	"teilen.karte.knopf":         "%s Karte speichern",
	"teilen.karte.wie":           "Dein Telefon fragt dann, ob sie in die Kontakte soll.",
	"teilen.mobil":               "Mobil",
	"teilen.wlan":                "Gast-WLAN",
	"teilen.wlan.name":           "WLAN-Name",
	"teilen.kennwort":            "Kennwort",
	"teilen.offen":               "Offenes Netz – kein Kennwort nötig.",
	"teilen.kopieren":            "Kopieren",
	"teilen.kopiert":             "Kopiert ✓",
	"teilen.markiert":            "Markiert – jetzt kopieren",
	"teilen.du":                  "Und du?",
	"teilen.picker":              "Aus deinen Kontakten wählen",
	"teilen.datei":               "Visitenkarte (.vcf) wählen",
	"teilen.quelle.wie":          "Du siehst alles, bevor du es sendest.",
	"teilen.uebernommen":         "Übernommen – schau kurz drüber, dann „Angaben senden“.",
	"teilen.keine-karte":         "In der Datei steht keine Visitenkarte.",
	"teilen.beendet":             "%s hat das Teilen beendet.",
	"teilen.beendet.text":        "Was geteilt war, ist hier nicht mehr zu sehen. Hast du den Kontakt gespeichert, bleibt er in deinem Telefon.",
	"teilen.fertig":              "Fertig! %s hat deine Daten.",
	"teilen.nichts-da":           "Es ist noch nichts angekommen.",
	"teilen.schon":               "Das ist schon erledigt.",
	"teilen.ziel-weg":            "Diesen Kontakt gibt es in deinen Kontakten nicht mehr. Leg ihn neu an.",
	"teilen.buch-nicht":          "Deine Kontakte ließen sich gerade nicht lesen. Versuch es gleich noch einmal.",
	"neu.anlegen.eigen":          "In meine Kontakte",
	"neu.angelegt.eigen":         "Übernommen – dein Telefon trägt %s ein, sobald die Homes-App darauf läuft.",
	"neu.ergaenzt.eigen":         "Übernommen – dein Telefon ergänzt %s, sobald die Homes-App darauf läuft.",
	"antwort.meldung.neu":        "%s hat sich eingetragen. %s",
	"ankunft.titel":              "Neuer Kontakt",
	"ankunft.gehoert":            "Gehört zu %s?",
	"ankunft.zusammen":           "Zusammenführen",
	"ankunft.neu":                "Neu anlegen",
	"ankunft.laeuft":             "Übernimmt …",
	"ankunft.spaeter":            "Später",
	"ankunft.fertig":             "%s ist in deinen Kontakten.",
	"ankunft.verworfen":          "Verworfen – nichts kam in deine Kontakte.",
	"ankunft.weg":                "Diese Antwort gibt es nicht mehr.",
	"teilen.abgelaufen":          "Das Teilen ist abgelaufen.",
	"teilen.abgelaufen.text":     "%[1]s hat 30 Minuten lang geteilt, die Zeit ist um. Brauchst du noch etwas, bitte %[1]s, es noch einmal zu teilen.",
	"teilen.werbung":             "Geteilt mit Homes – das Zuhause der ganzen Familie, auf eurer eigenen Box statt in fremden Clouds.",
	"teilen.mehr":                "Mehr erfahren →",
	NavStart:                     "Start",
	NavAufgaben:                  "Deine Aufgaben",
	NavAbmelden:                  "Abmelden",
	NavAngemeldet:                "Angemeldet als",
	NavPlatte:                    "Platte erfassen",
	"modul.familie":              "Familie", // then the areas of modul.Katalog that are no module's title (ADR 0001 §13)
	"bereich.rezepte":            "Rezepte",
	"bereich.discogs":            "Discogs",
	"bereich.archiv":             "Dein Archiv",
	"bereich.box":                "Box",
	"bereich.apps":               "Apps",
	"bereich.ausloeser":          "Auslöser",
	"bereich.austausch":          "Kontakt teilen", // the app's tile, one line in a third of a phone (owner field feedback 2026-12-07)
	"bereich.homes":              "Homes",
	"box.telefone":               "Telefone", // Box → Haushalt: the paired phones; „Geräte“ are Home Assistant's
	StartClaim:                   "Dein Zuhause, klar im Blick.",
	StartGut:                     "Deinem Zuhause geht es gut.",
	StartPinWie:                  "Tippe unter Geräte bei einem Gerät auf ☆, dann erscheint es hier.",
	StartJetzt:                   "Jetzt",
	StartAusblenden:              "Ausblenden",
	StartGesichertVor:            "%s: zuletzt vor %d Tagen gesichert",
	StartAufgabeOffen:            "1 Aufgabe offen",
	StartAufgabenOffen:           "%d Aufgaben offen",
	StartBereiche:                "Alles auf einen Blick",
	StartSprechen:                "Sag %s …",
	ImHausNiemand:                "Niemand zu Hause",
	ImHausDa:                     "%s da",
	ImHausEineAn:                 "%s an",
	ImHausAn:                     "%d Lichter an",
	ImHausAus:                    "Aus",
	ImHausAlleAus:                "Alle aus",
	Und:                          "und",
	"meine-daten.titel":          "Meine Daten",
	"meine-daten.mehr":           "Was von dir auf die Box kommt, und wann zuletzt",
	"meine-daten.da":             "Was ankommt",
	"meine-daten.wege":           "So kommt mehr dazu",
	"meine-daten.nach":           "still nach %s",
	"meine-daten.selbst":         "kommt, wenn du etwas schickst",
	"meine-daten.zahl":           "die Box zählt nur, sie sieht keine Uhrzeit",
	"meine-daten.wartet":         "öffne dein Archiv, dann liest es sie",
	"meine-daten.fehler":         "hängt: ",
	"meine-daten.stumm":          "Dein Archiv sagt gerade nicht, wann zuletzt etwas kam. Später noch einmal schauen.",
	"meine-daten.scannen":        "Dokumente → Stapel scannen",
	"meine-daten.ordner":         "Dateien in den Ordner „%s“ auf dem Netzlaufwerk legen",
	"meine-daten.mail-dok":       "Briefe und Rechnungen per Mail an %s schicken",
	"meine-daten.teilen":         "Ein Foto oder PDF auf dem Handy teilen → Homes",
	"meine-daten.takeout":        "Den Standortverlauf aus Google Takeout auf dem Handy teilen → Homes",
	"meine-daten.still.whatsapp": "die Homes-App öffnen: läuft die Sicherung noch?",
	"meine-daten.still.signal":   "die Homes-App öffnen: läuft die Sicherung noch?",
	"meine-daten.still.sms":      "die Homes-App öffnen: läuft die Sicherung noch?",
	"meine-daten.still.mail":     "im Archiv das Postfach prüfen",
	"meine-daten.still.standort": "auf dem Handy prüfen, ob der Standort an ist",
	"daten.in-der-app":           "in der Homes-App einschalten",
	"daten.teilen":               "Export auf dem Handy teilen → „Ins Archiv“",
	"daten.mail":                 "Trag dein Postfach einmal im Archiv ein; es holt dann jede Stunde neue Mails.",
	"daten.schluessel":           "Schlüssel im Archiv eintragen",
	"daten.welche":               "Signal-Passphrase, WhatsApp-Schlüssel und Postfach",
	"daten.bitwarden":            "Leg Archiv-Passwort, Signal-Passphrase und WhatsApp-Schlüssel auch in Bitwarden ab: wer einen verliert, kann diese Sicherungen nicht mehr lesen.",
	"daten.nie.titel":            "Was nie ins Archiv kommt",
	"daten.wechsel":              "Auf dem neuen Handy die Homes-App installieren und mit deinem Namen koppeln.\nIn der Homes-App: Mehr → Daten sichern → „Sicherung zurückholen“. Für Signal einen Ordner wählen, etwa „Dokumente/Signal“. WhatsApp vorher installieren, aber noch nicht öffnen, und den Ordner „Android/media/com.whatsapp/WhatsApp“ freigeben (gibt es ihn noch nicht: „Android/media“).\nSignal neu installieren, bei der Einrichtung „Aus Sicherung wiederherstellen“ wählen, die Datei auswählen und die 30-stellige Passphrase aus Bitwarden eingeben. WhatsApp öffnen, mit derselben Nummer anmelden und „Wiederherstellen“ wählen.",
	"daten.wechsel.medien":       "Die Sicherung kommt nur zurück, während dein Archiv offen ist: die Homes-App hat sie auf dem Handy für dein Archiv verschlüsselt, und nur das offene Archiv kann sie öffnen. Die App überschreibt nichts, ohne zu fragen.",
	"daten.nie":                  "Nachrichten, die sich selbst löschen, und Fotos oder Videos zur einmaligen Ansicht: sie stehen in keiner Sicherung.",
	"modul.geraete":              "Geräte",
	"modul.energie":              "Energie",
	"modul.sprechen":             "Sprechen",
	"modul.kalender":             "Kalender",
	"modul.kontakte":             "Kontakte",
	"modul.konto":                "Homes-Konto",
	"modul.einkauf":              "Einkauf",
	"modul.notizen":              "Notizen",
	"modul.dokumente":            "Dokumente",
	"modul.musik":                "Musik",
	"modul.podcasts":             "Podcasts",
	"modul.hoerbuecher":          "Hörbücher und Podcasts",
	"modul.gesehen":              "Gesehen & Gehört",
	"modul.sicherung":            "Daten sichern",
	"modul.standort":             "Standortverlauf",
	"modul.netzlaufwerk":         "Netzlaufwerk",
	"modul.werkstatt":            "Werkstatt",
	"modul.nutzung":              "Was wird genutzt",
	"modul.auftraege":            "Aufträge",
	"modul.fotos":                "Fotos",
	"modul.passwoerter":          "Passwörter",
	"modul.filme":                "Filme und Musik",

	SpurFehlt:           "auf dieser Box nicht eingerichtet",
	SpurAus:             "ausgeschaltet",
	SpurAngefordert:     "angefordert",
	SpurWartet:          "wartet auf Freigabe",
	SpurAbgelehnt:       "abgelehnt",
	SpurEingerichtet:    "wird eingerichtet",
	Anfordern:           "Hier anfordern",
	Anfordernd:          "Wird angefordert …",
	SpurenTitel:         "Gibt es hier noch nicht",
	SpurenHinweis:       "Das kann Homes, auf dieser Box aber noch nicht. Fordere es an, dann sieht es der Admin.",
	SpurenStandNicht:    "Ob es schon jemand angefordert hat, lässt sich gerade nicht lesen.",
	AnfordernNicht:      "Die Anfrage ließ sich gerade nicht aufschreiben. Versuch es später noch einmal.",
	AnfordernStumm:      "Die Box hat nicht rechtzeitig geantwortet. Schau gleich nach, ob die Anfrage angekommen ist, bevor du es noch einmal versuchst.",
	AnfordernGibtsNicht: "Das gibt es hier schon, oder es gibt es gar nicht.",
	AnfordernKeinLaib:   "Diese Box nimmt noch keine Anfragen an.",
	GrundAus:            "Auf dieser Box ausgeschaltet.",
	GrundBraucht:        "Ausgeschaltet, weil es „%s“ braucht, und das ist hier ausgeschaltet.",
	ModulSeiteTitel:     "Was Homes kann",
	ModulAn:             "an",
	ModulDienst:         "Dienst",
	ModulStand:          "Stand",
	ModulWunsch:         "Anfrage",
	WunschVon:           "%s, angefragt von %s seit %s",
	AusVorschlagen:      "Ausschalten vorschlagen",
	AnVorschlagen:       "Wieder einschalten vorschlagen",
	Vorschlagend:        "Wird vorgeschlagen …",
	Vorgeschlagen:       "Vorgeschlagen. Der Vorschlag wartet in Laibs Inbox auf Freigabe.",
	ZurInbox:            "Zur Inbox",
	VorschlagNicht:      "Laib hat den Vorschlag nicht angenommen. Versuch es später noch einmal; sonst weiß laib diag mehr.",
	VorschlagStumm:      "Laib hat nicht rechtzeitig geantwortet. Schau in Laibs Inbox nach, ob der Vorschlag angekommen ist, bevor du es noch einmal versuchst.",
	VorschlagKeinLaib:   "Diese Box nimmt diesen Vorschlag noch nicht an: Laib braucht dafür ein Update.",
	GrundVorschlagAus:   "%s verschwindet aus Homes und der App.",
	GrundVorschlagAn:    "%s kommt in Homes und die App zurück.",
	NichtSchaltbar:      "Dieses Modul lässt sich noch nicht ausschalten.",
	ModuleSeite:         "Module",
	Geraete:             "Deine Geräte",
	GeraeteAlle:         "Alle →",
	GeraeteHinweis:      "Tippen schaltet, lange drücken öffnet das Gerät.",
	GeraeteSchaltet:     "schaltet …",
	BoxWeg:              "Box nicht erreichbar – versucht es wieder …",
	Stand:               "Stand %s",
	TorOeffnen:          "%s öffnen?",
	TorJa:               "Öffnen",
	TorNein:             "Abbrechen",
	Farbe:               "Farbe",
	FarbeWarmweiss:      "Warmweiß",
	FarbeNeutral:        "Neutral",
	FarbeKaltweiss:      "Kaltweiß",
	FarbeRot:            "Rot",
	FarbeOrange:         "Orange",
	FarbeGelb:           "Gelb",
	FarbeGruen:          "Grün",
	FarbeBlau:           "Blau",
	FarbeLila:           "Lila",
	FarbePink:           "Pink",
	StandortOeffnen:     "Zeitleiste öffnen",
	StandortZuletzt:     "Verbunden · zuletzt aufgezeichnet %s",
	StandortEinschalten: "Noch ist kein Punkt angekommen. Schalte in der Homes-App unter „Standortverlauf“ die Aufzeichnung ein.",
	Aufgabe:             "%s auf dem Handy einrichten",
	MitApp:              "Mit der App „%s“.",
	HomesApp:            "Homes-App",
	AppLaden:            "Lade die App „%s“ aufs Handy.",
	Laden:               "App laden",
	Oeffnen:             "Öffnen",
	Anleitung:           "Ausführliche Anleitung",
	Eingerichtet:        "Ist eingerichtet",
	Hakt:                "Hakt ab …",
	Weiteres:            "Auf einem weiteren Gerät einrichten",
	GesehenAm:           "Erledigt, gesehen am %s",
	HakenNicht:          "Das ließ sich gerade nicht abhaken. Versuch es gleich noch einmal.",
	Offen:               "%d offen",
	Hallo:               "Hallo %s",
	Benutzername:        "Dein Benutzername:",
	Schritte:            "Deine nächsten Schritte",
	AllesFertig:         "Alles eingerichtet.",
	ZurStartseite:       "Weiter zur Startseite",
	GrundDienst:         "Auf dieser Box läuft %s nicht.",

	"schritt.anmelden":                "Trag als Server-Adresse {adresse} ein und melde dich mit deinem Benutzernamen und Passwort an.",
	"schritt.fotos":                   "Trag als Server-Adresse {adresse} ein, tippe auf „Mit Familienkonto anmelden“ und melde dich an.",
	"schritt.fotos-sichern":           "Schalte unter „Sicherung“ ein, dass neue Fotos von selbst auf die Box kommen.",
	"schritt.tresor":                  "Wähle „Selbst gehostet“, trag {adresse} ein und melde dich mit „Single Sign-On“ und deinem Familienkonto an.",
	"schritt.tresor-passwort":         "Beim ersten Mal legst du ein Master-Passwort fest. Das kennst nur du, niemand kann es zurücksetzen: Schreib es auf.",
	"schritt.signal":                  "Tippe unten auf „Öffnen“ und schreib „Hallo“. {name} antwortet, sobald ein Admin dich einmal freigegeben hat.",
	"schritt.homes-android":           "Android fragt beim ersten Mal, ob dein Browser Apps installieren darf: Tippe auf „Einstellungen“, erlaube es, geh zurück und tippe auf „Installieren“. Warnt Play Protect, tippe auf „Trotzdem installieren“.",
	"schritt.homes":                   "Öffne die App, trag {adresse} ein und tippe auf „Koppeln“. Melde dich an, tippe auf der Seite auf „Koppeln“ und in der App noch einmal auf „Koppeln“.",
	"schritt.homes-iphone":            "iPhone: Öffne {adresse} in Safari, tippe auf „Teilen“ und dann auf „Zum Home-Bildschirm“.",
	"musik.dazu":                      "Hinzufügen",
	"musik.handy":                     "Auf dem Handy: Lieder oder ein ganzes Album als ZIP teilen und Homes wählen.",
	"musik.computer":                  "Am Computer, zu Hause: in den Ordner „musik-eingang“ auf dem Netzlaufwerk legen.",
	"musik.wird-einsortiert":          "wird einsortiert …",
	"musik.dauert":                    "Das dauert länger als sonst; sobald es fertig ist, bekommst du eine Nachricht.",
	"musik.fertig":                    "fertig: %s in der Musik",
	"musik.nicht":                     "nicht übernommen",
	"musik.platten":                   "Platten",
	"musik.platte-erfassen":           "Platte erfassen",
	"musik.wunschliste":               "Wunschliste",
	"musik.discogs-verbunden":         "Discogs: verbunden mit „%s“",
	"musik.discogs-verbinden":         "Mit Discogs verbinden",
	"musik.discogs-bringt":            "dann erfasst du Platten mit einem Foto in deine Sammlung.",
	"kalender.bearbeiten":             "Neue Termine und Änderungen machst du auf dem Handy im Haushalts-Kalender oder über den Boten.",
	"kontakte.bearbeiten":             "Neue Kontakte und Änderungen machst du auf dem Handy in den Haushalts-Kontakten oder über den Boten.",
	"kontakte.suchen":                 "Name, Nummer, E-Mail",
	"kontakte.leer":                   "Im Adressbuch steht noch niemand.",
	"kontakte.keiner":                 "Kein Kontakt passt zu „%s“.",
	"kontakte.seg.haushalt":           "Haushalt",
	"kontakte.seg.meine":              "Meine",
	"kontakte.wie":                    "Wie das funktioniert",
	"kontakte.pfad":                   "Wo du bist",
	"kontakte.adressbuch":             "Adressbuch",
	"kontakt.dokumente":               "Dokumente in Paperless",
	"kontakt.nachrichten":             "Nachrichten im Archiv",
	"kontakt.dokumente-kurz":          "Dokumente",
	"kontakt.nachrichten-kurz":        "Nachrichten",
	"kontakt.kein-paperless":          "Auf dieser Box gibt es kein Paperless.",
	"kontakt.kein-archiv":             "Für dich gibt es auf dieser Box noch kein Archiv für Nachrichten.",
	"kontakt.archiv-daheim":           "Dein Archiv öffnet sich nur zu Hause im WLAN; gerade bist du unterwegs.",
	"kontakt.fotos":                   "Fotos in Immich",
	"kontakt.fotos-kurz":              "Fotos",
	"kontakt.kein-immich":             "Auf dieser Box gibt es kein Immich.",
	"kontakt.keine-nachrichten":       "Zu diesem Kontakt ist keine Nummer und keine Mail-Adresse bekannt, also keine Nachrichten.",
	"kontakt.keine-fotos":             "Zu diesem Kontakt gibt es in Immich keine Person, also keine Fotos.",
	"meine-kontakte":                  "Meine Kontakte",
	"meine-kontakte.hinweis":          "Deine eigenen Handy-Kontakte; nur du siehst sie. Ändern kannst du sie auf dem Handy.",
	"meine-kontakte.leer":             "Dein Handy hat noch keine Kontakte geschickt. In der Homes-App: Kontakte übertragen.",
	"meine-kontakte.weg":              "Diesen Kontakt gibt es in deinen Handy-Kontakten nicht mehr.",
	"meine-kontakte.recht":            "Dem Immich-Schlüssel von Homes fehlt diese Berechtigung: %s. Ohne sie bekommen neue Kontakte keine Person in Immich, doppelte Personen bleiben getrennt, oder die Bilder deiner Kontakte kommen nicht als Vorschlag. In Immich: oben rechts dein Bild → Kontoeinstellungen → API-Schlüssel, beim Schlüssel „Homes“ auf Bearbeiten tippen und sie ankreuzen.",
	"dieselbe":                        "Dieselbe Person?",
	"dieselbe.hinweis":                "Immich hält diese Gesichter für ähnlich. Sagst du Ja, führt Homes beide in Immich zu einer Person zusammen. Ein Nein merkt sich Homes, dann fragt es nicht wieder. Nur du siehst diese Seite.",
	"dieselbe.leer":                   "Gerade gibt es nichts zu fragen. Homes schaut jede Stunde in Immich nach ähnlichen Gesichtern.",
	"dieselbe.ohne-name":              "ohne Namen",
	"dieselbe.ja":                     "Ja, dieselbe Person",
	"dieselbe.ja.laeuft":              "Führt zusammen …",
	"dieselbe.nein":                   "Nein",
	"dieselbe.nein.laeuft":            "Merkt es sich …",
	"dieselbe.spaeter":                "Überspringen",
	"dieselbe.spaeter.laeuft":         "Schiebt nach hinten …",
	"dieselbe.zusammen":               "Zusammengeführt: Die Fotos gehören jetzt zu %s.",
	"dieselbe.gemerkt":                "Gemerkt: Nach diesen beiden fragt Homes nicht wieder.",
	"dieselbe.hinten":                 "Übersprungen: Dieser Vorschlag kommt am Ende wieder.",
	"dieselbe.weiter":                 "‹ Zurück zur Liste",
	"dieselbe.weg":                    "Diesen Vorschlag gibt es nicht mehr. Hier sind die aktuellen.",
	"dieselbe.nicht":                  "Immich hat die beiden nicht zusammengeführt, weil es eine davon nicht mehr gibt. Nichts wurde geändert.",
	"dieselbe.stumm":                  "Immich hat gerade nicht geantwortet, nichts wurde zusammengeführt. Versuch es gleich noch einmal.",
	"dieselbe.orte":                   "Orte: %s",
	"dieselbe.mit":                    "Auch dabei: %s",
	"dieselbe.immich":                 "Alle Fotos von %s in Immich",
	"dieselbe.immich.ohne":            "Alle Fotos dieses Gesichts in Immich",
	"dieselbe.foto":                   "Das ganze Foto in Immich",
	"dieselbe.aufgabe":                "%s in Immich prüfen",
	"dieselbe.aufgabe.warum":          "Immich hält Gesichter für dieselbe Person oder fragt, ob ein Kontaktbild passt. Ein Ja führt sie zusammen.",
	"ist-das":                         "Ist das …?",
	"ist-das.hinweis":                 "Das Bild aus deinem Handy-Kontakt, daneben die Person, der Immich das Gesicht darauf zuordnet. Erst dein Ja führt sie zusammen.",
	"ist-das.frage":                   "Ist das %s?",
	"ist-das.kontaktbild":             "Bild im Kontakt",
	"ist-das.ja":                      "Ja, das ist %s",
	"ist-das.kein-foto":               "Kein Foto von %s",
	"ist-das.kein-foto.laeuft":        "Nimmt das Bild heraus …",
	"ist-das.nein.gemerkt":            "Gemerkt: Homes hat das Bild aus Immich genommen und fragt nach dieser Person nicht wieder.",
	"ist-das.kein-foto.gemerkt":       "Gemerkt: Homes hat das Bild aus Immich genommen und nimmt es nicht wieder.",
	"ist-das.stumm":                   "Immich hat gerade nicht geantwortet, nichts wurde geändert. Versuch es gleich noch einmal.",
	"wer-ist-das":                     "Wer ist das?",
	"wer-ist-das.hinweis":             "Oft auf deinen Fotos, aber noch ohne Namen. Der Name gilt in Immich; heißt dort schon jemand so, führt Homes beide zusammen.",
	"wer-ist-das.name":                "Name",
	"wer-ist-das.speichern":           "Speichern",
	"wer-ist-das.speichern.laeuft":    "Speichert …",
	"wer-ist-das.unbekannt":           "Kenne ich nicht",
	"wer-ist-das.unbekannt.laeuft":    "Merkt es sich …",
	"wer-ist-das.kein-mensch":         "Kein Mensch",
	"wer-ist-das.kein-mensch.laeuft":  "Blendet aus …",
	"wer-ist-das.ausgeblendet":        "Ausgeblendet.",
	"wer-ist-das.rueckgaengig":        "Rückgängig",
	"wer-ist-das.rueckgaengig.laeuft": "Holt zurück …",
	"wer-ist-das.wieder-da":           "Wieder da: Das Gesicht ist in Immich wieder zu sehen, und Homes fragt wieder danach.",
	"wer-ist-das.vorschlag":           "Sieht aus wie %s aus deinen Kontakten.",
	"wer-ist-das.vorschlag.ja":        "Ja, das ist %s",
	"familie.eintragen":               "Beziehung eintragen",
	"familie":                         "Familie",
	"familie.von":                     "von",
	"familie.angeheiratet":            "angeheiratet",
	"familie.ehemals-angeheiratet":    "ehemals angeheiratet",
	"familie.fragen":                  "Wer ist wer? Offene Fragen: %d ›",
	"familie.ich-frage":               "Welche Karte bist du? Von dir aus zeigt Homes deine Familie.",
	"familie.das-bin-ich":             "Das bin ich",
	"familie.ich-gesagt":              "Gespeichert: von dir aus zeigt Homes jetzt deine Familie.",
	"familie.im-haushalt":             "Familien-Adressbuch",
	"familie.auf-dem-handy":           "dein Handy",
	"familie.leer":                    "Noch steht niemand hier. Tipp unten auf „Weiter“ und sag, wie jemand zu dir steht.",
	"familie.weitere":                 "Weitere",
	"familie.alle-linien":             "Alle Beziehungen (%d)",
	"familie.ist-von":                 "ist %s von %s",
	"familie.du":                      "Du",
	"familie.generation":              "Generation %+d",
	"familie.dazu":                    "Jemanden eintragen",
	"familie.oeffnet":                 "Öffnet …",
	"familie.weiter":                  "Weiter",
	"familie.neu-name":                "Neue Person: Name",
	"familie.neu":                     "Neu anlegen",
	"familie.weg-person":              "Diese Person gibt es in deinen Adressbüchern nicht mehr.",
	"familie.fuer-dich":               "Für dich: %s",
	"familie.erst-ich":                "Sag Homes zuerst, welche Karte du bist:",
	"familie.gespeichert":             "Gespeichert:",
	"familie.ins-haushalt":            "im Adressbuch der Familie (alle sehen es).",
	"familie.ins-familie":             "in deinem Adressbuch „Familie“, nur für dich.",
	"familie.aufs-handy":              "Dein Handy trägt es beim nächsten Abgleich ein.",
	"familie.entfernt":                "Entfernt.",
	"familie.weissnicht-gesagt":       "Du hast gesagt: Weiß ich nicht. Homes fragt nicht danach.",
	"familie.entfernen":               "Entfernen",
	"familie.entfernt-laeuft":         "Entfernt …",
	"familie.wie-zu":                  "Wie steht %s zu …",
	"familie.neu-option":              "Neue Person (Name unten) …",
	"familie.ist":                     "%s ist …",
	"familie.andere-rolle":            "Andere Rolle",
	"familie.genauer":                 "Genauer: früher, Stief-, Halb-, eigene Worte",
	"familie.genauer-hinweis":         "Gilt für die Rolle oben. „früher“ für Partner/in und die angeheiratete Familie, „Stief-“ für Mutter/Vater, Kind und Geschwister, „Halb-“ für Geschwister.",
	"familie.frueher":                 "früher (Ex-)",
	"familie.stief":                   "Stief-",
	"familie.halb":                    "Halb-",
	"familie.auch":                    "und außerdem",
	"familie.andere":                  "Andere …",
	"familie.andere-platz":            "z. B. Trauzeugin, aus dem Chor",
	"familie.nur-handy":               "Deine eigenen Worte kommen nur auf dein Handy, nie ins Adressbuch der Familie.",
	"familie.von-jemand":              "%s ist … von jemand anderem",
	"familie.rolle":                   "Rolle",
	"familie.von-wem":                 "von",
	"familie.von-beispiel":            "Zum Beispiel: Partner/in von Thomas; früher Partner/in von Peter.",
	"familie.speichern":               "Speichern",
	"familie.weissnicht":              "Weiß ich nicht",
	"familie.wie":                     "Deine Familie steht in deinen eigenen Adressbüchern: zwischen zwei Karten des Familien-Adressbuchs dort (alle sehen es), sonst in deinem Adressbuch „Familie“, nur für dich, und auf deinem Handy. Was jemand über andere für dich ist, liest Homes aus den Beziehungen; gespeichert wird es nicht. Das geht auch ohne Archiv.",
	"familie.generation.0":            "Urgroßeltern",
	"familie.generation.1":            "Großeltern",
	"familie.generation.2":            "Eltern",
	"familie.generation.3":            "Deine Generation",
	"familie.generation.4":            "Kinder",
	"familie.generation.5":            "Enkel",
	"familie.weg.E":                   "Mutter/Vater",
	"familie.weg.K":                   "Kind",
	"familie.weg.P":                   "Partner/in",
	"familie.weg.G":                   "Geschwister",
	"familie.weg.GG":                  "Geschwister",
	"familie.weg.EE":                  "Großeltern",
	"familie.weg.EEE":                 "Urgroßeltern",
	"familie.weg.EEEE":                "Ururgroßeltern",
	"familie.weg.KK":                  "Enkel/in",
	"familie.weg.KKK":                 "Urenkel/in",
	"familie.weg.EG":                  "Onkel/Tante",
	"familie.weg.EGP":                 "Onkel/Tante (angeheiratet)",
	"familie.weg.EEG":                 "Großonkel/Großtante",
	"familie.weg.EEGP":                "Großonkel/Großtante (angeheiratet)",
	"familie.weg.GK":                  "Neffe/Nichte",
	"familie.weg.PGK":                 "Neffe/Nichte (angeheiratet)",
	"familie.weg.GKK":                 "Großneffe/Großnichte",
	"familie.weg.EGK":                 "Cousin/e",
	"familie.weg.EEGK":                "Onkel/Tante 2. Grades",
	"familie.weg.EGKK":                "Neffe/Nichte 2. Grades",
	"familie.weg.EEGKK":               "Cousin/e 2. Grades",
	"familie.weg.PE":                  "Schwiegereltern",
	"familie.weg.KP":                  "Schwiegerkind",
	"familie.weg.PG":                  "Schwager/Schwägerin",
	"familie.weg.GP":                  "Schwager/Schwägerin",
	"familie.weg.PGP":                 "Schwippschwager/-schwägerin",
	"familie.weg.GPG":                 "Schwippschwager/-schwägerin",
	"familie.weg.X":                   "Ex-Partner/in",
	"wer-ist-wer":                     "Wer ist wer?",
	"wer-ist-wer.dieselbe":            "Ist %s %s derselbe Mensch wie %s in deiner Familie?",
	"wer-ist-wer.ich":                 "Bist das du: %s %s?",
	"wer-ist-wer.im-haushalt":         "im Adressbuch der Familie",
	"wer-ist-wer.auf-dem-handy":       "auf deinem Handy",
	"wer-ist-wer.in-familie":          "in deiner Familie (nur für dich)",
	"wer-ist-wer.warum":               "Gleich: %s.",
	"wer-ist-wer.grund.mobil":         "die Handynummer",
	"wer-ist-wer.grund.mail":          "die E-Mail-Adresse",
	"wer-ist-wer.grund.name":          "der Name",
	"wer-ist-wer.ja":                  "Ja, derselbe",
	"wer-ist-wer.nein":                "Nein, zwei Menschen",
	"wer-ist-wer.nicht-ich":           "Nein, das bin ich nicht",
	"wer-ist-wer.spaeter":             "Später",
	"wer-ist-wer.laeuft":              "Speichert …",
	"wer-ist-wer.ja-gesagt":           "Gespeichert: %s und %s sind ein Mensch.",
	"wer-ist-wer.ich-gesagt":          "Gespeichert: %s bist du.",
	"wer-ist-wer.nein-gesagt":         "Gespeichert: %s ist ein anderer Mensch. Homes fragt nicht wieder.",
	"wer-ist-wer.spaeter-gesagt":      "Gut, Homes fragt in einer Woche wieder.",
	"wer-ist-wer.weg":                 "Diese Frage ist schon beantwortet oder eine der Karten ist weg. Hier stehen die übrigen.",
	"wer-ist-wer.nicht-gespeichert":   "Das konnte Homes gerade nicht speichern: das Adressbuch antwortet nicht. Versuch es gleich noch einmal.",
	"wer-ist-wer.nicht":               "Homes kann deine Adressbücher gerade nicht lesen. Versuch es gleich noch einmal.",
	"wer-ist-wer.leer":                "Gerade gibt es nichts zu fragen. Wenn Homes nicht sicher weiß, ob zwei Karten ein Mensch sind, fragt es hier.",
	"wer-ist-wer.selbst":              "%d Karten hat Homes eben selbst verbunden: gleiche Handynummer oder E-Mail-Adresse und ein passender Name.",
	"wer-ist-wer.wie":                 "Deine Familie hat ein eigenes Adressbuch „Familie“, nur für dich. Homes verbindet eine Karte dort mit derselben Person im Adressbuch der Familie und auf deinem Handy nur, wenn Handynummer oder E-Mail-Adresse eindeutig gleich sind und der Name passt. Alles andere fragt es dich, nie nur wegen eines gleichen Namens: zwei Thomas bleiben zwei.",
	"netz.beziehungen":                "Beziehungen",
	"netz.nur-im-archiv":              "Beziehungen stehen hier gerade nur. Ändern kannst du sie bald hier, bei der Person.",
	"netz.ex":                         "Ex-%s",
	"netz.halb":                       "Halbgeschwister",
	"netz.stief.eltern":               "Stiefmutter/-vater",
	"netz.stief.kind":                 "Stiefkind",
	"netz.stief.geschwister":          "Stiefgeschwister",
	"netz.im-archiv":                  "Dein Netzwerk im Archiv ›",
	"gruppen":                         "Gruppen",
	"gruppen.keine":                   "Noch in keiner Gruppe.",
	"gruppen.alle":                    "Alle",
	"gruppen.leer":                    "In dieser Gruppe ist niemand.",
	"gruppe.dazu":                     "Zu Gruppe hinzufügen",
	"gruppe.beispiel":                 "z. B. Stammtisch",
	"gruppe.dazu.knopf":               "Hinzufügen",
	"gruppe.dazu.laeuft":              "Fügt hinzu …",
	"gruppe.weg":                      "Aus „%s“ entfernen",
	"gruppe.weg.laeuft":               "…",
	"gruppe.dazu.gesagt":              "Hinzugefügt: „%s“.",
	"gruppe.weg.gesagt":               "Aus „%s“ entfernt.",
	"gruppe.ohne-name":                "Bitte gib den Namen der Gruppe ein.",
	"gruppe.zu-lang":                  "Der Name der Gruppe ist zu lang (höchstens 60 Zeichen).",
	"gruppe.firma":                    "„Firma“ nutzt Homes schon für Firmen-Kontakte. Wähle bitte einen anderen Namen.",
	"gruppe.nur-admins":               "Gruppen eines Haushalts-Kontakts ändert nur ein Admin.",
	"gruppe.fehler":                   "Ins Adressbuch konnte Homes es gerade nicht schreiben. Versuch es gleich noch einmal.",
	"frage.beziehung.ist":             "%s ist für dich",
	"frage.beziehung.name":            "Weitere Person (Name)",
	"frage.beziehung.art":             "ist für dich",
	"frage.beziehung.loeschen":        "Beziehung entfernen",
	"frage.beziehung.ohne-art":        "Bitte wähle, was diese Person für dich ist.",
	// the kinds a question offers (netz.Arten): „X ist <kind> von Y“
	"netz.art.partner":         "Partner/in",
	"netz.art.expartner":       "Ex-Partner/in",
	"netz.art.eltern":          "Mutter/Vater (Eltern)",
	"netz.art.kind":            "Kind",
	"netz.art.geschwister":     "Geschwister",
	"netz.art.grosseltern":     "Großeltern",
	"netz.art.enkel":           "Enkel/in",
	"netz.art.onkel":           "Onkel/Tante",
	"netz.art.neffe":           "Neffe/Nichte",
	"netz.art.cousin":          "Cousin/e",
	"netz.art.schwiegereltern": "Schwiegereltern",
	"netz.art.schwiegerkind":   "Schwiegerkind",
	"netz.art.schwager":        "Schwager/Schwägerin",
	"netz.art.pate":            "Pate/Patin",
	"netz.art.patenkind":       "Patenkind",
	"netz.art.freund":          "Freund/in",
	"netz.art.kollege":         "Kollege/Kollegin",
	"netz.art.nachbar":         "Nachbar/in",
	"netz.art.bekannt":         "Bekannte/r",
	"netz.art.verwandt":        "Sonstige verwandt",
	// a relation's kind as phones write it (netz.label): vCard's RELATED TYPE, iOS's labels, Android's types
	"netz.rel.spouse":          "Ehepartner/in",
	"netz.rel.partner":         "Partner/in",
	"netz.rel.child":           "Kind",
	"netz.rel.son":             "Sohn",
	"netz.rel.daughter":        "Tochter",
	"netz.rel.parent":          "Elternteil",
	"netz.rel.mother":          "Mutter",
	"netz.rel.father":          "Vater",
	"netz.rel.sibling":         "Geschwister",
	"netz.rel.brother":         "Bruder",
	"netz.rel.sister":          "Schwester",
	"netz.rel.friend":          "Freund/in",
	"netz.rel.relative":        "Verwandt",
	"netz.rel.kin":             "Verwandt",
	"netz.rel.colleague":       "Kollege/Kollegin",
	"netz.rel.coworker":        "Kollege/Kollegin",
	"netz.rel.manager":         "Vorgesetzte/r",
	"netz.rel.assistant":       "Assistenz",
	"netz.rel.neighbor":        "Nachbar/in",
	"netz.rel.acquaintance":    "Bekannte/r",
	"netz.rel.sweetheart":      "Partner/in",
	"netz.rel.domesticpartner": "Partner/in",
	"netz.rel.xexpartner":      "Ex-Partner/in",
	"netz.rel.contact":         "Kontakt",
	"netz.rel.met":             "Kennengelernt",
	"netz.rel.date":            "Date",
	"netz.rel.crush":           "Schwarm",
	"netz.rel.muse":            "Muse",
	"netz.rel.agent":           "Vertretung",
	"netz.rel.emergency":       "Notfallkontakt",
	"netz.rel.me":              "Ich",
	"netz.rel.referredby":      "Kennengelernt über",
	"netz.rel.xreferredby":     "Kennengelernt über",
	"wer-ist-das.genannt":      "Gespeichert: Das Gesicht heißt in Immich jetzt %s.",
	"wer-ist-das.gemerkt":      "Gemerkt: Nach diesem Gesicht fragt Homes nicht wieder.",
	"wer-ist-das.ohne-name":    "Der Name fehlt. Schreib ihn ins Feld, oder tippe auf „Kenne ich nicht“.",
	"wer-ist-das.stumm":        "Immich hat gerade nicht geantwortet, nichts wurde gespeichert. Versuch es gleich noch einmal.",
	"wer-ist-das.dann":         "Wer ist das dann?",
	"wer-ist-das.dann.hinweis": "Kennst du das Gesicht, schreib seinen Namen dazu. Er gilt dann in Immich.",
	"wer-ist-das.doch":         "Das ist derselbe Name wie links, also doch dieselbe Person: Die Fotos gehören jetzt zu %s.",
	"dieselbe.kontakt":         "Kontakt",
	"dieselbe.kontakt.von":     "Kontakt von %s öffnen",
	"dieselbe.von":             "Frage %d von %d",
	"dieselbe.naechste":        "Nächste Frage",
	"dieselbe.alle":            "Alle zeigen",

	// „So hängt alles zusammen“ (owner 2026-11-05): the page, its web's nodes ("knoten.<…>", a word and a line under it), its moments ("<…>" and "<…>.so")
	"zusammen.titel":                    "So hängt alles zusammen",
	"zusammen.mehr":                     "Von der Rechnung zum Anruf: was deine Daten miteinander können",
	"zusammen.kurz":                     "Kontakte, Dokumente, Nachrichten und Termine kennen einander. Das macht vieles leichter.",
	"zusammen.bild":                     "In der Mitte ein Haushalts-Kontakt, verbunden mit Dokumenten, Nachrichten, Terminen, Bank, Telefonbuch und seinen Fotos; drumherum Zeitleiste, Musik und Geräte.",
	"zusammen.mitte":                    "Haushalts-",
	"zusammen.mitte.unter":              "Kontakt",
	"zusammen.knoten.termine":           "Termine",
	"zusammen.knoten.termine.unter":     "Haushalts-Kalender",
	"zusammen.knoten.bank":              "Bank & IBAN",
	"zusammen.knoten.bank.unter":        "aus der Rechnung",
	"zusammen.knoten.telefonbuch":       "Telefonbuch",
	"zusammen.knoten.telefonbuch.unter": "auf jedem Handy",
	"zusammen.knoten.nachrichten":       "Nachrichten",
	"zusammen.knoten.nachrichten.unter": "dein Archiv",
	"zusammen.knoten.dokumente":         "Dokumente",
	"zusammen.knoten.dokumente.unter":   "Paperless",
	"zusammen.knoten.zeitleiste":        "Zeitleiste",
	"zusammen.knoten.zeitleiste.unter":  "Standortverlauf",
	"zusammen.knoten.musik":             "Musik",
	"zusammen.knoten.musik.unter":       "Wunschliste",
	"zusammen.knoten.fotos":             "Fotos",
	"zusammen.knoten.fotos.unter":       "Immich",
	"zusammen.knoten.geraete":           "Geräte",
	"zusammen.knoten.geraete.unter":     "per Signal",
	"zusammen.geht":                     "Das geht",
	"zusammen.rechnung":                 "Von der Rechnung zum Anruf",
	"zusammen.rechnung.so":              "Eine Rechnung wird gescannt, die Firma landet mit ihrer IBAN in den Haushalts-Kontakten, und du rufst sie aus dem Telefonbuch an.",
	"zusammen.tipp":                     "Ein Tipp zu allen Dokumenten eines Kontakts",
	"zusammen.tipp.so":                  "Beim Kontakt auf „Dokumente“ tippen: alles, was er geschickt hat, in Paperless.",
	"zusammen.gesichter":                "Ein Tipp vom Kontakt zu allen Fotos dieser Person",
	"zusammen.gesichter.so":             "Beim Kontakt auf „Fotos“ tippen: Immich zeigt alle Bilder, auf denen es dieses Gesicht erkannt hat.",
	"zusammen.termin":                   "Termin auf dem Handy verschieben, alle sehen es",
	"zusammen.termin.so":                "Im Haushalts-Kalender geändert, kurz darauf auf allen Handys.",
	"zusammen.zeitachse":                "Google-Zeitachse teilen, die Zeitleiste füllt sich",
	"zusammen.zeitachse.so":             "Den Takeout mit der Homes-App teilen: Jahre voller Orte in deinem Standortverlauf, nur für dich.",
	"zusammen.waschmaschine":            "Waschmaschine fertig, Nachricht in Signal",
	"zusammen.waschmaschine.so":         "Geräte im Haus sagen Bescheid, der Bote schreibt dir.",
	"zusammen.fotos":                    "Fotos vom Handy landen von selbst in Immich",
	"zusammen.fotos.so":                 "Einmal in der Immich-App die Sicherung einschalten; ein Tipp öffnet deine Fotos.",
	"zusammen.fehlt":                    "Etwas fehlt? Hier anfordern",
	"zusammen.fehlt.so":                 "Was diese Box noch nicht kann, steht unten auf Mehr. Eine Anfrage, und der Admin sieht es.",
	// Box → Übersicht, „Was braucht mich?“ (owner 2026-11-06)
	"box.ruhig":           "Alles in Ordnung.",
	"box.gesichert":       "Letzte Sicherung %s, an %s",
	"box.keine-sicherung": "Noch keine gültige Sicherung",
	"box.geaendert":       "Letzte Änderung: %s (%s)",
	"box.faellig":         "Box-Aufgabe fällig",
	"box.faellig.n":       "Box-Aufgaben fällig",
	"box.drift":           "%d Dateien auf der Box weichen von Laibs Plan ab",
	"box.diag-stumm":      "Die Befunde von laib diag lassen sich gerade nicht lesen.",
	"box.diag-fehlt":      "Gelbe Befunde (laib diag) zeigt Homes, sobald Laib das Verb befunde kennt (ein Laib-Update); bis dahin nur die roten aus laib status.",
	"box.diag-nie":        "laib diag ist noch nicht gelaufen: Befunde gibt es noch keine.",
	"box.gemessen":        "Befunde gemessen %s",
	"box.betrieb":         "Auslastung, Temperaturen, Operator, Morgenbericht und Journal stehen auf der Laib-Seite ›",
	// Box → Haushalt → Messungen: what the phones measured for Laib's hands (homes ADR 0006)
	"messungen.titel":      "Messungen",
	"messungen.karte":      "Was die Telefone für die Werkstatt gemessen haben",
	"messungen.zeile":      "%d in den letzten 30 Tagen",
	"messungen.leer":       "Noch keine Messung. Die Werkstatt fragt mit „werkstatt messen“ ein Telefon, und die Person sagt dort Ja oder Nein.",
	"messungen.von":        "gefragt von %s",
	"messungen.wartet-bis": "wartet auf Ja oder Nein bis %s",
	"messungen.erlaubt":    "erlaubt, misst …",
	"messungen.abgelehnt":  "abgelehnt",
	"messungen.gemessen":   "gemessen",
	"messungen.abgelaufen": "abgelaufen, niemand hat geantwortet",
	"messungen.wartet":     "wartet",
	// Box → Haushalt: the five rows and their state (owner 2026-11-06)
	"haushalt.karte":         "Was zum Haushalt gehört",
	"haushalt.einladen":      "Jemanden einladen",
	"haushalt.einladung":     "Einladung offen",
	"haushalt.einladung.n":   "Einladungen offen",
	"haushalt.telefon":       "Telefon gekoppelt",
	"haushalt.telefon.n":     "Telefone gekoppelt",
	"haushalt.stumm":         "lässt sich gerade nicht lesen",
	"haushalt.adresse":       "Adresse gesetzt",
	"haushalt.keine-adresse": "Noch keine Adresse",
	"haushalt.module":        "%d von %d Modulen an",
	"haushalt.nutzung":       "Homes zählt seit %s",
	// Dokumente: finden (owner 2026-11-06: „Kategorien und Rechnungsnummern/Versicherungsart+Nr/gekaufte Produkte … suchbar“)
	"dok.finden":                  "Finden",
	"dok.suchen":                  "Suchen",
	"dok.sucht":                   "Sucht …",
	"dok.suchen.feld":             "Name, Nummer, Produkt",
	"dok.versicherungen":          "Versicherungen",
	"dok.garantie":                "Garantie läuft noch",
	"dok.fuer":                    "Für %s",
	"dok.alle":                    "Alle Dokumente",
	"dok.gesucht":                 "Gesucht: „%s“",
	"dok.zurueck":                 "Dokumente",
	"dok.fehler":                  "Paperless antwortet gerade nicht. Später noch einmal versuchen.",
	"dok.keine":                   "Nichts gefunden für „%s“. Ein Stück der Nummer reicht, oder ein Wort aus dem Titel.",
	"dok.leer":                    "Hier liegt noch nichts.",
	"dok.versicherungen.leer":     "Keine Versicherung gefunden. Hier stehen Versicherungsscheine und Verträge mit dem Bereich „Versicherung“.",
	"dok.garantie.leer":           "Keine Garantie, die noch läuft. Hier steht, was im Feld „Garantie bis“ ein Datum in der Zukunft hat.",
	"dok.mehr":                    "Die ersten %d. Mit einem Wort mehr wird es genauer.",
	"dok.nr.Rechnungsnummer":      "Rechnung %s",
	"dok.nr.Versicherungsnummer":  "Vers.-Nr. %s",
	"dok.nr.Vertragsnummer":       "Vertrag %s",
	"dok.nr.Kundennummer":         "Kunde %s",
	"dok.garantie.bis":            "Garantie bis %s",
	"dok.kuendbar":                "kündbar bis %s",
	"dok.termin":                  "Kündigungstermin %s",
	"pruefen.erstellen.laeuft":    "Erstellt den Link …",
	"pruefen.teilen-fuer":         "Daten von %s prüfen lassen",
	"pruefen.nochmal":             "Jetzt teilen",
	"kontakt.antwort":             "Antwort auf deinen Link",
	"fehlt.mobil":                 "Mobilnummer",
	"fehlt.mail":                  "E-Mail",
	"fehlt.adresse":               "Adresse",
	"fehlt.geburtstag":            "Geburtstag",
	"fehlt.eines":                 "Bei %s fehlt noch: %s.",
	"fehlt.mehrere":               "Bei %s fehlen %s.",
	"fehlt.fragen":                "%s selbst fragen",
	"fehlt.fragen.kurz":           "Fragen",
	"fehlt.unvollstaendig":        "Unvollständig (%d)",
	"fehlt.alle-vollstaendig":     "Bei allen Kontakten sind Mobilnummer, E-Mail, Adresse und Geburtstag da.",
	"fehlt.mehrdeutig":            "Zu %s passen mehrere Kontakte im Haushalts-Adressbuch. Wähle den richtigen.",
	"fehlt.mehrdeutig.eigen":      "Zu %s passen mehrere deiner Kontakte. Wähle den richtigen.",
	"fehlt.vor.text":              "Hallo %s, ich möchte deine Kontaktdaten in meinem Adressbuch aktuell halten. Magst du kurz prüfen, ob alles stimmt, und ergänzen, was fehlt? Der Link gilt 7 Tage und nur einmal: %s",
	"fehlt.uid-weg":               "Diesen Kontakt gibt es nicht mehr. Teile ihn noch einmal aus den Kontakten.",
	"fehlt.ohne-angaben":          "Der Kontakt kam ohne Namen, Nummer und E-Mail an. Teile ihn noch einmal aus den Kontakten.",
	"fehlt.nicht-lesbar":          "Die Kontakte lassen sich gerade nicht lesen. Versuch es gleich noch einmal.",
	"fehlt.aus":                   "Kontakte fragen geht auf dieser Box noch nicht: die Seite für die Antworten ist nicht eingerichtet. Sag dem Admin Bescheid.",
	"pruefen.text":                "Hallo %s, ich möchte deine Kontaktdaten in unserem Adressbuch aktuell halten. Magst du kurz prüfen, ob alles stimmt? Der Link gilt 14 Tage und nur einmal: %s",
	"pruefen.teilen":              "Daten prüfen lassen",
	"pruefen.wozu":                "%s bekommt einen Link und bestätigt Telefon, Adresse und Co. selbst.",
	"pruefen.kopiert":             "Link kopiert",
	"pruefen.weg":                 "Diesen Kontakt gibt es nicht mehr.",
	"pruefen.nicht":               "Der Link ließ sich nicht erstellen. Versuch es gleich noch einmal; hilft das nicht, sag dem Admin Bescheid.",
	"pruefen.nur-admins":          "Kontakte des Hauses lässt nur ein Admin prüfen. Deine eigenen Handy-Kontakte kannst du prüfen lassen.",
	"antworten.aufgabe":           "%s prüfen",
	"antworten.aufgabe.warum":     "Jemand hat seine Kontaktdaten geprüft. Übernimm, was stimmt.",
	"antwort.weg":                 "Diese Antwort gibt es nicht (mehr).",
	"antwort.von":                 "Antwort vom %s · %s",
	"buch.haus":                   "Kontakt des Hauses",
	"buch.handy":                  "dein Handy-Kontakt",
	"antwort.nur-bestaetigt":      "%s hat bestätigt: alles stimmt so.",
	"antwort.neu":                 "neu",
	"antwort.entfernt":            "entfernen",
	"antwort.auswahl":             "Ausgewählte übernehmen",
	"antwort.alle":                "Alle übernehmen",
	"antwort.laeuft":              "Übernimmt …",
	"antwort.erledigt":            "Erledigt",
	"antwort.verwerfen":           "Verwerfen",
	"antwort.verwirft":            "Verwirft …",
	"antwort.verwerfen.frage":     "Diese Antwort verwerfen? Nichts davon wird übernommen.",
	"antwort.verworfen":           "Verworfen: nichts wurde geändert.",
	"antwort.geschrieben":         "%s ins Adressbuch geschrieben; die Handys bekommen sie beim nächsten Abgleich.",
	"antwort.zum-handy":           "%s gehen an dein Telefon.",
	"antwort.uebersprungen":       "%s nicht geschrieben: das Feld war inzwischen anders. Sieh dir den Kontakt an.",
	"antwort.kontakt-weg":         "Den Kontakt gibt es im Adressbuch nicht mehr; nichts wurde geschrieben.",
	"antwort.nicht":               "Das Adressbuch hat nicht geantwortet; nichts wurde geschrieben. Versuch es gleich noch einmal.",
	"antwort.erledigt.gesagt":     "Erledigt.",
	"stand.uebernommen":           "übernommen",
	"stand.abgelehnt":             "nicht übernommen",
	"stand.uebersprungen":         "nicht geschrieben: inzwischen anders, oder der Kontakt fehlt",
	"stand.angenommen":            "wartet auf dein Telefon",
	"handy.traegt-ein":            "Dein Telefon trägt es ein, sobald die Homes-App darauf läuft – offen oder mit eingeschaltetem Bildschirm.",
	"handy.eingetragen":           "Auf deinem Telefon eingetragen ✓",
	"handy.nichts":                "Dein Telefon hat nichts davon eingetragen: der Kontakt war dort inzwischen anders, oder er fehlt.",
	"art.name":                    "Name",
	"art.telefon":                 "Telefon",
	"art.mail":                    "E-Mail",
	"art.adresse":                 "Adresse",
	"art.geburtstag":              "Geburtstag",
	"frage":                       "Stimmen deine Kontaktdaten?",
	"frage.hinweis":               "So stehen deine Angaben in unserem Adressbuch. Ändere oder ergänze, was nicht stimmt, und schick sie ab. Du siehst hier nur deine eigenen Angaben.",
	"frage.nummern":               "Telefonnummern",
	"frage.weitere-nummer":        "Weitere Nummer",
	"frage.weitere-mail":          "Weitere E-Mail",
	"frage.weitere-adresse":       "Weitere Adresse",
	"frage.strasse":               "Straße",
	"frage.hausnummer":            "Hausnummer",
	"frage.haupt-nummer":          "Haupt-Nummer",
	"frage.haupt-mail":            "Haupt-Adresse",
	"frage.nummer-loeschen":       "Nummer löschen",
	"frage.mail-loeschen":         "E-Mail löschen",
	"frage.adresse-loeschen":      "Adresse löschen",
	"frage.rueckgaengig":          "Rückgängig",
	"frage.zeile.neu":             "+ Neu",
	"frage.zeile.neu.nummer":      "Neue Nummer",
	"frage.zeile.neu.mail":        "Neue E-Mail",
	"frage.zeile.neu.adresse":     "Neue Adresse",
	"frage.fertig":                "Fertig",
	"frage.loeschen":              "Löschen",
	"frage.wirklich":              "Wirklich löschen?",
	"frage.ja":                    "Ja",
	"frage.nein":                  "Nein",
	"frage.leer":                  "leer",
	"frage.stern.leer.nummer":     "Trag erst die Nummer ein, dann kann sie die Haupt-Nummer werden.",
	"frage.stern.leer.mail":       "Trag erst die Adresse ein, dann kann sie die Haupt-Adresse werden.",
	"frage.stern.weg.nummer":      "Diese Nummer ist zum Löschen markiert: erst Rückgängig, dann kann sie die Haupt-Nummer werden.",
	"frage.stern.weg.mail":        "Diese Adresse ist zum Löschen markiert: erst Rückgängig, dann kann sie die Haupt-Adresse werden.",
	"frage.foto":                  "Dein Foto",
	"frage.foto.wahl":             "Foto wählen (wenn du magst)",
	"frage.foto.keins":            "Dieses Bild lässt sich nicht öffnen. Wähle ein Foto als JPEG, PNG, HEIC oder WebP.",
	"frage.foto.gross":            "Das Foto ist zu groß: höchstens 5 MB.",
	"frage.foto.nochmal":          "Wähle das Foto bitte noch einmal.",
	"frage.nachricht":             "Nachricht",
	"frage.nachricht.an":          "Nachricht an %s (wenn du magst)",
	"frage.dir":                   "die Person, die dir den Link geschickt hat",
	"frage.fehler":                "Ein paar Angaben passen so noch nicht. Was fehlt, steht beim Feld.",
	"frage.form.name":             "Ein Name hat nur Buchstaben, Leerzeichen, Punkte, Bindestriche und Apostrophe.",
	"frage.form.nummer":           "So ist es keine Telefonnummer: Ziffern mit Vorwahl, etwa 0171 2345678 oder +49 171 2345678.",
	"frage.form.mail":             "So ist die E-Mail-Adresse nicht gültig, etwa name@beispiel.de.",
	"frage.form.strasse":          "Eine Straße hat nur Buchstaben, Ziffern, Leerzeichen und . , - ' / ( ).",
	"frage.form.hausnummer":       "Eine Hausnummer beginnt mit einer Ziffer, etwa 5, 12a oder 3-5.",
	"frage.form.plz":              "So sieht hier keine Postleitzahl aus; in Deutschland sind es fünf Ziffern.",
	"frage.form.ort":              "Ein Ort hat nur Buchstaben, Leerzeichen und . - ' / ( ).",
	"frage.form.land":             "Ein Land hat nur Buchstaben, Leerzeichen und Bindestriche.",
	"frage.form.tag":              "Der Tag als Zahl, 1 bis 31.",
	"frage.form.jahr":             "Das Jahr mit vier Ziffern, oder leer.",
	"nummer.andere":               "andere",
	"art.foto":                    "Foto",
	"art.notiz":                   "Notiz",
	"antwort.nachricht":           "Nachricht von %s",
	"antwort.notiz":               "An die Notiz des Kontakts anhängen",
	"frage.plz":                   "PLZ",
	"frage.ort":                   "Ort",
	"frage.land":                  "Land",
	"frage.geburtstag":            "Tag, Monat, Jahr (TT.MM.JJJJ)",
	"frage.senden":                "Änderungen senden",
	"frage.stimmt":                "Stimmt so",
	"frage.sendet":                "Wird gesendet …",
	"frage.bis":                   "Der Link gilt bis %s und nur einmal.",
	"frage.danke":                 "Danke!",
	"frage.danke.text":            "Deine Angaben sind angekommen. Bevor sich im Adressbuch etwas ändert, sieht sie sich jemand an. Du kannst die Seite jetzt schließen.",
	"frage.ungueltig":             "Link ungültig oder abgelaufen",
	"frage.ungueltig.text":        "Frag bei der Person nach, die dir den Link geschickt hat.",
	"frage.zu-viele":              "Zu viele Versuche",
	"frage.zu-viele.text":         "Bitte warte ein paar Minuten und versuch es dann noch einmal.",
	"frage.zu-gross":              "Das waren zu viele Angaben auf einmal. Lass ein paar leere Felder weg und schick es noch einmal.",
	"frage.datum":                 "Der Geburtstag ist so kein Tag im Kalender: Tag und Monat als Zahl, das Jahr mit vier Ziffern oder leer.",
	"frage.nicht":                 "Das ließ sich gerade nicht speichern. Versuch es in ein paar Minuten noch einmal.",
	"zugang.ohne-name":            "Sag uns bitte, wie du heißt (höchstens 80 Zeichen).",
	"zugang.ohne-kontakt":         "Wie erreichen wir dich? Eine Telefonnummer oder E-Mail-Adresse (höchstens 120 Zeichen).",
	"zugang.zu-lang":              "Die Nachricht ist zu lang, höchstens 300 Zeichen.",
	"zugang.spaeter":              "Gerade geht es nicht, versuch es später noch einmal.",
	"zugang.fremd":                "Bitte schick die Anfrage von dieser Seite aus.",
	"zugang.nicht-da":             "Diese Seite gibt es nicht.",
	"zugang.meldung":              "Zugangsanfrage von %s (%s)%s",
	"zugang.anfragen":             "Zugangsanfragen",
	"zugang.anfrage":              "Zugangsanfrage von %s",
	"zugang.keine":                "Gerade fragt niemand nach Zugang.",
	"zugang.erledigt":             "Erledigt",
	"zugang.hinweis":              "Wer die Box ohne Anmeldung aufruft, kann hier um Zugang bitten. Melde dich bei der Person; ein Login legst du direkt an der Box an. „Erledigt“ nimmt die Anfrage von der Startseite; „Ablehnen“ auch, und weitere Anfragen von diesem Absender kommen nicht mehr an. Der Absender erfährt davon nichts.",
	"zugang.ablehnen":             "Ablehnen",
	"zugang.zulassen":             "Wieder zulassen",
	"zugang.abgelehnt":            "Abgelehnt: %d",
	"zugang.abgelehnt-von":        "%s · von %s",
	"zugang.getan-erledigt":       "Erledigt. Die Anfrage ist von der Startseite.",
	"zugang.getan-abgelehnt":      "Abgelehnt. Neue Anfragen von diesem Absender kommen nicht mehr an; er erfährt davon nichts.",
	"zugang.getan-zugelassen":     "Wieder zugelassen. Neue Anfragen von diesem Absender kommen wieder an.",
	"zugang.nur-admins":           "Zugangsanfragen beantworten nur Admins.",
	"art.vorname":                 "Vorname",
	"art.nachname":                "Nachname",
	"art.firma":                   "Firma",
	"art.position":                "Position",
	"nummer.mobil":                "mobil",
	"nummer.privat":               "privat",
	"nummer.geschaeftlich":        "geschäftlich",
	"frage.nummer-art":            "Art",
	"frage.tag":                   "Tag",
	"frage.monat":                 "Monat",
	"frage.jahr":                  "Jahr (wenn du magst)",
	"frage.beruf":                 "Firma und Position",
	"art.spitzname":               "Spitzname",
	"art.profil":                  "Gamer-Tag oder Profil",
	"frage.spitz-mehr":            "+ Spitzname oder Gamer-Tag (freiwillig)",
	"frage.spitznamen":            "Spitznamen",
	"frage.spitznamen-wozu":       "Wie nennen dich andere – in einer Gruppe oder in einem Spiel? Alles freiwillig.",
	"frage.spitzname-neu":         "Spitzname hinzufügen",
	"frage.hinzufuegen":           "Hinzufügen",
	"frage.spitzname-weg":         "%s entfernen",
	"frage.profile":               "Gamer-Tags & Profile",
	"frage.plattform":             "Plattform",
	"frage.profil-name":           "Dein Name dort",
	"frage.profil-weg":            "Profil entfernen",
	"frage.weiteres-profil":       "Weiteres Profil",
	"frage.spitz-form":            "Höchstens 40 Zeichen: Buchstaben, Ziffern, Leerzeichen und . _ # ' - ! ? & + * ~ @ : ( ).",
	"frage.plattform-form":        "Höchstens 40 Zeichen: Buchstaben, Ziffern, Leerzeichen und . _ - + &.",
	"neu.grund.spitzname":         "gleicher Spitzname oder Gamer-Tag",
	"kontakt.spitznamen":          "Spitznamen und Profile",
	"teilen.spitznamen":           "Spitznamen",
	"teilen.profile":              "Gamer-Tags & Profile",
	"kennen.titel":                "Kennengelernt",
	"kennen.laeuft":               "Speichert …",
	"kennen.ueber":                "Kennengelernt über",
	"kennen.niemand":              "– niemanden –",
	"kennen.ueber-wahl":           "Person",
	"kennen.speichern":            "Speichern",
	"kennen.bei":                  "Kennengelernt bei",
	"kennen.bei-beispiel":         "z. B. Kita, Yoga, Arbeit",
	"kennen.vorschlag":            "Vorschlag – ändere ihn oder speichere ihn so.",
	"kennen.zusatz":               "Zusatz",
	"kennen.zusatz-beispiel":      "steht in Listen hinter dem Namen, z. B. Kita",
	"kennen.ueber-du":             "Über %s kennst du:",
	"kennen.wartet":               "Dein Telefon trägt es ein: %s.",
	"kennen.gruppe":               "Gruppe",
	"kennen.ohne":                 "%s „%s“ entfernt",
	"kennen.nicht":                "Das geht nur bei deinen eigenen Kontakten.",
	"kennen.zusatz-form":          "Ein Zusatz hat höchstens 40 Zeichen, auf einer Zeile, ohne < > und Anführungszeichen.",
	"kennen.schon":                "Das ist schon so.",
	"kennen.fehler":               "Das ließ sich gerade nicht speichern. Versuch es gleich noch einmal.",
	"kennen.gesagt":               "Gespeichert: %s. Dein Telefon trägt es ein, sobald die Homes-App läuft.",
	"aufraeumen.titel":            "Namen aufräumen",
	"aufraeumen.link":             "Namen aufräumen (%d)",
	"aufraeumen.wozu":             "Manche Namen tragen mit, woher du jemanden kennst – „Thomas - Kita“, „Anna (Yoga)“. Hier wird daraus der Name und ein Zusatz, und wo mehrere ihn teilen, eine Gruppe; eine Bemerkung wird eine Notiz. Nachnamen bleiben, wie sie sind. Passt etwas nicht, tippe „Anpassen“. Nichts ändert sich, bevor du tippst.",
	"aufraeumen.nichts":           "Alles aufgeräumt – kein Name trägt mehr einen Zusatz.",
	"aufraeumen.alle":             "Alle passenden übernehmen",
	"aufraeumen.zeile":            "Name %s, Zusatz %s?",
	"aufraeumen.zeile-gruppe":     "Name %s, Zusatz %s, Gruppe %s?",
	"aufraeumen.passt":            "Passt",
	"aufraeumen.lassen":           "So lassen",
	"aufraeumen.gelassen":         "Bleibt so. Unten unter „Erledigte anzeigen“ kannst du es dir noch anders überlegen.",
	"aufraeumen.gesagt":           "%d übernommen. Dein Telefon trägt es ein, sobald die Homes-App läuft.",
	"aufraeumen.wartet":           "Übernommen – dein Telefon trägt es ein.",
	"aufraeumen.nicht":            "Dein Telefon konnte das nicht eintragen – der Kontakt hat sich dort wohl geändert. Tippe noch einmal „Passt“, „Anpassen“ oder „So lassen“.",
	"vorschau.neu":                "%s (neu)",
	"vorschau.liste":              "In der Liste: „%s“",
	"aufraeumen.anpassen":         "Anpassen",
	"aufraeumen.uebernehmen":      "Übernehmen",
	"aufraeumen.abbrechen":        "Abbrechen",
	"aufraeumen.gruppen":          "Gruppen",
	"aufraeumen.gruppe-neu":       "Gruppe dazu",
	"aufraeumen.name-fehlt":       "Gib einen Vor- oder Nachnamen ein.",
	"aufraeumen.notiz-form":       "Die Notiz darf höchstens 500 Zeichen lang sein.",
	"aufraeumen.erledigt":         "Erledigte anzeigen (%d)",
	"aufraeumen.doch":             "Doch anpassen",
	"gruppen-v.titel":             "Gruppen",
	"gruppen-v.wozu":              "Die Gruppen deines Telefons, die größten zuerst. Tippe eine an, um sie umzubenennen, aufzuteilen oder Leute hinzuzufügen. Dein Telefon trägt jede Änderung ein.",
	"gruppen-v.keine":             "Noch keine Gruppen. Eine Gruppe gibst du einem Kontakt auf seiner Seite unter „Kennengelernt“.",
	"gruppen-v.person":            "Person",
	"gruppen-v.personen":          "Personen",
	"gruppen-v.anhaken":           "„%s“ zum Zusammenlegen auswählen",
	"gruppen-v.laedt":             "Lädt …",
	"gruppen-v.zusammenlegen":     "Zusammenlegen",
	"gruppen-v.zusammen-wie":      "Hake zwei oder mehr Gruppen an, die zusammengehören, und tippe „Zusammenlegen“.",
	"gruppen-v.zusammen-titel":    "Gruppen zusammenlegen",
	"gruppen-v.zwei":              "Hake mindestens zwei Gruppen an, die zusammengehören.",
	"gruppen-v.zurueck":           "Zurück zu den Gruppen",
	"gruppen-v.name-waehlen":      "So soll die Gruppe heißen",
	"gruppen-v.anderer-name":      "Anderer Name",
	"gruppen-v.neuer-name":        "Neuer Name",
	"gruppen-v.vorschau":          "%d Gruppen → „%s“, %s",
	"gruppen-v.doppelt":           " (%d doppelt)",
	"gruppen-v.einmal":            "Wer in mehreren war, ist danach einmal drin. Die Kontakte selbst bleiben, wie sie sind.",
	"gruppen-v.umbenennen":        "Umbenennen",
	"gruppen-v.wer-drin":          "Wer drin ist",
	"gruppen-v.leer":              "In dieser Gruppe ist niemand mehr.",
	"gruppen-v.entfernen":         "Ausgewählte aus der Gruppe entfernen",
	"gruppen-v.teilen":            "Ausgewählte in eine Gruppe verschieben",
	"gruppen-v.neue-name":         "Name der neuen Gruppe",
	"gruppen-v.in-neue":           "In neue Gruppe",
	"gruppen-v.andere-waehlen":    "Andere Gruppe",
	"gruppen-v.in-andere":         "In andere Gruppe",
	"gruppen-v.aus-dieser":        "aus dieser entfernen",
	"gruppen-v.dazu-titel":        "Jemanden hinzufügen",
	"gruppen-v.suche":             "Name suchen, dann anhaken",
	"gruppen-v.kein-treffer":      "Niemand gefunden.",
	"gruppen-v.loeschen":          "Gruppe löschen",
	"gruppen-v.loeschen-frage":    "„%s“ löschen? Wer drin ist (%s), bleibt in deinen Kontakten – nur die Gruppe geht.",
	"gruppen-v.loeschen-ja":       "Ja, Gruppe löschen",
	"gruppen-v.system":            "„%s“ ist eine Gruppe deines Telefons selbst. Wähle bitte einen anderen Namen.",
	"gruppen-v.gibts-nicht":       "Diese Gruppe gibt es nicht mehr.",
	"gruppen-v.keine-auswahl":     "Hake zuerst an, wen es betrifft.",
	"gruppen-v.schon-so":          "Da ändert sich nichts – es ist schon so.",
	"gruppen-v.fehler":            "Homes konnte sich das gerade nicht merken. Versuch es gleich noch einmal.",
	"gruppen-v.wird-geaendert":    "%s werden geändert – dein Telefon trägt es ein.",
	"gruppen-v.fortschritt":       "%d von %d eingetragen.",
	"gruppen-v.app":               "Das geht, sobald die Homes-App auf deinem Telefon läuft – öffne sie, wenn es zu lange dauert.",
	"gruppen-v.fertig":            "Fertig – dein Telefon hat %s geändert.",
	"gruppen-v.nicht":             "Diese konnte dein Telefon nicht ändern (%d von %d) – der Kontakt hat sich dort wohl geändert oder ist weg:",
	"gruppen-v.wird-eine":         "1 Karte wird geändert – dein Telefon trägt es ein.",
	"gruppen-v.karte":             "Karte",
	"gruppen-v.karten":            "Karten",
	"gruppen-v.nochmal":           "Noch einmal senden",
	"name.nicht":                  "Homes konnte sich das gerade nicht merken. Versuch es gleich noch einmal.",
	"name.laeuft":                 "Speichert …",
	"namen.pause":                 "Namen ändert Homes gerade nicht auf deinem Telefon. Bitte im Telefon selbst ändern:",
	"namen.pause-aufraeumen":      "Namen ändert Homes gerade nicht auf deinem Telefon – %d Vorschläge warten darauf. Bitte im Telefon selbst ändern:",
	"namen.so-bei":                "So steht dein Name bei %s: %s",
	"namen.so-bisher":             "So steht dein Name bisher: %s",
	"name.aendern":                "Ändern",
	"name.bisher":                 "Bisher: %s",
	"name.titel":                  "Titel",
	"name.weitere":                "Weitere Vornamen",
	"name.neu-so":                 "So steht er danach:",
	"name.konflikt-jetzt":         "Auf deinem Telefon steht jetzt: %s.",
	"name.konflikt-gast":          "%s hat geschrieben: %s.",
	"name.konflikt-homes":         "Eingetragen werden sollte: %s.",
	"name.konflikt-eintragen":     "%s eintragen",
	"name.konflikt-lassen":        "%s lassen",
	"name.konflikt-geht":          "„%s“ geht an dein Telefon.",
	"name.konflikt-gelassen":      "Bleibt so: „%s“.",
	"name.keiner":                 "(kein Name)",
	"konflikt.leer":               "(nichts)",
	"konflikt.entfernen":          "Entfernen",
	"konflikt.leer-lassen":        "Leer lassen",
	"antwort.aelter":              "Ältere Antwort vom %s – erledigt",
	"antwort.aelter-offen":        "Ältere Antwort vom %s – noch nicht entschieden",
	"karte.aktualisiert":          "aktualisiert gerade …",
	"karte.stand":                 "Stand vom %s",
	"karte.stand-sicherung":       "Stand der letzten Sicherung deines Telefons",
	ZustandAn:                     "an",
	ZustandAus:                    "aus",
	ZustandOffen:                  "offen",
	ZustandZu:                     "zu",
	ZustandOeffnet:                "öffnet …",
	ZustandSchliesst:              "schließt …",
	ZustandAngehalten:             "angehalten",
	ZustandAbgeschlossen:          "abgeschlossen",
	ZustandAufgeschlossen:         "aufgeschlossen",
	ZustandEntriegelt:             "entriegelt",
	ZustandEntriegeltGerade:       "entriegelt …",
	ZustandSchliesstAb:            "schließt ab …",
	ZustandSchliesstAuf:           "schließt auf …",
	ZustandKlemmt:                 "klemmt",
	ZustandSpielt:                 "spielt",
	ZustandPausiert:               "pausiert",
	ZustandBereit:                 "bereit",
	ZustandLaedt:                  "lädt …",
	ZustandHeizt:                  "heizt",
	ZustandKuehlt:                 "kühlt",
	ZustandAutomatisch:            "automatisch",
	ZustandTrocknet:               "trocknet",
	ZustandLueftet:                "lüftet",
	ZustandSoll:                   "Soll",
	ZustandNichtErreichbar:        "nicht erreichbar",
	ZustandSchlaeft:               "schläft",
	ZustandUnbekannt:              "unbekannt",
	ZustandBatterieFastLeer:       "Batterie fast leer",
	ZustandBewegung:               "Bewegung",
	ZustandRuhig:                  "ruhig",
	ZustandDa:                     "da",
	ZustandWeg:                    "weg",
	ZustandNass:                   "nass",
	ZustandTrocken:                "trocken",
	ZustandAlarm:                  "Alarm",
	ZustandInOrdnung:              "in Ordnung",
	ZustandProblem:                "Problem",
	ZustandBatterieLeer:           "fast leer",
	ZustandVerbunden:              "verbunden",
	ZustandGetrennt:               "getrennt",
	ZustandSaugt:                  "saugt",
	ZustandLaedtAkku:              "lädt",
	ZustandGeladen:                "geladen",
	ZustandInStation:              "in der Station",
	ZustandStecktFest:             "steckt fest",
	ZustandFaehrtHeim:             "fährt zur Station …",
	SaugerSaugen:                  "Saugen",
	SaugerPause:                   "Pause",
	SaugerZurStation:              "Zur Station",
	SaugerFinden:                  "Finden",
	SaugerStartet:                 "startet …",
	SaugerHaeltAn:                 "hält an …",
	SaugerKommtHeim:               "fährt heim …",
	SaugerPiept:                   "piept …",
	SaugerJetzt:                   "Jetzt",
	SaugerAkku:                    "Akku",
	SaugerFlaeche:                 "Fläche dieser Reinigung",
	SaugerDauer:                   "Dauer",
	SaugerMopp:                    "Wischmopp",
	SaugerMoppDran:                "angebracht",
	SaugerMoppAb:                  "nicht angebracht",
	SaugerKarte:                   "Karte",
	SaugerKarteAlt:                "Karte der Wohnung, wie %s sie kennt",
	SaugerKeineKarte:              "%s hat noch keine Karte: sie entsteht bei der ersten Reinigung.",
	SaugerPflege:                  "Pflege",
	SaugerBaldTauschen:            "bald tauschen",
	SaugerPflegeHinweis:           "Wie lange jedes Teil noch hält. Hast du eins getauscht, tipp daneben auf „Gewechselt“.",
	SaugerFilter:                  "Filter",
	SaugerHauptbuerste:            "Hauptbürste",
	SaugerSeitenbuerste:           "Seitenbürste",
	SaugerPflegeeinheit:           "Pflegeeinheit",
	SaugerGewechselt:              "Gewechselt",
	SaugerFrageFilter:             "Neuen Filter eingesetzt? %s zählt dann wieder ab 100 %%.",
	SaugerFrageHaupt:              "Neue Hauptbürste eingesetzt? %s zählt dann wieder ab 100 %%.",
	SaugerFrageSeite:              "Neue Seitenbürste eingesetzt? %s zählt dann wieder ab 100 %%.",
	SaugerFragePflege:             "Neue Pflegeeinheit eingesetzt? %s zählt dann wieder ab 100 %%.",
	SaugerGewechseltJa:            "Ja, eingesetzt",
	SaugerSetztZurueck:            "setzt zurück …",
	SaugerGleich:                  "gewechselt",
	SaugerGleichHinweis:           "Wird gleich auf 100 %% gesetzt: %s zeigt es an, sobald er seinen Stand das nächste Mal meldet.",
	SaugerGewechseltNein:          "Das hat nicht geklappt: Home Assistant hat den Befehl nicht angenommen, %s zählt weiter wie bisher. Versuch es gleich noch einmal.",
	SaugerGewechseltLange:         "Home Assistant hat nicht rechtzeitig geantwortet. Ob %s wieder ab 100 %% zählt, ist nicht sicher: schau später hier nach, bevor du es noch einmal versuchst.",
	SaugerLetzte:                  "Letzte Reinigung",
	SaugerLetzteFertig:            "fertig",
	SaugerLetzteHinweise:          "fertig, mit Hinweisen",
	SaugerLetzteVonHand:           "von Hand beendet",
	SaugerKeineLetzte:             "Noch keine Reinigung bekannt.",
	SaugerNichtErreichbar:         "Home Assistant erreicht %s gerade nicht: die Knöpfe gehen wieder, sobald er sich meldet.",
	SaugerStummUhr:                "keine Antwort seit %s",
	SaugerStummTag:                "keine Antwort seit %s",
	SaugerStummDatum:              "02.01.",
	SaugerStummHinweis:            "%s meldet sich nicht mehr: was hier steht, ist sein letzter Stand, nicht jetzt. Die Knöpfe gehen wieder, sobald er sich meldet.",
	SaugerStecktFestZeile:         "%s steckt fest",
	SaugerFertigZeile:             "%s ist fertig",
	SaugerTauschen:                "%s tauschen",
	SaugerNoch:                    "Noch %d %% Lebensdauer.",
	AutoTitel:                     "Automationen",
	AutoMitGeraet:                 "Automationen mit diesem Gerät",
	AutoKeine:                     "Keine Automation nutzt dieses Gerät.",
	AutoKeineImHaus:               "Im Haus gibt es noch keine Automation.",
	AutoZuletzt:                   "zuletzt %s",
	AutoNie:                       "noch nie gelaufen",
	AutoAus:                       "ausgeschaltet",
	AutoAlle:                      "Alle Automationen",
	AutoHinweis:                   "Der Schalter schaltet eine Automation an oder aus. Was sie tut, änderst du in Worten.",
	AutoNeu:                       "Eine neue Automation? Sag %s, was passieren soll, zum Beispiel: „Wenn ich abends heimkomme, mach das Flurlicht an.“",
	AutoSagen:                     "Sag es %s",
	AutoStumm:                     "Welche Automationen es gibt, sagt Home Assistant gerade nicht. Gleich noch einmal versuchen.",
	AutoGeraetStumm:               "Welche Automationen dieses Gerät nutzen, sagt Home Assistant gerade nicht.",
	AutoGanzesHaus:                "Im ganzen Haus",
	AutoSchaltet:                  "Schaltet …",
	SaugerFahren:                  "Fahren",
	SaugerFahrenHinweis:           "Gedrückt halten: %s fährt, solange du drückst, und hält an, sobald du loslässt.",
	SaugerVor:                     "Vorwärts",
	SaugerZurueck:                 "Rückwärts",
	SaugerLinks:                   "Nach links drehen",
	SaugerRechts:                  "Nach rechts drehen",
	SaugerStopp:                   "Stopp",
	SaugerFaehrtVor:               "fährt vorwärts …",
	SaugerFaehrtZurueck:           "fährt rückwärts …",
	SaugerDrehtLinks:              "dreht nach links …",
	SaugerDrehtRechts:             "dreht nach rechts …",
	SaugerFahrenFehler:            "%s nimmt das Fahren gerade nicht an. Er hält von selbst an; versuch es gleich noch einmal.",
	SaugerFahrenZuLange:           "%s antwortet nicht. Er hält von selbst an, wenn kein Befehl mehr kommt.",
	SaugerSteht:                   "steht",
	Hauskarte:                     "Hauskarte",
	HauskarteKeine:                "Noch kein Saugroboter hat eine Karte des Hauses gezeichnet.",
	HauskarteLink:                 "Zur Hauskarte",
	RaeumeTitel:                   "Nur einen Raum saugen",
	RaeumeNur:                     "Nur %s saugen",
	RaeumeLaeuft:                  "startet …",
	RaeumeKannNicht:               "Einzelne Räume kann Home Assistant mit %s nicht saugen lassen: er saugt immer die ganze Wohnung.",
	RaeumeOhne:                    "Die Räume, die %s kennt, sind noch keinem Raum im Haus zugeordnet.",
	RaeumeAdmin:                   "Das macht einmal ein Admin auf der Hauskarte.",
	RaeumeZuordnen:                "Räume zuordnen",
	RaeumeZuordnenHinweis:         "Zu jedem Raum, den %s kennt, der Raum im Haus. Danach kann jeder „nur diesen Raum“ saugen lassen. Home Assistant merkt es sich.",
	RaeumeKeiner:                  "– keiner –",
	RaeumeSpeichern:               "Speichern",
	RaeumeSpeichert:               "Speichert …",
	RaeumeGespeichert:             "Gespeichert.",
	RaeumeStumm:                   "Welche Räume %s kennt, sagt Home Assistant gerade nicht. Gleich noch einmal versuchen.",
	RaeumeFehler:                  "Das ließ sich nicht speichern: Home Assistant hat es nicht angenommen. Nichts wurde geändert; versuch es gleich noch einmal.",
	EinstTitel:                    "Einstellungen",
	EinstSaugkraft:                "Saugkraft",
	EinstStellt:                   "stellt …",
	EinstSetzen:                   "Setzen",
	EinstAus:                      "aus",
	EinstAn:                       "an",
	EinstWeg:                      "nicht erreichbar",
	EinstHinweis:                  "Was Home Assistant an diesem Gerät einstellen lässt.",
	OptLeise:                      "Leise",
	OptNormal:                     "Normal",
	OptStark:                      "Stark",
	OptMaximal:                    "Maximal",
	OptWenig:                      "Wenig",
	OptMittel:                     "Mittel",
	OptViel:                       "Viel",
	OptSehrViel:                   "Sehr viel",
	HauskarteOrdnenHinweis:        "Zieh jedes Gerät an seinen Platz auf der Karte – oder tipp es an und dann auf die Stelle. Zieh es von der Karte, um es wegzunehmen.",
	HauskarteFertig:               "Fertig",
	HauskarteAblage:               "Noch nicht auf der Karte",
	HauskarteAlleDa:               "Alle Geräte haben ihren Platz.",
	HauskarteSpeichert:            "speichert …",
	HauskarteGewaehlt:             "%s: tipp jetzt auf seinen Platz auf der Karte.",
	HauskartePlatzFehler:          "Der Platz ließ sich nicht speichern. Nichts wurde geändert; versuch es gleich noch einmal.",
	HauskarteKeinePlaetze:         "Noch kein Gerät hat seinen Platz auf der Karte.",
	HauskarteOrdnenAdmin:          "Die Geräte platziert einmal ein Admin.",
	HauskarteSchalten:             "%s: %s – tippen schaltet, lange drücken öffnet das Gerät",
	HauskarteOeffnen:              "%s: %s – tippen öffnet das Gerät",
	HauskarteWLAN:                 "WLAN",
	HauskarteWLANLaedt:            "WLAN lädt …",
	HauskarteWLANGut:              "gut",
	HauskarteWLANMittel:           "mittel",
	HauskarteWLANSchwach:          "schwach",
	HauskarteWLANGemessen:         "So gut war das WLAN, als %s am %s gesaugt hat.",
	HauskarteWLANNochNie:          "Noch keine WLAN-Karte: %s misst beim nächsten Saugen.",
	HauskarteWLANFehler:           "Die WLAN-Karte ist gerade nicht zu bekommen, weil die Box den Saugroboter-Dienst nicht erreicht. Versuch es in ein paar Minuten noch einmal.",
	HauskarteEtagen:               "Etagen",
	HauskarteEtageOhneKarte:       "Für diese Etage gibt es noch keine Karte. Lass %s dort einmal saugen.",
	HauskarteAndereEtage:          "%s hat gerade die Karte einer anderen Etage geladen. Die Karte dieser Etage zeigt er, sobald er wieder hier saugt.",
	HauskarteGrundriss:            "Grundriss",
	HauskarteGrundrissHinzu:       "Grundriss hinzufügen",
	HauskarteGrundrissAendern:     "Grundriss ändern",
	HauskarteGrundrissEntfernen:   "Grundriss entfernen",
	HauskarteGrundrissFrage:       "Den Grundriss dieser Etage entfernen?",
	HauskarteGrundrissHinweis:     "Ein Foto oder Screenshot vom Plan dieser Etage, als JPEG, PNG oder WebP. Er bleibt auf der Box.",
	HauskarteGrundrissPDF:         "Ein PDF kann Homes nicht als Grundriss nehmen. Mach ein Foto vom Plan oder einen Screenshot der PDF-Seite und lade das hoch.",
	HauskarteBildUnlesbar:         "Dieses Bild kann Homes nicht lesen. Nimm ein JPEG, PNG oder WebP, oder mach ein Foto.",
	HauskarteBildGross:            "Das Bild ist zu groß: höchstens 20 MB.",
	HauskarteBildFehler:           "Das Bild ließ sich auf der Box nicht speichern. Versuch es in ein paar Minuten noch einmal.",
	HauskarteHochladen:            "Hochladen",
	HauskarteLaedtHoch:            "Lädt hoch …",
	HauskarteVerkleinert:          "Wird verkleinert …",
	HauskarteGrundrissGespeichert: "Grundriss gespeichert.",
	HauskarteGrundrissEntfernt:    "Grundriss entfernt.",
	HauskarteGrundrissLiegt:       "Der Grundriss liegt auf der Karte von %s. Der Knopf „Grundriss“ über der Karte zeigt ihn darauf.",
	HauskarteGrundrissLose:        "Der Grundriss liegt noch nicht auf der Karte von %s.",
	HauskarteGrundrissOhneKarte:   "Für diese Etage ist gerade keine Karte eines Saugroboters geladen. Der Grundriss ist gespeichert, aber nicht auf eine Karte gelegt.",
	HauskarteAusrichten:           "Auf die Karte legen",
	HauskarteAusrichtenHinweis:    "Tipp zwei Punkte auf dem Grundriss an, die du auf der Karte von %s wiederfindest, am besten zwei weit auseinanderliegende Hausecken. Dann tippst du dieselben zwei Punkte in derselben Reihenfolge auf der Karte an.",
	HauskarteAusrichtenG1:         "Tipp Punkt 1 auf dem Grundriss an.",
	HauskarteAusrichtenG2:         "Tipp Punkt 2 auf dem Grundriss an.",
	HauskarteAusrichtenK1:         "Tipp jetzt Punkt 1 auf der Karte an.",
	HauskarteAusrichtenK2:         "Tipp Punkt 2 auf der Karte an.",
	HauskarteAusrichtenFertig:     "Alle vier Punkte sind gesetzt. Speichern legt den Grundriss auf die Karte.",
	HauskarteAusrichtenNeu:        "Neu anfangen",
	HauskarteAusrichtenZurueck:    "Zurück zur Hauskarte",
	HauskarteAusrichtenZuNah:      "Die zwei Punkte liegen zu nah beieinander. Fang neu an und nimm zwei Punkte weit auseinander.",
	HauskarteAusgerichtet:         "Der Grundriss liegt jetzt auf der Karte. Passt er nicht, leg ihn noch einmal auf.",
	HauskarteGrundrissAlt:         "Grundriss der Etage %s",
	HauskarteRaumFotos:            "Fotos",
	HauskarteFotoMachen:           "Foto machen",
	HauskarteFotosEins:            "1 Foto",
	HauskarteFotosN:               "%d Fotos",
	HauskarteFotoLoeschen:         "Löschen",
	HauskarteFotoFrage:            "Dieses Foto löschen?",
	HauskarteFotoGespeichert:      "Foto gespeichert.",
	HauskarteFotoGeloescht:        "Foto gelöscht.",
	HauskarteFotoVoll:             "Für diesen Raum sind schon %d Fotos da. Lösch erst eines.",
	ErkennenKnopf:                 "Möbel erkennen",
	ErkennenStartet:               "Startet …",
	ErkennenHinweis:               "Inkling 2 Mini und dann Qwen 3.6 schauen sich die Fotos dieses Raums an (höchstens die %d neuesten). Was beide sehen, gilt als sicher; was nur eines sieht, als vermutet. Die Fotos verlassen die Box nicht. Das dauert ein paar Minuten; ein neuer Durchgang ersetzt den alten, deine Korrekturen bleiben.",
	ErkennenLaedt:                 "%s wird geladen … %d von %d.",
	ErkennenSchaut:                "%s schaut sich %s an … %d von %d.",
	ErkennenSprache:               "Die Sprache ist währenddessen etwas langsamer.",
	ErkennenLaeuftSchon:           "Gerade schauen die Modelle schon Fotos an. Warte, bis sie fertig sind, und tipp dann noch einmal.",
	ErkennenHoehe:                 "Raumhöhe etwa %s m (%s)",
	ErkennenTuer:                  "Tür",
	ErkennenFenster:               "Fenster",
	ErkennenTreppe:                "Treppe",
	ErkennenFehlt:                 "Die Box bietet dieses Modell gerade nicht an; übersprungen.",
	ErkennenBesetzt:               "Die Grafikkarte nutzt gerade %s; dieses Modell wurde übersprungen. Probier es später noch einmal.",
	ErkennenZeit:                  "Keine Antwort innerhalb von %d Min.; abgebrochen.",
	ErkennenKaputt:                "Das Modell hat mit einem Fehler geantwortet; von ihm gibt es diesmal nichts.",
	ErkennenRoh:                   "So hat das Modell geantwortet",
	ErkennenJa:                    "stimmt",
	ErkennenNein:                  "stimmt nicht",
	ErkennenDazu:                  "Fehlt etwas? Zum Beispiel: Sofa",
	ErkennenDazuKnopf:             "Ergänzen",
	ErkennenNochmal:               "%s schaut noch einmal hin … %d von %d.",
	ErkennenStartetNoch:           "%s startet noch … neuer Versuch, %d von %d.",
	ErkennenStartNicht:            "Das Modell konnte nicht starten (die Grafikkarte war noch belegt). Versuch es gleich noch einmal.",
	ErkennenKeines:                "Keines der beiden Modelle hat diesmal eine brauchbare Antwort gegeben. Probier es später noch einmal.",
	ErkennenNurEines:              "Nur ein Modell hat geantwortet; darum ist alles nur vermutet. Sag bei jedem Ding „stimmt“ oder „stimmt nicht“.",
	ErkennenGesehen:               "%d Dinge in %d s",
	ErkennenGrundListe:            "keine Liste",
	ErkennenGrundSchleife:         "dasselbe Ding immer wieder",
	ErkennenGrundLang:             "zu lang, abgebrochen",
	ErkennenUnbrauchbar:           "keine brauchbare Antwort (%s), auch nicht beim zweiten Versuch; von ihm gibt es diesmal nichts.",
	ErkennenSicher:                "sicher",
	ErkennenErgaenzt:              "von dir ergänzt",
	ErkennenVermutet:              "vermutet: nur %s",
	VerbindenTitel:                "Was davon schaltbar ist",
	VerbindenFrageLicht:           "Welche Lampe ist %s?",
	VerbindenFrageRollo:           "Welches Rollo ist %s?",
	VerbindenFrageMedien:          "Welches Gerät ist %s?",
	VerbindenFrageMehr:            "Welche Geräte sind %s?",
	VerbindenKeine:                "keine davon",
	VerbindenIst:                  "%s ist „%s“.",
	VerbindenSind:                 "%s sind „%s“.",
	VerbindenVonHomes:             "von Homes zugeordnet",
	VerbindenVonDir:               "von dir zugeordnet",
	VerbindenAendern:              "Ändern",
	VerbindenNicht:                "%s ist nicht schaltbar. Mit einer smarten Steckdose ginge das.",
	VerbindenNichtMehr:            "%s sind nicht schaltbar. Mit einer smarten Steckdose ginge das.",
	VerbindenAusblenden:           "Ausblenden",
	VerbindenVerloren:             "Das Gerät „%s“, das du gewählt hattest, ist in Home Assistant nicht mehr in diesem Raum.",
	ErkennenAuch:                  "auch: %s",
	ErkennenOrdnet:                "%s legt zusammen, was beide Modelle verschieden genannt haben …",
	ErkennenUmbenennen:            "Umbenennen",
	ErkennenNeuerName:             "Neuer Name",
	ErkennenNameFalsch:            "Ein Name braucht Buchstaben, passt in eine Zeile und hat höchstens 80 Zeichen. Leer lassen gibt den Namen der Modelle zurück.",
	ErkennenKeinModell:            "Auf der Box läuft gerade kein Bildmodell, darum geht „Möbel erkennen“ nicht. Was schon erkannt ist, bleibt hier.",
	ErkennenRundgangWeg:           "Der Rundgang antwortet gerade nicht, darum zeigt Homes hier nichts von „Möbel erkennen“. Lade die Seite gleich noch einmal.",
	HauskarteFotoAlt:              "Foto von %s",
	HauskarteBildGeaendert:        "Die Etage, der Raum oder die Karte hat sich inzwischen geändert. Lade die Seite neu.",
	HauskarteLoescht:              "Löscht …",
	HauskarteKartenEtagen:         "Karte dieser Etage",
	HauskarteKartenEtagenHinweis:  "Welche Karte von %s ist diese Etage? Tipp sie an.",
	HauskarteKarteName:            "Karte „%s“",
	HauskarteKarteGeladen:         "gerade geladen",
	HauskarteBewahrt:              "Stand vom %s, %s hat gerade eine andere Karte geladen.",
	HauskarteGrundrissAndereKarte: "Der Grundriss wurde auf einer anderen Karte ausgerichtet (%s), nicht auf der Karte dieser Etage. Leg ihn neu darauf.",
	HauskarteNeuAusrichten:        "Neu ausrichten",
	HauskarteKeineEtagen:          "Hat das Haus mehrere Etagen? Leg sie in Home Assistant an (Einstellungen → Bereiche → Etage hinzufügen) und gib jedem Raum seine Etage. Dann zeigt die Hauskarte jede Etage für sich.",
	HauskarteEtagenAnlegen:        "Etagen in Home Assistant anlegen",
	HauskarteKarteOhneName:        "Karte ohne Namen",
	HauskarteZuletzt:              "zuletzt gesehen %s",
	HauskarteKeinBild:             "noch kein Bild – Homes sieht sie, sobald %s sie lädt",
	HauskarteKarte:                "Karte",
	HauskarteKarten:               "Karten",
	HauskarteGleicheEtage:         "%s liegen auf dieser Etage, sie zeigt %s. Nimm die richtige, dann liegt nur sie hier.",
	HauskarteGleicheEtageKeine:    "%s liegen auf dieser Etage, sie zeigt keine: Homes hat noch kein Bild davon. Nimm die richtige, dann liegt nur sie hier.",
	HauskarteLiegtAuf:             "liegt auf %s",
	HauskarteBearbeiten:           "Karte bearbeiten",
	HauskarteRundgang:             "Durchs Haus gehen",
	HauskarteNurHier:              "Nur hier saugen",
	HauskarteGeraeteEbene:         "Geräte",
	HauskarteEbenen:               "Was die Karte zeigt",
	HauskarteSchliessen:           "Schließen",
	HauskarteRaumLeer:             "In diesem Raum ist noch kein Gerät.",
	HauskarteRaumMarke:            "Raum",
	HauskarteOffen:                "Noch offen: %s – jetzt einrichten",
	HauskarteOffenKarte:           "Karte für diese Etage",
	HauskarteOffenGrundriss:       "Grundriss für diese Etage",
	HauskarteOffenGeraete:         "Geräte auf die Karte legen",
	HauskarteOffenRaeumeVon:       "Welcher Raum ist das bei %s?",
	KarteLoeschen:                 "Karte löschen …",
	KarteLoeschenWas:              "Wenn du die Karte löschst, ist das weg:",
	KarteLoeschenKarte:            "die Karte, die %s von der Wohnung gezeichnet hat",
	KarteLoeschenRaeume:           "welcher seiner Räume zu welchem Raum des Hauses gehört",
	KarteLoeschenPlaetze:          "die Plätze der Geräte auf dieser Karte",
	KarteLoeschenDanach:           "Beim nächsten Saugen fährt %s die ganze Wohnung ab und zeichnet eine neue Karte. Danach ordnest du seine Räume und die Geräte neu zu.",
	KarteLoeschenJa:               "Ja, Karte löschen",
	KarteLoeschtGerade:            "löscht die Karte …",
	KarteGeloescht:                "%s zeichnet die Karte beim nächsten Saugen neu.",
	KarteLoeschenSaugt:            "%s saugt gerade. Lösch seine Karte, wenn er wieder in der Station steht.",
	KarteLoeschenBenannt:          "Die Karte von %s hat einen eigenen Namen, und Home Assistant nennt ihre Nummer nicht: hier lässt sie sich nicht löschen.",
	KarteLoeschenFehler:           "Home Assistant hat den Auftrag nicht angenommen, die Karte ist noch da. Versuch es später noch einmal.",
	KarteLoeschenZuLange:          "Home Assistant hat nach 20 Sekunden nicht geantwortet. Ob die Karte gelöscht ist, ist nicht sicher: schau beim nächsten Saugen nach, bevor du es noch einmal versuchst.",
	KarteLoeschenPlatzWeg:         "Die Karte ist gelöscht, aber die Plätze der Geräte ließen sich nicht entfernen. Nimm sie unter „Geräte platzieren“ von der Karte.",
	// a guest's invitation (owner 2026-12-18, homes ADR 0007): the guest's page, and Box → Gäste
	"gast.titel":              "Zu Gast",
	"gast.hallo":              "Hallo %s",
	"gast.willkommen":         "Willkommen",
	"gast.bei":                "Du bist zu Gast bei %s. Hier kannst du Licht und ein paar Geräte im Haus schalten.",
	"gast.bei.ohne":           "Hier kannst du Licht und ein paar Geräte im Haus schalten.",
	"gast.bis":                "Der Link gilt bis einschließlich %s.",
	"gast.nichts":             "Gerade gibt es hier nichts zu schalten. Frag die Person, die dich eingeladen hat.",
	"gast.weg":                "Licht und Geräte antworten gerade nicht. Versuch es in einer Minute noch einmal.",
	"gast.abgelaufen":         "Diese Einladung ist abgelaufen.",
	"gast.abgelaufen.text":    "Frag die Person, die dich eingeladen hat, nach einem neuen Link.",
	"gast.wlan":               "Dieser Link funktioniert nur im WLAN des Hauses.",
	"gast.wlan.text":          "Verbinde dein Handy mit dem WLAN des Hauses und lade die Seite neu. Bist du schon im WLAN? Dann schalte am Handy „Privates DNS“ aus und versuch es noch einmal.",
	"gast.zu-viele":           "Das war zu viel auf einmal. Warte einen Moment und versuch es dann noch einmal.",
	"gast.nicht":              "Das darfst du hier nicht schalten.",
	"gast.fehler":             "Das hat nicht geklappt: Licht und Geräte antworten gerade nicht. Versuch es gleich noch einmal.",
	"gast.nur":                "Auf dieser Seite kannst du nur schalten, nichts einstellen oder ändern.",
	"gaeste.titel":            "Gäste",
	"gaeste.wozu":             "Mit einem Link schalten Gäste Licht, Steckdosen, Rollläden und Musik, nur im WLAN des Hauses. Einstellen oder öffnen können sie nichts: keine Türen, keine Kameras, keine Automationen.",
	"gaeste.neu":              "Gast einladen",
	"gaeste.name":             "Für wen? (freiwillig)",
	"gaeste.name.bsp":         "zum Beispiel Oma",
	"gaeste.was":              "Was darf der Gast schalten?",
	"gaeste.raum":             "Alles in %s, auch was später dazukommt",
	"gaeste.wie-lange":        "Wie lange?",
	"gaeste.bis":              "Bis einschließlich",
	"gaeste.immer":            "Bis ich sie beende",
	"gaeste.anlegen":          "Einladung anlegen",
	"gaeste.legt-an":          "Legt an …",
	"gaeste.fertig":           "Die Einladung für %s ist fertig.",
	"gaeste.fertig.ohne":      "Die Einladung ist fertig.",
	"gaeste.einmal":           "Schick den Link oder schreib ihn auf einen NFC-Anhänger. Homes zeigt ihn nur jetzt: Ist er weg, leg einfach eine neue Einladung an. Er funktioniert nur im WLAN des Hauses.",
	"gaeste.kopieren":         "Kopieren",
	"gaeste.teilen":           "Teilen",
	"gaeste.nfc":              "Auf NFC-Anhänger schreiben",
	"gaeste.nfc.nur":          "NFC-Anhänger beschreiben geht mit Chrome auf Android.",
	"gaeste.nfc.halten":       "Halte den Anhänger an die Rückseite des Handys …",
	"gaeste.nfc.fertig":       "Fertig: Gäste halten ihr Handy an den Anhänger.",
	"gaeste.nfc.fehler":       "Der Anhänger wurde nicht beschrieben: Er war zu kurz am Handy, ist gesperrt oder zu klein. Halte ihn noch einmal ruhig an, sonst nimm einen anderen.",
	"gaeste.nfc.verboten":     "Das Handy erlaubt NFC hier nicht. Schalte NFC ein und erlaube es für diese Seite, dann noch einmal.",
	"gaeste.nfc.zeit":         "Kein Anhänger gefunden. Tipp noch einmal und halte ihn ruhig an die Rückseite.",
	"gaeste.liste":            "Einladungen",
	"gaeste.keine":            "Noch keine Einladungen.",
	"gaeste.ohne-name":        "Gast ohne Namen",
	"gaeste.gilt-bis":         "gilt bis einschließlich %s",
	"gaeste.gilt-immer":       "gilt, bis du sie beendest",
	"gaeste.beendet-am":       "beendet am %s",
	"gaeste.abgelaufen-am":    "abgelaufen am %s",
	"gaeste.raum.1":           "Raum",
	"gaeste.raum.n":           "Räume",
	"gaeste.geraet.1":         "Gerät",
	"gaeste.geraet.n":         "Geräte",
	"gaeste.mal":              "%d× geschaltet, zuletzt %s",
	"gaeste.nie":              "noch nicht benutzt",
	"gaeste.beenden":          "Beenden",
	"gaeste.beendet-gerade":   "Beendet …",
	"gaeste.beenden.frage":    "Die Einladung für %s beenden? Der Link geht dann sofort nicht mehr.",
	"gaeste.beendet":          "Die Einladung für %s ist beendet. Der Link geht nicht mehr.",
	"gaeste.fehler.leer":      "Wähl mindestens einen Raum oder ein Gerät aus.",
	"gaeste.fehler.datum":     "Wähl ein Datum ab heute.",
	"gaeste.fehler.name":      "Der Name darf höchstens 40 Zeichen haben.",
	"gaeste.fehler.viele":     "Es sind schon 30 Einladungen offen. Beende erst eine davon.",
	"gaeste.fehler.fremd":     "Diese Einladung gibt es nicht mehr. Lade die Seite neu.",
	"gaeste.fehler.speichern": "Homes konnte die Einladung nicht speichern. Versuch es noch einmal; bleibt es so, steht der Grund im Protokoll von Homes.",
	"gaeste.ha-weg":           "Home Assistant antwortet gerade nicht, darum fehlt die Liste der Geräte. Versuch es in einer Minute noch einmal.",
	"gaeste.nichts":           "Home Assistant kennt kein Licht, keine Steckdose, keinen Rollladen und keine Musik, die ein Gast schalten dürfte.",
	"gaeste.zeile":            "Licht für Gäste, mit einem Link",
	"gaeste.offen.1":          "Einladung offen",
	"gaeste.offen.n":          "Einladungen offen",
}

// The other languages (owner 2026-11-04: the family's words in de/en/es/fr),
// by id and language; a word missing here is German (In). The client's
// language picks them (owner 2026-11-18). First the frame and Start, the
// module titles and the traces the app shows.
var uebersetzt = map[ID]map[string]string{
	NavStart:                      {"en": "Home", "es": "Inicio", "fr": "Accueil"},
	NavAufgaben:                   {"en": "Your tasks", "es": "Tus tareas", "fr": "Tes tâches"},
	NavAbmelden:                   {"en": "Sign out", "es": "Cerrar sesión", "fr": "Se déconnecter"},
	NavAngemeldet:                 {"en": "Signed in as", "es": "Sesión iniciada como", "fr": "Connecté en tant que"},
	NavPlatte:                     {"en": "Add a record", "es": "Añadir un disco", "fr": "Ajouter un disque"},
	"modul.familie":               {"en": "Family", "es": "Familia", "fr": "Famille"},
	"bereich.rezepte":             {"en": "Recipes", "es": "Recetas", "fr": "Recettes"},
	"bereich.archiv":              {"en": "Your archive", "es": "Tu archivo", "fr": "Ton archive"},
	"bereich.ausloeser":           {"en": "Triggers", "es": "Disparadores", "fr": "Déclencheurs"},
	"bereich.austausch":           {"en": "Share contact", "es": "Compartir contacto", "fr": "Partager contact"},
	"box.telefone":                {"en": "Phones", "es": "Teléfonos", "fr": "Téléphones"},
	StartClaim:                    {"en": "Your home, at a glance.", "es": "Tu hogar, de un vistazo.", "fr": "Ta maison, d'un coup d'œil."},
	StartGut:                      {"en": "Your home is doing fine.", "es": "Tu hogar está bien.", "fr": "Ta maison va bien."},
	StartJetzt:                    {"en": "Now", "es": "Ahora", "fr": "Maintenant"},
	StartAusblenden:               {"en": "Hide", "es": "Ocultar", "fr": "Masquer"},
	StartGesichertVor:             {"en": "%s: last backed up %d days ago", "es": "%s: última copia hace %d días", "fr": "%s : dernière sauvegarde il y a %d jours"},
	StartAufgabeOffen:             {"en": "1 task open", "es": "1 tarea pendiente", "fr": "1 tâche ouverte"},
	StartAufgabenOffen:            {"en": "%d tasks open", "es": "%d tareas pendientes", "fr": "%d tâches ouvertes"},
	StartBereiche:                 {"en": "Everything at a glance", "es": "Todo de un vistazo", "fr": "Tout d'un coup d'œil"},
	StartSprechen:                 {"en": "Tell %s …", "es": "Dile a %s …", "fr": "Dis à %s …"},
	StartPinWie:                   {"en": "Under Devices, tap ☆ on a device and it shows up here.", "es": "En Dispositivos, toca ☆ en un dispositivo y aparecerá aquí.", "fr": "Dans Appareils, touche ☆ sur un appareil et il apparaîtra ici."},
	GeraeteAlle:                   {"en": "All →", "es": "Todos →", "fr": "Tous →"},
	GeraeteHinweis:                {"en": "Tap to switch, press and hold to open the device.", "es": "Toca para encender o apagar, mantén pulsado para abrir el dispositivo.", "fr": "Touche pour allumer ou éteindre, appui long pour ouvrir l'appareil."},
	BoxWeg:                        {"en": "Box not reachable – trying again …", "es": "Caja no disponible – reintentando …", "fr": "Box injoignable – nouvel essai …"},
	Stand:                         {"en": "As of %s", "es": "Estado %s", "fr": "État à %s"},
	Geraete:                       {"en": "Your devices", "es": "Tus dispositivos", "fr": "Tes appareils"},
	ImHausNiemand:                 {"en": "Nobody home", "es": "No hay nadie en casa", "fr": "Personne à la maison"},
	ImHausDa:                      {"en": "%s home", "es": "%s en casa", "fr": "%s à la maison"},
	ImHausEineAn:                  {"en": "%s on", "es": "%s encendida", "fr": "%s allumée"},
	ImHausAn:                      {"en": "%d lights on", "es": "%d luces encendidas", "fr": "%d lumières allumées"},
	ImHausAus:                     {"en": "Off", "es": "Apagar", "fr": "Éteindre"},
	ImHausAlleAus:                 {"en": "All off", "es": "Apagar todo", "fr": "Tout éteindre"},
	Und:                           {"en": "and", "es": "y", "fr": "et"},
	"modul.geraete":               {"en": "Devices", "es": "Dispositivos", "fr": "Appareils"},
	"modul.energie":               {"en": "Energy", "es": "Energía", "fr": "Énergie"},
	"modul.sprechen":              {"en": "Talk", "es": "Hablar", "fr": "Parler"},
	"modul.kalender":              {"en": "Calendar", "es": "Calendario", "fr": "Calendrier"},
	"modul.kontakte":              {"en": "Contacts", "es": "Contactos", "fr": "Contacts"},
	"modul.konto":                 {"en": "Homes account", "es": "Cuenta de Homes", "fr": "Compte Homes"},
	"modul.einkauf":               {"en": "Shopping", "es": "Compras", "fr": "Courses"},
	"modul.notizen":               {"en": "Notes", "es": "Notas", "fr": "Notes"},
	"modul.dokumente":             {"en": "Documents", "es": "Documentos", "fr": "Documents"},
	"modul.musik":                 {"en": "Music", "es": "Música", "fr": "Musique"},
	"modul.podcasts":              {"en": "Podcasts", "es": "Pódcasts", "fr": "Podcasts"},
	"modul.hoerbuecher":           {"en": "Audiobooks and podcasts", "es": "Audiolibros y pódcasts", "fr": "Livres audio et podcasts"},
	"modul.gesehen":               {"en": "Watched & heard", "es": "Visto y oído", "fr": "Vu et entendu"},
	"modul.sicherung":             {"en": "Back up data", "es": "Copia de datos", "fr": "Sauvegarder les données"},
	"modul.standort":              {"en": "Location history", "es": "Historial de ubicaciones", "fr": "Historique des positions"},
	"modul.netzlaufwerk":          {"en": "Network drive", "es": "Unidad de red", "fr": "Lecteur réseau"},
	"modul.werkstatt":             {"en": "Workshop", "es": "Taller", "fr": "Atelier"},
	"modul.nutzung":               {"en": "What gets used", "es": "Qué se usa", "fr": "Ce qui sert"},
	"modul.auftraege":             {"en": "Jobs", "es": "Encargos", "fr": "Commandes"},
	"modul.fotos":                 {"en": "Photos", "es": "Fotos", "fr": "Photos"},
	"modul.passwoerter":           {"en": "Passwords", "es": "Contraseñas", "fr": "Mots de passe"},
	"modul.filme":                 {"en": "Films and music", "es": "Películas y música", "fr": "Films et musique"},
	MeineDatenTitel:               {"en": "My data", "es": "Mis datos", "fr": "Mes données"},
	SpurFehlt:                     {"en": "not set up on this box", "es": "no está configurado en esta caja", "fr": "pas installé sur cette box"},
	SpurAus:                       {"en": "switched off", "es": "desactivado", "fr": "désactivé"},
	SpurAngefordert:               {"en": "requested", "es": "solicitado", "fr": "demandé"},
	SpurWartet:                    {"en": "waiting for approval", "es": "esperando aprobación", "fr": "en attente d'approbation"},
	SpurAbgelehnt:                 {"en": "declined", "es": "rechazado", "fr": "refusé"},
	SpurEingerichtet:              {"en": "being set up", "es": "se está configurando", "fr": "en cours d'installation"},
	GesehenAm:                     {"en": "Done, seen on %s", "es": "Hecho, visto el %s", "fr": "Fait, vu le %s"},
	Anfordern:                     {"en": "Request it here", "es": "Solicitarlo aquí", "fr": "Le demander ici"},
	Anfordernd:                    {"en": "Requesting …", "es": "Solicitando …", "fr": "Demande en cours …"},
	ZustandAn:                     {"en": "on", "es": "encendido", "fr": "allumé"},
	ZustandAus:                    {"en": "off", "es": "apagado", "fr": "éteint"},
	ZustandOffen:                  {"en": "open", "es": "abierto", "fr": "ouvert"},
	ZustandZu:                     {"en": "closed", "es": "cerrado", "fr": "fermé"},
	ZustandOeffnet:                {"en": "opening …", "es": "abriendo …", "fr": "s'ouvre …"},
	ZustandSchliesst:              {"en": "closing …", "es": "cerrando …", "fr": "se ferme …"},
	ZustandAngehalten:             {"en": "stopped", "es": "detenido", "fr": "arrêté"},
	ZustandAbgeschlossen:          {"en": "locked", "es": "cerrado con llave", "fr": "verrouillé"},
	ZustandAufgeschlossen:         {"en": "unlocked", "es": "sin llave", "fr": "déverrouillé"},
	ZustandEntriegelt:             {"en": "unlatched", "es": "pestillo abierto", "fr": "loquet ouvert"},
	ZustandEntriegeltGerade:       {"en": "unlatching …", "es": "abriendo el pestillo …", "fr": "ouverture du loquet …"},
	ZustandSchliesstAb:            {"en": "locking …", "es": "cerrando con llave …", "fr": "se verrouille …"},
	ZustandSchliesstAuf:           {"en": "unlocking …", "es": "quitando la llave …", "fr": "se déverrouille …"},
	ZustandKlemmt:                 {"en": "jammed", "es": "atascado", "fr": "bloqué"},
	ZustandSpielt:                 {"en": "playing", "es": "reproduciendo", "fr": "en lecture"},
	ZustandPausiert:               {"en": "paused", "es": "en pausa", "fr": "en pause"},
	ZustandBereit:                 {"en": "ready", "es": "listo", "fr": "prêt"},
	ZustandLaedt:                  {"en": "loading …", "es": "cargando …", "fr": "chargement …"},
	ZustandHeizt:                  {"en": "heating", "es": "calentando", "fr": "chauffe"},
	ZustandKuehlt:                 {"en": "cooling", "es": "enfriando", "fr": "refroidit"},
	ZustandAutomatisch:            {"en": "automatic", "es": "automático", "fr": "automatique"},
	ZustandTrocknet:               {"en": "drying", "es": "secando", "fr": "déshumidifie"},
	ZustandLueftet:                {"en": "fan", "es": "ventilando", "fr": "ventile"},
	ZustandSoll:                   {"en": "target", "es": "objetivo", "fr": "consigne"},
	ZustandNichtErreichbar:        {"en": "not reachable", "es": "no disponible", "fr": "injoignable"},
	ZustandSchlaeft:               {"en": "asleep", "es": "en reposo", "fr": "en veille"},
	ZustandUnbekannt:              {"en": "unknown", "es": "desconocido", "fr": "inconnu"},
	ZustandBatterieFastLeer:       {"en": "battery low", "es": "batería baja", "fr": "batterie faible"},
	ZustandBewegung:               {"en": "motion", "es": "movimiento", "fr": "mouvement"},
	ZustandRuhig:                  {"en": "still", "es": "sin movimiento", "fr": "calme"},
	ZustandDa:                     {"en": "home", "es": "en casa", "fr": "présent"},
	ZustandWeg:                    {"en": "away", "es": "fuera", "fr": "absent"},
	ZustandNass:                   {"en": "wet", "es": "mojado", "fr": "humide"},
	ZustandTrocken:                {"en": "dry", "es": "seco", "fr": "sec"},
	ZustandAlarm:                  {"en": "alarm", "es": "alarma", "fr": "alarme"},
	ZustandInOrdnung:              {"en": "OK", "es": "correcto", "fr": "OK"},
	ZustandProblem:                {"en": "problem", "es": "problema", "fr": "problème"},
	ZustandBatterieLeer:           {"en": "low", "es": "baja", "fr": "faible"},
	ZustandVerbunden:              {"en": "connected", "es": "conectado", "fr": "connecté"},
	ZustandGetrennt:               {"en": "disconnected", "es": "desconectado", "fr": "déconnecté"},
	ZustandSaugt:                  {"en": "cleaning", "es": "aspirando", "fr": "aspire"},
	ZustandLaedtAkku:              {"en": "charging", "es": "cargando", "fr": "en charge"},
	ZustandGeladen:                {"en": "charged", "es": "cargado", "fr": "chargé"},
	ZustandInStation:              {"en": "docked", "es": "en la base", "fr": "sur la base"},
	ZustandStecktFest:             {"en": "stuck", "es": "atascado", "fr": "coincé"},
	ZustandFaehrtHeim:             {"en": "returning …", "es": "volviendo a la base …", "fr": "retourne à la base …"},
	SaugerSaugen:                  {"en": "Clean", "es": "Aspirar", "fr": "Aspirer"},
	SaugerPause:                   {"en": "Pause", "es": "Pausa", "fr": "Pause"},
	SaugerZurStation:              {"en": "Return to base", "es": "Volver a la base", "fr": "Retour à la base"},
	SaugerFinden:                  {"en": "Locate", "es": "Localizar", "fr": "Localiser"},
	SaugerStartet:                 {"en": "starting …", "es": "arrancando …", "fr": "démarre …"},
	SaugerHaeltAn:                 {"en": "pausing …", "es": "pausando …", "fr": "se met en pause …"},
	SaugerKommtHeim:               {"en": "heading home …", "es": "volviendo …", "fr": "rentre …"},
	SaugerPiept:                   {"en": "beeping …", "es": "pitando …", "fr": "bipe …"},
	SaugerJetzt:                   {"en": "Now", "es": "Ahora", "fr": "Maintenant"},
	SaugerAkku:                    {"en": "Battery", "es": "Batería", "fr": "Batterie"},
	SaugerFlaeche:                 {"en": "Area of this clean", "es": "Superficie de esta limpieza", "fr": "Surface de ce nettoyage"},
	SaugerDauer:                   {"en": "Duration", "es": "Duración", "fr": "Durée"},
	SaugerMopp:                    {"en": "Mop", "es": "Mopa", "fr": "Serpillière"},
	SaugerMoppDran:                {"en": "attached", "es": "colocada", "fr": "fixée"},
	SaugerMoppAb:                  {"en": "not attached", "es": "no colocada", "fr": "non fixée"},
	SaugerKarte:                   {"en": "Map", "es": "Mapa", "fr": "Carte"},
	SaugerKarteAlt:                {"en": "Map of the home as %s knows it", "es": "Mapa de la casa tal como lo conoce %s", "fr": "Carte du logement telle que %s la connaît"},
	SaugerKeineKarte:              {"en": "%s has no map yet: it is made during the first clean.", "es": "%s aún no tiene mapa: se crea en la primera limpieza.", "fr": "%s n'a pas encore de carte : elle se crée au premier nettoyage."},
	SaugerPflege:                  {"en": "Care", "es": "Mantenimiento", "fr": "Entretien"},
	SaugerBaldTauschen:            {"en": "replace soon", "es": "cambiar pronto", "fr": "à remplacer bientôt"},
	SaugerPflegeHinweis:           {"en": "How long each part still lasts. Replaced one? Tap “Replaced” next to it.", "es": "Cuánto dura aún cada pieza. ¿Has cambiado una? Toca «Cambiada» a su lado.", "fr": "Combien de temps chaque pièce tient encore. Tu en as remplacé une ? Touche « Remplacée » à côté."},
	SaugerFilter:                  {"en": "Filter", "es": "Filtro", "fr": "Filtre"},
	SaugerHauptbuerste:            {"en": "Main brush", "es": "Cepillo principal", "fr": "Brosse principale"},
	SaugerSeitenbuerste:           {"en": "Side brush", "es": "Cepillo lateral", "fr": "Brosse latérale"},
	SaugerPflegeeinheit:           {"en": "Care unit", "es": "Unidad de mantenimiento", "fr": "Unité d'entretien"},
	SaugerGewechselt:              {"en": "Replaced", "es": "Cambiada", "fr": "Remplacée"},
	SaugerFrageFilter:             {"en": "Put in a new filter? %s then counts from 100 %% again.", "es": "¿Has puesto un filtro nuevo? %s vuelve a contar desde el 100 %%.", "fr": "Tu as mis un filtre neuf ? %s recompte alors à partir de 100 %%."},
	SaugerFrageHaupt:              {"en": "Put in a new main brush? %s then counts from 100 %% again.", "es": "¿Has puesto un cepillo principal nuevo? %s vuelve a contar desde el 100 %%.", "fr": "Tu as mis une brosse principale neuve ? %s recompte alors à partir de 100 %%."},
	SaugerFrageSeite:              {"en": "Put in a new side brush? %s then counts from 100 %% again.", "es": "¿Has puesto un cepillo lateral nuevo? %s vuelve a contar desde el 100 %%.", "fr": "Tu as mis une brosse latérale neuve ? %s recompte alors à partir de 100 %%."},
	SaugerFragePflege:             {"en": "Put in a new care unit? %s then counts from 100 %% again.", "es": "¿Has puesto una unidad de mantenimiento nueva? %s vuelve a contar desde el 100 %%.", "fr": "Tu as mis une unité d'entretien neuve ? %s recompte alors à partir de 100 %%."},
	SaugerGewechseltJa:            {"en": "Yes, it's new", "es": "Sí, es nueva", "fr": "Oui, c'est neuf"},
	SaugerSetztZurueck:            {"en": "resetting …", "es": "restableciendo …", "fr": "remise à zéro …"},
	SaugerGleich:                  {"en": "replaced", "es": "cambiada", "fr": "remplacée"},
	SaugerGleichHinweis:           {"en": "Set to 100 %% shortly: %s shows it as soon as it next reports its state.", "es": "Pronto en el 100 %%: %s lo mostrará en cuanto vuelva a informar de su estado.", "fr": "Bientôt à 100 %% : %s l'affichera dès qu'il donnera de nouveau son état."},
	SaugerGewechseltNein:          {"en": "That did not work: Home Assistant did not take the command, %s keeps counting as before. Try again in a moment.", "es": "No ha funcionado: Home Assistant no aceptó la orden, %s sigue contando como antes. Inténtalo de nuevo enseguida.", "fr": "Ça n'a pas marché : Home Assistant n'a pas pris la commande, %s continue de compter comme avant. Réessaie dans un instant."},
	SaugerGewechseltLange:         {"en": "Home Assistant did not answer in time. Whether %s counts from 100 %% again is not certain: look here again later before you try once more.", "es": "Home Assistant no respondió a tiempo. No es seguro si %s vuelve a contar desde el 100 %%: mira aquí más tarde antes de intentarlo otra vez.", "fr": "Home Assistant n'a pas répondu à temps. Pas sûr que %s recompte à partir de 100 %% : regarde ici plus tard avant de réessayer."},
	SaugerLetzte:                  {"en": "Last clean", "es": "Última limpieza", "fr": "Dernier nettoyage"},
	SaugerLetzteFertig:            {"en": "finished", "es": "terminada", "fr": "terminé"},
	SaugerLetzteHinweise:          {"en": "finished with warnings", "es": "terminada con avisos", "fr": "terminé avec des avertissements"},
	SaugerLetzteVonHand:           {"en": "stopped by hand", "es": "detenida a mano", "fr": "arrêté à la main"},
	SaugerKeineLetzte:             {"en": "No clean known yet.", "es": "Aún no se conoce ninguna limpieza.", "fr": "Aucun nettoyage connu pour l'instant."},
	SaugerNichtErreichbar:         {"en": "Home Assistant cannot reach %s right now: the buttons work again as soon as it reports back.", "es": "Home Assistant no llega a %s ahora mismo: los botones vuelven a funcionar en cuanto responda.", "fr": "Home Assistant ne joint pas %s pour l'instant : les boutons remarchent dès qu'il répond."},
	SaugerStummUhr:                {"en": "no answer since %s", "es": "sin respuesta desde las %s", "fr": "pas de réponse depuis %s"},
	SaugerStummTag:                {"en": "no answer since %s", "es": "sin respuesta desde el %s", "fr": "pas de réponse depuis le %s"},
	SaugerStummDatum:              {"en": "Jan 2", "es": "02/01", "fr": "02/01"},
	SaugerStummHinweis:            {"en": "%s is not reporting: what you see here is its last word, not now. The buttons work again as soon as it reports back.", "es": "%s no da señales: lo que ves aquí es su último estado, no el de ahora. Los botones vuelven a funcionar en cuanto responda.", "fr": "%s ne donne plus de nouvelles : ce que tu vois ici est son dernier état, pas l'actuel. Les boutons remarchent dès qu'il répond."},
	SaugerStecktFestZeile:         {"en": "%s is stuck", "es": "%s está atascado", "fr": "%s est coincé"},
	SaugerFertigZeile:             {"en": "%s is done", "es": "%s ha terminado", "fr": "%s a terminé"},
	SaugerTauschen:                {"en": "Replace the %s", "es": "Cambiar: %s", "fr": "Remplacer : %s"},
	SaugerNoch:                    {"en": "%d %% lifespan left.", "es": "Queda un %d %% de vida útil.", "fr": "Encore %d %% de durée de vie."},
	AutoTitel:                     {"en": "Automations", "es": "Automatizaciones", "fr": "Automatisations"},
	AutoMitGeraet:                 {"en": "Automations using this device", "es": "Automatizaciones con este dispositivo", "fr": "Automatisations avec cet appareil"},
	AutoKeine:                     {"en": "No automation uses this device.", "es": "Ninguna automatización usa este dispositivo.", "fr": "Aucune automatisation n'utilise cet appareil."},
	AutoKeineImHaus:               {"en": "There is no automation in the home yet.", "es": "Aún no hay ninguna automatización en casa.", "fr": "Il n'y a encore aucune automatisation à la maison."},
	AutoZuletzt:                   {"en": "last ran %s", "es": "última vez %s", "fr": "dernière fois %s"},
	AutoNie:                       {"en": "never ran yet", "es": "nunca se ha ejecutado", "fr": "jamais exécutée"},
	AutoAus:                       {"en": "switched off", "es": "desactivada", "fr": "désactivée"},
	AutoAlle:                      {"en": "All automations", "es": "Todas las automatizaciones", "fr": "Toutes les automatisations"},
	AutoHinweis:                   {"en": "The switch turns an automation on or off. What it does, you change in words.", "es": "El interruptor activa o desactiva una automatización. Lo que hace se cambia con palabras.", "fr": "L'interrupteur active ou désactive une automatisation. Ce qu'elle fait se change avec des mots."},
	AutoNeu:                       {"en": "A new automation? Tell %s what should happen, for example: “When I come home in the evening, turn on the hall light.”", "es": "¿Una automatización nueva? Dile a %s qué debe pasar, por ejemplo: «Cuando llegue a casa por la tarde, enciende la luz del pasillo».", "fr": "Une nouvelle automatisation ? Dis à %s ce qui doit se passer, par exemple : « Quand je rentre le soir, allume la lumière du couloir. »"},
	AutoSagen:                     {"en": "Tell %s", "es": "Díselo a %s", "fr": "Dis-le à %s"},
	AutoStumm:                     {"en": "Home Assistant is not saying which automations there are right now. Try again in a moment.", "es": "Home Assistant no dice ahora qué automatizaciones hay. Vuelve a intentarlo enseguida.", "fr": "Home Assistant ne dit pas pour l'instant quelles automatisations existent. Réessaie dans un instant."},
	AutoGeraetStumm:               {"en": "Home Assistant is not saying right now which automations use this device.", "es": "Home Assistant no dice ahora qué automatizaciones usan este dispositivo.", "fr": "Home Assistant ne dit pas pour l'instant quelles automatisations utilisent cet appareil."},
	AutoGanzesHaus:                {"en": "Whole home", "es": "Toda la casa", "fr": "Toute la maison"},
	AutoSchaltet:                  {"en": "Switching …", "es": "Cambiando …", "fr": "Bascule …"},
	SaugerFahren:                  {"en": "Drive", "es": "Conducir", "fr": "Piloter"},
	SaugerFahrenHinweis:           {"en": "Press and hold: %s drives while you press and stops as soon as you let go.", "es": "Mantén pulsado: %s avanza mientras pulses y se detiene en cuanto sueltes.", "fr": "Maintiens appuyé : %s roule tant que tu appuies et s'arrête dès que tu lâches."},
	SaugerVor:                     {"en": "Forward", "es": "Adelante", "fr": "En avant"},
	SaugerZurueck:                 {"en": "Backward", "es": "Atrás", "fr": "En arrière"},
	SaugerLinks:                   {"en": "Turn left", "es": "Girar a la izquierda", "fr": "Tourner à gauche"},
	SaugerRechts:                  {"en": "Turn right", "es": "Girar a la derecha", "fr": "Tourner à droite"},
	SaugerStopp:                   {"en": "Stop", "es": "Parar", "fr": "Stop"},
	SaugerFaehrtVor:               {"en": "driving forward …", "es": "avanzando …", "fr": "avance …"},
	SaugerFaehrtZurueck:           {"en": "driving backward …", "es": "retrocediendo …", "fr": "recule …"},
	SaugerDrehtLinks:              {"en": "turning left …", "es": "girando a la izquierda …", "fr": "tourne à gauche …"},
	SaugerDrehtRechts:             {"en": "turning right …", "es": "girando a la derecha …", "fr": "tourne à droite …"},
	SaugerFahrenFehler:            {"en": "%s is not taking drive commands right now. It stops by itself; try again in a moment.", "es": "%s no acepta ahora las órdenes de conducción. Se detiene solo; vuelve a intentarlo enseguida.", "fr": "%s n'accepte pas les commandes de pilotage pour l'instant. Il s'arrête tout seul ; réessaie dans un instant."},
	SaugerFahrenZuLange:           {"en": "%s does not answer. It stops by itself when no more commands come.", "es": "%s no responde. Se detiene solo cuando no llegan más órdenes.", "fr": "%s ne répond pas. Il s'arrête tout seul quand plus aucune commande n'arrive."},
	SaugerSteht:                   {"en": "stopped", "es": "parado", "fr": "à l'arrêt"},
	Hauskarte:                     {"en": "House map", "es": "Mapa de la casa", "fr": "Plan de la maison"},
	HauskarteKeine:                {"en": "No robot vacuum has drawn a map of the home yet.", "es": "Ningún robot aspirador ha dibujado aún un mapa de la casa.", "fr": "Aucun robot aspirateur n'a encore dessiné de plan de la maison."},
	HauskarteLink:                 {"en": "To the house map", "es": "Al mapa de la casa", "fr": "Vers le plan de la maison"},
	RaeumeTitel:                   {"en": "Clean one room only", "es": "Aspirar solo una habitación", "fr": "N'aspirer qu'une pièce"},
	RaeumeNur:                     {"en": "Clean %s only", "es": "Aspirar solo %s", "fr": "N'aspirer que %s"},
	RaeumeLaeuft:                  {"en": "starting …", "es": "arrancando …", "fr": "démarre …"},
	RaeumeKannNicht:               {"en": "Home Assistant cannot have %s clean single rooms: it always cleans the whole home.", "es": "Home Assistant no puede hacer que %s aspire habitaciones sueltas: siempre aspira toda la casa.", "fr": "Home Assistant ne peut pas faire aspirer des pièces seules à %s : il aspire toujours tout le logement."},
	RaeumeOhne:                    {"en": "The rooms %s knows are not matched to the home's rooms yet.", "es": "Las habitaciones que conoce %s aún no están asignadas a las de la casa.", "fr": "Les pièces que %s connaît ne sont pas encore associées à celles de la maison."},
	RaeumeAdmin:                   {"en": "An admin does that once on the house map.", "es": "Lo hace una vez un administrador en el mapa de la casa.", "fr": "Un administrateur le fait une fois sur le plan de la maison."},
	RaeumeZuordnen:                {"en": "Match rooms", "es": "Asignar habitaciones", "fr": "Associer les pièces"},
	RaeumeZuordnenHinweis:         {"en": "For each room %s knows, the room in the home. Then anyone can have “this room only” cleaned. Home Assistant remembers it.", "es": "Para cada habitación que conoce %s, la habitación de la casa. Después cualquiera puede pedir que aspire «solo esta habitación». Home Assistant lo recuerda.", "fr": "Pour chaque pièce que %s connaît, la pièce de la maison. Ensuite chacun peut faire aspirer « seulement cette pièce ». Home Assistant s'en souvient."},
	RaeumeKeiner:                  {"en": "– none –", "es": "– ninguna –", "fr": "– aucune –"},
	RaeumeSpeichern:               {"en": "Save", "es": "Guardar", "fr": "Enregistrer"},
	RaeumeSpeichert:               {"en": "Saving …", "es": "Guardando …", "fr": "Enregistre …"},
	RaeumeGespeichert:             {"en": "Saved.", "es": "Guardado.", "fr": "Enregistré."},
	RaeumeStumm:                   {"en": "Home Assistant is not saying right now which rooms %s knows. Try again in a moment.", "es": "Home Assistant no dice ahora qué habitaciones conoce %s. Vuelve a intentarlo enseguida.", "fr": "Home Assistant ne dit pas pour l'instant quelles pièces %s connaît. Réessaie dans un instant."},
	RaeumeFehler:                  {"en": "That could not be saved: Home Assistant did not take it. Nothing was changed; try again in a moment.", "es": "No se pudo guardar: Home Assistant no lo aceptó. No se cambió nada; vuelve a intentarlo enseguida.", "fr": "Impossible d'enregistrer : Home Assistant ne l'a pas accepté. Rien n'a changé ; réessaie dans un instant."},
	EinstTitel:                    {"en": "Settings", "es": "Ajustes", "fr": "Réglages"},
	EinstSaugkraft:                {"en": "Suction power", "es": "Potencia de aspiración", "fr": "Puissance d'aspiration"},
	EinstStellt:                   {"en": "setting …", "es": "ajustando …", "fr": "règle …"},
	EinstSetzen:                   {"en": "Set", "es": "Fijar", "fr": "Régler"},
	EinstAus:                      {"en": "off", "es": "apagado", "fr": "éteint"},
	EinstAn:                       {"en": "on", "es": "encendido", "fr": "allumé"},
	EinstWeg:                      {"en": "not reachable", "es": "no disponible", "fr": "injoignable"},
	EinstHinweis:                  {"en": "What Home Assistant lets you set on this device.", "es": "Lo que Home Assistant permite ajustar en este aparato.", "fr": "Ce que Home Assistant permet de régler sur cet appareil."},
	OptLeise:                      {"en": "Quiet", "es": "Silencioso", "fr": "Silencieux"},
	OptNormal:                     {"en": "Normal", "es": "Normal", "fr": "Normal"},
	OptStark:                      {"en": "Strong", "es": "Fuerte", "fr": "Fort"},
	OptMaximal:                    {"en": "Maximum", "es": "Máximo", "fr": "Maximum"},
	OptWenig:                      {"en": "Low", "es": "Poco", "fr": "Faible"},
	OptMittel:                     {"en": "Medium", "es": "Medio", "fr": "Moyen"},
	OptViel:                       {"en": "High", "es": "Mucho", "fr": "Élevé"},
	OptSehrViel:                   {"en": "Very high", "es": "Muchísimo", "fr": "Très élevé"},
	HauskarteOrdnenHinweis:        {"en": "Drag each device to its place on the map – or tap it, then the spot. Drag it off the map to take it away.", "es": "Arrastra cada aparato a su sitio en el mapa, o tócalo y luego el lugar. Arrástralo fuera del mapa para quitarlo.", "fr": "Fais glisser chaque appareil à sa place sur le plan – ou touche-le, puis l'endroit. Fais-le glisser hors du plan pour l'enlever."},
	HauskarteFertig:               {"en": "Done", "es": "Listo", "fr": "Terminé"},
	HauskarteAblage:               {"en": "Not on the map yet", "es": "Aún no en el mapa", "fr": "Pas encore sur le plan"},
	HauskarteAlleDa:               {"en": "Every device has its place.", "es": "Todos los aparatos tienen su sitio.", "fr": "Chaque appareil a sa place."},
	HauskarteSpeichert:            {"en": "saving …", "es": "guardando …", "fr": "enregistre …"},
	HauskarteGewaehlt:             {"en": "%s: now tap its place on the map.", "es": "%s: ahora toca su sitio en el mapa.", "fr": "%s : touche maintenant sa place sur le plan."},
	HauskartePlatzFehler:          {"en": "The place could not be saved. Nothing was changed; try again in a moment.", "es": "No se pudo guardar el sitio. No se cambió nada; vuelve a intentarlo enseguida.", "fr": "Impossible d'enregistrer la place. Rien n'a changé ; réessaie dans un instant."},
	HauskarteKeinePlaetze:         {"en": "No device has its place on the map yet.", "es": "Ningún aparato tiene aún su sitio en el mapa.", "fr": "Aucun appareil n'a encore sa place sur le plan."},
	HauskarteOrdnenAdmin:          {"en": "An admin places the devices once.", "es": "Un administrador coloca los aparatos una vez.", "fr": "Un administrateur place les appareils une fois."},
	HauskarteSchalten:             {"en": "%s: %s – tap switches, long press opens the device", "es": "%s: %s – tocar conmuta, mantener abre el aparato", "fr": "%s : %s – toucher bascule, appui long ouvre l'appareil"},
	HauskarteOeffnen:              {"en": "%s: %s – tap opens the device", "es": "%s: %s – tocar abre el aparato", "fr": "%s : %s – toucher ouvre l'appareil"},
	HauskarteWLAN:                 {"en": "Wi-Fi", "es": "Wi-Fi", "fr": "Wi-Fi"},
	HauskarteWLANLaedt:            {"en": "Wi-Fi loading …", "es": "Cargando Wi-Fi …", "fr": "Wi-Fi en chargement …"},
	HauskarteWLANGut:              {"en": "good", "es": "buena", "fr": "bon"},
	HauskarteWLANMittel:           {"en": "fair", "es": "media", "fr": "moyen"},
	HauskarteWLANSchwach:          {"en": "weak", "es": "débil", "fr": "faible"},
	HauskarteWLANGemessen:         {"en": "How good the Wi-Fi was when %s cleaned on %s.", "es": "Así era el Wi-Fi cuando %s limpió el %s.", "fr": "La qualité du Wi-Fi quand %s a nettoyé le %s."},
	HauskarteWLANNochNie:          {"en": "No Wi-Fi map yet: %s measures it during the next clean.", "es": "Aún no hay mapa de Wi-Fi: %s lo mide en la próxima limpieza.", "fr": "Pas encore de carte Wi-Fi : %s la mesure au prochain nettoyage."},
	HauskarteWLANFehler:           {"en": "The Wi-Fi map cannot be fetched right now because the box does not reach the robot vacuum service. Try again in a few minutes.", "es": "Ahora no se puede obtener el mapa de Wi-Fi porque la caja no llega al servicio del robot aspirador. Vuelve a intentarlo en unos minutos.", "fr": "La carte Wi-Fi n'est pas disponible pour l'instant, car la box n'atteint pas le service de l'aspirateur robot. Réessaie dans quelques minutes."},
	HauskarteWLANBild:             {"en": "The Wi-Fi map cannot be laid over the map right now because Home Assistant delivers no matching picture of it. Try again in a few minutes.", "es": "Ahora el mapa de Wi-Fi no se puede poner sobre el mapa porque Home Assistant no da una imagen que encaje. Vuelve a intentarlo en unos minutos.", "fr": "La carte Wi-Fi ne peut pas être posée sur le plan pour l'instant, car Home Assistant ne fournit pas d'image qui corresponde. Réessaie dans quelques minutes."},
	HauskarteEtagen:               {"en": "Floors", "es": "Plantas", "fr": "Étages"},
	HauskarteEtageOhneKarte:       {"en": "There is no map for this floor yet. Let %s clean there once.", "es": "Aún no hay mapa de esta planta. Deja que %s limpie allí una vez.", "fr": "Il n'y a pas encore de carte pour cet étage. Laisse %s y nettoyer une fois."},
	HauskarteAndereEtage:          {"en": "%s has another floor's map loaded right now. It shows this floor's map once it cleans here again.", "es": "%s tiene cargado ahora el mapa de otra planta. Mostrará el de esta planta cuando vuelva a limpiar aquí.", "fr": "%s a chargé la carte d'un autre étage. Il montrera celle de cet étage dès qu'il y nettoiera de nouveau."},
	HauskarteGrundriss:            {"en": "Floor plan", "es": "Plano", "fr": "Plan"},
	HauskarteGrundrissHinzu:       {"en": "Add floor plan", "es": "Añadir plano", "fr": "Ajouter un plan"},
	HauskarteGrundrissAendern:     {"en": "Change floor plan", "es": "Cambiar plano", "fr": "Changer le plan"},
	HauskarteGrundrissEntfernen:   {"en": "Remove floor plan", "es": "Quitar plano", "fr": "Retirer le plan"},
	HauskarteGrundrissFrage:       {"en": "Remove this floor's plan?", "es": "¿Quitar el plano de esta planta?", "fr": "Retirer le plan de cet étage ?"},
	HauskarteGrundrissHinweis:     {"en": "A photo or screenshot of this floor's plan, as JPEG, PNG or WebP. It stays on the box.", "es": "Una foto o captura del plano de esta planta, en JPEG, PNG o WebP. Se queda en la caja.", "fr": "Une photo ou une capture du plan de cet étage, en JPEG, PNG ou WebP. Il reste sur la box."},
	HauskarteGrundrissPDF:         {"en": "Homes cannot take a PDF as a floor plan. Take a photo of the plan or a screenshot of the PDF page and upload that.", "es": "Homes no puede usar un PDF como plano. Haz una foto del plano o una captura de la página del PDF y súbela.", "fr": "Homes ne peut pas prendre un PDF comme plan. Prends une photo du plan ou une capture de la page du PDF et envoie-la."},
	HauskarteBildUnlesbar:         {"en": "Homes cannot read this picture. Use a JPEG, PNG or WebP, or take a photo.", "es": "Homes no puede leer esta imagen. Usa un JPEG, PNG o WebP, o haz una foto.", "fr": "Homes ne peut pas lire cette image. Prends un JPEG, PNG ou WebP, ou fais une photo."},
	HauskarteBildGross:            {"en": "The picture is too large: 20 MB at most.", "es": "La imagen es demasiado grande: 20 MB como máximo.", "fr": "L'image est trop grande : 20 Mo au maximum."},
	HauskarteBildFehler:           {"en": "The picture could not be saved on the box. Try again in a few minutes.", "es": "No se pudo guardar la imagen en la caja. Vuelve a intentarlo en unos minutos.", "fr": "L'image n'a pas pu être enregistrée sur la box. Réessaie dans quelques minutes."},
	HauskarteHochladen:            {"en": "Upload", "es": "Subir", "fr": "Envoyer"},
	HauskarteLaedtHoch:            {"en": "Uploading …", "es": "Subiendo …", "fr": "Envoi …"},
	HauskarteVerkleinert:          {"en": "Making it smaller …", "es": "Reduciendo …", "fr": "Réduction …"},
	HauskarteGrundrissGespeichert: {"en": "Floor plan saved.", "es": "Plano guardado.", "fr": "Plan enregistré."},
	HauskarteGrundrissEntfernt:    {"en": "Floor plan removed.", "es": "Plano quitado.", "fr": "Plan retiré."},
	HauskarteGrundrissLiegt:       {"en": "The floor plan lies on %s's map. The button “Floor plan” above the map shows it there.", "es": "El plano está sobre el mapa de %s. El botón «Plano» encima del mapa lo muestra.", "fr": "Le plan est posé sur la carte de %s. Le bouton « Plan » au-dessus de la carte l'y affiche."},
	HauskarteGrundrissLose:        {"en": "The floor plan is not on %s's map yet.", "es": "El plano aún no está sobre el mapa de %s.", "fr": "Le plan n'est pas encore posé sur la carte de %s."},
	HauskarteGrundrissOhneKarte:   {"en": "No robot vacuum map is loaded for this floor right now. The floor plan is saved, but not laid on a map.", "es": "Ahora no hay ningún mapa de robot aspirador cargado para esta planta. El plano está guardado, pero no colocado sobre un mapa.", "fr": "Aucune carte d'aspirateur robot n'est chargée pour cet étage. Le plan est enregistré, mais pas posé sur une carte."},
	HauskarteAusrichten:           {"en": "Lay on the map", "es": "Colocar sobre el mapa", "fr": "Poser sur la carte"},
	HauskarteAusrichtenHinweis:    {"en": "Tap two points on the floor plan that you can find on %s's map, ideally two corners of the house far apart. Then tap the same two points in the same order on the map.", "es": "Toca dos puntos del plano que encuentres en el mapa de %s, mejor dos esquinas de la casa alejadas. Luego toca los mismos dos puntos en el mismo orden en el mapa.", "fr": "Touche deux points du plan que tu retrouves sur la carte de %s, de préférence deux coins de la maison éloignés. Puis touche les mêmes deux points dans le même ordre sur la carte."},
	HauskarteAusrichtenG1:         {"en": "Tap point 1 on the floor plan.", "es": "Toca el punto 1 en el plano.", "fr": "Touche le point 1 sur le plan."},
	HauskarteAusrichtenG2:         {"en": "Tap point 2 on the floor plan.", "es": "Toca el punto 2 en el plano.", "fr": "Touche le point 2 sur le plan."},
	HauskarteAusrichtenK1:         {"en": "Now tap point 1 on the map.", "es": "Ahora toca el punto 1 en el mapa.", "fr": "Touche maintenant le point 1 sur la carte."},
	HauskarteAusrichtenK2:         {"en": "Tap point 2 on the map.", "es": "Toca el punto 2 en el mapa.", "fr": "Touche le point 2 sur la carte."},
	HauskarteAusrichtenFertig:     {"en": "All four points are set. Save lays the floor plan on the map.", "es": "Los cuatro puntos están puestos. Guardar coloca el plano sobre el mapa.", "fr": "Les quatre points sont placés. Enregistrer pose le plan sur la carte."},
	HauskarteAusrichtenNeu:        {"en": "Start over", "es": "Empezar de nuevo", "fr": "Recommencer"},
	HauskarteAusrichtenZurueck:    {"en": "Back to the house map", "es": "Volver al mapa de la casa", "fr": "Retour au plan de la maison"},
	HauskarteAusrichtenZuNah:      {"en": "The two points are too close together. Start over and pick two points far apart.", "es": "Los dos puntos están demasiado juntos. Empieza de nuevo y elige dos puntos alejados.", "fr": "Les deux points sont trop proches. Recommence avec deux points éloignés."},
	HauskarteAusgerichtet:         {"en": "The floor plan now lies on the map. If it does not fit, lay it on again.", "es": "El plano ya está sobre el mapa. Si no encaja, colócalo de nuevo.", "fr": "Le plan est maintenant posé sur la carte. S'il ne colle pas, pose-le à nouveau."},
	HauskarteGrundrissAlt:         {"en": "Floor plan of %s", "es": "Plano de %s", "fr": "Plan de %s"},
	HauskarteRaumFotos:            {"en": "Photos", "es": "Fotos", "fr": "Photos"},
	HauskarteFotoMachen:           {"en": "Take a photo", "es": "Hacer una foto", "fr": "Prendre une photo"},
	HauskarteFotosEins:            {"en": "1 photo", "es": "1 foto", "fr": "1 photo"},
	HauskarteFotosN:               {"en": "%d photos", "es": "%d fotos", "fr": "%d photos"},
	HauskarteFotoLoeschen:         {"en": "Delete", "es": "Borrar", "fr": "Supprimer"},
	HauskarteFotoFrage:            {"en": "Delete this photo?", "es": "¿Borrar esta foto?", "fr": "Supprimer cette photo ?"},
	HauskarteFotoGespeichert:      {"en": "Photo saved.", "es": "Foto guardada.", "fr": "Photo enregistrée."},
	HauskarteFotoGeloescht:        {"en": "Photo deleted.", "es": "Foto borrada.", "fr": "Photo supprimée."},
	HauskarteFotoVoll:             {"en": "This room already has %d photos. Delete one first.", "es": "Esta habitación ya tiene %d fotos. Borra una primero.", "fr": "Cette pièce a déjà %d photos. Supprimes-en une d'abord."},
	ErkennenKnopf:                 {"en": "Recognise furniture", "es": "Reconocer muebles", "fr": "Reconnaître les meubles"},
	ErkennenStartet:               {"en": "Starting …", "es": "Iniciando …", "fr": "Démarre …"},
	ErkennenHinweis:               {"en": "Inkling 2 Mini and then Qwen 3.6 look at this room's photos (at most the %d newest). What both see counts as sure; what only one sees, as a guess. The photos never leave the box. It takes a few minutes; a new run replaces the last one, your corrections stay.", "es": "Inkling 2 Mini y después Qwen 3.6 miran las fotos de esta habitación (como mucho las %d más recientes). Lo que ven los dos cuenta como seguro; lo que ve solo uno, como supuesto. Las fotos no salen de la caja. Tarda unos minutos; una pasada nueva sustituye a la anterior, tus correcciones se quedan.", "fr": "Inkling 2 Mini puis Qwen 3.6 regardent les photos de cette pièce (au plus les %d plus récentes). Ce que les deux voient compte comme sûr ; ce qu'un seul voit, comme supposé. Les photos ne quittent pas la box. Cela prend quelques minutes ; un nouveau passage remplace le précédent, tes corrections restent."},
	ErkennenLaedt:                 {"en": "Loading %s … %d of %d.", "es": "Cargando %s … %d de %d.", "fr": "Chargement de %s … %d sur %d."},
	ErkennenSchaut:                {"en": "%s is looking at %s … %d of %d.", "es": "%s está mirando %s … %d de %d.", "fr": "%s regarde %s … %d sur %d."},
	ErkennenSprache:               {"en": "Meanwhile the voice is a little slower.", "es": "Mientras tanto, la voz va algo más lenta.", "fr": "Pendant ce temps, la voix est un peu plus lente."},
	ErkennenLaeuftSchon:           {"en": "The models are already looking at photos. Wait until they are done, then tap again.", "es": "Los modelos ya están mirando fotos. Espera a que terminen y vuelve a tocar.", "fr": "Les modèles regardent déjà des photos. Attends qu'ils aient fini, puis touche à nouveau."},
	ErkennenHoehe:                 {"en": "Room height about %s m (%s)", "es": "Altura de la habitación unos %s m (%s)", "fr": "Hauteur de la pièce environ %s m (%s)"},
	ErkennenTuer:                  {"en": "door", "es": "puerta", "fr": "porte"},
	ErkennenFenster:               {"en": "window", "es": "ventana", "fr": "fenêtre"},
	ErkennenTreppe:                {"en": "stairs", "es": "escalera", "fr": "escalier"},
	ErkennenFehlt:                 {"en": "The box does not offer this model right now; skipped.", "es": "La caja no ofrece este modelo ahora mismo; omitido.", "fr": "La box ne propose pas ce modèle en ce moment ; ignoré."},
	ErkennenBesetzt:               {"en": "%s is using the graphics card right now; this model was skipped. Try again later.", "es": "%s está usando la tarjeta gráfica ahora mismo; se omitió este modelo. Inténtalo más tarde.", "fr": "%s utilise la carte graphique en ce moment ; ce modèle a été ignoré. Réessaie plus tard."},
	ErkennenZeit:                  {"en": "No answer within %d min; stopped.", "es": "Sin respuesta en %d min; cancelado.", "fr": "Pas de réponse en %d min ; arrêté."},
	ErkennenKaputt:                {"en": "The model answered with an error; nothing from it this time.", "es": "El modelo respondió con un error; esta vez no hay nada suyo.", "fr": "Le modèle a répondu par une erreur ; rien de lui cette fois."},
	ErkennenRoh:                   {"en": "What the model answered", "es": "Lo que respondió el modelo", "fr": "Ce que le modèle a répondu"},
	ErkennenJa:                    {"en": "right", "es": "correcto", "fr": "juste"},
	ErkennenNein:                  {"en": "wrong", "es": "incorrecto", "fr": "faux"},
	ErkennenDazu:                  {"en": "Something missing? For example: sofa", "es": "¿Falta algo? Por ejemplo: sofá", "fr": "Il manque quelque chose ? Par exemple : canapé"},
	ErkennenDazuKnopf:             {"en": "Add", "es": "Añadir", "fr": "Ajouter"},
	ErkennenNochmal:               {"en": "%s is taking another look … %d of %d.", "es": "%s vuelve a mirar … %d de %d.", "fr": "%s regarde encore une fois … %d sur %d."},
	ErkennenStartetNoch:           {"en": "%s is still starting … trying again, %d of %d.", "es": "%s todavía está arrancando … nuevo intento, %d de %d.", "fr": "%s démarre encore … nouvel essai, %d sur %d."},
	ErkennenStartNicht:            {"en": "The model could not start (the graphics card was still busy). Try again in a moment.", "es": "El modelo no pudo arrancar (la tarjeta gráfica aún estaba ocupada). Vuelve a intentarlo en un momento.", "fr": "Le modèle n'a pas pu démarrer (la carte graphique était encore occupée). Réessaie dans un instant."},
	ErkennenKeines:                {"en": "Neither model gave a usable answer this time. Try again later.", "es": "Ninguno de los dos modelos dio esta vez una respuesta útil. Inténtalo más tarde.", "fr": "Aucun des deux modèles n'a donné de réponse utilisable cette fois. Réessaie plus tard."},
	ErkennenNurEines:              {"en": "Only one model answered, so everything is only a guess. Say „right“ or „wrong“ for each thing.", "es": "Solo respondió un modelo; por eso todo es solo una suposición. Di „correcto“ o „incorrecto“ en cada cosa.", "fr": "Un seul modèle a répondu ; tout est donc seulement supposé. Dis « juste » ou « faux » pour chaque chose."},
	ErkennenGesehen:               {"en": "%d things in %d s", "es": "%d cosas en %d s", "fr": "%d choses en %d s"},
	ErkennenGrundListe:            {"en": "no list", "es": "ninguna lista", "fr": "pas de liste"},
	ErkennenGrundSchleife:         {"en": "the same thing over and over", "es": "la misma cosa una y otra vez", "fr": "la même chose encore et encore"},
	ErkennenGrundLang:             {"en": "too long, cut off", "es": "demasiado larga, cortada", "fr": "trop longue, coupée"},
	ErkennenUnbrauchbar:           {"en": "no usable answer (%s), not on the second try either; nothing from it this time.", "es": "ninguna respuesta útil (%s), tampoco en el segundo intento; esta vez no hay nada suyo.", "fr": "pas de réponse utilisable (%s), pas non plus au second essai ; rien de lui cette fois."},
	ErkennenSicher:                {"en": "sure", "es": "seguro", "fr": "sûr"},
	ErkennenErgaenzt:              {"en": "added by you", "es": "añadido por ti", "fr": "ajouté par toi"},
	ErkennenVermutet:              {"en": "a guess: only %s", "es": "supuesto: solo %s", "fr": "supposé : seulement %s"},
	VerbindenTitel:                {"en": "What of it can be switched", "es": "Qué se puede encender", "fr": "Ce qui se commande"},
	VerbindenFrageLicht:           {"en": "Which lamp is %s?", "es": "¿Qué lámpara es %s?", "fr": "Quelle lampe est %s ?"},
	VerbindenFrageRollo:           {"en": "Which blind is %s?", "es": "¿Qué persiana es %s?", "fr": "Quel volet est %s ?"},
	VerbindenFrageMedien:          {"en": "Which device is %s?", "es": "¿Qué aparato es %s?", "fr": "Quel appareil est %s ?"},
	VerbindenFrageMehr:            {"en": "Which devices are %s?", "es": "¿Qué aparatos son %s?", "fr": "Quels appareils sont %s ?"},
	VerbindenKeine:                {"en": "none of them", "es": "ninguno", "fr": "aucun"},
	VerbindenIst:                  {"en": "%s is „%s“.", "es": "%s es „%s“.", "fr": "%s est „%s“."},
	VerbindenSind:                 {"en": "%s are „%s“.", "es": "%s son „%s“.", "fr": "%s sont „%s“."},
	VerbindenVonHomes:             {"en": "matched by Homes", "es": "asignado por Homes", "fr": "associé par Homes"},
	VerbindenVonDir:               {"en": "matched by you", "es": "asignado por ti", "fr": "associé par toi"},
	VerbindenAendern:              {"en": "Change", "es": "Cambiar", "fr": "Modifier"},
	VerbindenNicht:                {"en": "%s can't be switched. A smart plug would change that.", "es": "%s no se puede encender ni apagar. Con un enchufe inteligente se podría.", "fr": "%s ne se commande pas. Une prise connectée le permettrait."},
	VerbindenNichtMehr:            {"en": "%s can't be switched. A smart plug would change that.", "es": "%s no se pueden encender ni apagar. Con un enchufe inteligente se podría.", "fr": "%s ne se commandent pas. Une prise connectée le permettrait."},
	VerbindenAusblenden:           {"en": "Hide", "es": "Ocultar", "fr": "Masquer"},
	VerbindenVerloren:             {"en": "The device „%s“ you chose is no longer in this room in Home Assistant.", "es": "El aparato „%s“ que elegiste ya no está en esta habitación en Home Assistant.", "fr": "L’appareil „%s“ que tu avais choisi n’est plus dans cette pièce dans Home Assistant."},
	ErkennenAuch:                  {"en": "also: %s", "es": "también: %s", "fr": "aussi : %s"},
	ErkennenOrdnet:                {"en": "%s is merging what the two models named differently …", "es": "%s está juntando lo que los dos modelos llamaron de forma distinta …", "fr": "%s regroupe ce que les deux modèles ont nommé différemment …"},
	ErkennenUmbenennen:            {"en": "Rename", "es": "Cambiar nombre", "fr": "Renommer"},
	ErkennenNeuerName:             {"en": "New name", "es": "Nombre nuevo", "fr": "Nouveau nom"},
	ErkennenNameFalsch:            {"en": "A name needs letters, fits on one line and has at most 80 characters. Leave it empty to get the models' name back.", "es": "Un nombre necesita letras, cabe en una línea y tiene como mucho 80 caracteres. Déjalo vacío para recuperar el nombre de los modelos.", "fr": "Un nom a besoin de lettres, tient sur une ligne et fait au plus 80 caractères. Laisse-le vide pour retrouver le nom des modèles."},
	ErkennenKeinModell:            {"en": "No image model is running on the box right now, so furniture recognition is not possible. What was recognised stays here.", "es": "Ahora mismo no hay ningún modelo de imagen en la caja, así que no se pueden reconocer muebles. Lo ya reconocido se queda aquí.", "fr": "Aucun modèle d'image ne tourne sur la box pour l'instant, la reconnaissance des meubles n'est donc pas possible. Ce qui a été reconnu reste ici."},
	ErkennenRundgangWeg:           {"en": "The Rundgang is not answering right now, so Homes shows nothing of the furniture recognition here. Reload the page in a moment.", "es": "El Rundgang no responde ahora mismo, así que Homes no muestra aquí nada del reconocimiento de muebles. Vuelve a cargar la página en un momento.", "fr": "Le Rundgang ne répond pas pour l'instant, Homes n'affiche donc rien de la reconnaissance des meubles ici. Recharge la page dans un instant."},
	HauskarteFotoAlt:              {"en": "Photo of %s", "es": "Foto de %s", "fr": "Photo de %s"},
	HauskarteBildGeaendert:        {"en": "The floor, the room or the map has changed in the meantime. Reload the page.", "es": "La planta, la habitación o el mapa ha cambiado mientras tanto. Recarga la página.", "fr": "L'étage, la pièce ou la carte a changé entre-temps. Recharge la page."},
	HauskarteLoescht:              {"en": "Deleting …", "es": "Borrando …", "fr": "Suppression …"},
	HauskarteKartenEtagen:         {"en": "This floor's map", "es": "Mapa de esta planta", "fr": "Carte de cet étage"},
	HauskarteKartenEtagenHinweis:  {"en": "Which of %s's maps is this floor? Tap it.", "es": "¿Qué mapa de %s es esta planta? Tócalo.", "fr": "Quelle carte de %s est cet étage ? Touche-la."},
	HauskarteKarteName:            {"en": "Map „%s“", "es": "Mapa «%s»", "fr": "Carte « %s »"},
	HauskarteKarteGeladen:         {"en": "loaded now", "es": "cargado ahora", "fr": "chargée maintenant"},
	HauskarteBewahrt:              {"en": "As of %s, %s has another map loaded right now.", "es": "Estado del %s, %s tiene cargado ahora otro mapa.", "fr": "État du %s, %s a chargé une autre carte en ce moment."},
	HauskarteGrundrissAndereKarte: {"en": "The floor plan was aligned on another map (%s), not on this floor's map. Lay it on again.", "es": "El plano se alineó sobre otro mapa (%s), no sobre el mapa de esta planta. Vuelve a colocarlo.", "fr": "Le plan a été aligné sur une autre carte (%s), pas sur celle de cet étage. Pose-le de nouveau."},
	HauskarteNeuAusrichten:        {"en": "Align again", "es": "Alinear de nuevo", "fr": "Réaligner"},
	HauskarteKeineEtagen:          {"en": "Does the house have several floors? Add them in Home Assistant (Settings → Areas → Add floor) and give each room its floor. Then the house map shows each floor on its own.", "es": "¿La casa tiene varias plantas? Créalas en Home Assistant (Ajustes → Áreas → Añadir planta) y asigna a cada habitación su planta. Así el plano muestra cada planta por separado.", "fr": "La maison a plusieurs étages ? Crée-les dans Home Assistant (Paramètres → Pièces → Ajouter un étage) et donne à chaque pièce son étage. Le plan montre alors chaque étage à part."},
	HauskarteEtagenAnlegen:        {"en": "Add floors in Home Assistant", "es": "Crear plantas en Home Assistant", "fr": "Créer des étages dans Home Assistant"},
	HauskarteKarteOhneName:        {"en": "Map without a name", "es": "Mapa sin nombre", "fr": "Carte sans nom"},
	HauskarteZuletzt:              {"en": "last seen %s", "es": "visto por última vez el %s", "fr": "vue pour la dernière fois le %s"},
	HauskarteKeinBild:             {"en": "no picture yet – Homes sees it as soon as %s loads it", "es": "aún sin imagen – Homes lo verá en cuanto %s lo cargue", "fr": "pas encore d'image – Homes la verra dès que %s la chargera"},
	HauskarteKarte:                {"en": "map", "es": "mapa", "fr": "carte"},
	HauskarteKarten:               {"en": "maps", "es": "mapas", "fr": "cartes"},
	HauskarteGleicheEtage:         {"en": "%s are on this floor, it shows %s. Take the right one, then only it is here.", "es": "%s están en esta planta, muestra %s. Elige el correcto y solo él quedará aquí.", "fr": "%s sont sur cet étage, il montre %s. Prends la bonne, alors seule elle restera ici."},
	HauskarteGleicheEtageKeine:    {"en": "%s are on this floor, it shows none: Homes has no picture of them yet. Take the right one, then only it is here.", "es": "%s están en esta planta, no muestra ninguno: Homes aún no tiene imagen. Elige el correcto y solo él quedará aquí.", "fr": "%s sont sur cet étage, il n'en montre aucune : Homes n'en a pas encore d'image. Prends la bonne, alors seule elle restera ici."},
	HauskarteLiegtAuf:             {"en": "is on %s", "es": "está en %s", "fr": "est sur %s"},
	HauskarteBearbeiten:           {"en": "Edit map", "es": "Editar mapa", "fr": "Modifier la carte"},
	HauskarteRundgang:             {"en": "Walk through the house", "es": "Recorrer la casa", "fr": "Parcourir la maison"},
	HauskarteNurHier:              {"en": "Clean only here", "es": "Aspirar solo aquí", "fr": "Aspirer seulement ici"},
	HauskarteGeraeteEbene:         {"en": "Devices", "es": "Aparatos", "fr": "Appareils"},
	HauskarteEbenen:               {"en": "What the map shows", "es": "Lo que muestra el mapa", "fr": "Ce que montre la carte"},
	HauskarteSchliessen:           {"en": "Close", "es": "Cerrar", "fr": "Fermer"},
	HauskarteRaumLeer:             {"en": "There is no device in this room yet.", "es": "En esta habitación aún no hay ningún aparato.", "fr": "Il n'y a encore aucun appareil dans cette pièce."},
	HauskarteRaumMarke:            {"en": "Room", "es": "Habitación", "fr": "Pièce"},
	HauskarteOffen:                {"en": "Still open: %s – set it up now", "es": "Pendiente: %s – configurar ahora", "fr": "Reste à faire : %s – configurer maintenant"},
	HauskarteOffenKarte:           {"en": "a map for this floor", "es": "mapa de esta planta", "fr": "carte de cet étage"},
	HauskarteOffenGrundriss:       {"en": "a floor plan for this floor", "es": "plano de esta planta", "fr": "plan de cet étage"},
	HauskarteOffenGeraete:         {"en": "put the devices on the map", "es": "poner los aparatos en el mapa", "fr": "placer les appareils sur la carte"},
	HauskarteOffenRaeumeVon:       {"en": "Which room is this for %s?", "es": "¿Qué habitación es esta para %s?", "fr": "Quelle pièce est-ce pour %s ?"},
	KarteLoeschen:                 {"en": "Delete map …", "es": "Borrar mapa …", "fr": "Supprimer la carte …"},
	KarteLoeschenWas:              {"en": "If you delete the map, this is gone:", "es": "Si borras el mapa, se pierde esto:", "fr": "Si tu supprimes la carte, ceci disparaît :"},
	KarteLoeschenKarte:            {"en": "the map %s drew of the home", "es": "el mapa de la casa que dibujó %s", "fr": "la carte du logement que %s a dessinée"},
	KarteLoeschenRaeume:           {"en": "which of its rooms belongs to which room of the house", "es": "qué habitación suya corresponde a qué habitación de la casa", "fr": "quelle de ses pièces correspond à quelle pièce de la maison"},
	KarteLoeschenPlaetze:          {"en": "the devices' places on this map", "es": "los sitios de los aparatos en este mapa", "fr": "les places des appareils sur cette carte"},
	KarteLoeschenDanach:           {"en": "On its next clean %s drives through the whole home and draws a new map. Then you match its rooms and the devices again.", "es": "En la próxima limpieza %s recorre toda la casa y dibuja un mapa nuevo. Después vuelves a asignar sus habitaciones y los aparatos.", "fr": "Au prochain nettoyage, %s parcourt tout le logement et dessine une nouvelle carte. Ensuite, tu réattribues ses pièces et les appareils."},
	KarteLoeschenJa:               {"en": "Yes, delete map", "es": "Sí, borrar mapa", "fr": "Oui, supprimer la carte"},
	KarteLoeschtGerade:            {"en": "deleting the map …", "es": "borrando el mapa …", "fr": "suppression de la carte …"},
	KarteGeloescht:                {"en": "%s will draw the map anew on its next clean.", "es": "%s dibujará el mapa de nuevo en la próxima limpieza.", "fr": "%s redessinera la carte au prochain nettoyage."},
	KarteLoeschenSaugt:            {"en": "%s is cleaning right now. Delete its map once it is back on its station.", "es": "%s está limpiando ahora. Borra su mapa cuando vuelva a la base.", "fr": "%s est en train de nettoyer. Supprime sa carte quand il est de retour sur sa station."},
	KarteLoeschenBenannt:          {"en": "The map of %s has its own name, and Home Assistant does not give its number: it cannot be deleted here.", "es": "El mapa de %s tiene nombre propio y Home Assistant no da su número: aquí no se puede borrar.", "fr": "La carte de %s a son propre nom, et Home Assistant ne donne pas son numéro : elle ne peut pas être supprimée ici."},
	KarteLoeschenFehler:           {"en": "Home Assistant did not take the order; the map is still there. Try again later.", "es": "Home Assistant no aceptó la orden; el mapa sigue ahí. Inténtalo más tarde.", "fr": "Home Assistant n'a pas accepté l'ordre ; la carte est toujours là. Réessaie plus tard."},
	KarteLoeschenZuLange:          {"en": "Home Assistant did not answer within 20 seconds. Whether the map is deleted is not certain: check on the next clean before you try again.", "es": "Home Assistant no respondió en 20 segundos. No es seguro que el mapa se haya borrado: compruébalo en la próxima limpieza antes de volver a intentarlo.", "fr": "Home Assistant n'a pas répondu en 20 secondes. Il n'est pas sûr que la carte soit supprimée : vérifie au prochain nettoyage avant de réessayer."},
	KarteLoeschenPlatzWeg:         {"en": "The map is deleted, but the devices' places could not be removed. Take them off the map under „Place devices“.", "es": "El mapa está borrado, pero no se pudieron quitar los sitios de los aparatos. Quítalos del mapa en „Colocar aparatos“.", "fr": "La carte est supprimée, mais les places des appareils n'ont pas pu être retirées. Enlève-les du plan sous « Placer les appareils »."},
	// a guest's invitation (homes ADR 0007)
	"gast.titel":              {"en": "Guest", "es": "Invitado", "fr": "Invité"},
	"gast.hallo":              {"en": "Hello %s", "es": "Hola, %s", "fr": "Bonjour %s"},
	"gast.willkommen":         {"en": "Welcome", "es": "Bienvenido", "fr": "Bienvenue"},
	"gast.bei":                {"en": "You are a guest at %s. Here you can switch the lights and a few devices in the house.", "es": "Estás de visita en %s. Aquí puedes encender la luz y algunos aparatos de la casa.", "fr": "Tu es invité chez %s. Ici, tu peux allumer la lumière et quelques appareils de la maison."},
	"gast.bei.ohne":           {"en": "Here you can switch the lights and a few devices in the house.", "es": "Aquí puedes encender la luz y algunos aparatos de la casa.", "fr": "Ici, tu peux allumer la lumière et quelques appareils de la maison."},
	"gast.bis":                {"en": "The link works until %s, inclusive.", "es": "El enlace vale hasta el %s incluido.", "fr": "Le lien est valable jusqu'au %s inclus."},
	"gast.nichts":             {"en": "There is nothing to switch here right now. Ask the person who invited you.", "es": "Ahora mismo no hay nada que encender aquí. Pregunta a quien te invitó.", "fr": "Il n'y a rien à allumer ici pour le moment. Demande à la personne qui t'a invité."},
	"gast.weg":                {"en": "The lights and devices are not answering right now. Try again in a minute.", "es": "La luz y los aparatos no responden ahora mismo. Vuelve a intentarlo en un minuto.", "fr": "La lumière et les appareils ne répondent pas pour le moment. Réessaie dans une minute."},
	"gast.abgelaufen":         {"en": "This invitation has expired.", "es": "Esta invitación ha caducado.", "fr": "Cette invitation a expiré."},
	"gast.abgelaufen.text":    {"en": "Ask the person who invited you for a new link.", "es": "Pide un enlace nuevo a quien te invitó.", "fr": "Demande un nouveau lien à la personne qui t'a invité."},
	"gast.wlan":               {"en": "This link only works on the house's Wi-Fi.", "es": "Este enlace solo funciona en el wifi de la casa.", "fr": "Ce lien ne fonctionne que sur le Wi-Fi de la maison."},
	"gast.wlan.text":          {"en": "Connect your phone to the house's Wi-Fi and reload the page. Already on the Wi-Fi? Then turn off „Private DNS“ on your phone and try again.", "es": "Conecta tu móvil al wifi de la casa y recarga la página. ¿Ya estás en el wifi? Entonces desactiva «DNS privado» en el móvil y vuelve a intentarlo.", "fr": "Connecte ton téléphone au Wi-Fi de la maison et recharge la page. Tu es déjà sur le Wi-Fi ? Alors désactive « DNS privé » sur ton téléphone et réessaie."},
	"gast.zu-viele":           {"en": "That was too much at once. Wait a moment and then try again.", "es": "Ha sido demasiado de golpe. Espera un momento y vuelve a intentarlo.", "fr": "C'était trop d'un coup. Attends un instant et réessaie."},
	"gast.nicht":              {"en": "You may not switch that here.", "es": "Eso no lo puedes encender aquí.", "fr": "Tu ne peux pas allumer cela ici."},
	"gast.fehler":             {"en": "That did not work: the lights and devices are not answering right now. Try again shortly.", "es": "No ha funcionado: la luz y los aparatos no responden ahora mismo. Vuelve a intentarlo enseguida.", "fr": "Cela n'a pas marché : la lumière et les appareils ne répondent pas pour le moment. Réessaie tout de suite."},
	"gast.nur":                {"en": "On this page you can only switch things, not set up or change anything.", "es": "En esta página solo puedes encender y apagar, no ajustar ni cambiar nada.", "fr": "Sur cette page, tu peux seulement allumer et éteindre, rien régler ni modifier."},
	"gaeste.titel":            {"en": "Guests", "es": "Invitados", "fr": "Invités"},
	"gaeste.wozu":             {"en": "With a link, guests switch lights, sockets, blinds and music, only on the house's Wi-Fi. They cannot set up or open anything: no doors, no cameras, no automations.", "es": "Con un enlace, los invitados encienden luces, enchufes, persianas y música, solo en el wifi de la casa. No pueden ajustar ni abrir nada: ni puertas, ni cámaras, ni automatizaciones.", "fr": "Avec un lien, les invités allument lumières, prises, volets et musique, uniquement sur le Wi-Fi de la maison. Ils ne peuvent rien régler ni ouvrir : ni portes, ni caméras, ni automatisations."},
	"gaeste.neu":              {"en": "Invite a guest", "es": "Invitar a alguien", "fr": "Inviter quelqu'un"},
	"gaeste.name":             {"en": "For whom? (optional)", "es": "¿Para quién? (opcional)", "fr": "Pour qui ? (facultatif)"},
	"gaeste.name.bsp":         {"en": "for example Grandma", "es": "por ejemplo, la abuela", "fr": "par exemple Mamie"},
	"gaeste.was":              {"en": "What may the guest switch?", "es": "¿Qué puede encender el invitado?", "fr": "Qu'est-ce que l'invité peut allumer ?"},
	"gaeste.raum":             {"en": "Everything in %s, including what is added later", "es": "Todo en %s, también lo que se añada después", "fr": "Tout dans %s, y compris ce qui sera ajouté plus tard"},
	"gaeste.wie-lange":        {"en": "For how long?", "es": "¿Durante cuánto tiempo?", "fr": "Pour combien de temps ?"},
	"gaeste.bis":              {"en": "Until, inclusive", "es": "Hasta el, incluido", "fr": "Jusqu'au, inclus"},
	"gaeste.immer":            {"en": "Until I end it", "es": "Hasta que la termine", "fr": "Jusqu'à ce que j'y mette fin"},
	"gaeste.anlegen":          {"en": "Create invitation", "es": "Crear invitación", "fr": "Créer l'invitation"},
	"gaeste.legt-an":          {"en": "Creating …", "es": "Creando …", "fr": "Création …"},
	"gaeste.fertig":           {"en": "The invitation for %s is ready.", "es": "La invitación para %s está lista.", "fr": "L'invitation pour %s est prête."},
	"gaeste.fertig.ohne":      {"en": "The invitation is ready.", "es": "La invitación está lista.", "fr": "L'invitation est prête."},
	"gaeste.einmal":           {"en": "Send the link or write it on an NFC tag. Homes shows it only now: if it is lost, simply create a new invitation. It only works on the house's Wi-Fi.", "es": "Envía el enlace o escríbelo en una etiqueta NFC. Homes solo lo muestra ahora: si se pierde, crea otra invitación. Solo funciona en el wifi de la casa.", "fr": "Envoie le lien ou écris-le sur une étiquette NFC. Homes ne le montre que maintenant : s'il est perdu, crée simplement une nouvelle invitation. Il ne fonctionne que sur le Wi-Fi de la maison."},
	"gaeste.kopieren":         {"en": "Copy", "es": "Copiar", "fr": "Copier"},
	"gaeste.teilen":           {"en": "Share", "es": "Compartir", "fr": "Partager"},
	"gaeste.nfc":              {"en": "Write to NFC tag", "es": "Escribir en etiqueta NFC", "fr": "Écrire sur une étiquette NFC"},
	"gaeste.nfc.nur":          {"en": "Writing NFC tags works with Chrome on Android.", "es": "Escribir etiquetas NFC funciona con Chrome en Android.", "fr": "Écrire des étiquettes NFC fonctionne avec Chrome sur Android."},
	"gaeste.nfc.halten":       {"en": "Hold the tag to the back of the phone …", "es": "Acerca la etiqueta a la parte trasera del móvil …", "fr": "Tiens l'étiquette contre le dos du téléphone …"},
	"gaeste.nfc.fertig":       {"en": "Done: guests hold their phone to the tag.", "es": "Listo: los invitados acercan su móvil a la etiqueta.", "fr": "C'est fait : les invités approchent leur téléphone de l'étiquette."},
	"gaeste.nfc.fehler":       {"en": "The tag was not written: it was not held long enough, is locked or too small. Hold it still once more, or use another one.", "es": "La etiqueta no se escribió: no se sostuvo el tiempo suficiente, está bloqueada o es demasiado pequeña. Sostenla quieta otra vez o usa otra.", "fr": "L'étiquette n'a pas été écrite : elle n'a pas été tenue assez longtemps, elle est verrouillée ou trop petite. Tiens-la immobile encore une fois, ou prends-en une autre."},
	"gaeste.nfc.verboten":     {"en": "The phone does not allow NFC here. Turn NFC on and allow it for this page, then try again.", "es": "El móvil no permite NFC aquí. Activa NFC y permítelo para esta página, luego inténtalo de nuevo.", "fr": "Le téléphone n'autorise pas le NFC ici. Active le NFC et autorise-le pour cette page, puis réessaie."},
	"gaeste.nfc.zeit":         {"en": "No tag found. Tap again and hold it still against the back.", "es": "No se encontró ninguna etiqueta. Pulsa de nuevo y mantenla quieta en la parte trasera.", "fr": "Aucune étiquette trouvée. Appuie de nouveau et tiens-la immobile contre le dos."},
	"gaeste.liste":            {"en": "Invitations", "es": "Invitaciones", "fr": "Invitations"},
	"gaeste.keine":            {"en": "No invitations yet.", "es": "Todavía no hay invitaciones.", "fr": "Pas encore d'invitations."},
	"gaeste.ohne-name":        {"en": "Guest without a name", "es": "Invitado sin nombre", "fr": "Invité sans nom"},
	"gaeste.gilt-bis":         {"en": "valid until %s, inclusive", "es": "vale hasta el %s incluido", "fr": "valable jusqu'au %s inclus"},
	"gaeste.gilt-immer":       {"en": "valid until you end it", "es": "vale hasta que la termines", "fr": "valable jusqu'à ce que tu y mettes fin"},
	"gaeste.beendet-am":       {"en": "ended on %s", "es": "terminada el %s", "fr": "terminée le %s"},
	"gaeste.abgelaufen-am":    {"en": "expired on %s", "es": "caducada el %s", "fr": "expirée le %s"},
	"gaeste.raum.1":           {"en": "room", "es": "habitación", "fr": "pièce"},
	"gaeste.raum.n":           {"en": "rooms", "es": "habitaciones", "fr": "pièces"},
	"gaeste.geraet.1":         {"en": "device", "es": "aparato", "fr": "appareil"},
	"gaeste.geraet.n":         {"en": "devices", "es": "aparatos", "fr": "appareils"},
	"gaeste.mal":              {"en": "switched %d×, last %s", "es": "%d× encendido, la última vez %s", "fr": "%d× allumé, la dernière fois %s"},
	"gaeste.nie":              {"en": "not used yet", "es": "todavía sin usar", "fr": "pas encore utilisée"},
	"gaeste.beenden":          {"en": "End", "es": "Terminar", "fr": "Terminer"},
	"gaeste.beendet-gerade":   {"en": "Ending …", "es": "Terminando …", "fr": "Fin …"},
	"gaeste.beenden.frage":    {"en": "End the invitation for %s? The link stops working at once.", "es": "¿Terminar la invitación para %s? El enlace dejará de funcionar al instante.", "fr": "Mettre fin à l'invitation pour %s ? Le lien ne fonctionnera plus immédiatement."},
	"gaeste.beendet":          {"en": "The invitation for %s has ended. The link no longer works.", "es": "La invitación para %s ha terminado. El enlace ya no funciona.", "fr": "L'invitation pour %s est terminée. Le lien ne fonctionne plus."},
	"gaeste.fehler.leer":      {"en": "Choose at least one room or device.", "es": "Elige al menos una habitación o un aparato.", "fr": "Choisis au moins une pièce ou un appareil."},
	"gaeste.fehler.datum":     {"en": "Choose a date from today on.", "es": "Elige una fecha a partir de hoy.", "fr": "Choisis une date à partir d'aujourd'hui."},
	"gaeste.fehler.name":      {"en": "The name may have at most 40 characters.", "es": "El nombre puede tener como máximo 40 caracteres.", "fr": "Le nom peut avoir au plus 40 caractères."},
	"gaeste.fehler.viele":     {"en": "30 invitations are already open. End one of them first.", "es": "Ya hay 30 invitaciones abiertas. Termina primero una de ellas.", "fr": "30 invitations sont déjà ouvertes. Termines-en d'abord une."},
	"gaeste.fehler.fremd":     {"en": "This invitation no longer exists. Reload the page.", "es": "Esta invitación ya no existe. Recarga la página.", "fr": "Cette invitation n'existe plus. Recharge la page."},
	"gaeste.fehler.speichern": {"en": "Homes could not save the invitation. Try again; if it stays so, the reason is in Homes' log.", "es": "Homes no pudo guardar la invitación. Vuelve a intentarlo; si sigue igual, el motivo está en el registro de Homes.", "fr": "Homes n'a pas pu enregistrer l'invitation. Réessaie ; si cela persiste, la raison est dans le journal de Homes."},
	"gaeste.ha-weg":           {"en": "Home Assistant is not answering right now, so the list of devices is missing. Try again in a minute.", "es": "Home Assistant no responde ahora mismo, por eso falta la lista de aparatos. Vuelve a intentarlo en un minuto.", "fr": "Home Assistant ne répond pas pour le moment, la liste des appareils manque donc. Réessaie dans une minute."},
	"gaeste.nichts":           {"en": "Home Assistant knows no light, socket, blind or music a guest could switch.", "es": "Home Assistant no conoce ninguna luz, enchufe, persiana ni música que un invitado pueda encender.", "fr": "Home Assistant ne connaît aucune lumière, prise, volet ou musique qu'un invité pourrait allumer."},
	"gaeste.zeile":            {"en": "Lights for guests, with a link", "es": "Luz para invitados, con un enlace", "fr": "De la lumière pour les invités, avec un lien"},
	"gaeste.offen.1":          {"en": "invitation open", "es": "invitación abierta", "fr": "invitation ouverte"},
	"gaeste.offen.n":          {"en": "invitations open", "es": "invitaciones abiertas", "fr": "invitations ouvertes"},
}
