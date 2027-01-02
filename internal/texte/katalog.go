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
	MusikHandy           ID = "musik.handy"            // from the phone: Teilen → Homes
	MusikComputer        ID = "musik.computer"         // from a computer at home; its word „Netzlaufwerk“ links to the page
	MusikWirdEinsortiert ID = "musik.wird-einsortiert" // a file beets has not finished
	MusikDauert          ID = "musik.dauert"           // an upload waits longer than ten minutes
	MusikFertig          ID = "musik.fertig"           // „%s“ what went in
	MusikNicht           ID = "musik.nicht"            // a file beets kept back; its reason after
	// „Web zeigt, Handy bearbeitet“ (owner 2026-11-05): the calendar and the contacts say where to edit, alike
	KalenderBearbeiten ID = "kalender.bearbeiten"
	KontakteLeer       ID = "kontakte.leer" // the address book has no card
	SucheKeine         ID = "suche.keine"   // „%s“: nothing found, the same on every page
	// the Kontakte area's segments and path (owner 2026-11-08)
	KontakteHaushalt ID = "kontakte.seg.haushalt"
	KontakteMeine    ID = "kontakte.seg.meine"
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
	FamilieIchFrage            ID = "familie.ich-frage"            // no card of hers yet
	FamilieDasBinIch           ID = "familie.das-bin-ich"          // its button
	FamilieIchGesagt           ID = "familie.ich-gesagt"           // done
	FamilieImHaushalt          ID = "familie.im-haushalt"          // where a card is, in a picker
	FamilieAufDemHandy         ID = "familie.auf-dem-handy"
	FamilieWeitere             ID = "familie.weitere" // tied in, but not by a way from her
	FamilieIstVon              ID = "familie.ist-von" // „Anna ist Partner/in von Ben“
	FamilieDu                  ID = "familie.du"
	FamilieGeneration          ID = "familie.generation" // a row without a name
	FamilieDazu                ID = "familie.dazu"
	FamilieNeuName             ID = "familie.neu-name"   // someone without a card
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
	FamilieIst                 ID = "familie.ist"
	FamilieFrueher             ID = "familie.frueher"
	FamilieStief               ID = "familie.stief"
	FamilieHalb                ID = "familie.halb"
	FamilieAuch                ID = "familie.auch"
	FamilieAndere              ID = "familie.andere"
	FamilieAnderePlatz         ID = "familie.andere-platz"
	FamilieNurHandy            ID = "familie.nur-handy"
	FamilieVonWem              ID = "familie.von-wem"
	FamilieVonBeispiel         ID = "familie.von-beispiel"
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
	FehltEines            ID = "fehlt.eines"            // the card on a contact: „%s“ the first name, „%s“ the one field
	FehltMehrere          ID = "fehlt.mehrere"          // „%s“ the first name, „%s“ the fields, „A, B und C“
	FehltFragen           ID = "fehlt.fragen"           // its button: „%s“ the first name
	FehltFragenKurz       ID = "fehlt.fragen.kurz"      // a row's button on Kontakte
	FehltMehrdeutig       ID = "fehlt.mehrdeutig"       // several household cards fit: „%s“ the name
	FehltMehrdeutigEigen  ID = "fehlt.mehrdeutig.eigen" // several of one's own contacts fit: „%s“ the name
	FehltVorText          ID = "fehlt.vor.text"         // the message for a contact no book has: the first name, the link
	FehltUIDWeg           ID = "fehlt.uid-weg"          // the card the app chose is gone
	FehltOhneAngaben      ID = "fehlt.ohne-angaben"     // the app sent neither a name, nor a number, nor an e-mail
	FehltNichtLesbar      ID = "fehlt.nicht-lesbar"     // Radicale not answering, one's own book or the household's
	FehltAus              ID = "fehlt.aus"              // the app asks, but the box has no public contact page
	AntwortenAufgabe      ID = "antworten.aufgabe"      // the task: „%s“ how many, „2 Kontakt-Antworten“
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
	// the frame and Start in the reader's language (owner 2026-11-18): the selection, the head, the blocks
	NavStart      ID = "nav.start"
	NavAufgaben   ID = "nav.aufgaben"
	NavAbmelden   ID = "nav.abmelden"
	NavAngemeldet ID = "nav.angemeldet" // before the login: „Angemeldet als anna“
	StartClaim    ID = "start.claim"    // under the name in Start's head
	StartGut      ID = "start.gut"      // the same place while all is well on the box (owner 2026-11-27)
	StartPinWie   ID = "start.pin-wie"  // Deine Geräte without one: how to get one
	// Start as clean as the app's (owner 2026-12-06)
	StartJetzt           ID = "start.jetzt"         // the hints' section, only while one wants attention
	StartAusblenden      ID = "start.ausblenden"    // a hint's ×, for a screen reader
	StartGesichertVor    ID = "start.gesichert-vor" // a backup part gone quiet: „WhatsApp: zuletzt vor 3 Tagen gesichert“
	StartBereiche        ID = "start.bereiche"      // Alles auf einen Blick
	ImHausNiemand        ID = "im-haus.niemand"
	ImHausDa             ID = "im-haus.da"               // „Anna und Ben da“
	Und                  ID = "und"                      // the last „und“ of a list of names
	ArtSpitzname         ID = "art.spitzname"            // owner 2026-11-29
	ArtProfil            ID = "art.profil"               // owner 2026-11-29
	FrageSpitzMehr       ID = "frage.spitz-mehr"         // owner 2026-11-29: one closed link at the end
	FrageSpitznamen      ID = "frage.spitznamen"         // owner 2026-11-29
	FrageSpitznamenWozu  ID = "frage.spitznamen-wozu"    // owner 2026-11-29
	FrageSpitznameNeu    ID = "frage.spitzname-neu"      // owner 2026-11-29
	FrageHinzufuegen     ID = "frage.hinzufuegen"        // owner 2026-11-29
	FrageSpitznameWeg    ID = "frage.spitzname-weg"      // owner 2026-11-29
	FrageProfile         ID = "frage.profile"            // owner 2026-11-29
	FragePlattform       ID = "frage.plattform"          // owner 2026-11-29
	FrageProfilName      ID = "frage.profil-name"        // owner 2026-11-29
	FrageProfilWeg       ID = "frage.profil-weg"         // owner 2026-11-29
	FrageWeiteresProfil  ID = "frage.weiteres-profil"    // owner 2026-11-29
	FrageSpitzForm       ID = "frage.spitz-form"         // owner 2026-11-29
	FragePlattformForm   ID = "frage.plattform-form"     // owner 2026-11-29
	NeuGrundSpitzname    ID = "neu.grund.spitzname"      // owner 2026-11-29
	KontaktSpitznamen    ID = "kontakt.spitznamen"       // owner 2026-11-29
	TeilenSpitznamen     ID = "teilen.spitznamen"        // owner 2026-11-29
	TeilenProfile        ID = "teilen.profile"           // owner 2026-11-29
	Kennen               ID = "kennen.titel"             // owner 2026-11-29 (Kennengelernt)
	KennenLaeuft         ID = "kennen.laeuft"            // owner 2026-11-29 (Kennengelernt)
	KennenUeber          ID = "kennen.ueber"             // owner 2026-11-29 (Kennengelernt)
	KennenNiemand        ID = "kennen.niemand"           // owner 2026-11-29 (Kennengelernt)
	KennenUeberWahl      ID = "kennen.ueber-wahl"        // owner 2026-11-29 (Kennengelernt)
	KennenSpeichern      ID = "kennen.speichern"         // owner 2026-11-29 (Kennengelernt)
	KennenBei            ID = "kennen.bei"               // owner 2026-11-29 (Kennengelernt)
	KennenBeiBeispiel    ID = "kennen.bei-beispiel"      // owner 2026-11-29 (Kennengelernt)
	KennenVorschlag      ID = "kennen.vorschlag"         // owner 2026-11-29 (Kennengelernt)
	KennenZusatz         ID = "kennen.zusatz"            // owner 2026-11-29 (Kennengelernt)
	KennenZusatzBeispiel ID = "kennen.zusatz-beispiel"   // owner 2026-11-29 (Kennengelernt)
	KennenUeberDu        ID = "kennen.ueber-du"          // owner 2026-11-29 (Kennengelernt)
	KennenWartet         ID = "kennen.wartet"            // owner 2026-11-29 (Kennengelernt)
	KennenGruppe         ID = "kennen.gruppe"            // owner 2026-11-29 (Kennengelernt)
	KennenOhne           ID = "kennen.ohne"              // owner 2026-11-29 (Kennengelernt)
	KennenNicht          ID = "kennen.nicht"             // owner 2026-11-29 (Kennengelernt)
	KennenZusatzForm     ID = "kennen.zusatz-form"       // owner 2026-11-29 (Kennengelernt)
	KennenSchon          ID = "kennen.schon"             // owner 2026-11-29 (Kennengelernt)
	KennenFehler         ID = "kennen.fehler"            // owner 2026-11-29 (Kennengelernt)
	KennenGesagt         ID = "kennen.gesagt"            // owner 2026-11-29 (Kennengelernt)
	Aufraeumen           ID = "aufraeumen.titel"         // owner 2026-11-29 (Kennengelernt)
	AufraeumenWozu       ID = "aufraeumen.wozu"          // owner 2026-11-29 (Kennengelernt)
	AufraeumenNichts     ID = "aufraeumen.nichts"        // owner 2026-11-29 (Kennengelernt)
	AufraeumenAlle       ID = "aufraeumen.alle"          // owner 2026-11-29 (Kennengelernt)
	AufraeumenPasst      ID = "aufraeumen.passt"         // owner 2026-11-29 (Kennengelernt)
	AufraeumenLassen     ID = "aufraeumen.lassen"        // owner 2026-11-29 (Kennengelernt)
	AufraeumenGelassen   ID = "aufraeumen.gelassen"      // owner 2026-11-29 (Kennengelernt)
	AufraeumenGesagt     ID = "aufraeumen.gesagt"        // owner 2026-11-29 (Kennengelernt)
	AufraeumenWartet     ID = "aufraeumen.wartet"        // field bug 2026-11-30
	AufraeumenNicht      ID = "aufraeumen.nicht"         // field bug 2026-11-30
	AufraeumenAnpassen   ID = "aufraeumen.anpassen"      // field bug 2026-11-30 (Anpassen statt nur Passt)
	AufraeumenGruppen    ID = "aufraeumen.gruppen"       // field bug 2026-11-30: the chips' legend
	AufraeumenNameFehlt  ID = "aufraeumen.name-fehlt"    // field bug 2026-11-30
	AufraeumenNotizForm  ID = "aufraeumen.notiz-form"    // field bug 2026-11-30
	AufraeumenDoch       ID = "aufraeumen.doch"          // field bug 2026-11-30: „So lassen“ can be undone
	GruppenTitel         ID = "gruppen-v.titel"          // owner 2026-11-30 (Gruppen verwalten)
	GruppenWozu          ID = "gruppen-v.wozu"           // owner 2026-11-30 (Gruppen verwalten)
	GruppenVKeine        ID = "gruppen-v.keine"          // owner 2026-11-30 (Gruppen verwalten)
	GruppenPerson        ID = "gruppen-v.person"         // owner 2026-11-30 (Gruppen verwalten)
	GruppenPersonen      ID = "gruppen-v.personen"       // owner 2026-11-30 (Gruppen verwalten)
	GruppenZusammenlegen ID = "gruppen-v.zusammenlegen"  // owner 2026-11-30 (Gruppen verwalten)
	GruppenZusammenTitel ID = "gruppen-v.zusammen-titel" // owner 2026-11-30 (Gruppen verwalten)
	GruppenZweiWaehlen   ID = "gruppen-v.zwei"           // owner 2026-11-30 (Gruppen verwalten)
	GruppenNameWaehlen   ID = "gruppen-v.name-waehlen"   // owner 2026-11-30 (Gruppen verwalten)
	ScanWie              ID = "scan.wie"                 // owner 2026-12: asked before the split, not put right after
	ScanMehrere          ID = "scan.wie.mehrere"
	ScanEins             ID = "scan.wie.eins"
	ScanTitel            ID = "scan.titel"
	GruppenNeuerName     ID = "gruppen-v.neuer-name"     // owner 2026-11-30 (Gruppen verwalten)
	GruppenEinmal        ID = "gruppen-v.einmal"         // owner 2026-11-30 (Gruppen verwalten)
	GruppenUmbenennen    ID = "gruppen-v.umbenennen"     // owner 2026-11-30 (Gruppen verwalten)
	GruppenWerDrin       ID = "gruppen-v.wer-drin"       // owner 2026-11-30 (Gruppen verwalten)
	GruppenVLeer         ID = "gruppen-v.leer"           // owner 2026-11-30 (Gruppen verwalten)
	GruppenTeilen        ID = "gruppen-v.teilen"         // owner 2026-11-30 (Gruppen verwalten)
	GruppenNeueName      ID = "gruppen-v.neue-name"      // owner 2026-11-30 (Gruppen verwalten)
	GruppenAusDieser     ID = "gruppen-v.aus-dieser"     // owner 2026-11-30 (Gruppen verwalten)
	GruppenDazuTitel     ID = "gruppen-v.dazu-titel"     // owner 2026-11-30 (Gruppen verwalten)
	GruppenSuche         ID = "gruppen-v.suche"          // owner 2026-11-30 (Gruppen verwalten)
	GruppenLoeschen      ID = "gruppen-v.loeschen"       // owner 2026-11-30 (Gruppen verwalten)
	GruppenLoeschenFrage ID = "gruppen-v.loeschen-frage" // owner 2026-11-30 (Gruppen verwalten)
	GruppenSystem        ID = "gruppen-v.system"         // owner 2026-11-30 (Gruppen verwalten)
	GruppenGibtsNicht    ID = "gruppen-v.gibts-nicht"    // owner 2026-11-30 (Gruppen verwalten)
	GruppenKeineAuswahl  ID = "gruppen-v.keine-auswahl"  // owner 2026-11-30 (Gruppen verwalten)
	GruppenSchonSo       ID = "gruppen-v.schon-so"       // owner 2026-11-30 (Gruppen verwalten)
	GruppenFehler        ID = "gruppen-v.fehler"         // owner 2026-11-30 (Gruppen verwalten)
	GruppenWirdGeaendert ID = "gruppen-v.wird-geaendert" // owner 2026-11-30 (Gruppen verwalten)
	GruppenApp           ID = "gruppen-v.app"            // owner 2026-11-30 (Gruppen verwalten)
	GruppenWirdEine      ID = "gruppen-v.wird-eine"      // owner 2026-11-30 (Gruppen verwalten)
	GruppenKarte         ID = "gruppen-v.karte"          // owner 2026-11-30 (Gruppen verwalten)
	GruppenKarten        ID = "gruppen-v.karten"         // owner 2026-11-30 (Gruppen verwalten)
	NameNicht            ID = "name.nicht"               // field bug 2026-11-30
	NameLaeuft           ID = "name.laeuft"              // field bug 2026-11-30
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
	HausgeraetHeizt         ID = "hausgeraet.heizt"         // an oven (internal/hausgeraet)
	HausgeraetLaeuft        ID = "hausgeraet.laeuft"        // an oven (internal/hausgeraet)
	HausgeraetPause         ID = "hausgeraet.pause"         // an oven (internal/hausgeraet)
	HausgeraetSpaeter       ID = "hausgeraet.spaeter"       // an oven (internal/hausgeraet)
	HausgeraetAbbruch       ID = "hausgeraet.abbruch"       // an oven (internal/hausgeraet)
	HausgeraetFertig        ID = "hausgeraet.fertig"        // an oven (internal/hausgeraet)
	HausgeraetHilfe         ID = "hausgeraet.hilfe"         // an oven (internal/hausgeraet)
	HausgeraetFehler        ID = "hausgeraet.fehler"        // an oven (internal/hausgeraet)
	HausgeraetGleich        ID = "hausgeraet.gleich"        // an oven (internal/hausgeraet)
	HausgeraetMinuten       ID = "hausgeraet.minuten"       // an oven (internal/hausgeraet)
	HausgeraetStunden       ID = "hausgeraet.stunden"       // an oven (internal/hausgeraet)
	HausgeraetGrad          ID = "hausgeraet.grad"          // an oven (internal/hausgeraet)
	HausgeraetIstFertig     ID = "hausgeraet.istfertig"     // an oven (internal/hausgeraet)
	HausgeraetSeit          ID = "hausgeraet.seit"          // an oven (internal/hausgeraet)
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
	SaugerTauschen        ID = "sauger.tauschen" // „Filter tauschen“ for when there is time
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
)

// A robot vacuum's joystick and its rooms, the Hauskarte (pages sauger.go,
// hauskarte.go; owner 2026-12-15).
const (
	SaugerFahren        ID = "sauger.fahren" // the joystick's card
	SaugerFahrenHinweis ID = "sauger.fahren-hinweis"
	SaugerVor           ID = "sauger.vor" // the joystick's buttons, for a screen reader
	SaugerZurueck       ID = "sauger.zurueck"
	SaugerLinks         ID = "sauger.links"
	SaugerRechts        ID = "sauger.rechts"
	SaugerStopp         ID = "sauger.stopp"
	SaugerFaehrtVor     ID = "sauger.faehrt-vor" // while a button is held
	SaugerFaehrtZurueck ID = "sauger.faehrt-zurueck"
	SaugerDrehtLinks    ID = "sauger.dreht-links"
	SaugerDrehtRechts   ID = "sauger.dreht-rechts"
	SaugerFahrenFehler  ID = "sauger.fahren-fehler"
	SaugerFahrenZuLange ID = "sauger.fahren-zu-lange"
	SaugerSteht         ID = "sauger.steht"    // after the stop settled
	Hauskarte           ID = "hauskarte.titel" // the page
	HauskarteLink       ID = "hauskarte.link"
	HauskarteFehlt      ID = "hauskarte.fehlt"   // /hauskarte without the Rundgang (ADR 0008)
	RaeumeTitel         ID = "sauger.raeume"     // the rooms' card
	RaeumeNur           ID = "sauger.raeume-nur" // a room's button
	RaeumeLaeuft        ID = "sauger.raeume-laeuft"
	RaeumeKannNicht     ID = "sauger.raeume-kann-nicht"
	RaeumeOhne          ID = "sauger.raeume-ohne"
	RaeumeAdmin         ID = "sauger.raeume-admin"
	RaeumeStumm         ID = "sauger.raeume-stumm"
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

var de = map[ID]string{
	"einladen.text":              "Hallo, magst du mir deine Kontaktdaten geben? Trag sie hier ein, dann kommen sie in meine Kontakte. Der Link gilt 7 Tage und nur einmal: %s",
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
	"teilen.titel":               "%s möchte etwas mit dir teilen …",
	"teilen.wartet":              "%s wählt gerade aus, was geteilt wird.",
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
	NavAufgaben:                  "Für dich",
	NavAbmelden:                  "Abmelden",
	NavAngemeldet:                "Angemeldet als",
	"modul.familie":              "Familie", // then the areas of modul.Katalog that are no module's title (ADR 0001 §13)
	"bereich.rezepte":            "Rezepte",
	"bereich.dateien":            "Dateien",
	"bereich.hoeren":             "Hören",
	"bereich.sehen":              "Sehen",
	"bereich.musikmix":           "Musik für dich",
	"bereich.standort":           "Standort",
	"bereich.gaeste":             "Gäste & Displays",
	"opt.geht":                   "Geht",
	"opt.gesperrt":               "Gesperrt",
	"opt.tastenfolge":            "Nur mit Tastenfolge",
	"opt.sehr":                   "Sehr",
	"opt.an":                     "An",
	"opt.aus":                    "Aus",
	"opt.vorher":                 "Wie vorher",
	"opt.melden":                 "Nur melden",
	"einst.taster":               "Taster am Gerät",
	"einst.stromausfall":         "Nach einem Stromausfall",
	"einst.hitze":                "Warnung bei Überhitzung",
	"einst.hitze-tun":            "Bei Überhitzung",
	"einst.hoert":                "Wie leicht es dich hört",
	"einst.ton":                  "Ton, wenn es zuhört",
	"einst.mikrofon":             "Mikrofon stumm",
	"einkauf.liste":              "Liste",
	"hinweis.kalender":           "Termine der Familie",
	"hinweis.einkauf":            "Was ihr braucht",
	"hinweis.notizen":            "Aufschreiben und finden",
	"hinweis.kontakte":           "Menschen und Nummern",
	"hinweis.fotos":              "Eure Bilder",
	"hinweis.dokumente":          "Briefe und Belege",
	"hinweis.netzlaufwerk":       "Zu Hause",
	"hinweis.hoeren":             "Musik, Podcasts, Radio",
	"hinweis.energie":            "Strom im Haus",
	"hinweis.archiv":             "Gut verwahrt",
	"hinweis.standort":           "Wo du warst",
	"zahnrad.titel":              "Einstellungen",
	"zahnrad.admins":             "Nur für Admins",
	"bereich.archiv":             "Archiv",
	"bereich.kalender":           "Kalender verwalten",
	"bereich.box":                "Box",
	"bereich.apps":               "Apps",
	"bereich.ausloeser":          "Automationen",
	"bereich.austausch":          "Kontakt teilen", // the app's tile, one line in a third of a phone (owner field feedback 2026-12-07)
	"bereich.homes":              "Homes",
	"box.telefone":               "Telefone", // Box → Haushalt: the paired phones; „Geräte“ are Home Assistant's
	StartClaim:                   "Dein Zuhause, klar im Blick.",
	StartGut:                     "Deinem Zuhause geht es gut.",
	StartPinWie:                  "Tippe unter Geräte bei einem Gerät auf ☆, dann erscheint es hier.",
	StartJetzt:                   "Jetzt",
	StartAusblenden:              "Ausblenden",
	StartGesichertVor:            "%s: zuletzt vor %d Tagen gesichert",
	StartBereiche:                "Alles auf einen Blick",
	ImHausNiemand:                "Niemand zu Hause",
	ImHausDa:                     "%s da",
	Und:                          "und",
	"meine-daten.titel":          "Meine Daten",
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
	"modul.gesehen":              "Gesehen & Gehört",
	"modul.sicherung":            "Daten sichern",
	"modul.standort":             "Standortverlauf",
	"modul.netzlaufwerk":         "Netzlaufwerk",
	"modul.werkstatt":            "Claude und Tickets",
	"modul.nutzung":              "Was wird genutzt",
	"modul.auftraege":            "Werkstatt",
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
	"musik.computer":                  "Am Computer, zu Hause: in den Ordner „musik-eingang“ unter „Gemeinsam“ auf dem Netzlaufwerk legen.",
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
	"kontakte.leer":                   "Im Adressbuch steht noch niemand.",
	"suche.keine":                     "Nichts gefunden für „%s“. Ein Stück vom Wort oder von der Nummer reicht.",
	"kontakte.seg.haushalt":           "Haushalt",
	"kontakte.seg.meine":              "Meine",
	"kontakte.pfad":                   "Wo du bist",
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
	"familie.ich-frage":               "Welche Karte bist du? Von dir aus zeigt Homes deine Familie.",
	"familie.das-bin-ich":             "Das bin ich",
	"familie.ich-gesagt":              "Gespeichert: von dir aus zeigt Homes jetzt deine Familie.",
	"familie.im-haushalt":             "Familien-Adressbuch",
	"familie.auf-dem-handy":           "dein Handy",
	"familie.weitere":                 "Weitere",
	"familie.ist-von":                 "ist %s von %s",
	"familie.du":                      "Du",
	"familie.generation":              "Generation %+d",
	"familie.dazu":                    "Jemanden eintragen",
	"familie.neu-name":                "Neue Person: Name",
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
	"familie.ist":                     "%s ist …",
	"familie.frueher":                 "früher (Ex-)",
	"familie.stief":                   "Stief-",
	"familie.halb":                    "Halb-",
	"familie.auch":                    "und außerdem",
	"familie.andere":                  "Andere …",
	"familie.andere-platz":            "z. B. Trauzeugin, aus dem Chor",
	"familie.nur-handy":               "Deine eigenen Worte kommen nur auf dein Handy, nie ins Adressbuch der Familie.",
	"familie.von-wem":                 "von",
	"familie.von-beispiel":            "Zum Beispiel: Partner/in von Thomas; früher Partner/in von Peter.",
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

	// „So hängt alles zusammen“ (owner 2026-11-05): the page, its web's nodes ("knoten.<…>", a word and a line under it), its moments ("<…>" and "<…>.so")
	// Box → Übersicht, „Was braucht mich?“ (owner 2026-11-06)
	"box.ruhig":           "Alles in Ordnung.",
	"box.gesichert":       "Letzte Sicherung %s, an %s",
	"box.keine-sicherung": "Noch keine gültige Sicherung",
	"box.geaendert":       "Letzte Änderung: %s (%s)",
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
	"dok.finden":                 "Finden",
	"dok.suchen.feld":            "Name, Nummer, Produkt",
	"dok.versicherungen":         "Versicherungen",
	"dok.garantie":               "Garantie läuft noch",
	"dok.fuer":                   "Für %s",
	"dok.alle":                   "Alle Dokumente",
	"dok.gesucht":                "Gesucht: „%s“",
	"dok.zurueck":                "Dokumente",
	"dok.fehler":                 "Paperless antwortet gerade nicht. Später noch einmal versuchen.",
	"dok.leer":                   "Hier liegt noch nichts.",
	"dok.versicherungen.leer":    "Keine Versicherung gefunden. Hier stehen Versicherungsscheine und Verträge mit dem Bereich „Versicherung“.",
	"dok.garantie.leer":          "Keine Garantie, die noch läuft. Hier steht, was im Feld „Garantie bis“ ein Datum in der Zukunft hat.",
	"dok.mehr":                   "Die ersten %d. Mit einem Wort mehr wird es genauer.",
	"dok.nr.Rechnungsnummer":     "Rechnung %s",
	"dok.nr.Versicherungsnummer": "Vers.-Nr. %s",
	"dok.nr.Vertragsnummer":      "Vertrag %s",
	"dok.nr.Kundennummer":        "Kunde %s",
	"dok.garantie.bis":           "Garantie bis %s",
	"dok.kuendbar":               "kündbar bis %s",
	"dok.termin":                 "Kündigungstermin %s",
	"pruefen.erstellen.laeuft":   "Erstellt den Link …",
	"pruefen.teilen-fuer":        "Daten von %s prüfen lassen",
	"pruefen.nochmal":            "Jetzt teilen",
	"kontakt.antwort":            "Antwort auf deinen Link",
	"fehlt.mobil":                "Mobilnummer",
	"fehlt.mail":                 "E-Mail",
	"fehlt.adresse":              "Adresse",
	"fehlt.geburtstag":           "Geburtstag",
	"fehlt.eines":                "Bei %s fehlt noch: %s.",
	"fehlt.mehrere":              "Bei %s fehlen %s.",
	"fehlt.fragen":               "%s selbst fragen",
	"fehlt.fragen.kurz":          "Fragen",
	"fehlt.mehrdeutig":           "Zu %s passen mehrere Kontakte im Haushalts-Adressbuch. Wähle den richtigen.",
	"fehlt.mehrdeutig.eigen":     "Zu %s passen mehrere deiner Kontakte. Wähle den richtigen.",
	"fehlt.vor.text":             "Hallo %s, ich möchte deine Kontaktdaten in meinem Adressbuch aktuell halten. Magst du kurz prüfen, ob alles stimmt, und ergänzen, was fehlt? Der Link gilt 7 Tage und nur einmal: %s",
	"fehlt.uid-weg":              "Diesen Kontakt gibt es nicht mehr. Teile ihn noch einmal aus den Kontakten.",
	"fehlt.ohne-angaben":         "Der Kontakt kam ohne Namen, Nummer und E-Mail an. Teile ihn noch einmal aus den Kontakten.",
	"fehlt.nicht-lesbar":         "Die Kontakte lassen sich gerade nicht lesen. Versuch es gleich noch einmal.",
	"fehlt.aus":                  "Kontakte fragen geht auf dieser Box noch nicht: die Seite für die Antworten ist nicht eingerichtet. Sag dem Admin Bescheid.",
	"pruefen.text":               "Hallo %s, ich möchte deine Kontaktdaten in unserem Adressbuch aktuell halten. Magst du kurz prüfen, ob alles stimmt? Der Link gilt 14 Tage und nur einmal: %s",
	"pruefen.teilen":             "Daten prüfen lassen",
	"pruefen.wozu":               "%s bekommt einen Link und bestätigt Telefon, Adresse und Co. selbst.",
	"pruefen.kopiert":            "Link kopiert",
	"pruefen.weg":                "Diesen Kontakt gibt es nicht mehr.",
	"pruefen.nicht":              "Der Link ließ sich nicht erstellen. Versuch es gleich noch einmal; hilft das nicht, sag dem Admin Bescheid.",
	"pruefen.nur-admins":         "Kontakte des Hauses lässt nur ein Admin prüfen. Deine eigenen Handy-Kontakte kannst du prüfen lassen.",
	"antworten.aufgabe":          "%s prüfen",
	"antworten.aufgabe.warum":    "Jemand hat seine Kontaktdaten geprüft. Übernimm, was stimmt.",
	"antwort.weg":                "Diese Antwort gibt es nicht (mehr).",
	"antwort.von":                "Antwort vom %s · %s",
	"buch.haus":                  "Kontakt des Hauses",
	"buch.handy":                 "dein Handy-Kontakt",
	"antwort.nur-bestaetigt":     "%s hat bestätigt: alles stimmt so.",
	"antwort.neu":                "neu",
	"antwort.entfernt":           "entfernen",
	"antwort.auswahl":            "Ausgewählte übernehmen",
	"antwort.alle":               "Alle übernehmen",
	"antwort.laeuft":             "Übernimmt …",
	"antwort.erledigt":           "Erledigt",
	"antwort.verwerfen":          "Verwerfen",
	"antwort.verwirft":           "Verwirft …",
	"antwort.verwerfen.frage":    "Diese Antwort verwerfen? Nichts davon wird übernommen.",
	"antwort.verworfen":          "Verworfen: nichts wurde geändert.",
	"antwort.geschrieben":        "%s ins Adressbuch geschrieben; die Handys bekommen sie beim nächsten Abgleich.",
	"antwort.zum-handy":          "%s gehen an dein Telefon.",
	"antwort.uebersprungen":      "%s nicht geschrieben: das Feld war inzwischen anders. Sieh dir den Kontakt an.",
	"antwort.kontakt-weg":        "Den Kontakt gibt es im Adressbuch nicht mehr; nichts wurde geschrieben.",
	"antwort.nicht":              "Das Adressbuch hat nicht geantwortet; nichts wurde geschrieben. Versuch es gleich noch einmal.",
	"antwort.erledigt.gesagt":    "Erledigt.",
	"stand.uebernommen":          "übernommen",
	"stand.abgelehnt":            "nicht übernommen",
	"stand.uebersprungen":        "nicht geschrieben: inzwischen anders, oder der Kontakt fehlt",
	"stand.angenommen":           "wartet auf dein Telefon",
	"handy.traegt-ein":           "Dein Telefon trägt es ein, sobald die Homes-App darauf läuft – offen oder mit eingeschaltetem Bildschirm.",
	"handy.eingetragen":          "Auf deinem Telefon eingetragen ✓",
	"handy.nichts":               "Dein Telefon hat nichts davon eingetragen: der Kontakt war dort inzwischen anders, oder er fehlt.",
	"art.name":                   "Name",
	"art.telefon":                "Telefon",
	"art.mail":                   "E-Mail",
	"art.adresse":                "Adresse",
	"art.geburtstag":             "Geburtstag",
	"frage":                      "Stimmen deine Kontaktdaten?",
	"frage.hinweis":              "So stehen deine Angaben in unserem Adressbuch. Ändere oder ergänze, was nicht stimmt, und schick sie ab. Du siehst hier nur deine eigenen Angaben.",
	"frage.nummern":              "Telefonnummern",
	"frage.weitere-nummer":       "Weitere Nummer",
	"frage.weitere-mail":         "Weitere E-Mail",
	"frage.weitere-adresse":      "Weitere Adresse",
	"frage.strasse":              "Straße",
	"frage.hausnummer":           "Hausnummer",
	"frage.haupt-nummer":         "Haupt-Nummer",
	"frage.haupt-mail":           "Haupt-Adresse",
	"frage.nummer-loeschen":      "Nummer löschen",
	"frage.mail-loeschen":        "E-Mail löschen",
	"frage.adresse-loeschen":     "Adresse löschen",
	"frage.rueckgaengig":         "Rückgängig",
	"frage.zeile.neu":            "+ Neu",
	"frage.zeile.neu.nummer":     "Neue Nummer",
	"frage.zeile.neu.mail":       "Neue E-Mail",
	"frage.zeile.neu.adresse":    "Neue Adresse",
	"frage.fertig":               "Fertig",
	"frage.loeschen":             "Löschen",
	"frage.wirklich":             "Wirklich löschen?",
	"frage.ja":                   "Ja",
	"frage.nein":                 "Nein",
	"frage.leer":                 "leer",
	"frage.stern.leer.nummer":    "Trag erst die Nummer ein, dann kann sie die Haupt-Nummer werden.",
	"frage.stern.leer.mail":      "Trag erst die Adresse ein, dann kann sie die Haupt-Adresse werden.",
	"frage.stern.weg.nummer":     "Diese Nummer ist zum Löschen markiert: erst Rückgängig, dann kann sie die Haupt-Nummer werden.",
	"frage.stern.weg.mail":       "Diese Adresse ist zum Löschen markiert: erst Rückgängig, dann kann sie die Haupt-Adresse werden.",
	"frage.foto":                 "Dein Foto",
	"frage.foto.wahl":            "Foto wählen (wenn du magst)",
	"frage.foto.keins":           "Dieses Bild lässt sich nicht öffnen. Wähle ein Foto als JPEG, PNG, HEIC oder WebP.",
	"frage.foto.gross":           "Das Foto ist zu groß: höchstens 5 MB.",
	"frage.foto.nochmal":         "Wähle das Foto bitte noch einmal.",
	"frage.nachricht":            "Nachricht",
	"frage.nachricht.an":         "Nachricht an %s (wenn du magst)",
	"frage.dir":                  "die Person, die dir den Link geschickt hat",
	"frage.fehler":               "Ein paar Angaben passen so noch nicht. Was fehlt, steht beim Feld.",
	"frage.form.name":            "Ein Name hat nur Buchstaben, Leerzeichen, Punkte, Bindestriche und Apostrophe.",
	"frage.form.nummer":          "So ist es keine Telefonnummer: Ziffern mit Vorwahl, etwa 0171 2345678 oder +49 171 2345678.",
	"frage.form.mail":            "So ist die E-Mail-Adresse nicht gültig, etwa name@beispiel.de.",
	"frage.form.strasse":         "Eine Straße hat nur Buchstaben, Ziffern, Leerzeichen und . , - ' / ( ).",
	"frage.form.hausnummer":      "Eine Hausnummer beginnt mit einer Ziffer, etwa 5, 12a oder 3-5.",
	"frage.form.plz":             "So sieht hier keine Postleitzahl aus; in Deutschland sind es fünf Ziffern.",
	"frage.form.ort":             "Ein Ort hat nur Buchstaben, Leerzeichen und . - ' / ( ).",
	"frage.form.land":            "Ein Land hat nur Buchstaben, Leerzeichen und Bindestriche.",
	"frage.form.tag":             "Der Tag als Zahl, 1 bis 31.",
	"frage.form.jahr":            "Das Jahr mit vier Ziffern, oder leer.",
	"nummer.andere":              "andere",
	"art.foto":                   "Foto",
	"art.notiz":                  "Notiz",
	"antwort.nachricht":          "Nachricht von %s",
	"antwort.notiz":              "An die Notiz des Kontakts anhängen",
	"frage.plz":                  "PLZ",
	"frage.ort":                  "Ort",
	"frage.land":                 "Land",
	"frage.geburtstag":           "Tag, Monat, Jahr (TT.MM.JJJJ)",
	"frage.senden":               "Änderungen senden",
	"frage.stimmt":               "Stimmt so",
	"frage.sendet":               "Wird gesendet …",
	"frage.bis":                  "Der Link gilt bis %s und nur einmal.",
	"frage.danke":                "Danke!",
	"frage.danke.text":           "Deine Angaben sind angekommen. Bevor sich im Adressbuch etwas ändert, sieht sie sich jemand an. Du kannst die Seite jetzt schließen.",
	"frage.ungueltig":            "Link ungültig oder abgelaufen",
	"frage.ungueltig.text":       "Frag bei der Person nach, die dir den Link geschickt hat.",
	"frage.zu-viele":             "Zu viele Versuche",
	"frage.zu-viele.text":        "Bitte warte ein paar Minuten und versuch es dann noch einmal.",
	"frage.zu-gross":             "Das waren zu viele Angaben auf einmal. Lass ein paar leere Felder weg und schick es noch einmal.",
	"frage.datum":                "Der Geburtstag ist so kein Tag im Kalender: Tag und Monat als Zahl, das Jahr mit vier Ziffern oder leer.",
	"frage.nicht":                "Das ließ sich gerade nicht speichern. Versuch es in ein paar Minuten noch einmal.",
	"zugang.ohne-name":           "Sag uns bitte, wie du heißt (höchstens 80 Zeichen).",
	"zugang.ohne-kontakt":        "Wie erreichen wir dich? Eine Telefonnummer oder E-Mail-Adresse (höchstens 120 Zeichen).",
	"zugang.zu-lang":             "Die Nachricht ist zu lang, höchstens 300 Zeichen.",
	"zugang.spaeter":             "Gerade geht es nicht, versuch es später noch einmal.",
	"zugang.fremd":               "Bitte schick die Anfrage von dieser Seite aus.",
	"zugang.nicht-da":            "Diese Seite gibt es nicht.",
	"zugang.meldung":             "Zugangsanfrage von %s (%s)%s",
	"zugang.anfragen":            "Zugangsanfragen",
	"zugang.anfrage":             "Zugangsanfrage von %s",
	"zugang.keine":               "Gerade fragt niemand nach Zugang.",
	"zugang.erledigt":            "Erledigt",
	"zugang.hinweis":             "Wer die Box ohne Anmeldung aufruft, kann hier um Zugang bitten. Melde dich bei der Person; ein Login legst du direkt an der Box an. „Erledigt“ nimmt die Anfrage von der Startseite; „Ablehnen“ auch, und weitere Anfragen von diesem Absender kommen nicht mehr an. Der Absender erfährt davon nichts.",
	"zugang.ablehnen":            "Ablehnen",
	"zugang.zulassen":            "Wieder zulassen",
	"zugang.abgelehnt":           "Abgelehnt: %d",
	"zugang.abgelehnt-von":       "%s · von %s",
	"zugang.getan-erledigt":      "Erledigt. Die Anfrage ist von der Startseite.",
	"zugang.getan-abgelehnt":     "Abgelehnt. Neue Anfragen von diesem Absender kommen nicht mehr an; er erfährt davon nichts.",
	"zugang.getan-zugelassen":    "Wieder zugelassen. Neue Anfragen von diesem Absender kommen wieder an.",
	"art.vorname":                "Vorname",
	"art.nachname":               "Nachname",
	"art.firma":                  "Firma",
	"art.position":               "Position",
	"nummer.mobil":               "mobil",
	"nummer.privat":              "privat",
	"nummer.geschaeftlich":       "geschäftlich",
	"frage.nummer-art":           "Art",
	"frage.tag":                  "Tag",
	"frage.monat":                "Monat",
	"frage.jahr":                 "Jahr (wenn du magst)",
	"frage.beruf":                "Firma und Position",
	"art.spitzname":              "Spitzname",
	"art.profil":                 "Gamer-Tag oder Profil",
	"frage.spitz-mehr":           "+ Spitzname oder Gamer-Tag (freiwillig)",
	"frage.spitznamen":           "Spitznamen",
	"frage.spitznamen-wozu":      "Wie nennen dich andere – in einer Gruppe oder in einem Spiel? Alles freiwillig.",
	"frage.spitzname-neu":        "Spitzname hinzufügen",
	"frage.hinzufuegen":          "Hinzufügen",
	"frage.spitzname-weg":        "%s entfernen",
	"frage.profile":              "Gamer-Tags & Profile",
	"frage.plattform":            "Plattform",
	"frage.profil-name":          "Dein Name dort",
	"frage.profil-weg":           "Profil entfernen",
	"frage.weiteres-profil":      "Weiteres Profil",
	"frage.spitz-form":           "Höchstens 40 Zeichen: Buchstaben, Ziffern, Leerzeichen und . _ # ' - ! ? & + * ~ @ : ( ).",
	"frage.plattform-form":       "Höchstens 40 Zeichen: Buchstaben, Ziffern, Leerzeichen und . _ - + &.",
	"neu.grund.spitzname":        "gleicher Spitzname oder Gamer-Tag",
	"kontakt.spitznamen":         "Spitznamen und Profile",
	"teilen.spitznamen":          "Spitznamen",
	"teilen.profile":             "Gamer-Tags & Profile",
	"kennen.titel":               "Kennengelernt",
	"kennen.laeuft":              "Speichert …",
	"kennen.ueber":               "Kennengelernt über",
	"kennen.niemand":             "– niemanden –",
	"kennen.ueber-wahl":          "Person",
	"kennen.speichern":           "Speichern",
	"kennen.bei":                 "Kennengelernt bei",
	"kennen.bei-beispiel":        "z. B. Kita, Yoga, Arbeit",
	"kennen.vorschlag":           "Vorschlag – ändere ihn oder speichere ihn so.",
	"kennen.zusatz":              "Zusatz",
	"kennen.zusatz-beispiel":     "steht in Listen hinter dem Namen, z. B. Kita",
	"kennen.ueber-du":            "Über %s kennst du:",
	"kennen.wartet":              "Dein Telefon trägt es ein: %s.",
	"kennen.gruppe":              "Gruppe",
	"kennen.ohne":                "%s „%s“ entfernt",
	"kennen.nicht":               "Das geht nur bei deinen eigenen Kontakten.",
	"kennen.zusatz-form":         "Ein Zusatz hat höchstens 40 Zeichen, auf einer Zeile, ohne < > und Anführungszeichen.",
	"kennen.schon":               "Das ist schon so.",
	"kennen.fehler":              "Das ließ sich gerade nicht speichern. Versuch es gleich noch einmal.",
	"kennen.gesagt":              "Gespeichert: %s. Dein Telefon trägt es ein, sobald die Homes-App läuft.",
	"aufraeumen.titel":           "Namen aufräumen",
	"aufraeumen.wozu":            "Manche Namen tragen mit, woher du jemanden kennst – „Thomas - Kita“, „Anna (Yoga)“. Hier wird daraus der Name und ein Zusatz, und wo mehrere ihn teilen, eine Gruppe; eine Bemerkung wird eine Notiz. Nachnamen bleiben, wie sie sind. Passt etwas nicht, tippe „Anpassen“. Nichts ändert sich, bevor du tippst.",
	"aufraeumen.nichts":          "Alles aufgeräumt – kein Name trägt mehr einen Zusatz.",
	"aufraeumen.alle":            "Alle passenden übernehmen",
	"aufraeumen.passt":           "Passt",
	"aufraeumen.lassen":          "So lassen",
	"aufraeumen.gelassen":        "Bleibt so. Unten unter „Erledigte anzeigen“ kannst du es dir noch anders überlegen.",
	"aufraeumen.gesagt":          "%d übernommen. Dein Telefon trägt es ein, sobald die Homes-App läuft.",
	"aufraeumen.wartet":          "Übernommen – dein Telefon trägt es ein.",
	"aufraeumen.nicht":           "Dein Telefon konnte das nicht eintragen – der Kontakt hat sich dort wohl geändert. Tippe noch einmal „Passt“, „Anpassen“ oder „So lassen“.",
	"aufraeumen.anpassen":        "Anpassen",
	"aufraeumen.gruppen":         "Gruppen",
	"aufraeumen.name-fehlt":      "Gib einen Vor- oder Nachnamen ein.",
	"aufraeumen.notiz-form":      "Die Notiz darf höchstens 500 Zeichen lang sein.",
	"aufraeumen.doch":            "Doch anpassen",
	"gruppen-v.titel":            "Gruppen",
	"gruppen-v.wozu":             "Die Gruppen deines Telefons, die größten zuerst. Tippe eine an, um sie umzubenennen, aufzuteilen oder Leute hinzuzufügen. Dein Telefon trägt jede Änderung ein.",
	"gruppen-v.keine":            "Noch keine Gruppen. Eine Gruppe gibst du einem Kontakt auf seiner Seite unter „Kennengelernt“.",
	"gruppen-v.person":           "Person",
	"gruppen-v.personen":         "Personen",
	"gruppen-v.zusammenlegen":    "Zusammenlegen",
	"gruppen-v.zusammen-titel":   "Gruppen zusammenlegen",
	"gruppen-v.zwei":             "Hake mindestens zwei Gruppen an, die zusammengehören.",
	"gruppen-v.name-waehlen":     "So soll die Gruppe heißen",
	"scan.wie":                   "Was liegt im Einzug?",
	"scan.wie.mehrere":           "Mehrere Dokumente",
	"scan.wie.eins":              "Alles ein Dokument",
	"scan.titel":                 "Titel, wenn du magst",
	"gruppen-v.neuer-name":       "Neuer Name",
	"gruppen-v.einmal":           "Wer in mehreren war, ist danach einmal drin. Die Kontakte selbst bleiben, wie sie sind.",
	"gruppen-v.umbenennen":       "Umbenennen",
	"gruppen-v.wer-drin":         "Wer drin ist",
	"gruppen-v.leer":             "In dieser Gruppe ist niemand mehr.",
	"gruppen-v.teilen":           "Ausgewählte in eine Gruppe verschieben",
	"gruppen-v.neue-name":        "Name der neuen Gruppe",
	"gruppen-v.aus-dieser":       "aus dieser entfernen",
	"gruppen-v.dazu-titel":       "Jemanden hinzufügen",
	"gruppen-v.suche":            "Name suchen, dann anhaken",
	"gruppen-v.loeschen":         "Gruppe löschen",
	"gruppen-v.loeschen-frage":   "„%s“ löschen? Wer drin ist (%s), bleibt in deinen Kontakten – nur die Gruppe geht.",
	"gruppen-v.system":           "„%s“ ist eine Gruppe deines Telefons selbst. Wähle bitte einen anderen Namen.",
	"gruppen-v.gibts-nicht":      "Diese Gruppe gibt es nicht mehr.",
	"gruppen-v.keine-auswahl":    "Hake zuerst an, wen es betrifft.",
	"gruppen-v.schon-so":         "Da ändert sich nichts – es ist schon so.",
	"gruppen-v.fehler":           "Homes konnte sich das gerade nicht merken. Versuch es gleich noch einmal.",
	"gruppen-v.wird-geaendert":   "%s werden geändert – dein Telefon trägt es ein.",
	"gruppen-v.app":              "Das geht, sobald die Homes-App auf deinem Telefon läuft – öffne sie, wenn es zu lange dauert.",
	"gruppen-v.wird-eine":        "1 Karte wird geändert – dein Telefon trägt es ein.",
	"gruppen-v.karte":            "Karte",
	"gruppen-v.karten":           "Karten",
	"name.nicht":                 "Homes konnte sich das gerade nicht merken. Versuch es gleich noch einmal.",
	"name.laeuft":                "Speichert …",
	"namen.pause":                "Namen ändert Homes gerade nicht auf deinem Telefon. Bitte im Telefon selbst ändern:",
	"namen.pause-aufraeumen":     "Namen ändert Homes gerade nicht auf deinem Telefon – %d Vorschläge warten darauf. Bitte im Telefon selbst ändern:",
	"namen.so-bei":               "So steht dein Name bei %s: %s",
	"namen.so-bisher":            "So steht dein Name bisher: %s",
	"name.aendern":               "Ändern",
	"name.bisher":                "Bisher: %s",
	"name.titel":                 "Titel",
	"name.weitere":               "Weitere Vornamen",
	"name.neu-so":                "So steht er danach:",
	"name.konflikt-jetzt":        "Auf deinem Telefon steht jetzt: %s.",
	"name.konflikt-gast":         "%s hat geschrieben: %s.",
	"name.konflikt-homes":        "Eingetragen werden sollte: %s.",
	"name.konflikt-eintragen":    "%s eintragen",
	"name.konflikt-lassen":       "%s lassen",
	"name.konflikt-geht":         "„%s“ geht an dein Telefon.",
	"name.konflikt-gelassen":     "Bleibt so: „%s“.",
	"name.keiner":                "(kein Name)",
	"konflikt.leer":              "(nichts)",
	"konflikt.entfernen":         "Entfernen",
	"konflikt.leer-lassen":       "Leer lassen",
	"antwort.aelter":             "Ältere Antwort vom %s – erledigt",
	"antwort.aelter-offen":       "Ältere Antwort vom %s – noch nicht entschieden",
	"karte.aktualisiert":         "aktualisiert gerade …",
	"karte.stand":                "Stand vom %s",
	"karte.stand-sicherung":      "Stand der letzten Sicherung deines Telefons",
	ZustandAn:                    "an",
	ZustandAus:                   "aus",
	ZustandOffen:                 "offen",
	ZustandZu:                    "zu",
	ZustandOeffnet:               "öffnet …",
	ZustandSchliesst:             "schließt …",
	ZustandAngehalten:            "angehalten",
	ZustandAbgeschlossen:         "abgeschlossen",
	ZustandAufgeschlossen:        "aufgeschlossen",
	ZustandEntriegelt:            "entriegelt",
	ZustandEntriegeltGerade:      "entriegelt …",
	ZustandSchliesstAb:           "schließt ab …",
	ZustandSchliesstAuf:          "schließt auf …",
	ZustandKlemmt:                "klemmt",
	ZustandSpielt:                "spielt",
	ZustandPausiert:              "pausiert",
	ZustandBereit:                "bereit",
	ZustandLaedt:                 "lädt …",
	ZustandHeizt:                 "heizt",
	ZustandKuehlt:                "kühlt",
	ZustandAutomatisch:           "automatisch",
	ZustandTrocknet:              "trocknet",
	ZustandLueftet:               "lüftet",
	ZustandSoll:                  "Soll",
	ZustandNichtErreichbar:       "nicht erreichbar",
	HausgeraetHeizt:              "heizt auf",
	HausgeraetLaeuft:             "läuft",
	HausgeraetPause:              "Pause",
	HausgeraetSpaeter:            "startet später",
	HausgeraetAbbruch:            "bricht ab",
	HausgeraetFertig:             "Fertig",
	HausgeraetHilfe:              "braucht dich",
	HausgeraetFehler:             "Fehler, schau am Gerät nach",
	HausgeraetGleich:             "gleich fertig",
	HausgeraetMinuten:            "noch %d Min.",
	HausgeraetStunden:            "noch %d:%02d Std.",
	HausgeraetGrad:               "%.0f von %.0f °C",
	HausgeraetIstFertig:          "%s ist fertig",
	HausgeraetSeit:               "seit %d Min.",
	ZustandSchlaeft:              "schläft",
	ZustandUnbekannt:             "unbekannt",
	ZustandBatterieFastLeer:      "Batterie fast leer",
	ZustandBewegung:              "Bewegung",
	ZustandRuhig:                 "ruhig",
	ZustandDa:                    "da",
	ZustandWeg:                   "weg",
	ZustandNass:                  "nass",
	ZustandTrocken:               "trocken",
	ZustandAlarm:                 "Alarm",
	ZustandInOrdnung:             "in Ordnung",
	ZustandProblem:               "Problem",
	ZustandBatterieLeer:          "fast leer",
	ZustandVerbunden:             "verbunden",
	ZustandGetrennt:              "getrennt",
	ZustandSaugt:                 "saugt",
	ZustandLaedtAkku:             "lädt",
	ZustandGeladen:               "geladen",
	ZustandInStation:             "in der Station",
	ZustandStecktFest:            "steckt fest",
	ZustandFaehrtHeim:            "fährt zur Station …",
	SaugerSaugen:                 "Saugen",
	SaugerPause:                  "Pause",
	SaugerZurStation:             "Zur Station",
	SaugerFinden:                 "Finden",
	SaugerStartet:                "startet …",
	SaugerHaeltAn:                "hält an …",
	SaugerKommtHeim:              "fährt heim …",
	SaugerPiept:                  "piept …",
	SaugerJetzt:                  "Jetzt",
	SaugerAkku:                   "Akku",
	SaugerFlaeche:                "Fläche dieser Reinigung",
	SaugerDauer:                  "Dauer",
	SaugerMopp:                   "Wischmopp",
	SaugerMoppDran:               "angebracht",
	SaugerMoppAb:                 "nicht angebracht",
	SaugerKarte:                  "Karte",
	SaugerKarteAlt:               "Karte der Wohnung, wie %s sie kennt",
	SaugerKeineKarte:             "%s hat noch keine Karte: sie entsteht bei der ersten Reinigung.",
	SaugerPflege:                 "Pflege",
	SaugerBaldTauschen:           "bald tauschen",
	SaugerPflegeHinweis:          "Wie lange jedes Teil noch hält. Hast du eins getauscht, tipp daneben auf „Gewechselt“.",
	SaugerFilter:                 "Filter",
	SaugerHauptbuerste:           "Hauptbürste",
	SaugerSeitenbuerste:          "Seitenbürste",
	SaugerPflegeeinheit:          "Pflegeeinheit",
	SaugerGewechselt:             "Gewechselt",
	SaugerFrageFilter:            "Neuen Filter eingesetzt? %s zählt dann wieder ab 100 %%.",
	SaugerFrageHaupt:             "Neue Hauptbürste eingesetzt? %s zählt dann wieder ab 100 %%.",
	SaugerFrageSeite:             "Neue Seitenbürste eingesetzt? %s zählt dann wieder ab 100 %%.",
	SaugerFragePflege:            "Neue Pflegeeinheit eingesetzt? %s zählt dann wieder ab 100 %%.",
	SaugerGewechseltJa:           "Ja, eingesetzt",
	SaugerSetztZurueck:           "setzt zurück …",
	SaugerGleich:                 "gewechselt",
	SaugerGleichHinweis:          "Wird gleich auf 100 %% gesetzt: %s zeigt es an, sobald er seinen Stand das nächste Mal meldet.",
	SaugerGewechseltNein:         "Das hat nicht geklappt: Home Assistant hat den Befehl nicht angenommen, %s zählt weiter wie bisher. Versuch es gleich noch einmal.",
	SaugerGewechseltLange:        "Home Assistant hat nicht rechtzeitig geantwortet. Ob %s wieder ab 100 %% zählt, ist nicht sicher: schau später hier nach, bevor du es noch einmal versuchst.",
	SaugerLetzte:                 "Letzte Reinigung",
	SaugerLetzteFertig:           "fertig",
	SaugerLetzteHinweise:         "fertig, mit Hinweisen",
	SaugerLetzteVonHand:          "von Hand beendet",
	SaugerKeineLetzte:            "Noch keine Reinigung bekannt.",
	SaugerNichtErreichbar:        "Home Assistant erreicht %s gerade nicht: die Knöpfe gehen wieder, sobald er sich meldet.",
	SaugerStummUhr:               "keine Antwort seit %s",
	SaugerStummTag:               "keine Antwort seit %s",
	SaugerStummDatum:             "02.01.",
	SaugerStummHinweis:           "%s meldet sich nicht mehr: was hier steht, ist sein letzter Stand, nicht jetzt. Die Knöpfe gehen wieder, sobald er sich meldet.",
	SaugerStecktFestZeile:        "%s steckt fest",
	SaugerFertigZeile:            "%s ist fertig",
	SaugerTauschen:               "%s tauschen",
	SaugerNoch:                   "Noch %d %% Lebensdauer.",
	AutoTitel:                    "Automationen",
	AutoMitGeraet:                "Automationen mit diesem Gerät",
	AutoKeine:                    "Keine Automation nutzt dieses Gerät.",
	AutoKeineImHaus:              "Im Haus gibt es noch keine Automation.",
	AutoZuletzt:                  "zuletzt %s",
	AutoNie:                      "noch nie gelaufen",
	AutoAus:                      "ausgeschaltet",
	AutoAlle:                     "Alle Automationen",
	AutoHinweis:                  "Der Schalter schaltet eine Automation an oder aus. Was sie tut, änderst du in Worten.",
	AutoNeu:                      "Eine neue Automation? Sag %s, was passieren soll, zum Beispiel: „Wenn ich abends heimkomme, mach das Flurlicht an.“",
	AutoSagen:                    "Sag es %s",
	AutoStumm:                    "Welche Automationen es gibt, sagt Home Assistant gerade nicht. Gleich noch einmal versuchen.",
	AutoGeraetStumm:              "Welche Automationen dieses Gerät nutzen, sagt Home Assistant gerade nicht.",
	AutoGanzesHaus:               "Im ganzen Haus",
	SaugerFahren:                 "Fahren",
	SaugerFahrenHinweis:          "Gedrückt halten: %s fährt, solange du drückst, und hält an, sobald du loslässt.",
	SaugerVor:                    "Vorwärts",
	SaugerZurueck:                "Rückwärts",
	SaugerLinks:                  "Nach links drehen",
	SaugerRechts:                 "Nach rechts drehen",
	SaugerStopp:                  "Stopp",
	SaugerFaehrtVor:              "fährt vorwärts …",
	SaugerFaehrtZurueck:          "fährt rückwärts …",
	SaugerDrehtLinks:             "dreht nach links …",
	SaugerDrehtRechts:            "dreht nach rechts …",
	SaugerFahrenFehler:           "%s nimmt das Fahren gerade nicht an. Er hält von selbst an; versuch es gleich noch einmal.",
	SaugerFahrenZuLange:          "%s antwortet nicht. Er hält von selbst an, wenn kein Befehl mehr kommt.",
	SaugerSteht:                  "steht",
	Hauskarte:                    "Hauskarte",
	HauskarteLink:                "Zur Hauskarte",
	HauskarteFehlt:               "Die Hauskarte ist hier noch nicht eingerichtet. Licht und Geräte schaltest du in der Homes-App.",
	RaeumeTitel:                  "Nur einen Raum saugen",
	RaeumeNur:                    "Nur %s saugen",
	RaeumeLaeuft:                 "startet …",
	RaeumeKannNicht:              "Einzelne Räume kann Home Assistant mit %s nicht saugen lassen: er saugt immer die ganze Wohnung.",
	RaeumeOhne:                   "Die Räume, die %s kennt, sind noch keinem Raum im Haus zugeordnet.",
	RaeumeAdmin:                  "Benenn die Räume in der App des Saugroboters so wie im Haus, dann ordnet Homes sie selbst zu.",
	RaeumeStumm:                  "Welche Räume %s kennt, sagt Home Assistant gerade nicht. Gleich noch einmal versuchen.",
	EinstTitel:                   "Einstellungen",
	EinstSaugkraft:               "Saugkraft",
	EinstStellt:                  "stellt …",
	EinstSetzen:                  "Setzen",
	EinstAus:                     "aus",
	EinstAn:                      "an",
	EinstWeg:                     "nicht erreichbar",
	EinstHinweis:                 "Was Home Assistant an diesem Gerät einstellen lässt.",
	OptLeise:                     "Leise",
	OptNormal:                    "Normal",
	OptStark:                     "Stark",
	OptMaximal:                   "Maximal",
	OptWenig:                     "Wenig",
	OptMittel:                    "Mittel",
	OptViel:                      "Viel",
	OptSehrViel:                  "Sehr viel",
	// the Rundgang's relay (pages rundgang_tun.go): a tun it does not know, a wert that does not fit it
	"rundgang.tun":  "Das kann der Rundgang nicht.",
	"rundgang.wert": "Dieser Wert passt hier nicht.",
	// a guest's invitation (owner 2026-12-18, homes ADR 0007): the guest's page, and Box → Gäste
	"gast.titel":           "Zu Gast",
	"gast.hallo":           "Hallo %s",
	"gast.willkommen":      "Willkommen",
	"gast.bei":             "Du bist zu Gast bei %s. Hier kannst du Licht und ein paar Geräte im Haus schalten.",
	"gast.bei.ohne":        "Hier kannst du Licht und ein paar Geräte im Haus schalten.",
	"gast.bis":             "Der Link gilt bis einschließlich %s.",
	"gast.nichts":          "Gerade gibt es hier nichts zu schalten. Frag die Person, die dich eingeladen hat.",
	"gast.weg":             "Licht und Geräte antworten gerade nicht. Versuch es in einer Minute noch einmal.",
	"gast.abgelaufen":      "Diese Einladung ist abgelaufen.",
	"gast.abgelaufen.text": "Frag die Person, die dich eingeladen hat, nach einem neuen Link.",
	"gast.wlan":            "Dieser Link funktioniert nur im WLAN des Hauses.",
	"gast.wlan.text":       "Verbinde dein Handy mit dem WLAN des Hauses und lade die Seite neu. Bist du schon im WLAN? Dann schalte am Handy „Privates DNS“ aus und versuch es noch einmal.",
	"gast.zu-viele":        "Das war zu viel auf einmal. Warte einen Moment und versuch es dann noch einmal.",
	"seite.fremd":          "Das geht nur auf Homes' eigener Seite. Lade sie neu und versuch es noch einmal.",
	"auftraege.nur-admins": "Die Werkstatt gibt es nur für die Admins der Box. Bist du einer? Dann öffne Homes einmal im Browser und melde dich dort an.",
	"telefone.deine":       "Deine Telefone",
	"telefone.wie":         "Diese Telefone kommen mit deinem Namen in Homes. Ist eines weg, entferne es hier; es ist sofort ausgesperrt. Eines, das 90 Tage nicht da war, koppelst du neu.",
	"telefone.frage":       "Dieses Telefon entfernen? Die Homes-App darauf kommt dann nicht mehr ins Haus, bis du es neu koppelst.",
	"telefone.entfernen":   "Entfernen",
	"telefone.zuletzt":     "seit %s · zuletzt %s",
	"telefone.nie":         "nie",
	"telefone.fremd":       "Dieses Telefon ist nicht (mehr) deins. Lade die Seite neu.",
	"koppeln.anfrage":      "Die Homes-App hat die Kopplung nicht richtig angefragt. Fang in der App noch einmal mit dem Koppeln an.",
	"koppeln.vorbei":       "Diese Kopplung gilt nicht mehr. Fang in der Homes-App noch einmal mit dem Koppeln an.",
	"koppeln.viele":        "Das waren zu viele Versuche. Warte eine Minute und kopple dann noch einmal.",
	"koppeln.fehler":       "Die Kopplung ließ sich gerade nicht anlegen. Versuch es noch einmal.",
	"einkauf.liste-weg":    "Diese Liste gibt es nicht mehr.",
	"einkauf.stumm":        "Die Liste ist gerade nicht erreichbar. Homes versucht es von selbst wieder.",
	"rezepte.stumm":        "Die Rezepte lassen sich gerade nicht lesen. Versuch es gleich noch einmal.",
	"einkauf.unklar":       "Diese Änderung versteht Homes nicht. Aktualisiere die Homes-App.",
	"laufwerk.weg":         "Das Netzlaufwerk antwortet gerade nicht. Versuch es in einer Minute noch einmal.",
	"hoeren.box-weg":       "Die Hörbücher und Podcasts der Box antworten gerade nicht. Versuch es in einer Minute noch einmal.",
	"party.nur-admins":     "Eine Party startet ein Admin. Frag kurz, wer sich bei euch um die Box kümmert.",
	"party.stumm":          "Die Party antwortet gerade nicht. Versuch es in einer Minute noch einmal.",
	"spieler.stumm":        "Eure Musik antwortet gerade nicht. Versuch es in einer Minute noch einmal.",
	"spieler.kein-konto":   "Du warst noch nie in Jellyfin. Melde dich dort einmal an, dann ist eure Musik auch hier.",
	"hoeren.haus-weg":      "Der Lautsprecher antwortet gerade nicht. Versuch es gleich noch einmal.",
	"laufwerk.noch-nicht":  "Das Netzlaufwerk dieser Box kann Handys noch keinen eigenen Zugang geben.",
	"unterwegs.nur-daheim": "Einschalten geht nur zu Hause im WLAN.",
	"unterwegs.ging-nicht": "Das hat nicht geklappt. Versuch es noch einmal.",
	"draussen":             "Unterwegs geht Schalten nur mit VPN oder im Browser, mit dem zweiten Faktor.",
	"seite.admins":         "Das dürfen nur Admins.",
	// „Für dich“ (owner 2026-12-22): the one page of what is a person's to do, and the count every surface says
	"fuer-dich.nichts":             "Gerade ist nichts für dich zu tun.",
	"fuer-dich.entscheiden":        "Entscheiden",
	"fuer-dich.nichts-entscheiden": "Gerade gibt es nichts zu entscheiden.",
	"fuer-dich.ruhig":              "Nichts zu entscheiden",
	"fuer-dich.zeit":               "Wenn du mal Zeit hast",
	"fuer-dich.weggelegt":          "Weggelegt",
	"fuer-dich.zurueck":            "Zurückholen",
	"fuer-dich.zurueck.laeuft":     "Holt zurück …",
	"fuer-dich.spaeter":            "Später",
	"fuer-dich.spaeter.laeuft":     "Stellt zurück …",
	"fuer-dich.nicht":              "Nicht nötig",
	"fuer-dich.nicht.laeuft":       "Legt weg …",
	"fuer-dich.nicht.frage":        "„%s“ ablehnen? Die Aufgabe kommt für niemanden wieder.",
	"fuer-dich.erledigt":           "Erledigt",
	"fuer-dich.erledigt.laeuft":    "Hakt ab …",
	"fuer-dich.einrichten":         "Einrichten",
	"fuer-dich.ansehen":            "Ansehen",
	"fuer-dich.oeffnen":            "Entscheiden",
	"fuer-dich.antworten":          "Antworten",
	"fuer-dich.beantworten":        "Beantworten",
	"fuer-dich.weiter":             "Weiter versuchen",
	"fuer-dich.weiter.laeuft":      "Gibt weiter …",
	"fuer-dich.beenden":            "Beenden",
	"fuer-dich.beenden.laeuft":     "Beendet …",
	"fuer-dich.beenden.frage":      "„%s“ beenden? Der Auftrag steht danach unter „Erledigt“.",
	"fuer-dich.mehr":               "Mehr",
	"fuer-dich.auftrag":            "Auftrag öffnen",
	"fuer-dich.sagt.weiter":        "Der Auftrag läuft weiter.",
	"fuer-dich.sagt.beenden":       "Der Auftrag ist beendet.",
	"fuer-dich.sagt.spaeter":       "Kommt in vier Wochen wieder.",
	"fuer-dich.sagt.nicht":         "Weggelegt.",
	"fuer-dich.sagt.zurueck":       "Wieder da.",
	"fuer-dich.sagt.erledigt":      "Erledigt.",
	"fuer-dich.fehler":             "Das hat gerade nicht geklappt; es ist alles, wie es war. Versuch es gleich noch einmal.",
	"fuer-dich.entscheidung.1":     "1 Freigabe",
	"fuer-dich.entscheidung.n":     "%d Freigaben",
	"fuer-dich.frage.1":            "1 Auftrag fragt dich",
	"fuer-dich.frage.n":            "%d Aufträge fragen dich",
	"fuer-dich.fehler.1":           "1 Auftrag kommt nicht weiter",
	"fuer-dich.fehler.n":           "%d Aufträge kommen nicht weiter",
	"fuer-dich.pruefung.1":         "1 Auftrag ist fertig zum Ansehen",
	"fuer-dich.pruefung.n":         "%d Aufträge sind fertig zum Ansehen",
	"fuer-dich.anfrage.1":          "1 Anfrage",
	"fuer-dich.anfrage.n":          "%d Anfragen",
	"fuer-dich.warum.entscheidung": "Laib fragt, bevor es die Box ändert.",
	"fuer-dich.warum.frage":        "Der Auftrag fragt dich etwas.",
	"fuer-dich.warum.fehler":       "Der Auftrag kommt nicht weiter. Weiter versuchen oder beenden?",
	"fuer-dich.warum.pruefung":     "Der Auftrag ist fertig. Schau, ob es passt.",
	"fuer-dich.warum.zugang":       "Ja oder Nein sagt ein Admin.",
	"fuer-dich.warum.tag":          "Freigeben oder ablehnen; die erste Antwort eines Admins zählt.",
	"fuer-dich.stumm.inbox":        "Laibs Inbox hat nicht geantwortet: was dort wartet, fehlt hier.",
	"fuer-dich.stumm.aufgaben":     "Die Aufgaben von der Box lassen sich gerade nicht lesen.",
	"fuer-dich.stumm.dienst":       "%s antwortet gerade nicht.",
	"fuer-dich.stumm.brett":        "Die Werkstatt hat nicht geantwortet: was dort wartet, fehlt hier.",
	"gast.nicht":                   "Das darfst du hier nicht schalten.",
	"gast.fehler":                  "Das hat nicht geklappt: Licht und Geräte antworten gerade nicht. Versuch es gleich noch einmal.",
	"gast.nur":                     "Hier kannst du alles bedienen, was du siehst. Einrichten kannst du nichts.",
	"gast.musik":                   "Musik",
	"gast.musik.auf":               "Auf %s aussuchen",
	"gast.musik.radio":             "Radio",
	"gast.musik.listen":            "Playlists",
	"gast.musik.startet":           "Startet …",
	"gast.musik.nicht":             "Die Musik startet gerade nicht. Versuch es noch einmal oder nimm etwas anderes.",
	"gaeste.musik":                 "Welche Musik darf der Gast aussuchen?",
	"gaeste.musik.wo":              "Ohne Häkchen sieht der Gast keine Musik. Sie spielt auf den Lautsprechern, die du oben freigibst, und in der App auf dem Handy des Gastes.",
	"gaeste.musik.radio":           "Eure Radiosender",
	"gaeste.musik.liste":           "Deine Playlist „%s“",
	"gaeste.musik.kurz":            "Musik",
	"gaeste.musik.alles":           "Ganze Musiksammlung: jedes Lied suchen und hören, das du auch siehst",
	"gaeste.musik.alles.kurz":      "ganze Musiksammlung",
	"gaeste.musik.podcasts":        "Deine Podcasts: alle Folgen; wie weit du gehört hast, sieht der Gast nicht. Sein Handy bekommt die Adressen, bei bezahlten Podcasts also auch deine private",
	"gast.podcasts":                "Podcasts",
	"gast.podcasts.app":            "Die Podcasts hörst du in der Homes-App.",
	"gast.musik.app":               "In der Homes-App kannst du die ganze Musiksammlung durchsuchen.",
	"gast.liste.voll":              "Mehr passt nicht hinein: 20 Playlists mit je 500 Liedern.",
	"gaeste.fehler.musik":          "Gib oben auch einen Lautsprecher frei, auf dem die Musik spielen soll.",
	"gaeste.fehler.liste":          "Eine der Playlists gibt es nicht mehr. Lade die Seite neu und wähl noch einmal.",
	"gast.name":                    "Wie heißt du?",
	"gast.name.wozu":               "Sag kurz, wer du bist. Deine Gastgeber bekommen eine Nachricht und lassen dich rein.",
	"gast.los":                     "Los geht’s",
	"gast.name.fehlt":              "Trag bitte deinen Namen ein, höchstens 40 Zeichen.",
	"gast.name.nicht":              "Das hat gerade nicht geklappt. Versuch es gleich noch einmal.",
	"gast.voll":                    "Gerade geht es nicht.",
	"gast.voll.text":               "Es warten schon zu viele auf ein Ja. Sag deinen Gastgebern Bescheid.",
	"gast.wartet":                  "Deine Gastgeber lassen dich gleich rein.",
	"gast.wartet.text":             "Lass die Seite offen, sie geht von selbst weiter. Dauert es länger, sag ihnen kurz Bescheid.",
	"gaeste.drin":                  "%s ist drin.",
	"gaeste.wartet":                "möchte rein, seit %s",
	"gaeste.herein":                "Reinlassen",
	"gaeste.ablehnen":              "Ablehnen",
	"fuer-dich.gast":               "%s möchte als Gast rein",
	"fuer-dich.warum.gast":         "Kennst du die Person? Erst mit deinem Ja kann sie schalten.",
	"fuer-dich.herein":             "Reinlassen",
	"fuer-dich.herein.laeuft":      "Lässt rein …",
	"fuer-dich.hinaus":             "Ablehnen",
	"fuer-dich.hinaus.laeuft":      "Lehnt ab …",
	"fuer-dich.sagt.herein":        "Der Gast ist drin.",
	"fuer-dich.sagt.hinaus":        "Abgelehnt.",
	"gast.meldung":                 "%s möchte als Gast ins Haus schalten. Reinlassen oder ablehnen: %s",
	"gast.raus":                    "Du hast hier keinen Zugang.",
	"gast.raus.text":               "Frag deine Gastgeber nach einem neuen QR-Code, wenn du hier schalten möchtest.",
	"gast.app":                     "Homes als App",
	"in-der-app.satz":              "Das findest du in der Homes-App auf deinem Handy.",
	"in-der-app.oeffnen":           "In der App öffnen",
	"in-der-app.laden":             "App für Android herunterladen",
	"in-der-app.scanner":           "Scanner einrichten und Trennblätter drucken",
	"gast.app.wozu":                "Für Android, wenn du öfter hier bist: App laden, dort auf „QR-Code scannen“ tippen und denselben Code noch einmal scannen. Nötig ist sie nicht.",
	"gast.app.laden":               "App herunterladen",
	"zert.fremd":                   "Dieses Gerät ist hier nicht freigeschaltet",
	"zert.fremd.text":              "Die Fotos öffnen sich nur auf Geräten, die dafür eingerichtet sind. Hast du das Zertifikat schon installiert, schließ den Browser ganz und öffne die Seite noch einmal. Sonst frag die Person, die dir den Link gegeben hat.",
	"zert.alt":                     "Dieser Link gilt nicht mehr",
	"zert.alt.text":                "Er gilt einen Tag und nur für ein einziges Herunterladen. Lass dir einen neuen geben.",
	"zert.titel":                   "Fotos auf diesem Gerät einrichten",
	"zert.wozu":                    "Mit dieser Datei öffnet „%s“ die Fotos von überall. Das Passwort dazu hast du extra bekommen.",
	"zert.laden":                   "Datei herunterladen",
	"zert.einmal":                  "Das geht nur einmal. Tipp erst darauf, wenn du auf dem Gerät bist, das die Fotos bekommen soll.",
	"zert.pc":                      "Am Windows-PC",
	"zert.pc.1":                    "Öffne die heruntergeladene Datei mit einem Doppelklick.",
	"zert.pc.2":                    "Lass „Aktueller Benutzer“ stehen, klick auf „Weiter“, gib das Passwort ein und klick weiter bis „Fertig stellen“.",
	"zert.pc.3":                    "Öffne in Chrome oder Edge die Adresse unten, wähl das Zertifikat aus und speicher die Seite als Lesezeichen.",
	"zert.handy":                   "Am Android-Handy",
	"zert.handy.1":                 "Öffne die heruntergeladene Datei, gib das Passwort ein und wähl „VPN und Apps“.",
	"zert.handy.2":                 "Öffne Immich, noch vor dem Anmelden: „Einstellungen“, „Erweitert“, „SSL-Client-Zertifikat“, „Importieren“.",
	"zert.handy.3":                 "Gib in Immich die Adresse unten als Server ein und melde dich an.",
	"zert.adresse":                 "Die Adresse der Fotos",
	"leser.nein":                   "Dafür gibt es Homes noch nicht. Jedes Modell wird einmal angepasst und an einem echten Gerät ausprobiert.",
	"leser.geht":                   "Geht",
	"leser.noch":                   "Noch nicht",
	"leser.touch":                  "Die Seriennummer beginnt mit N905, ohne C dahinter. Du findest sie hinten auf dem Gerät oder unter Einstellungen, Geräteinformationen.",
	"leser.touch-c":                "Die Seriennummer beginnt mit N905C.",
	"leser.kobo":                   "Ein anderer Kobo",
	"leser.anderer":                "Ein anderer E-Reader",
	"kobo.titel":                   "Kobo einrichten",
	"kobo.wozu":                    "Aus einem alten Kobo wird ein Display für einen Raum oder ein Player fürs Kind. Deine Bücher bleiben drauf, und zum normalen Kobo kommst du jederzeit zurück.",
	"kobo.welcher":                 "Welcher ist es?",
	"kobo.wlan":                    "Dein WLAN",
	"kobo.wlan.was":                "Name und Passwort gehen nur auf den Kobo, nicht an Homes. Er kann nur WLAN mit 2,4 GHz. War er schon bei Homes, lass beides leer.",
	"kobo.wlan.name":               "Name des WLANs",
	"kobo.wlan.wort":               "Passwort des WLANs",
	"kobo.kopieren":                "Auf den Kobo kopieren",
	"kobo.kopieren.was":            "Steck den Kobo mit dem Kabel an diesen PC und tippe auf dem Kobo auf „Verbinden“. Wähle dann hier sein Laufwerk aus, es heißt KOBOeReader.",
	"kobo.waehlen":                 "Kobo auswählen",
	"kobo.hand":                    "Lieber von Hand kopieren",
	"kobo.hand.programm":           "KoboRoot.tgz herunterladen",
	"kobo.hand.programm.wohin":     "und in den Ordner .kobo auf dem Kobo legen. Er ist versteckt: Im Windows-Explorer hilft Ansicht, Einblenden, Ausgeblendete Elemente. Nicht entpacken.",
	"kobo.hand.wlan":               "wlan.txt herunterladen",
	"kobo.hand.wlan.wohin":         "und ganz oben auf den Kobo legen, nicht in einen Ordner. Darin steht dein WLAN von oben.",
	"kobo.fertig":                  "Kabel ab und Zahl eintippen",
	"kobo.fertig.was":              "Wirf das Laufwerk am PC aus und zieh das Kabel. Der Kobo startet neu und fragt nach einer Zahl. Die zeigt dir die Homes-App unter „Gäste & Displays“, Plus, „Ein alter E-Reader“.",
	"kobo.sagt.kann-nicht":         "Dieser Browser kann nicht selbst auf den Kobo schreiben. Mit Chrome oder Edge geht es von allein, sonst so:",
	"kobo.sagt.moment":             "Ich kopiere … Lass das Kabel dran.",
	"kobo.sagt.kein-kobo":          "Das ist kein Kobo. Wähle das Laufwerk KOBOeReader selbst aus, keinen Ordner darin. Es wurde nichts verändert.",
	"kobo.sagt.falscher":           "Das ist ein anderes Kobo-Modell. Dafür gibt es Homes noch nicht. Es wurde nichts verändert.",
	"kobo.sagt.ging-nicht":         "Das Kopieren hat nicht geklappt. Prüfe das Kabel und versuch es noch einmal, oder kopiere von Hand:",
	"kobo.sagt.da":                 "Alles ist auf dem Kobo. Weiter mit Schritt 4.",
	"kobo.sagt.alt":                "Auf ihm läuft die Kobo-Software {x}, ausprobiert ist Homes mit 4.38. Geht es nicht, spiele zuerst das Update von Kobo auf.",
	"kobo.sagt.netz-kurz":          "Trag oben den Namen und das Passwort deines WLANs ein. Das Passwort hat mindestens 8 Zeichen.",
	"anzeige.holen":                "Ein Display für euer Zuhause",
	"anzeige.holen.wozu":           "Dieses Tablet zeigt dann immer Uhr, Termine, Einkaufsliste und Timer. Lade dafür zuerst die Homes-App und installiere sie.",
	"anzeige.holen.dann":           "Danach öffnest du Homes, tippst auf „Code scannen“ und scannst denselben Code noch einmal.",
	"gaeste.qr":                    "QR-Code zum Link",
	"gaeste.seit":                  "angemeldet am %s",
	"gaeste.hinaus":                "Rauswerfen",
	"gaeste.hinaus.frage":          "%s rauswerfen? Das gilt sofort. Wieder rein geht es nur mit eurem Ja.",
	"gaeste.raus":                  "%s ist draußen.",
	"gaeste.raus-am":               "rausgeworfen am %s",
	"gaeste.neuer":                 "Neuer QR-Code",
	"gaeste.neuer.frage":           "Einen neuen QR-Code machen? Mit dem alten Link kann sich dann niemand mehr anmelden; wer schon angemeldet ist, bleibt drin.",
	"gaeste.neuer.fertig":          "Der neue QR-Code ist fertig.",
	"gaeste.titel":                 "Gäste",
	"gaeste.wozu":                  "Mit einem Link schalten Gäste Licht, Steckdosen, Rollläden und Musik, nur im WLAN des Hauses. Einstellen oder öffnen können sie nichts: keine Türen, keine Kameras, keine Automationen.",
	"gaeste.neu":                   "Gast einladen",
	"gaeste.name":                  "Für wen? (freiwillig)",
	"gaeste.name.bsp":              "zum Beispiel Oma",
	"gaeste.was":                   "Was darf der Gast schalten?",
	"gaeste.raum":                  "Alles in %s, auch was später dazukommt",
	"gaeste.wie-lange":             "Wie lange?",
	"gaeste.bis":                   "Bis einschließlich",
	"gaeste.immer":                 "Bis ich sie beende",
	"gaeste.anlegen":               "Einladung anlegen",
	"gaeste.legt-an":               "Legt an …",
	"gaeste.fertig":                "Die Einladung für %s ist fertig.",
	"gaeste.fertig.ohne":           "Die Einladung ist fertig.",
	"gaeste.einmal":                "Lass den QR-Code scannen, schick den Link oder schreib ihn auf einen NFC-Anhänger. Homes zeigt ihn nur jetzt; später machst du bei der Einladung einen neuen. Er funktioniert nur im WLAN des Hauses.",
	"gaeste.kopieren":              "Kopieren",
	"gaeste.teilen":                "Teilen",
	"gaeste.nfc":                   "Auf NFC-Anhänger schreiben",
	"gaeste.nfc.nur":               "NFC-Anhänger beschreiben geht mit Chrome auf Android.",
	"gaeste.nfc.halten":            "Halte den Anhänger an die Rückseite des Handys …",
	"gaeste.nfc.fertig":            "Fertig: Gäste halten ihr Handy an den Anhänger.",
	"gaeste.nfc.fehler":            "Der Anhänger wurde nicht beschrieben: Er war zu kurz am Handy, ist gesperrt oder zu klein. Halte ihn noch einmal ruhig an, sonst nimm einen anderen.",
	"gaeste.nfc.verboten":          "Das Handy erlaubt NFC hier nicht. Schalte NFC ein und erlaube es für diese Seite, dann noch einmal.",
	"gaeste.nfc.zeit":              "Kein Anhänger gefunden. Tipp noch einmal und halte ihn ruhig an die Rückseite.",
	"gaeste.liste":                 "Einladungen",
	"gaeste.keine":                 "Noch keine Einladungen.",
	"gaeste.vorbei":                "Vorbei",
	"gaeste.liste-weg":             "Homes kann die Einladungen gerade nicht lesen. Versuch es in einer Minute noch einmal.",
	"gaeste.ohne-name":             "Gast ohne Namen",
	"gaeste.gilt-bis":              "gilt bis einschließlich %s",
	"gaeste.gilt-immer":            "gilt, bis du sie beendest",
	"gaeste.beendet-am":            "beendet am %s",
	"gaeste.abgelaufen-am":         "abgelaufen am %s",
	"gaeste.raum.1":                "Raum",
	"gaeste.raum.n":                "Räume",
	"gaeste.geraet.1":              "Gerät",
	"gaeste.geraet.n":              "Geräte",
	"gaeste.mal":                   "%d× geschaltet, zuletzt %s",
	"gaeste.nie":                   "noch nicht benutzt",
	"gaeste.dabei.1":               "ist dabei",
	"gaeste.dabei.n":               "%d sind dabei",
	"gaeste.niemand":               "noch nicht angemeldet",
	"gaeste.frist.immer":           "bis du es beendest",
	"gaeste.frist.heute":           "nur heute",
	"gaeste.frist.bis":             "bis %s",
	"gaeste.bis-am":                "Vorbei seit %s",
	"gaeste.person.seit":           "Seit %s, %s",
	"gaeste.person.wartet":         "Möchte herein, seit %s",
	"gaeste.ja":                    "Ja",
	"kind.nicht-dein":              "Das gehört nicht zu deinem Zugang. Frag einen Erwachsenen, wenn du es brauchst.",
	"kind.unlesbar":                "Homes weiß gerade nicht, was du hier darfst. Sag bitte einem Admin Bescheid.",
	"kind.nicht-gespeichert":       "Das ließ sich nicht speichern. Es ist nichts geändert, versuch es gleich noch einmal.",
	"kind.admin":                   "Ein Admin darf immer alles. Ein Kind kann nur sein, wer kein Admin ist.",
	"mitbewohner.kind":             "Kind",
	"mitbewohner.nur-admins":       "Wer hier wohnt, verwalten nur die Admins der Box.",
	"mitbewohner.nein":             "Das geht hier nicht.",
	"mitbewohner.stumm":            "Die Box weiß gerade nicht, wer hier wohnt. Schau in ein paar Minuten noch einmal.",
	"mitbewohner.laib-stumm":       "Die Box antwortet gerade nicht. Es ist nichts geändert, versuch es gleich noch einmal.",
	"mitbewohner.laib-alt":         "Einen Zugang beenden geht nach dem nächsten Update der Box.",
	"mitbewohner.selbst":           "Das bist du. Deinen Zugang kann nur ein anderer Admin beenden.",
	"mitbewohner.letzter":          "Der einzige Admin bleibt, sonst könnte niemand mehr die Box verwalten.",
	"mitbewohner.admin":            "Admin",
	"mitbewohner.familie":          "Familie",
	"mitbewohner.handy":            "Handy",
	"mitbewohner.handy.zuletzt":    "Zuletzt benutzt: %s",
	"mitbewohner.handy.nie":        "Noch nicht benutzt",
	"mitbewohner.laufwerk":         "Netzlaufwerk",
	"mitbewohner.laufwerk.da":      "Eingerichtet",
	"mitbewohner.beenden":          "Zugang beenden",
	"mitbewohner.frage":            "Zugang von %s beenden?",
	"mitbewohner.weg.handys":       "Handys und Browser werden abgemeldet",
	"mitbewohner.weg.laufwerk":     "Das Netzlaufwerk ist gesperrt",
	"mitbewohner.weg.neu":          "Neu anmelden geht nicht mehr",
	"mitbewohner.da.dateien":       "Dateien bleiben auf der Box",
	"mitbewohner.da.fotos":         "Fotos bleiben",
	"mitbewohner.da.kalender":      "Kalender bleibt",
	"mitbewohner.dazu":             "Der Passwort-Tresor hat ein eigenes Passwort und bleibt offen.",
	"mitbewohner.wartet":           "Wartet auf deine Freigabe in der Inbox. Bis dahin ändert sich nichts.",
	"gaeste.nein":                  "Nein",
	"antwort.app":                  "%s hat geantwortet. Was soll übernommen werden?",
	"antwort.uebernehmen":          "Übernehmen",
	"gaeste.beenden":               "Beenden",
	"gaeste.beendet-gerade":        "Beendet …",
	"gaeste.beenden.frage":         "Die Einladung für %s beenden? Der Link geht dann sofort nicht mehr.",
	"gaeste.beendet":               "Die Einladung für %s ist beendet. Der Link geht nicht mehr.",
	"gaeste.fehler.leer":           "Wähl mindestens einen Raum oder ein Gerät aus.",
	"gaeste.fehler.datum":          "Wähl ein Datum ab heute.",
	"gaeste.fehler.name":           "Der Name darf höchstens 40 Zeichen haben.",
	"gaeste.fehler.viele":          "Es sind schon 30 Einladungen offen. Beende erst eine davon.",
	"gaeste.fehler.fremd":          "Diese Einladung gibt es nicht mehr. Lade die Seite neu.",
	"gaeste.fehler.speichern":      "Homes konnte die Einladung nicht speichern. Versuch es noch einmal; bleibt es so, steht der Grund im Protokoll von Homes.",
	"gaeste.ha-weg":                "Home Assistant antwortet gerade nicht, darum fehlt die Liste der Geräte. Versuch es in einer Minute noch einmal.",
	"gaeste.nichts":                "Home Assistant kennt kein Licht, keine Steckdose, keinen Rollladen und keine Musik, die ein Gast schalten dürfte.",
	"gaeste.zeile":                 "Licht für Gäste, mit einem Link",
	"gaeste.offen.1":               "Einladung offen",
	"gaeste.offen.n":               "Einladungen offen",

	// the Netzlaufwerk page; the shares' names (Meine Dateien, Gemeinsam) are file-share's and stay German
	"netzlaufwerk.was":              "Mit dem Netzlaufwerk öffnest du deine Dateien und die des Hauses direkt am Computer oder Handy. Du meldest dich mit deinem Namen und einem eigenen Passwort an, das du hier festlegst.",
	"netzlaufwerk.keins":            "Noch kein Passwort – bis du eins festlegst, kommst du nicht aufs Netzlaufwerk.",
	"netzlaufwerk.regel":            "Mindestens 8 Zeichen. Es darf dasselbe sein wie das Passwort deines Familienkontos, wenn du magst – dann merkst du dir nur eins. Geräte, die schon verbunden sind, fragen nach dem neuen.",
	"netzlaufwerk.nicht-frei":       "Dein Konto ist nicht für das Netzlaufwerk freigegeben: es ist für die Familie und die Admins. Ein neues Konto kommt nach ein paar Minuten dazu.",
	"netzlaufwerk.gibts-nicht":      "Auf dieser Box gibt es kein Netzlaufwerk.",
	"netzlaufwerk.ungleich":         "Die beiden Passwörter sind nicht gleich. Bitte noch einmal.",
	"netzlaufwerk.laenge":           "Das Passwort braucht 8 bis 128 Zeichen, in einer Zeile.",
	"netzlaufwerk.weg":              "Das Netzlaufwerk antwortet gerade nicht. Später noch einmal versuchen.",
	"netzlaufwerk.unbestaetigt":     "Übergeben, aber das Netzlaufwerk hat es nicht bestätigt. Gleich noch einmal nachsehen.",
	"netzlaufwerk.nur-admin":        "Das Passwort einer anderen Person kann nur ein Admin ändern.",
	"netzlaufwerk.sag-es":           "Sag der Person das neue Passwort; sie kann es danach hier selbst ändern.",
	"netzlaufwerk.gespeichert":      "Gespeichert. Das neue Passwort gilt ab sofort.",
	"netzlaufwerk.gespeichert-fuer": "Für %s gespeichert.",
	"netzlaufwerk.entfernt":         "Das Passwort von %s ist entfernt; ein neues legt die Person hier selbst fest.",
	"netzlaufwerk.verbinden":        "So verbindest du dich",
	"netzlaufwerk.name":             "Benutzername",
	"netzlaufwerk.windows":          "Explorer, oben in die Adresszeile:",
	"netzlaufwerk.mac":              "Finder → Gehe zu → Mit Server verbinden:",
	"netzlaufwerk.handy":            "Handy",
	"netzlaufwerk.handy-wie":        "In einer Datei-App, die Netzlaufwerke (SMB 3) öffnet, als Server:",
	"netzlaufwerk.nur-hier":         "Das geht nur zu Hause im WLAN oder mit eingeschaltetem VPN.",
	"netzlaufwerk.dort":             "Was du dort findest",
	"netzlaufwerk.meine":            "Nur für dich. Im Netzlaufwerk kann das sonst niemand öffnen, auch kein Admin. Daneben stehen, wenn es sie gibt, „Meine Fotos“ und „Mein bisheriger Ordner“, genauso nur für dich.",
	"netzlaufwerk.gemeinsam":        "Für alle im Haus. Was du hier ablegst, können alle öffnen, ändern und löschen.",
	"netzlaufwerk.papierkorb":       "Gelöschtes liegt hier noch 30 Tage, solange genug Platz ist. Überschriebenes nicht.",
	"netzlaufwerk.ehrlich":          "Wer die Box selbst verwaltet, kann direkt auf der Platte alle Dateien lesen.",
	"netzlaufwerk.alt":              "Vorher anders verbunden?",
	"netzlaufwerk.alt-wie":          "Mit dem alten Zugang siehst du nur „Gemeinsam“. Trenne die alte Verbindung und verbinde dich neu mit deinem Namen. Unter Windows: Rechtsklick auf das Laufwerk → Trennen, dann den Computer neu starten.",
	"netzlaufwerk.seit":             "Passwort seit %s",
	"netzlaufwerk.seit-kurz":        "seit %s",
	"netzlaufwerk.noch-keins":       "noch keins",
	"netzlaufwerk.festlegen":        "Passwort festlegen",
	"netzlaufwerk.aendern":          "Passwort ändern",
	"netzlaufwerk.neues":            "Neues Passwort",
	"netzlaufwerk.familie":          "Passwörter der Familie",
	"netzlaufwerk.entfernen":        "Entfernen",
	"netzlaufwerk.entfernen-laeuft": "Entfernt …",
	"netzlaufwerk.entfernen-von":    "Passwort von %s entfernen",
	"netzlaufwerk.entfernen-frage":  "Das Netzlaufwerk-Passwort von %s entfernen? Die Person kommt dann nicht mehr auf das Netzlaufwerk.",
	"netzlaufwerk.fuer-jemand":      "Für jemanden neu setzen",
	"netzlaufwerk.fuer":             "Für",
	"netzlaufwerk.feld":             "Neues Passwort für das Netzlaufwerk",
	"netzlaufwerk.nochmal":          "Noch einmal",
	"netzlaufwerk.speichern":        "Passwort speichern",
	"netzlaufwerk.speichert":        "Speichert …",
}

// The other languages (owner 2026-11-04: the family's words in de/en/es/fr),
// by id and language; a word missing here is German (In). The client's
// language picks them (owner 2026-11-18). First the frame and Start, the
// module titles and the traces the app shows.
var uebersetzt = map[ID]map[string]string{
	NavStart:                {"en": "Home", "es": "Inicio", "fr": "Accueil"},
	NavAufgaben:             {"en": "For you", "es": "Para ti", "fr": "Pour toi"},
	NavAbmelden:             {"en": "Sign out", "es": "Cerrar sesión", "fr": "Se déconnecter"},
	NavAngemeldet:           {"en": "Signed in as", "es": "Sesión iniciada como", "fr": "Connecté en tant que"},
	"modul.familie":         {"en": "Family", "es": "Familia", "fr": "Famille"},
	"bereich.dateien":       {"en": "Files", "es": "Archivos", "fr": "Fichiers"},
	"bereich.musikmix":      {"en": "Music for you", "es": "Música para ti", "fr": "Musique pour toi"},
	"bereich.hoeren":        {"en": "Listen", "es": "Escuchar", "fr": "Écouter"},
	"bereich.sehen":         {"en": "Watch", "es": "Ver", "fr": "Regarder"},
	"opt.geht":              {"en": "Works", "es": "Funciona", "fr": "Marche"},
	"opt.gesperrt":          {"en": "Locked", "es": "Bloqueado", "fr": "Bloqué"},
	"opt.tastenfolge":       {"en": "Only with a sequence", "es": "Solo con una secuencia", "fr": "Seulement avec une séquence"},
	"opt.sehr":              {"en": "Very", "es": "Mucho", "fr": "Très"},
	"opt.an":                {"en": "On", "es": "Encendido", "fr": "Allumé"},
	"opt.aus":               {"en": "Off", "es": "Apagado", "fr": "Éteint"},
	"opt.vorher":            {"en": "As before", "es": "Como antes", "fr": "Comme avant"},
	"opt.melden":            {"en": "Only say so", "es": "Solo avisar", "fr": "Seulement prévenir"},
	"einst.taster":          {"en": "Buttons on the device", "es": "Botones del aparato", "fr": "Boutons de l'appareil"},
	"einst.stromausfall":    {"en": "After a power cut", "es": "Tras un corte de luz", "fr": "Après une coupure de courant"},
	"einst.hitze":           {"en": "Warning when overheating", "es": "Aviso de sobrecalentamiento", "fr": "Alerte de surchauffe"},
	"einst.hitze-tun":       {"en": "When overheating", "es": "Al sobrecalentarse", "fr": "En cas de surchauffe"},
	"einst.hoert":           {"en": "How easily it hears you", "es": "Con qué facilidad te oye", "fr": "Facilité à t'entendre"},
	"einst.ton":             {"en": "Sound when it listens", "es": "Sonido al escuchar", "fr": "Son quand il écoute"},
	"einst.mikrofon":        {"en": "Microphone off", "es": "Micrófono apagado", "fr": "Micro coupé"},
	"bereich.gaeste":        {"en": "Guests & displays", "es": "Invitados y pantallas", "fr": "Invités et écrans"},
	"bereich.standort":      {"en": "Location", "es": "Ubicación", "fr": "Position"},
	"hinweis.kalender":      {"en": "The family's dates", "es": "Citas de la familia", "fr": "Les rendez-vous de la famille"},
	"hinweis.einkauf":       {"en": "What you need", "es": "Lo que necesitáis", "fr": "Ce qu'il vous faut"},
	"hinweis.notizen":       {"en": "Write down and find", "es": "Anotar y encontrar", "fr": "Noter et retrouver"},
	"hinweis.kontakte":      {"en": "People and numbers", "es": "Personas y números", "fr": "Personnes et numéros"},
	"hinweis.fotos":         {"en": "Your pictures", "es": "Vuestras fotos", "fr": "Vos photos"},
	"hinweis.dokumente":     {"en": "Letters and receipts", "es": "Cartas y recibos", "fr": "Lettres et reçus"},
	"hinweis.netzlaufwerk":  {"en": "At home", "es": "En casa", "fr": "À la maison"},
	"hinweis.hoeren":        {"en": "Music, podcasts, radio", "es": "Música, pódcasts, radio", "fr": "Musique, podcasts, radio"},
	"hinweis.energie":       {"en": "Power at home", "es": "Electricidad en casa", "fr": "L'électricité à la maison"},
	"hinweis.archiv":        {"en": "Safely kept", "es": "Bien guardado", "fr": "Bien gardé"},
	"hinweis.standort":      {"en": "Where you were", "es": "Dónde estuviste", "fr": "Où tu étais"},
	"einkauf.liste":         {"en": "List", "es": "Lista", "fr": "Liste"},
	"zahnrad.titel":         {"en": "Settings", "es": "Ajustes", "fr": "Réglages"},
	"zahnrad.admins":        {"en": "Admins only", "es": "Solo administradores", "fr": "Admins seulement"},
	"bereich.rezepte":       {"en": "Recipes", "es": "Recetas", "fr": "Recettes"},
	"bereich.kalender":      {"en": "Manage calendars", "es": "Gestionar calendarios", "fr": "Gérer les calendriers"},
	"bereich.archiv":        {"en": "Archive", "es": "Archivo", "fr": "Archives"},
	"bereich.ausloeser":     {"en": "Automations", "es": "Automatizaciones", "fr": "Automatisations"},
	"bereich.austausch":     {"en": "Share contact", "es": "Compartir contacto", "fr": "Partager contact"},
	"box.telefone":          {"en": "Phones", "es": "Teléfonos", "fr": "Téléphones"},
	StartClaim:              {"en": "Your home, at a glance.", "es": "Tu hogar, de un vistazo.", "fr": "Ta maison, d'un coup d'œil."},
	StartGut:                {"en": "Your home is doing fine.", "es": "Tu hogar está bien.", "fr": "Ta maison va bien."},
	StartJetzt:              {"en": "Now", "es": "Ahora", "fr": "Maintenant"},
	StartAusblenden:         {"en": "Hide", "es": "Ocultar", "fr": "Masquer"},
	StartGesichertVor:       {"en": "%s: last backed up %d days ago", "es": "%s: última copia hace %d días", "fr": "%s : dernière sauvegarde il y a %d jours"},
	StartBereiche:           {"en": "Everything at a glance", "es": "Todo de un vistazo", "fr": "Tout d'un coup d'œil"},
	StartPinWie:             {"en": "Under Devices, tap ☆ on a device and it shows up here.", "es": "En Dispositivos, toca ☆ en un dispositivo y aparecerá aquí.", "fr": "Dans Appareils, touche ☆ sur un appareil et il apparaîtra ici."},
	GeraeteHinweis:          {"en": "Tap to switch, press and hold to open the device.", "es": "Toca para encender o apagar, mantén pulsado para abrir el dispositivo.", "fr": "Touche pour allumer ou éteindre, appui long pour ouvrir l'appareil."},
	BoxWeg:                  {"en": "Box not reachable – trying again …", "es": "Caja no disponible – reintentando …", "fr": "Box injoignable – nouvel essai …"},
	Stand:                   {"en": "As of %s", "es": "Estado %s", "fr": "État à %s"},
	Geraete:                 {"en": "Your devices", "es": "Tus dispositivos", "fr": "Tes appareils"},
	ImHausNiemand:           {"en": "Nobody home", "es": "No hay nadie en casa", "fr": "Personne à la maison"},
	ImHausDa:                {"en": "%s home", "es": "%s en casa", "fr": "%s à la maison"},
	Und:                     {"en": "and", "es": "y", "fr": "et"},
	"modul.geraete":         {"en": "Devices", "es": "Dispositivos", "fr": "Appareils"},
	"modul.energie":         {"en": "Energy", "es": "Energía", "fr": "Énergie"},
	"modul.sprechen":        {"en": "Talk", "es": "Hablar", "fr": "Parler"},
	"modul.kalender":        {"en": "Calendar", "es": "Calendario", "fr": "Calendrier"},
	"modul.kontakte":        {"en": "Contacts", "es": "Contactos", "fr": "Contacts"},
	"modul.konto":           {"en": "Homes account", "es": "Cuenta de Homes", "fr": "Compte Homes"},
	"modul.einkauf":         {"en": "Shopping", "es": "Compras", "fr": "Courses"},
	"modul.notizen":         {"en": "Notes", "es": "Notas", "fr": "Notes"},
	"modul.dokumente":       {"en": "Documents", "es": "Documentos", "fr": "Documents"},
	"modul.musik":           {"en": "Music", "es": "Música", "fr": "Musique"},
	"modul.podcasts":        {"en": "Podcasts", "es": "Pódcasts", "fr": "Podcasts"},
	"modul.gesehen":         {"en": "Watched & heard", "es": "Visto y oído", "fr": "Vu et entendu"},
	"modul.sicherung":       {"en": "Back up data", "es": "Copia de datos", "fr": "Sauvegarder les données"},
	"modul.standort":        {"en": "Location history", "es": "Historial de ubicaciones", "fr": "Historique des positions"},
	"modul.netzlaufwerk":    {"en": "Network drive", "es": "Unidad de red", "fr": "Lecteur réseau"},
	"modul.werkstatt":       {"en": "Claude and tickets", "es": "Claude y tickets", "fr": "Claude et tickets"},
	"modul.nutzung":         {"en": "What gets used", "es": "Qué se usa", "fr": "Ce qui sert"},
	"modul.auftraege":       {"en": "Workshop", "es": "Taller", "fr": "Atelier"},
	"modul.fotos":           {"en": "Photos", "es": "Fotos", "fr": "Photos"},
	"modul.passwoerter":     {"en": "Passwords", "es": "Contraseñas", "fr": "Mots de passe"},
	"modul.filme":           {"en": "Films and music", "es": "Películas y música", "fr": "Films et musique"},
	MeineDatenTitel:         {"en": "My data", "es": "Mis datos", "fr": "Mes données"},
	SpurFehlt:               {"en": "not set up on this box", "es": "no está configurado en esta caja", "fr": "pas installé sur cette box"},
	SpurAus:                 {"en": "switched off", "es": "desactivado", "fr": "désactivé"},
	SpurAngefordert:         {"en": "requested", "es": "solicitado", "fr": "demandé"},
	SpurWartet:              {"en": "waiting for approval", "es": "esperando aprobación", "fr": "en attente d'approbation"},
	SpurAbgelehnt:           {"en": "declined", "es": "rechazado", "fr": "refusé"},
	SpurEingerichtet:        {"en": "being set up", "es": "se está configurando", "fr": "en cours d'installation"},
	GesehenAm:               {"en": "Done, seen on %s", "es": "Hecho, visto el %s", "fr": "Fait, vu le %s"},
	Anfordern:               {"en": "Request it here", "es": "Solicitarlo aquí", "fr": "Le demander ici"},
	Anfordernd:              {"en": "Requesting …", "es": "Solicitando …", "fr": "Demande en cours …"},
	ZustandAn:               {"en": "on", "es": "encendido", "fr": "allumé"},
	ZustandAus:              {"en": "off", "es": "apagado", "fr": "éteint"},
	ZustandOffen:            {"en": "open", "es": "abierto", "fr": "ouvert"},
	ZustandZu:               {"en": "closed", "es": "cerrado", "fr": "fermé"},
	ZustandOeffnet:          {"en": "opening …", "es": "abriendo …", "fr": "s'ouvre …"},
	ZustandSchliesst:        {"en": "closing …", "es": "cerrando …", "fr": "se ferme …"},
	ZustandAngehalten:       {"en": "stopped", "es": "detenido", "fr": "arrêté"},
	ZustandAbgeschlossen:    {"en": "locked", "es": "cerrado con llave", "fr": "verrouillé"},
	ZustandAufgeschlossen:   {"en": "unlocked", "es": "sin llave", "fr": "déverrouillé"},
	ZustandEntriegelt:       {"en": "unlatched", "es": "pestillo abierto", "fr": "loquet ouvert"},
	ZustandEntriegeltGerade: {"en": "unlatching …", "es": "abriendo el pestillo …", "fr": "ouverture du loquet …"},
	ZustandSchliesstAb:      {"en": "locking …", "es": "cerrando con llave …", "fr": "se verrouille …"},
	ZustandSchliesstAuf:     {"en": "unlocking …", "es": "quitando la llave …", "fr": "se déverrouille …"},
	ZustandKlemmt:           {"en": "jammed", "es": "atascado", "fr": "bloqué"},
	ZustandSpielt:           {"en": "playing", "es": "reproduciendo", "fr": "en lecture"},
	ZustandPausiert:         {"en": "paused", "es": "en pausa", "fr": "en pause"},
	ZustandBereit:           {"en": "ready", "es": "listo", "fr": "prêt"},
	ZustandLaedt:            {"en": "loading …", "es": "cargando …", "fr": "chargement …"},
	ZustandHeizt:            {"en": "heating", "es": "calentando", "fr": "chauffe"},
	ZustandKuehlt:           {"en": "cooling", "es": "enfriando", "fr": "refroidit"},
	ZustandAutomatisch:      {"en": "automatic", "es": "automático", "fr": "automatique"},
	ZustandTrocknet:         {"en": "drying", "es": "secando", "fr": "déshumidifie"},
	ZustandLueftet:          {"en": "fan", "es": "ventilando", "fr": "ventile"},
	ZustandSoll:             {"en": "target", "es": "objetivo", "fr": "consigne"},
	ZustandNichtErreichbar:  {"en": "not reachable", "es": "no disponible", "fr": "injoignable"},
	HausgeraetHeizt:         {"en": "heating up", "es": "calentando", "fr": "préchauffe"},
	HausgeraetLaeuft:        {"en": "running", "es": "en marcha", "fr": "en marche"},
	HausgeraetPause:         {"en": "paused", "es": "en pausa", "fr": "en pause"},
	HausgeraetSpaeter:       {"en": "starts later", "es": "empieza más tarde", "fr": "démarre plus tard"},
	HausgeraetAbbruch:       {"en": "stopping", "es": "cancelando", "fr": "s’arrête"},
	HausgeraetFertig:        {"en": "done", "es": "listo", "fr": "terminé"},
	HausgeraetHilfe:         {"en": "needs you", "es": "te necesita", "fr": "a besoin de toi"},
	HausgeraetFehler:        {"en": "fault, look at the appliance", "es": "fallo, mira el aparato", "fr": "erreur, regarde l’appareil"},
	HausgeraetGleich:        {"en": "nearly done", "es": "casi listo", "fr": "bientôt prêt"},
	HausgeraetMinuten:       {"en": "%d min left", "es": "quedan %d min", "fr": "encore %d min"},
	HausgeraetStunden:       {"en": "%d:%02d h left", "es": "quedan %d:%02d h", "fr": "encore %d:%02d h"},
	HausgeraetGrad:          {"en": "%.0f of %.0f °C", "es": "%.0f de %.0f °C", "fr": "%.0f sur %.0f °C"},
	HausgeraetIstFertig:     {"en": "%s is done", "es": "%s: listo", "fr": "%s : terminé"},
	HausgeraetSeit:          {"en": "for %d min", "es": "desde hace %d min", "fr": "depuis %d min"},
	ZustandSchlaeft:         {"en": "asleep", "es": "en reposo", "fr": "en veille"},
	ZustandUnbekannt:        {"en": "unknown", "es": "desconocido", "fr": "inconnu"},
	ZustandBatterieFastLeer: {"en": "battery low", "es": "batería baja", "fr": "batterie faible"},
	ZustandBewegung:         {"en": "motion", "es": "movimiento", "fr": "mouvement"},
	ZustandRuhig:            {"en": "still", "es": "sin movimiento", "fr": "calme"},
	ZustandDa:               {"en": "home", "es": "en casa", "fr": "présent"},
	ZustandWeg:              {"en": "away", "es": "fuera", "fr": "absent"},
	ZustandNass:             {"en": "wet", "es": "mojado", "fr": "humide"},
	ZustandTrocken:          {"en": "dry", "es": "seco", "fr": "sec"},
	ZustandAlarm:            {"en": "alarm", "es": "alarma", "fr": "alarme"},
	ZustandInOrdnung:        {"en": "OK", "es": "correcto", "fr": "OK"},
	ZustandProblem:          {"en": "problem", "es": "problema", "fr": "problème"},
	ZustandBatterieLeer:     {"en": "low", "es": "baja", "fr": "faible"},
	ZustandVerbunden:        {"en": "connected", "es": "conectado", "fr": "connecté"},
	ZustandGetrennt:         {"en": "disconnected", "es": "desconectado", "fr": "déconnecté"},
	ZustandSaugt:            {"en": "cleaning", "es": "aspirando", "fr": "aspire"},
	ZustandLaedtAkku:        {"en": "charging", "es": "cargando", "fr": "en charge"},
	ZustandGeladen:          {"en": "charged", "es": "cargado", "fr": "chargé"},
	ZustandInStation:        {"en": "docked", "es": "en la base", "fr": "sur la base"},
	ZustandStecktFest:       {"en": "stuck", "es": "atascado", "fr": "coincé"},
	ZustandFaehrtHeim:       {"en": "returning …", "es": "volviendo a la base …", "fr": "retourne à la base …"},
	SaugerSaugen:            {"en": "Clean", "es": "Aspirar", "fr": "Aspirer"},
	SaugerPause:             {"en": "Pause", "es": "Pausa", "fr": "Pause"},
	SaugerZurStation:        {"en": "Return to base", "es": "Volver a la base", "fr": "Retour à la base"},
	SaugerFinden:            {"en": "Locate", "es": "Localizar", "fr": "Localiser"},
	SaugerStartet:           {"en": "starting …", "es": "arrancando …", "fr": "démarre …"},
	SaugerHaeltAn:           {"en": "pausing …", "es": "pausando …", "fr": "se met en pause …"},
	SaugerKommtHeim:         {"en": "heading home …", "es": "volviendo …", "fr": "rentre …"},
	SaugerPiept:             {"en": "beeping …", "es": "pitando …", "fr": "bipe …"},
	SaugerJetzt:             {"en": "Now", "es": "Ahora", "fr": "Maintenant"},
	SaugerAkku:              {"en": "Battery", "es": "Batería", "fr": "Batterie"},
	SaugerFlaeche:           {"en": "Area of this clean", "es": "Superficie de esta limpieza", "fr": "Surface de ce nettoyage"},
	SaugerDauer:             {"en": "Duration", "es": "Duración", "fr": "Durée"},
	SaugerMopp:              {"en": "Mop", "es": "Mopa", "fr": "Serpillière"},
	SaugerMoppDran:          {"en": "attached", "es": "colocada", "fr": "fixée"},
	SaugerMoppAb:            {"en": "not attached", "es": "no colocada", "fr": "non fixée"},
	SaugerKarte:             {"en": "Map", "es": "Mapa", "fr": "Carte"},
	SaugerKarteAlt:          {"en": "Map of the home as %s knows it", "es": "Mapa de la casa tal como lo conoce %s", "fr": "Carte du logement telle que %s la connaît"},
	SaugerKeineKarte:        {"en": "%s has no map yet: it is made during the first clean.", "es": "%s aún no tiene mapa: se crea en la primera limpieza.", "fr": "%s n'a pas encore de carte : elle se crée au premier nettoyage."},
	SaugerPflege:            {"en": "Care", "es": "Mantenimiento", "fr": "Entretien"},
	SaugerBaldTauschen:      {"en": "replace soon", "es": "cambiar pronto", "fr": "à remplacer bientôt"},
	SaugerPflegeHinweis:     {"en": "How long each part still lasts. Replaced one? Tap “Replaced” next to it.", "es": "Cuánto dura aún cada pieza. ¿Has cambiado una? Toca «Cambiada» a su lado.", "fr": "Combien de temps chaque pièce tient encore. Tu en as remplacé une ? Touche « Remplacée » à côté."},
	SaugerFilter:            {"en": "Filter", "es": "Filtro", "fr": "Filtre"},
	SaugerHauptbuerste:      {"en": "Main brush", "es": "Cepillo principal", "fr": "Brosse principale"},
	SaugerSeitenbuerste:     {"en": "Side brush", "es": "Cepillo lateral", "fr": "Brosse latérale"},
	SaugerPflegeeinheit:     {"en": "Care unit", "es": "Unidad de mantenimiento", "fr": "Unité d'entretien"},
	SaugerGewechselt:        {"en": "Replaced", "es": "Cambiada", "fr": "Remplacée"},
	SaugerFrageFilter:       {"en": "Put in a new filter? %s then counts from 100 %% again.", "es": "¿Has puesto un filtro nuevo? %s vuelve a contar desde el 100 %%.", "fr": "Tu as mis un filtre neuf ? %s recompte alors à partir de 100 %%."},
	SaugerFrageHaupt:        {"en": "Put in a new main brush? %s then counts from 100 %% again.", "es": "¿Has puesto un cepillo principal nuevo? %s vuelve a contar desde el 100 %%.", "fr": "Tu as mis une brosse principale neuve ? %s recompte alors à partir de 100 %%."},
	SaugerFrageSeite:        {"en": "Put in a new side brush? %s then counts from 100 %% again.", "es": "¿Has puesto un cepillo lateral nuevo? %s vuelve a contar desde el 100 %%.", "fr": "Tu as mis une brosse latérale neuve ? %s recompte alors à partir de 100 %%."},
	SaugerFragePflege:       {"en": "Put in a new care unit? %s then counts from 100 %% again.", "es": "¿Has puesto una unidad de mantenimiento nueva? %s vuelve a contar desde el 100 %%.", "fr": "Tu as mis une unité d'entretien neuve ? %s recompte alors à partir de 100 %%."},
	SaugerGewechseltJa:      {"en": "Yes, it's new", "es": "Sí, es nueva", "fr": "Oui, c'est neuf"},
	SaugerSetztZurueck:      {"en": "resetting …", "es": "restableciendo …", "fr": "remise à zéro …"},
	SaugerGleich:            {"en": "replaced", "es": "cambiada", "fr": "remplacée"},
	SaugerGleichHinweis:     {"en": "Set to 100 %% shortly: %s shows it as soon as it next reports its state.", "es": "Pronto en el 100 %%: %s lo mostrará en cuanto vuelva a informar de su estado.", "fr": "Bientôt à 100 %% : %s l'affichera dès qu'il donnera de nouveau son état."},
	SaugerGewechseltNein:    {"en": "That did not work: Home Assistant did not take the command, %s keeps counting as before. Try again in a moment.", "es": "No ha funcionado: Home Assistant no aceptó la orden, %s sigue contando como antes. Inténtalo de nuevo enseguida.", "fr": "Ça n'a pas marché : Home Assistant n'a pas pris la commande, %s continue de compter comme avant. Réessaie dans un instant."},
	SaugerGewechseltLange:   {"en": "Home Assistant did not answer in time. Whether %s counts from 100 %% again is not certain: look here again later before you try once more.", "es": "Home Assistant no respondió a tiempo. No es seguro si %s vuelve a contar desde el 100 %%: mira aquí más tarde antes de intentarlo otra vez.", "fr": "Home Assistant n'a pas répondu à temps. Pas sûr que %s recompte à partir de 100 %% : regarde ici plus tard avant de réessayer."},
	SaugerLetzte:            {"en": "Last clean", "es": "Última limpieza", "fr": "Dernier nettoyage"},
	SaugerLetzteFertig:      {"en": "finished", "es": "terminada", "fr": "terminé"},
	SaugerLetzteHinweise:    {"en": "finished with warnings", "es": "terminada con avisos", "fr": "terminé avec des avertissements"},
	SaugerLetzteVonHand:     {"en": "stopped by hand", "es": "detenida a mano", "fr": "arrêté à la main"},
	SaugerKeineLetzte:       {"en": "No clean known yet.", "es": "Aún no se conoce ninguna limpieza.", "fr": "Aucun nettoyage connu pour l'instant."},
	SaugerNichtErreichbar:   {"en": "Home Assistant cannot reach %s right now: the buttons work again as soon as it reports back.", "es": "Home Assistant no llega a %s ahora mismo: los botones vuelven a funcionar en cuanto responda.", "fr": "Home Assistant ne joint pas %s pour l'instant : les boutons remarchent dès qu'il répond."},
	SaugerStummUhr:          {"en": "no answer since %s", "es": "sin respuesta desde las %s", "fr": "pas de réponse depuis %s"},
	SaugerStummTag:          {"en": "no answer since %s", "es": "sin respuesta desde el %s", "fr": "pas de réponse depuis le %s"},
	SaugerStummDatum:        {"en": "Jan 2", "es": "02/01", "fr": "02/01"},
	SaugerStummHinweis:      {"en": "%s is not reporting: what you see here is its last word, not now. The buttons work again as soon as it reports back.", "es": "%s no da señales: lo que ves aquí es su último estado, no el de ahora. Los botones vuelven a funcionar en cuanto responda.", "fr": "%s ne donne plus de nouvelles : ce que tu vois ici est son dernier état, pas l'actuel. Les boutons remarchent dès qu'il répond."},
	SaugerStecktFestZeile:   {"en": "%s is stuck", "es": "%s está atascado", "fr": "%s est coincé"},
	SaugerFertigZeile:       {"en": "%s is done", "es": "%s ha terminado", "fr": "%s a terminé"},
	SaugerTauschen:          {"en": "Replace the %s", "es": "Cambiar: %s", "fr": "Remplacer : %s"},
	SaugerNoch:              {"en": "%d %% lifespan left.", "es": "Queda un %d %% de vida útil.", "fr": "Encore %d %% de durée de vie."},
	AutoTitel:               {"en": "Automations", "es": "Automatizaciones", "fr": "Automatisations"},
	AutoMitGeraet:           {"en": "Automations using this device", "es": "Automatizaciones con este dispositivo", "fr": "Automatisations avec cet appareil"},
	AutoKeine:               {"en": "No automation uses this device.", "es": "Ninguna automatización usa este dispositivo.", "fr": "Aucune automatisation n'utilise cet appareil."},
	AutoKeineImHaus:         {"en": "There is no automation in the home yet.", "es": "Aún no hay ninguna automatización en casa.", "fr": "Il n'y a encore aucune automatisation à la maison."},
	AutoZuletzt:             {"en": "last ran %s", "es": "última vez %s", "fr": "dernière fois %s"},
	AutoNie:                 {"en": "never ran yet", "es": "nunca se ha ejecutado", "fr": "jamais exécutée"},
	AutoAus:                 {"en": "switched off", "es": "desactivada", "fr": "désactivée"},
	AutoAlle:                {"en": "All automations", "es": "Todas las automatizaciones", "fr": "Toutes les automatisations"},
	AutoHinweis:             {"en": "The switch turns an automation on or off. What it does, you change in words.", "es": "El interruptor activa o desactiva una automatización. Lo que hace se cambia con palabras.", "fr": "L'interrupteur active ou désactive une automatisation. Ce qu'elle fait se change avec des mots."},
	AutoNeu:                 {"en": "A new automation? Tell %s what should happen, for example: “When I come home in the evening, turn on the hall light.”", "es": "¿Una automatización nueva? Dile a %s qué debe pasar, por ejemplo: «Cuando llegue a casa por la tarde, enciende la luz del pasillo».", "fr": "Une nouvelle automatisation ? Dis à %s ce qui doit se passer, par exemple : « Quand je rentre le soir, allume la lumière du couloir. »"},
	AutoSagen:               {"en": "Tell %s", "es": "Díselo a %s", "fr": "Dis-le à %s"},
	AutoStumm:               {"en": "Home Assistant is not saying which automations there are right now. Try again in a moment.", "es": "Home Assistant no dice ahora qué automatizaciones hay. Vuelve a intentarlo enseguida.", "fr": "Home Assistant ne dit pas pour l'instant quelles automatisations existent. Réessaie dans un instant."},
	AutoGeraetStumm:         {"en": "Home Assistant is not saying right now which automations use this device.", "es": "Home Assistant no dice ahora qué automatizaciones usan este dispositivo.", "fr": "Home Assistant ne dit pas pour l'instant quelles automatisations utilisent cet appareil."},
	AutoGanzesHaus:          {"en": "Whole home", "es": "Toda la casa", "fr": "Toute la maison"},
	SaugerFahren:            {"en": "Drive", "es": "Conducir", "fr": "Piloter"},
	SaugerFahrenHinweis:     {"en": "Press and hold: %s drives while you press and stops as soon as you let go.", "es": "Mantén pulsado: %s avanza mientras pulses y se detiene en cuanto sueltes.", "fr": "Maintiens appuyé : %s roule tant que tu appuies et s'arrête dès que tu lâches."},
	SaugerVor:               {"en": "Forward", "es": "Adelante", "fr": "En avant"},
	SaugerZurueck:           {"en": "Backward", "es": "Atrás", "fr": "En arrière"},
	SaugerLinks:             {"en": "Turn left", "es": "Girar a la izquierda", "fr": "Tourner à gauche"},
	SaugerRechts:            {"en": "Turn right", "es": "Girar a la derecha", "fr": "Tourner à droite"},
	SaugerStopp:             {"en": "Stop", "es": "Parar", "fr": "Stop"},
	SaugerFaehrtVor:         {"en": "driving forward …", "es": "avanzando …", "fr": "avance …"},
	SaugerFaehrtZurueck:     {"en": "driving backward …", "es": "retrocediendo …", "fr": "recule …"},
	SaugerDrehtLinks:        {"en": "turning left …", "es": "girando a la izquierda …", "fr": "tourne à gauche …"},
	SaugerDrehtRechts:       {"en": "turning right …", "es": "girando a la derecha …", "fr": "tourne à droite …"},
	SaugerFahrenFehler:      {"en": "%s is not taking drive commands right now. It stops by itself; try again in a moment.", "es": "%s no acepta ahora las órdenes de conducción. Se detiene solo; vuelve a intentarlo enseguida.", "fr": "%s n'accepte pas les commandes de pilotage pour l'instant. Il s'arrête tout seul ; réessaie dans un instant."},
	SaugerFahrenZuLange:     {"en": "%s does not answer. It stops by itself when no more commands come.", "es": "%s no responde. Se detiene solo cuando no llegan más órdenes.", "fr": "%s ne répond pas. Il s'arrête tout seul quand plus aucune commande n'arrive."},
	SaugerSteht:             {"en": "stopped", "es": "parado", "fr": "à l'arrêt"},
	Hauskarte:               {"en": "House map", "es": "Mapa de la casa", "fr": "Plan de la maison"},
	HauskarteLink:           {"en": "To the house map", "es": "Al mapa de la casa", "fr": "Vers le plan de la maison"},
	HauskarteFehlt:          {"en": "The house map is not set up here yet. Switch lights and devices in the Homes app.", "es": "El mapa de la casa aún no está configurado aquí. Enciende luces y aparatos en la aplicación Homes.", "fr": "Le plan de la maison n'est pas encore configuré ici. Allume lumières et appareils dans l'application Homes."},
	RaeumeTitel:             {"en": "Clean one room only", "es": "Aspirar solo una habitación", "fr": "N'aspirer qu'une pièce"},
	RaeumeNur:               {"en": "Clean %s only", "es": "Aspirar solo %s", "fr": "N'aspirer que %s"},
	RaeumeLaeuft:            {"en": "starting …", "es": "arrancando …", "fr": "démarre …"},
	RaeumeKannNicht:         {"en": "Home Assistant cannot have %s clean single rooms: it always cleans the whole home.", "es": "Home Assistant no puede hacer que %s aspire habitaciones sueltas: siempre aspira toda la casa.", "fr": "Home Assistant ne peut pas faire aspirer des pièces seules à %s : il aspire toujours tout le logement."},
	RaeumeOhne:              {"en": "The rooms %s knows are not matched to the home's rooms yet.", "es": "Las habitaciones que conoce %s aún no están asignadas a las de la casa.", "fr": "Les pièces que %s connaît ne sont pas encore associées à celles de la maison."},
	RaeumeAdmin:             {"en": "Name the rooms in the robot vacuum's app as in the house, then Homes matches them by itself.", "es": "Nombra las habitaciones en la app del robot aspirador como en la casa y Homes las asignará solo.", "fr": "Nomme les pièces dans l'app du robot aspirateur comme dans la maison, et Homes les associera tout seul."},
	RaeumeStumm:             {"en": "Home Assistant is not saying right now which rooms %s knows. Try again in a moment.", "es": "Home Assistant no dice ahora qué habitaciones conoce %s. Vuelve a intentarlo enseguida.", "fr": "Home Assistant ne dit pas pour l'instant quelles pièces %s connaît. Réessaie dans un instant."},
	EinstTitel:              {"en": "Settings", "es": "Ajustes", "fr": "Réglages"},
	EinstSaugkraft:          {"en": "Suction power", "es": "Potencia de aspiración", "fr": "Puissance d'aspiration"},
	EinstStellt:             {"en": "setting …", "es": "ajustando …", "fr": "règle …"},
	EinstSetzen:             {"en": "Set", "es": "Fijar", "fr": "Régler"},
	EinstAus:                {"en": "off", "es": "apagado", "fr": "éteint"},
	EinstAn:                 {"en": "on", "es": "encendido", "fr": "allumé"},
	EinstWeg:                {"en": "not reachable", "es": "no disponible", "fr": "injoignable"},
	EinstHinweis:            {"en": "What Home Assistant lets you set on this device.", "es": "Lo que Home Assistant permite ajustar en este aparato.", "fr": "Ce que Home Assistant permet de régler sur cet appareil."},
	OptLeise:                {"en": "Quiet", "es": "Silencioso", "fr": "Silencieux"},
	OptNormal:               {"en": "Normal", "es": "Normal", "fr": "Normal"},
	OptStark:                {"en": "Strong", "es": "Fuerte", "fr": "Fort"},
	OptMaximal:              {"en": "Maximum", "es": "Máximo", "fr": "Maximum"},
	OptWenig:                {"en": "Low", "es": "Poco", "fr": "Faible"},
	OptMittel:               {"en": "Medium", "es": "Medio", "fr": "Moyen"},
	OptViel:                 {"en": "High", "es": "Mucho", "fr": "Élevé"},
	OptSehrViel:             {"en": "Very high", "es": "Muchísimo", "fr": "Très élevé"},
	"rundgang.tun":          {"en": "The tour cannot do that.", "es": "El recorrido no puede hacer eso.", "fr": "La visite ne peut pas faire cela."},
	"rundgang.wert":         {"en": "This value does not fit here.", "es": "Este valor no encaja aquí.", "fr": "Cette valeur ne convient pas ici."},
	// a guest's invitation (homes ADR 0007)
	"gast.titel":                   {"en": "Guest", "es": "Invitado", "fr": "Invité"},
	"gast.hallo":                   {"en": "Hello %s", "es": "Hola, %s", "fr": "Bonjour %s"},
	"gast.willkommen":              {"en": "Welcome", "es": "Bienvenido", "fr": "Bienvenue"},
	"gast.bei":                     {"en": "You are a guest at %s. Here you can switch the lights and a few devices in the house.", "es": "Estás de visita en %s. Aquí puedes encender la luz y algunos aparatos de la casa.", "fr": "Tu es invité chez %s. Ici, tu peux allumer la lumière et quelques appareils de la maison."},
	"gast.bei.ohne":                {"en": "Here you can switch the lights and a few devices in the house.", "es": "Aquí puedes encender la luz y algunos aparatos de la casa.", "fr": "Ici, tu peux allumer la lumière et quelques appareils de la maison."},
	"gast.bis":                     {"en": "The link works until %s, inclusive.", "es": "El enlace vale hasta el %s incluido.", "fr": "Le lien est valable jusqu'au %s inclus."},
	"gast.nichts":                  {"en": "There is nothing to switch here right now. Ask the person who invited you.", "es": "Ahora mismo no hay nada que encender aquí. Pregunta a quien te invitó.", "fr": "Il n'y a rien à allumer ici pour le moment. Demande à la personne qui t'a invité."},
	"gast.weg":                     {"en": "The lights and devices are not answering right now. Try again in a minute.", "es": "La luz y los aparatos no responden ahora mismo. Vuelve a intentarlo en un minuto.", "fr": "La lumière et les appareils ne répondent pas pour le moment. Réessaie dans une minute."},
	"gast.abgelaufen":              {"en": "This invitation has expired.", "es": "Esta invitación ha caducado.", "fr": "Cette invitation a expiré."},
	"gast.abgelaufen.text":         {"en": "Ask the person who invited you for a new link.", "es": "Pide un enlace nuevo a quien te invitó.", "fr": "Demande un nouveau lien à la personne qui t'a invité."},
	"gast.wlan":                    {"en": "This link only works on the house's Wi-Fi.", "es": "Este enlace solo funciona en el wifi de la casa.", "fr": "Ce lien ne fonctionne que sur le Wi-Fi de la maison."},
	"gast.wlan.text":               {"en": "Connect your phone to the house's Wi-Fi and reload the page. Already on the Wi-Fi? Then turn off „Private DNS“ on your phone and try again.", "es": "Conecta tu móvil al wifi de la casa y recarga la página. ¿Ya estás en el wifi? Entonces desactiva «DNS privado» en el móvil y vuelve a intentarlo.", "fr": "Connecte ton téléphone au Wi-Fi de la maison et recharge la page. Tu es déjà sur le Wi-Fi ? Alors désactive « DNS privé » sur ton téléphone et réessaie."},
	"gast.zu-viele":                {"en": "That was too much at once. Wait a moment and then try again.", "es": "Ha sido demasiado de golpe. Espera un momento y vuelve a intentarlo.", "fr": "C'était trop d'un coup. Attends un instant et réessaie."},
	"seite.fremd":                  {"en": "That only works on Homes' own page. Reload it and try again.", "es": "Eso solo funciona en la propia página de Homes. Recárgala e inténtalo de nuevo.", "fr": "Cela ne marche que sur la page de Homes elle-même. Recharge-la et réessaie."},
	"auftraege.nur-admins":         {"en": "The workshop is only for the box's admins. Are you one? Then open Homes in the browser once and sign in there.", "es": "El taller es solo para los administradores de la caja. ¿Eres uno de ellos? Entonces abre Homes una vez en el navegador e inicia sesión allí.", "fr": "L'atelier est réservé aux administrateurs de la box. Tu en es un ? Alors ouvre Homes une fois dans le navigateur et connecte-toi."},
	"telefone.deine":               {"en": "Your phones", "es": "Tus teléfonos", "fr": "Tes téléphones"},
	"telefone.wie":                 {"en": "These phones enter Homes in your name. If one is gone, remove it here; it is locked out at once. One that was away for 90 days you pair again.", "es": "Estos teléfonos entran en Homes con tu nombre. Si falta uno, quítalo aquí; queda bloqueado al momento. Uno que no haya aparecido en 90 días lo vuelves a vincular.", "fr": "Ces téléphones entrent dans Homes à ton nom. Si l'un d'eux a disparu, retire-le ici ; il est bloqué aussitôt. Un téléphone absent depuis 90 jours est à associer de nouveau."},
	"telefone.frage":               {"en": "Remove this phone? The Homes app on it can no longer get in until you pair it again.", "es": "¿Quitar este teléfono? La app Homes ya no podrá entrar hasta que lo vincules de nuevo.", "fr": "Retirer ce téléphone ? L'app Homes n'y aura plus accès tant que tu ne l'associes pas de nouveau."},
	"telefone.entfernen":           {"en": "Remove", "es": "Quitar", "fr": "Retirer"},
	"telefone.zuletzt":             {"en": "since %s · last seen %s", "es": "desde el %s · visto por última vez: %s", "fr": "depuis le %s · vu pour la dernière fois : %s"},
	"telefone.fremd":               {"en": "This phone is not yours (any more). Reload the page.", "es": "Este teléfono no es tuyo (o ya no lo es). Recarga la página.", "fr": "Ce téléphone n'est pas (ou plus) le tien. Recharge la page."},
	"telefone.nie":                 {"en": "never", "es": "nunca", "fr": "jamais"},
	"koppeln.anfrage":              {"en": "The Homes app did not ask for the pairing correctly. Start pairing again in the app.", "es": "La app Homes no pidió bien la vinculación. Empieza a vincular otra vez en la app.", "fr": "L'app Homes n'a pas demandé l'association correctement. Recommence l'association dans l'app."},
	"koppeln.vorbei":               {"en": "This pairing is no longer valid. Start pairing again in the Homes app.", "es": "Esta vinculación ya no es válida. Empieza a vincular otra vez en la app Homes.", "fr": "Cette association n'est plus valable. Recommence l'association dans l'app Homes."},
	"koppeln.viele":                {"en": "That was too many attempts. Wait a minute, then pair again.", "es": "Han sido demasiados intentos. Espera un minuto y vuelve a vincular.", "fr": "Cela fait trop d'essais. Attends une minute, puis recommence l'association."},
	"koppeln.fehler":               {"en": "The pairing could not be set up right now. Try again.", "es": "Ahora mismo no se pudo crear la vinculación. Inténtalo otra vez.", "fr": "L'association n'a pas pu être créée pour le moment. Réessaie."},
	"einkauf.liste-weg":            {"en": "This list no longer exists.", "es": "Esta lista ya no existe.", "fr": "Cette liste n’existe plus."},
	"einkauf.stumm":                {"en": "The list cannot be reached right now. Homes will try again by itself.", "es": "Ahora no se puede acceder a la lista. Homes lo volverá a intentar solo.", "fr": "La liste est injoignable pour le moment. Homes réessaiera tout seul."},
	"rezepte.stumm":                {"en": "The recipes cannot be read right now. Try again in a moment.", "es": "Ahora no se pueden leer las recetas. Inténtalo otra vez enseguida.", "fr": "Les recettes ne peuvent pas être lues pour le moment. Réessaie dans un instant."},
	"einkauf.unklar":               {"en": "Homes does not understand this change. Update the Homes app.", "es": "Homes no entiende este cambio. Actualiza la app Homes.", "fr": "Homes ne comprend pas cette modification. Mets à jour l’app Homes."},
	"laufwerk.weg":                 {"en": "The network drive is not answering right now. Try again in a minute.", "es": "La unidad de red no responde ahora. Inténtalo otra vez en un minuto.", "fr": "Le lecteur réseau ne répond pas pour le moment. Réessaie dans une minute."},
	"hoeren.box-weg":               {"en": "The box's audiobooks and podcasts are not answering right now. Try again in a minute.", "es": "Los audiolibros y pódcasts de la box no responden ahora. Inténtalo otra vez en un minuto.", "fr": "Les livres audio et podcasts de la box ne répondent pas pour le moment. Réessaie dans une minute."},
	"party.nur-admins":             {"en": "An administrator starts a party. Ask whoever looks after the box.", "es": "Una fiesta la inicia un administrador. Pregunta a quien se ocupa de la caja.", "fr": "C'est un administrateur qui lance une fête. Demande à la personne qui s'occupe de la box."},
	"party.stumm":                  {"en": "The party is not answering right now. Try again in a minute.", "es": "La fiesta no responde ahora. Inténtalo otra vez en un minuto.", "fr": "La fête ne répond pas pour le moment. Réessaie dans une minute."},
	"spieler.stumm":                {"en": "Your music is not answering right now. Try again in a minute.", "es": "Vuestra música no responde ahora. Inténtalo otra vez en un minuto.", "fr": "Votre musique ne répond pas pour le moment. Réessaie dans une minute."},
	"spieler.kein-konto":           {"en": "You have never been in Jellyfin. Sign in there once, then your music is here too.", "es": "Nunca has entrado en Jellyfin. Inicia sesión allí una vez y vuestra música estará también aquí.", "fr": "Tu n'es jamais allé dans Jellyfin. Connecte-toi là-bas une fois, et votre musique sera ici aussi."},
	"hoeren.haus-weg":              {"en": "The speaker is not answering right now. Try again in a moment.", "es": "El altavoz no responde ahora. Inténtalo otra vez enseguida.", "fr": "L'enceinte ne répond pas pour le moment. Réessaie dans un instant."},
	"laufwerk.noch-nicht":          {"en": "This box's network drive cannot give phones an access of their own yet.", "es": "La unidad de red de esta box aún no puede dar a los móviles un acceso propio.", "fr": "Le lecteur réseau de cette box ne peut pas encore donner aux téléphones leur propre accès."},
	"unterwegs.nur-daheim":         {"en": "This can only be switched on at home, in the Wi-Fi.", "es": "Solo se puede activar en casa, en el wifi.", "fr": "Cela ne s'active qu'à la maison, en Wi-Fi."},
	"unterwegs.ging-nicht":         {"en": "That did not work. Try again.", "es": "No ha funcionado. Inténtalo de nuevo.", "fr": "Cela n'a pas marché. Réessaie."},
	"draussen":                     {"en": "Away from home, switching only works with the VPN or in the browser, with the second factor.", "es": "Fuera de casa solo se puede encender y apagar con la VPN o en el navegador, con el segundo factor.", "fr": "Hors de la maison, on ne peut commander les appareils qu'avec le VPN ou dans le navigateur, avec le second facteur."},
	"seite.admins":                 {"en": "Only admins may do that.", "es": "Eso solo lo pueden hacer los administradores.", "fr": "Seuls les administrateurs peuvent le faire."},
	"fuer-dich.nichts":             {"en": "There is nothing for you to do right now.", "es": "Ahora mismo no tienes nada que hacer.", "fr": "Il n'y a rien à faire pour toi en ce moment."},
	"fuer-dich.entscheiden":        {"en": "Decide", "es": "Decidir", "fr": "À décider"},
	"fuer-dich.nichts-entscheiden": {"en": "There is nothing to decide right now.", "es": "Ahora mismo no hay nada que decidir.", "fr": "Il n'y a rien à décider en ce moment."},
	"fuer-dich.ruhig":              {"en": "Nothing to decide", "es": "Nada que decidir", "fr": "Rien à décider"},
	"fuer-dich.zeit":               {"en": "When you have time", "es": "Cuando tengas tiempo", "fr": "Quand tu auras le temps"},
	"fuer-dich.weggelegt":          {"en": "Put away", "es": "Apartado", "fr": "Mis de côté"},
	"fuer-dich.zurueck":            {"en": "Bring back", "es": "Recuperar", "fr": "Reprendre"},
	"fuer-dich.zurueck.laeuft":     {"en": "Bringing back …", "es": "Recuperando …", "fr": "Reprend …"},
	"fuer-dich.spaeter":            {"en": "Later", "es": "Más tarde", "fr": "Plus tard"},
	"fuer-dich.spaeter.laeuft":     {"en": "Putting off …", "es": "Aplazando …", "fr": "Reporte …"},
	"fuer-dich.nicht":              {"en": "Not needed", "es": "No hace falta", "fr": "Pas nécessaire"},
	"fuer-dich.nicht.laeuft":       {"en": "Putting away …", "es": "Apartando …", "fr": "Met de côté …"},
	"fuer-dich.nicht.frage":        {"en": "Decline “%s”? The task will not come back for anyone.", "es": "¿Rechazar «%s»? La tarea no volverá para nadie.", "fr": "Refuser « %s » ? La tâche ne reviendra pour personne."},
	"fuer-dich.erledigt":           {"en": "Done", "es": "Hecho", "fr": "Fait"},
	"fuer-dich.erledigt.laeuft":    {"en": "Ticking off …", "es": "Marcando …", "fr": "Coche …"},
	"fuer-dich.einrichten":         {"en": "Set up", "es": "Configurar", "fr": "Configurer"},
	"fuer-dich.ansehen":            {"en": "View", "es": "Ver", "fr": "Voir"},
	"fuer-dich.oeffnen":            {"en": "Decide", "es": "Decidir", "fr": "Décider"},
	"fuer-dich.antworten":          {"en": "Answer", "es": "Responder", "fr": "Répondre"},
	"fuer-dich.beantworten":        {"en": "Answer", "es": "Responder", "fr": "Répondre"},
	"fuer-dich.weiter":             {"en": "Keep trying", "es": "Seguir intentando", "fr": "Continuer"},
	"fuer-dich.weiter.laeuft":      {"en": "Passing on …", "es": "Enviando …", "fr": "Transmet …"},
	"fuer-dich.beenden":            {"en": "End it", "es": "Terminar", "fr": "Arrêter"},
	"fuer-dich.beenden.laeuft":     {"en": "Ending …", "es": "Terminando …", "fr": "Arrête …"},
	"fuer-dich.beenden.frage":      {"en": "End “%s”? You will then find it under “Erledigt”.", "es": "¿Terminar «%s»? Después estará en «Erledigt».", "fr": "Arrêter « %s » ? Tu le retrouveras sous « Erledigt »."},
	"fuer-dich.mehr":               {"en": "More", "es": "Más", "fr": "Plus"},
	"fuer-dich.auftrag":            {"en": "Open the job", "es": "Abrir el encargo", "fr": "Ouvrir la demande"},
	"fuer-dich.sagt.weiter":        {"en": "The job goes on.", "es": "El encargo continúa.", "fr": "La demande continue."},
	"fuer-dich.sagt.beenden":       {"en": "The job has ended.", "es": "El encargo ha terminado.", "fr": "La demande est arrêtée."},
	"fuer-dich.sagt.spaeter":       {"en": "It comes back in four weeks.", "es": "Volverá dentro de cuatro semanas.", "fr": "Reviendra dans quatre semaines."},
	"fuer-dich.sagt.nicht":         {"en": "Put away.", "es": "Apartado.", "fr": "Mis de côté."},
	"fuer-dich.sagt.zurueck":       {"en": "Back again.", "es": "Ya está de vuelta.", "fr": "De retour."},
	"fuer-dich.sagt.erledigt":      {"en": "Done.", "es": "Hecho.", "fr": "C'est fait."},
	"fuer-dich.fehler":             {"en": "That did not work; everything is as it was. Try again shortly.", "es": "No ha funcionado; todo sigue como estaba. Vuelve a intentarlo enseguida.", "fr": "Cela n'a pas marché ; rien n'a changé. Réessaie tout de suite."},
	"fuer-dich.entscheidung.1":     {"en": "1 approval", "es": "1 aprobación", "fr": "1 autorisation"},
	"fuer-dich.entscheidung.n":     {"en": "%d approvals", "es": "%d aprobaciones", "fr": "%d autorisations"},
	"fuer-dich.frage.1":            {"en": "1 job asks you", "es": "1 encargo te pregunta", "fr": "1 demande te pose une question"},
	"fuer-dich.frage.n":            {"en": "%d jobs ask you", "es": "%d encargos te preguntan", "fr": "%d demandes te posent une question"},
	"fuer-dich.fehler.1":           {"en": "1 job is stuck", "es": "1 encargo no avanza", "fr": "1 demande est bloquée"},
	"fuer-dich.fehler.n":           {"en": "%d jobs are stuck", "es": "%d encargos no avanzan", "fr": "%d demandes sont bloquées"},
	"fuer-dich.pruefung.1":         {"en": "1 job is ready to look at", "es": "1 encargo está listo para ver", "fr": "1 demande est prête à voir"},
	"fuer-dich.pruefung.n":         {"en": "%d jobs are ready to look at", "es": "%d encargos están listos para ver", "fr": "%d demandes sont prêtes à voir"},
	"fuer-dich.anfrage.1":          {"en": "1 request", "es": "1 solicitud", "fr": "1 requête"},
	"fuer-dich.anfrage.n":          {"en": "%d requests", "es": "%d solicitudes", "fr": "%d requêtes"},
	"fuer-dich.warum.entscheidung": {"en": "Laib asks before it changes the box.", "es": "Laib pregunta antes de cambiar la caja.", "fr": "Laib demande avant de modifier la box."},
	"fuer-dich.warum.frage":        {"en": "The job asks you something.", "es": "El encargo te pregunta algo.", "fr": "La demande te pose une question."},
	"fuer-dich.warum.fehler":       {"en": "The job is stuck. Keep trying or end it?", "es": "El encargo no avanza. ¿Seguir intentando o terminar?", "fr": "La demande est bloquée. Continuer ou arrêter ?"},
	"fuer-dich.warum.pruefung":     {"en": "The job is done. See whether it is right.", "es": "El encargo está hecho. Mira si está bien.", "fr": "La demande est terminée. Regarde si cela convient."},
	"fuer-dich.warum.zugang":       {"en": "An admin says yes or no.", "es": "Un administrador dice sí o no.", "fr": "Un administrateur dit oui ou non."},
	"fuer-dich.warum.tag":          {"en": "Allow or refuse; the first admin's answer counts.", "es": "Permitir o rechazar; cuenta la primera respuesta de un administrador.", "fr": "Autoriser ou refuser ; la première réponse d'un administrateur compte."},
	"fuer-dich.stumm.inbox":        {"en": "Laib's inbox did not answer: what waits there is missing here.", "es": "La bandeja de Laib no ha respondido: aquí falta lo que espera allí.", "fr": "La boîte de Laib n'a pas répondu : ce qui y attend manque ici."},
	"fuer-dich.stumm.aufgaben":     {"en": "The box's tasks cannot be read right now.", "es": "Ahora mismo no se pueden leer las tareas de la caja.", "fr": "Les tâches de la box ne se lisent pas pour le moment."},
	"fuer-dich.stumm.dienst":       {"en": "%s is not answering right now.", "es": "%s no responde ahora mismo.", "fr": "%s ne répond pas pour le moment."},
	"fuer-dich.stumm.brett":        {"en": "The workshop did not answer: what waits there is missing here.", "es": "El taller no ha respondido: aquí falta lo que espera allí.", "fr": "L'atelier n'a pas répondu : ce qui y attend manque ici."},
	"gast.nicht":                   {"en": "You may not switch that here.", "es": "Eso no lo puedes encender aquí.", "fr": "Tu ne peux pas allumer cela ici."},
	"gast.fehler":                  {"en": "That did not work: the lights and devices are not answering right now. Try again shortly.", "es": "No ha funcionado: la luz y los aparatos no responden ahora mismo. Vuelve a intentarlo enseguida.", "fr": "Cela n'a pas marché : la lumière et les appareils ne répondent pas pour le moment. Réessaie tout de suite."},
	"gast.nur":                     {"en": "You can use everything you see here. You cannot set anything up.", "es": "Puedes usar todo lo que ves aquí. No puedes configurar nada.", "fr": "Tu peux utiliser tout ce que tu vois ici. Tu ne peux rien configurer."},
	"gast.musik":                   {"en": "Music", "es": "Música", "fr": "Musique"},
	"gast.musik.auf":               {"en": "Choose on %s", "es": "Elegir en %s", "fr": "Choisir sur %s"},
	"gast.musik.radio":             {"en": "Radio", "es": "Radio", "fr": "Radio"},
	"gast.musik.listen":            {"en": "Playlists", "es": "Listas", "fr": "Playlists"},
	"gast.musik.startet":           {"en": "Starting …", "es": "Empezando …", "fr": "Démarrage …"},
	"gast.musik.nicht":             {"en": "The music is not starting right now. Try again or pick something else.", "es": "La música no empieza ahora mismo. Inténtalo de nuevo o elige otra cosa.", "fr": "La musique ne démarre pas pour le moment. Réessaie ou choisis autre chose."},
	"gaeste.musik":                 {"en": "Which music may the guest choose?", "es": "¿Qué música puede elegir el invitado?", "fr": "Quelle musique l'invité peut-il choisir ?"},
	"gaeste.musik.wo":              {"en": "Without a tick the guest sees no music. It plays on the speakers you allow above and, in the app, on the guest's phone.", "es": "Sin marcar nada, el invitado no ve música. Suena en los altavoces que permites arriba y, en la app, en el móvil del invitado.", "fr": "Sans coche, l'invité ne voit aucune musique. Elle joue sur les enceintes que tu autorises ci-dessus et, dans l'app, sur le téléphone de l'invité."},
	"gaeste.musik.radio":           {"en": "Your radio stations", "es": "Vuestras emisoras de radio", "fr": "Vos stations de radio"},
	"gaeste.musik.liste":           {"en": "Your playlist “%s”", "es": "Tu lista «%s»", "fr": "Ta playlist « %s »"},
	"gaeste.musik.alles":           {"en": "The whole music collection: find and hear every song you see too", "es": "Toda la colección de música: buscar y escuchar cada canción que tú también ves", "fr": "Toute la collection de musique : chercher et écouter chaque titre que tu vois aussi"},
	"gaeste.musik.alles.kurz":      {"en": "the whole music collection", "es": "toda la colección de música", "fr": "toute la collection de musique"},
	"gaeste.musik.podcasts":        {"en": "Your podcasts: every episode; the guest does not see how far you have listened. Their phone gets the addresses, so for paid podcasts your private one too", "es": "Tus podcasts: todos los episodios; el invitado no ve hasta dónde has escuchado. Su móvil recibe las direcciones; en los podcasts de pago, también la tuya privada", "fr": "Tes podcasts : tous les épisodes ; l'invité ne voit pas où tu en es. Son téléphone reçoit les adresses, donc aussi ton adresse privée pour les podcasts payants"},
	"gast.podcasts":                {"en": "Podcasts", "es": "Podcasts", "fr": "Podcasts"},
	"gast.podcasts.app":            {"en": "You can hear the podcasts in the Homes app.", "es": "Los podcasts se escuchan en la app Homes.", "fr": "Les podcasts s'écoutent dans l'app Homes."},
	"gast.musik.app":               {"en": "In the Homes app you can search the whole music collection.", "es": "En la app Homes puedes buscar en toda la colección de música.", "fr": "Dans l'app Homes, tu peux chercher dans toute la collection de musique."},
	"gast.liste.voll":              {"en": "No more fits in: 20 playlists with 500 songs each.", "es": "No cabe más: 20 listas con 500 canciones cada una.", "fr": "Il n'y a plus de place : 20 playlists de 500 titres chacune."},
	"gaeste.musik.kurz":            {"en": "music", "es": "música", "fr": "musique"},
	"gaeste.fehler.musik":          {"en": "Also allow a speaker above for the music to play on.", "es": "Permite arriba también un altavoz en el que suene la música.", "fr": "Autorise aussi ci-dessus une enceinte pour jouer la musique."},
	"gaeste.fehler.liste":          {"en": "One of the playlists no longer exists. Reload the page and choose again.", "es": "Una de las listas ya no existe. Recarga la página y elige otra vez.", "fr": "Une des playlists n'existe plus. Recharge la page et choisis à nouveau."},
	"gast.name":                    {"en": "What is your name?", "es": "¿Cómo te llamas?", "fr": "Comment t'appelles-tu ?"},
	"gast.name.wozu":               {"en": "Say who you are. Your hosts get a message and let you in.", "es": "Di quién eres. Tus anfitriones reciben un aviso y te dejan entrar.", "fr": "Dis qui tu es. Tes hôtes reçoivent un message et te laissent entrer."},
	"gast.los":                     {"en": "Let's go", "es": "Empezar", "fr": "C'est parti"},
	"gast.name.fehlt":              {"en": "Please enter your name, at most 40 characters.", "es": "Escribe tu nombre, como máximo 40 caracteres.", "fr": "Entre ton nom, 40 caractères au plus."},
	"gast.name.nicht":              {"en": "That did not work just now. Try again shortly.", "es": "No ha funcionado ahora mismo. Inténtalo de nuevo enseguida.", "fr": "Cela n'a pas marché. Réessaie dans un instant."},
	"gast.voll":                    {"en": "Not possible right now.", "es": "Ahora no es posible.", "fr": "Ce n'est pas possible pour le moment."},
	"gast.voll.text":               {"en": "Too many are already waiting for a yes. Tell your hosts.", "es": "Ya hay demasiadas personas esperando. Avisa a tus anfitriones.", "fr": "Trop de personnes attendent déjà. Préviens tes hôtes."},
	"gast.wartet":                  {"en": "Your hosts will let you in shortly.", "es": "Tus anfitriones te dejarán entrar enseguida.", "fr": "Tes hôtes vont te laisser entrer."},
	"gast.wartet.text":             {"en": "Keep this page open, it continues by itself. If it takes longer, give them a nudge.", "es": "Deja la página abierta, sigue sola. Si tarda, avísales.", "fr": "Laisse la page ouverte, elle continue d'elle-même. Si cela dure, préviens-les."},
	"gaeste.drin":                  {"en": "%s is in.", "es": "%s ya está dentro.", "fr": "%s est entré."},
	"gaeste.wartet":                {"en": "wants in, since %s", "es": "quiere entrar, desde %s", "fr": "veut entrer, depuis %s"},
	"gaeste.herein":                {"en": "Let in", "es": "Dejar entrar", "fr": "Laisser entrer"},
	"gaeste.ablehnen":              {"en": "Refuse", "es": "Rechazar", "fr": "Refuser"},
	"fuer-dich.gast":               {"en": "%s wants in as a guest", "es": "%s quiere entrar como invitado", "fr": "%s veut entrer comme invité"},
	"fuer-dich.warum.gast":         {"en": "Do you know this person? They can switch things only after your yes.", "es": "¿Conoces a esta persona? Solo con tu sí podrá usar los aparatos.", "fr": "Connais-tu cette personne ? Elle ne peut rien commander sans ton oui."},
	"fuer-dich.herein":             {"en": "Let in", "es": "Dejar entrar", "fr": "Laisser entrer"},
	"fuer-dich.herein.laeuft":      {"en": "Letting in …", "es": "Dejando entrar …", "fr": "Ouverture …"},
	"fuer-dich.hinaus":             {"en": "Refuse", "es": "Rechazar", "fr": "Refuser"},
	"fuer-dich.hinaus.laeuft":      {"en": "Refusing …", "es": "Rechazando …", "fr": "Refus …"},
	"fuer-dich.sagt.herein":        {"en": "The guest is in.", "es": "El invitado ya está dentro.", "fr": "L'invité est entré."},
	"fuer-dich.sagt.hinaus":        {"en": "Refused.", "es": "Rechazado.", "fr": "Refusé."},
	"gast.meldung":                 {"en": "%s wants to use the house as a guest. Let in or refuse: %s", "es": "%s quiere usar la casa como invitado. Dejar entrar o rechazar: %s", "fr": "%s veut utiliser la maison comme invité. Laisser entrer ou refuser : %s"},
	"gast.raus":                    {"en": "You have no access here.", "es": "No tienes acceso aquí.", "fr": "Tu n'as pas accès ici."},
	"gast.raus.text":               {"en": "Ask your hosts for a new QR code if you would like to switch things here.", "es": "Pide a tus anfitriones un código QR nuevo si quieres usar esto.", "fr": "Demande un nouveau code QR à tes hôtes si tu veux commander ici."},
	"in-der-app.satz":              {"en": "You find this in the Homes app on your phone.", "es": "Lo encuentras en la aplicación Homes de tu móvil.", "fr": "Tu le trouves dans l'application Homes sur ton téléphone."},
	"in-der-app.oeffnen":           {"en": "Open in the app", "es": "Abrir en la aplicación", "fr": "Ouvrir dans l'application"},
	"in-der-app.laden":             {"en": "Get the app for Android", "es": "Descargar la aplicación para Android", "fr": "Télécharger l'application pour Android"},
	"in-der-app.scanner":           {"en": "Set up the scanner and print separator sheets", "es": "Configurar el escáner e imprimir hojas separadoras", "fr": "Configurer le scanner et imprimer des feuilles de séparation"},
	"gast.app":                     {"en": "Homes as an app", "es": "Homes como aplicación", "fr": "Homes en application"},
	"gast.app.wozu":                {"en": "For Android, if you visit often: get the app, tap “QR-Code scannen” there and scan the same code again. You do not need it.", "es": "Para Android, si vienes a menudo: descarga la aplicación, toca «QR-Code scannen» y escanea el mismo código otra vez. No es necesaria.", "fr": "Pour Android, si tu viens souvent : télécharge l'application, touche « QR-Code scannen » et scanne le même code encore une fois. Elle n'est pas nécessaire."},
	"zert.fremd":                   {"en": "This device is not enabled here", "es": "Este dispositivo no está autorizado aquí", "fr": "Cet appareil n'est pas autorisé ici"},
	"zert.fremd.text":              {"en": "The photos open only on devices set up for them. If you already installed the certificate, close the browser completely and open the page again. Otherwise ask the person who gave you the link.", "es": "Las fotos solo se abren en dispositivos preparados para ello. Si ya instalaste el certificado, cierra el navegador por completo y abre la página otra vez. Si no, pregunta a quien te dio el enlace.", "fr": "Les photos ne s'ouvrent que sur les appareils prévus pour cela. Si tu as déjà installé le certificat, ferme complètement le navigateur et rouvre la page. Sinon, demande à la personne qui t'a donné le lien."},
	"zert.alt":                     {"en": "This link is no longer valid", "es": "Este enlace ya no es válido", "fr": "Ce lien n'est plus valable"},
	"zert.alt.text":                {"en": "It is valid for one day and for a single download. Ask for a new one.", "es": "Vale un día y para una sola descarga. Pide uno nuevo.", "fr": "Il est valable un jour et pour un seul téléchargement. Demandes-en un nouveau."},
	"zert.titel":                   {"en": "Set up the photos on this device", "es": "Preparar las fotos en este dispositivo", "fr": "Installer les photos sur cet appareil"},
	"zert.wozu":                    {"en": "With this file “%s” opens the photos from anywhere. You were given its password separately.", "es": "Con este archivo, «%s» abre las fotos desde cualquier lugar. La contraseña te la dieron aparte.", "fr": "Avec ce fichier, « %s » ouvre les photos de partout. Son mot de passe t'a été donné à part."},
	"zert.laden":                   {"en": "Download the file", "es": "Descargar el archivo", "fr": "Télécharger le fichier"},
	"zert.einmal":                  {"en": "This works only once. Tap it only on the device that should get the photos.", "es": "Solo funciona una vez. Tócalo cuando estés en el dispositivo que debe recibir las fotos.", "fr": "Cela ne marche qu'une fois. Fais-le seulement sur l'appareil qui doit recevoir les photos."},
	"zert.pc":                      {"en": "On a Windows PC", "es": "En un PC con Windows", "fr": "Sur un PC Windows"},
	"zert.pc.1":                    {"en": "Open the downloaded file with a double click.", "es": "Abre el archivo descargado con doble clic.", "fr": "Ouvre le fichier téléchargé d'un double clic."},
	"zert.pc.2":                    {"en": "Keep “Current User”, click “Next”, enter the password and go on to “Finish”.", "es": "Deja «Usuario actual», haz clic en «Siguiente», escribe la contraseña y sigue hasta «Finalizar».", "fr": "Laisse « Utilisateur actuel », clique sur « Suivant », saisis le mot de passe et continue jusqu'à « Terminer »."},
	"zert.pc.3":                    {"en": "Open the address below in Chrome or Edge, choose the certificate and bookmark the page.", "es": "Abre la dirección de abajo en Chrome o Edge, elige el certificado y guarda la página en favoritos.", "fr": "Ouvre l'adresse ci-dessous dans Chrome ou Edge, choisis le certificat et ajoute la page aux favoris."},
	"zert.handy":                   {"en": "On an Android phone", "es": "En un móvil Android", "fr": "Sur un téléphone Android"},
	"zert.handy.1":                 {"en": "Open the downloaded file, enter the password and choose “VPN and apps”.", "es": "Abre el archivo descargado, escribe la contraseña y elige «VPN y aplicaciones».", "fr": "Ouvre le fichier téléchargé, saisis le mot de passe et choisis « VPN et applications »."},
	"zert.handy.2":                 {"en": "Open Immich, before signing in: “Settings”, “Advanced”, “SSL client certificate”, “Import”.", "es": "Abre Immich, antes de iniciar sesión: ajustes, avanzado, certificado de cliente SSL, importar.", "fr": "Ouvre Immich, avant de te connecter : réglages, avancé, certificat client SSL, importer."},
	"zert.handy.3":                 {"en": "Enter the address below in Immich as the server and sign in.", "es": "Escribe en Immich la dirección de abajo como servidor e inicia sesión.", "fr": "Saisis dans Immich l'adresse ci-dessous comme serveur et connecte-toi."},
	"zert.adresse":                 {"en": "The address of the photos", "es": "La dirección de las fotos", "fr": "L'adresse des photos"},
	"leser.nein":                   {"en": "Homes is not made for it yet. Each model is adapted once and tried on a real device.", "es": "Homes aún no existe para él. Cada modelo se adapta una vez y se prueba en un aparato real.", "fr": "Homes n'existe pas encore pour lui. Chaque modèle est adapté une fois et essayé sur un vrai appareil."},
	"leser.geht":                   {"en": "Works", "es": "Funciona", "fr": "Marche"},
	"leser.noch":                   {"en": "Not yet", "es": "Todavía no", "fr": "Pas encore"},
	"leser.touch":                  {"en": "The serial number starts with N905, without a C after it. It is on the back or under Settings, Device information.", "es": "El número de serie empieza por N905, sin una C detrás. Está en la parte trasera o en Ajustes, Información del dispositivo.", "fr": "Le numéro de série commence par N905, sans C derrière. Il est au dos ou dans Paramètres, Informations sur l'appareil."},
	"leser.touch-c":                {"en": "The serial number starts with N905C.", "es": "El número de serie empieza por N905C.", "fr": "Le numéro de série commence par N905C."},
	"leser.kobo":                   {"en": "Another Kobo", "es": "Otro Kobo", "fr": "Un autre Kobo"},
	"leser.anderer":                {"en": "Another e-reader", "es": "Otro lector electrónico", "fr": "Une autre liseuse"},
	"kobo.titel":                   {"en": "Set up a Kobo", "es": "Configurar un Kobo", "fr": "Configurer une Kobo"},
	"kobo.wozu":                    {"en": "An old Kobo becomes a display for a room or a player for a child. Your books stay on it, and you can always go back to the normal Kobo.", "es": "Un Kobo viejo se convierte en pantalla para una habitación o en reproductor para un niño. Tus libros se quedan y siempre puedes volver al Kobo normal.", "fr": "Une vieille Kobo devient l'écran d'une pièce ou le lecteur d'un enfant. Tes livres restent dessus et tu peux toujours revenir à la Kobo normale."},
	"kobo.welcher":                 {"en": "Which one is it?", "es": "¿Cuál es?", "fr": "Laquelle est-ce ?"},
	"kobo.wlan":                    {"en": "Your Wi-Fi", "es": "Tu wifi", "fr": "Ton Wi-Fi"},
	"kobo.wlan.was":                {"en": "Name and password go only to the Kobo, not to Homes. It can only use 2.4 GHz Wi-Fi. If it was with Homes before, leave both empty.", "es": "El nombre y la contraseña van solo al Kobo, no a Homes. Solo admite wifi de 2,4 GHz. Si ya estuvo en Homes, deja ambos vacíos.", "fr": "Le nom et le mot de passe ne vont que sur la Kobo, pas à Homes. Elle ne connaît que le Wi-Fi 2,4 GHz. Si elle était déjà chez Homes, laisse les deux vides."},
	"kobo.wlan.name":               {"en": "Name of the Wi-Fi", "es": "Nombre de la wifi", "fr": "Nom du Wi-Fi"},
	"kobo.wlan.wort":               {"en": "Wi-Fi password", "es": "Contraseña de la wifi", "fr": "Mot de passe du Wi-Fi"},
	"kobo.kopieren":                {"en": "Copy to the Kobo", "es": "Copiar al Kobo", "fr": "Copier sur la Kobo"},
	"kobo.kopieren.was":            {"en": "Plug the Kobo into this computer and tap “Connect” on the Kobo. Then choose its drive here, it is called KOBOeReader.", "es": "Conecta el Kobo a este ordenador con el cable y toca «Conectar» en el Kobo. Después elige aquí su unidad, se llama KOBOeReader.", "fr": "Branche la Kobo à cet ordinateur et touche « Connecter » sur la Kobo. Choisis ensuite ici son lecteur, il s'appelle KOBOeReader."},
	"kobo.waehlen":                 {"en": "Choose the Kobo", "es": "Elegir el Kobo", "fr": "Choisir la Kobo"},
	"kobo.hand":                    {"en": "Copy by hand instead", "es": "Copiar a mano", "fr": "Copier à la main"},
	"kobo.hand.programm":           {"en": "Download KoboRoot.tgz", "es": "Descargar KoboRoot.tgz", "fr": "Télécharger KoboRoot.tgz"},
	"kobo.hand.programm.wohin":     {"en": "and put it into the folder .kobo on the Kobo. It is hidden: in Windows Explorer choose View, Show, Hidden items. Do not unpack it.", "es": "y ponerlo en la carpeta .kobo del Kobo. Está oculta: en el Explorador de Windows elige Ver, Mostrar, Elementos ocultos. No lo descomprimas.", "fr": "et le mettre dans le dossier .kobo de la Kobo. Il est caché : dans l'Explorateur Windows, choisis Affichage, Afficher, Éléments masqués. Ne le décompresse pas."},
	"kobo.hand.wlan":               {"en": "Download wlan.txt", "es": "Descargar wlan.txt", "fr": "Télécharger wlan.txt"},
	"kobo.hand.wlan.wohin":         {"en": "and put it at the very top of the Kobo's drive, not into a folder. It holds your Wi-Fi from above.", "es": "y ponerlo arriba del todo en el Kobo, no en una carpeta. Contiene tu wifi de arriba.", "fr": "et le mettre tout en haut de la Kobo, pas dans un dossier. Il contient ton Wi-Fi ci-dessus."},
	"kobo.fertig":                  {"en": "Unplug and type the number", "es": "Desconectar y escribir el número", "fr": "Débrancher et saisir le nombre"},
	"kobo.fertig.was":              {"en": "Eject the drive on the computer and pull the cable. The Kobo restarts and asks for a number. The Homes app shows it under “Gäste & Displays”, plus, “Ein alter E-Reader”.", "es": "Expulsa la unidad en el ordenador y quita el cable. El Kobo se reinicia y pide un número. La aplicación Homes lo muestra en «Gäste & Displays», más, «Ein alter E-Reader».", "fr": "Éjecte le lecteur sur l'ordinateur et retire le câble. La Kobo redémarre et demande un nombre. L'application Homes l'affiche sous « Gäste & Displays », plus, « Ein alter E-Reader »."},
	"kobo.sagt.kann-nicht":         {"en": "This browser cannot write to the Kobo itself. Chrome or Edge can; otherwise do this:", "es": "Este navegador no puede escribir en el Kobo. Chrome o Edge sí; si no, haz esto:", "fr": "Ce navigateur ne peut pas écrire sur la Kobo. Chrome ou Edge le peuvent ; sinon :"},
	"kobo.sagt.moment":             {"en": "Copying … Leave the cable in.", "es": "Copiando … No quites el cable.", "fr": "Copie en cours … Laisse le câble branché."},
	"kobo.sagt.kein-kobo":          {"en": "This is not a Kobo. Choose the drive KOBOeReader itself, not a folder in it. Nothing was changed.", "es": "Esto no es un Kobo. Elige la unidad KOBOeReader, no una carpeta dentro. No se ha cambiado nada.", "fr": "Ce n'est pas une Kobo. Choisis le lecteur KOBOeReader lui-même, pas un dossier dedans. Rien n'a été modifié."},
	"kobo.sagt.falscher":           {"en": "This is another Kobo model. Homes is not made for it yet. Nothing was changed.", "es": "Es otro modelo de Kobo. Homes aún no existe para él. No se ha cambiado nada.", "fr": "C'est un autre modèle de Kobo. Homes n'existe pas encore pour lui. Rien n'a été modifié."},
	"kobo.sagt.ging-nicht":         {"en": "Copying did not work. Check the cable and try again, or copy by hand:", "es": "No se ha podido copiar. Revisa el cable e inténtalo otra vez, o copia a mano:", "fr": "La copie n'a pas marché. Vérifie le câble et réessaie, ou copie à la main :"},
	"kobo.sagt.da":                 {"en": "Everything is on the Kobo. Go on with step 4.", "es": "Todo está en el Kobo. Sigue con el paso 4.", "fr": "Tout est sur la Kobo. Continue avec l'étape 4."},
	"kobo.sagt.alt":                {"en": "It runs Kobo's software {x}; Homes was tried with 4.38. If it does not work, install Kobo's update first.", "es": "Tiene el software {x} de Kobo; Homes se probó con 4.38. Si no funciona, instala antes la actualización de Kobo.", "fr": "Elle a le logiciel Kobo {x} ; Homes a été essayé avec 4.38. Si cela ne marche pas, installe d'abord la mise à jour de Kobo."},
	"kobo.sagt.netz-kurz":          {"en": "Enter your Wi-Fi's name and password above. The password has at least 8 characters.", "es": "Escribe arriba el nombre y la contraseña de tu wifi. La contraseña tiene al menos 8 caracteres.", "fr": "Saisis plus haut le nom et le mot de passe de ton Wi-Fi. Le mot de passe a au moins 8 caractères."},
	"anzeige.holen":                {"en": "A display for your home", "es": "Una pantalla para vuestra casa", "fr": "Un écran pour votre maison"},
	"anzeige.holen.wozu":           {"en": "This tablet will then always show the clock, appointments, shopping list and timers. First download the Homes app and install it.", "es": "Esta tableta mostrará siempre la hora, las citas, la lista de la compra y los temporizadores. Primero descarga la aplicación Homes e instálala.", "fr": "Cette tablette affichera toujours l'heure, les rendez-vous, la liste de courses et les minuteurs. Télécharge d'abord l'application Homes et installe-la."},
	"anzeige.holen.dann":           {"en": "Then open Homes, tap “Code scannen” and scan the same code again.", "es": "Después abre Homes, toca «Code scannen» y escanea el mismo código otra vez.", "fr": "Ouvre ensuite Homes, touche « Code scannen » et scanne le même code une nouvelle fois."},
	"gast.app.laden":               {"en": "Download the app", "es": "Descargar la aplicación", "fr": "Télécharger l'application"},
	"gaeste.qr":                    {"en": "QR code of the link", "es": "Código QR del enlace", "fr": "Code QR du lien"},
	"gaeste.seit":                  {"en": "signed in on %s", "es": "registrado el %s", "fr": "connecté le %s"},
	"gaeste.hinaus":                {"en": "Remove", "es": "Expulsar", "fr": "Exclure"},
	"gaeste.hinaus.frage":          {"en": "Remove %s? This takes effect at once. They get back in only with your yes.", "es": "¿Expulsar a %s? Vale al instante. Solo volverá a entrar con vuestro sí.", "fr": "Exclure %s ? C'est immédiat. Le retour n'est possible qu'avec votre oui."},
	"gaeste.raus":                  {"en": "%s is out.", "es": "%s está fuera.", "fr": "%s est dehors."},
	"gaeste.raus-am":               {"en": "removed on %s", "es": "expulsado el %s", "fr": "exclu le %s"},
	"gaeste.neuer":                 {"en": "New QR code", "es": "Nuevo código QR", "fr": "Nouveau code QR"},
	"gaeste.neuer.frage":           {"en": "Make a new QR code? Nobody can sign in with the old link then; those already signed in stay.", "es": "¿Hacer un código QR nuevo? Con el enlace anterior ya no podrá entrar nadie; quien ya entró se queda.", "fr": "Créer un nouveau code QR ? Plus personne ne pourra entrer avec l'ancien lien ; ceux déjà connectés restent."},
	"gaeste.neuer.fertig":          {"en": "The new QR code is ready.", "es": "El nuevo código QR está listo.", "fr": "Le nouveau code QR est prêt."},
	"gaeste.titel":                 {"en": "Guests", "es": "Invitados", "fr": "Invités"},
	"gaeste.wozu":                  {"en": "With a link, guests switch lights, sockets, blinds and music, only on the house's Wi-Fi. They cannot set up or open anything: no doors, no cameras, no automations.", "es": "Con un enlace, los invitados encienden luces, enchufes, persianas y música, solo en el wifi de la casa. No pueden ajustar ni abrir nada: ni puertas, ni cámaras, ni automatizaciones.", "fr": "Avec un lien, les invités allument lumières, prises, volets et musique, uniquement sur le Wi-Fi de la maison. Ils ne peuvent rien régler ni ouvrir : ni portes, ni caméras, ni automatisations."},
	"gaeste.neu":                   {"en": "Invite a guest", "es": "Invitar a alguien", "fr": "Inviter quelqu'un"},
	"gaeste.name":                  {"en": "For whom? (optional)", "es": "¿Para quién? (opcional)", "fr": "Pour qui ? (facultatif)"},
	"gaeste.name.bsp":              {"en": "for example Grandma", "es": "por ejemplo, la abuela", "fr": "par exemple Mamie"},
	"gaeste.was":                   {"en": "What may the guest switch?", "es": "¿Qué puede encender el invitado?", "fr": "Qu'est-ce que l'invité peut allumer ?"},
	"gaeste.raum":                  {"en": "Everything in %s, including what is added later", "es": "Todo en %s, también lo que se añada después", "fr": "Tout dans %s, y compris ce qui sera ajouté plus tard"},
	"gaeste.wie-lange":             {"en": "For how long?", "es": "¿Durante cuánto tiempo?", "fr": "Pour combien de temps ?"},
	"gaeste.bis":                   {"en": "Until, inclusive", "es": "Hasta el, incluido", "fr": "Jusqu'au, inclus"},
	"gaeste.immer":                 {"en": "Until I end it", "es": "Hasta que la termine", "fr": "Jusqu'à ce que j'y mette fin"},
	"gaeste.anlegen":               {"en": "Create invitation", "es": "Crear invitación", "fr": "Créer l'invitation"},
	"gaeste.legt-an":               {"en": "Creating …", "es": "Creando …", "fr": "Création …"},
	"gaeste.fertig":                {"en": "The invitation for %s is ready.", "es": "La invitación para %s está lista.", "fr": "L'invitation pour %s est prête."},
	"gaeste.fertig.ohne":           {"en": "The invitation is ready.", "es": "La invitación está lista.", "fr": "L'invitation est prête."},
	"gaeste.einmal":                {"en": "Let them scan the QR code, send the link or write it on an NFC tag. Homes shows it only now; later you make a new one at the invitation. It only works on the house's Wi-Fi.", "es": "Deja que escaneen el código QR, envía el enlace o escríbelo en una etiqueta NFC. Homes solo lo muestra ahora; más tarde haces uno nuevo en la invitación. Solo funciona en el wifi de la casa.", "fr": "Fais scanner le code QR, envoie le lien ou écris-le sur une étiquette NFC. Homes ne le montre que maintenant ; plus tard, tu en crées un nouveau dans l'invitation. Il ne fonctionne que sur le Wi-Fi de la maison."},
	"gaeste.kopieren":              {"en": "Copy", "es": "Copiar", "fr": "Copier"},
	"gaeste.teilen":                {"en": "Share", "es": "Compartir", "fr": "Partager"},
	"gaeste.nfc":                   {"en": "Write to NFC tag", "es": "Escribir en etiqueta NFC", "fr": "Écrire sur une étiquette NFC"},
	"gaeste.nfc.nur":               {"en": "Writing NFC tags works with Chrome on Android.", "es": "Escribir etiquetas NFC funciona con Chrome en Android.", "fr": "Écrire des étiquettes NFC fonctionne avec Chrome sur Android."},
	"gaeste.nfc.halten":            {"en": "Hold the tag to the back of the phone …", "es": "Acerca la etiqueta a la parte trasera del móvil …", "fr": "Tiens l'étiquette contre le dos du téléphone …"},
	"gaeste.nfc.fertig":            {"en": "Done: guests hold their phone to the tag.", "es": "Listo: los invitados acercan su móvil a la etiqueta.", "fr": "C'est fait : les invités approchent leur téléphone de l'étiquette."},
	"gaeste.nfc.fehler":            {"en": "The tag was not written: it was not held long enough, is locked or too small. Hold it still once more, or use another one.", "es": "La etiqueta no se escribió: no se sostuvo el tiempo suficiente, está bloqueada o es demasiado pequeña. Sostenla quieta otra vez o usa otra.", "fr": "L'étiquette n'a pas été écrite : elle n'a pas été tenue assez longtemps, elle est verrouillée ou trop petite. Tiens-la immobile encore une fois, ou prends-en une autre."},
	"gaeste.nfc.verboten":          {"en": "The phone does not allow NFC here. Turn NFC on and allow it for this page, then try again.", "es": "El móvil no permite NFC aquí. Activa NFC y permítelo para esta página, luego inténtalo de nuevo.", "fr": "Le téléphone n'autorise pas le NFC ici. Active le NFC et autorise-le pour cette page, puis réessaie."},
	"gaeste.nfc.zeit":              {"en": "No tag found. Tap again and hold it still against the back.", "es": "No se encontró ninguna etiqueta. Pulsa de nuevo y mantenla quieta en la parte trasera.", "fr": "Aucune étiquette trouvée. Appuie de nouveau et tiens-la immobile contre le dos."},
	"gaeste.liste":                 {"en": "Invitations", "es": "Invitaciones", "fr": "Invitations"},
	"gaeste.keine":                 {"en": "No invitations yet.", "es": "Todavía no hay invitaciones.", "fr": "Pas encore d'invitations."},
	"gaeste.vorbei":                {"en": "Over", "es": "Terminadas", "fr": "Terminées"},
	"gaeste.liste-weg":             {"en": "Homes cannot read the invitations right now. Try again in a minute.", "es": "Homes no puede leer las invitaciones ahora mismo. Inténtalo de nuevo en un minuto.", "fr": "Homes ne peut pas lire les invitations pour le moment. Réessaie dans une minute."},
	"gaeste.ohne-name":             {"en": "Guest without a name", "es": "Invitado sin nombre", "fr": "Invité sans nom"},
	"gaeste.gilt-bis":              {"en": "valid until %s, inclusive", "es": "vale hasta el %s incluido", "fr": "valable jusqu'au %s inclus"},
	"gaeste.gilt-immer":            {"en": "valid until you end it", "es": "vale hasta que la termines", "fr": "valable jusqu'à ce que tu y mettes fin"},
	"gaeste.beendet-am":            {"en": "ended on %s", "es": "terminada el %s", "fr": "terminée le %s"},
	"gaeste.abgelaufen-am":         {"en": "expired on %s", "es": "caducada el %s", "fr": "expirée le %s"},
	"gaeste.raum.1":                {"en": "room", "es": "habitación", "fr": "pièce"},
	"gaeste.raum.n":                {"en": "rooms", "es": "habitaciones", "fr": "pièces"},
	"gaeste.geraet.1":              {"en": "device", "es": "aparato", "fr": "appareil"},
	"gaeste.geraet.n":              {"en": "devices", "es": "aparatos", "fr": "appareils"},
	"gaeste.mal":                   {"en": "switched %d×, last %s", "es": "%d× encendido, la última vez %s", "fr": "%d× allumé, la dernière fois %s"},
	"gaeste.dabei.1":               {"en": "is in", "es": "ya está dentro", "fr": "est là"},
	"gaeste.dabei.n":               {"en": "%d are in", "es": "%d están dentro", "fr": "%d sont là"},
	"gaeste.niemand":               {"en": "not signed in yet", "es": "todavía sin entrar", "fr": "pas encore inscrit"},
	"gaeste.frist.immer":           {"en": "until you end it", "es": "hasta que lo termines", "fr": "jusqu'à ce que tu y mettes fin"},
	"gaeste.frist.heute":           {"en": "today only", "es": "solo hoy", "fr": "aujourd'hui seulement"},
	"gaeste.frist.bis":             {"en": "until %s", "es": "hasta %s", "fr": "jusqu'au %s"},
	"gaeste.bis-am":                {"en": "Over since %s", "es": "Terminado desde %s", "fr": "Terminé depuis %s"},
	"gaeste.person.seit":           {"en": "Since %s, %s", "es": "Desde %s, %s", "fr": "Depuis %s, %s"},
	"gaeste.person.wartet":         {"en": "Wants in, since %s", "es": "Quiere entrar, desde las %s", "fr": "Veut entrer, depuis %s"},
	"kind.nicht-dein":              {"en": "This is not part of your access. Ask a grown-up if you need it.", "es": "Esto no forma parte de tu acceso. Pregunta a un adulto si lo necesitas.", "fr": "Ça ne fait pas partie de ton accès. Demande à un adulte si tu en as besoin."},
	"kind.unlesbar":                {"en": "Homes does not know right now what you may do here. Please tell an admin.", "es": "Homes no sabe ahora qué puedes hacer aquí. Avisa a un administrador.", "fr": "Homes ne sait pas pour l'instant ce que tu peux faire ici. Préviens un admin."},
	"kind.nicht-gespeichert":       {"en": "That could not be saved. Nothing has changed, try again in a moment.", "es": "No se pudo guardar. No ha cambiado nada, inténtalo de nuevo.", "fr": "Impossible d'enregistrer. Rien n'a changé, réessaie dans un instant."},
	"kind.admin":                   {"en": "An admin may always do everything. Only someone who is no admin can be a child.", "es": "Un administrador siempre puede todo. Solo quien no lo es puede ser un niño.", "fr": "Un admin peut toujours tout faire. Seul quelqu'un qui ne l'est pas peut être un enfant."},
	"mitbewohner.kind":             {"en": "Child", "es": "Niño", "fr": "Enfant"},
	"mitbewohner.nur-admins":       {"en": "Only the box's admins manage who lives here.", "es": "Solo los administradores gestionan quién vive aquí.", "fr": "Seuls les admins gèrent qui habite ici."},
	"mitbewohner.nein":             {"en": "That does not work here.", "es": "Eso no funciona aquí.", "fr": "Ça ne marche pas ici."},
	"mitbewohner.stumm":            {"en": "The box does not know right now who lives here. Look again in a few minutes.", "es": "La caja no sabe ahora quién vive aquí. Mira de nuevo en unos minutos.", "fr": "La box ne sait pas qui habite ici pour l'instant. Regarde à nouveau dans quelques minutes."},
	"mitbewohner.laib-stumm":       {"en": "The box does not answer right now. Nothing has changed, try again in a moment.", "es": "La caja no responde ahora. No ha cambiado nada, inténtalo de nuevo enseguida.", "fr": "La box ne répond pas pour l'instant. Rien n'a changé, réessaie dans un instant."},
	"mitbewohner.laib-alt":         {"en": "Ending an access works after the box's next update.", "es": "Se podrá terminar un acceso tras la próxima actualización de la caja.", "fr": "Mettre fin à un accès sera possible après la prochaine mise à jour de la box."},
	"mitbewohner.selbst":           {"en": "This is you. Only another admin can end your access.", "es": "Eres tú. Solo otro administrador puede terminar tu acceso.", "fr": "C'est toi. Seul un autre admin peut mettre fin à ton accès."},
	"mitbewohner.letzter":          {"en": "The only admin stays, or nobody could manage the box.", "es": "El único administrador se queda, si no nadie podría gestionar la caja.", "fr": "Le seul admin reste, sinon personne ne pourrait gérer la box."},
	"mitbewohner.admin":            {"en": "Admin", "es": "Administrador", "fr": "Admin"},
	"mitbewohner.familie":          {"en": "Family", "es": "Familia", "fr": "Famille"},
	"mitbewohner.handy":            {"en": "Phone", "es": "Móvil", "fr": "Téléphone"},
	"mitbewohner.handy.zuletzt":    {"en": "Last used: %s", "es": "Usado por última vez: %s", "fr": "Dernière utilisation : %s"},
	"mitbewohner.handy.nie":        {"en": "Not used yet", "es": "Todavía sin usar", "fr": "Pas encore utilisé"},
	"mitbewohner.laufwerk":         {"en": "Network drive", "es": "Unidad de red", "fr": "Lecteur réseau"},
	"mitbewohner.laufwerk.da":      {"en": "Set up", "es": "Configurada", "fr": "Configuré"},
	"mitbewohner.beenden":          {"en": "End access", "es": "Terminar el acceso", "fr": "Mettre fin à l'accès"},
	"mitbewohner.frage":            {"en": "End %s's access?", "es": "¿Terminar el acceso de %s?", "fr": "Mettre fin à l'accès de %s ?"},
	"mitbewohner.weg.handys":       {"en": "Phones and browsers are signed out", "es": "Se cierra la sesión en móviles y navegadores", "fr": "Téléphones et navigateurs sont déconnectés"},
	"mitbewohner.weg.laufwerk":     {"en": "The network drive is locked", "es": "La unidad de red queda bloqueada", "fr": "Le lecteur réseau est bloqué"},
	"mitbewohner.weg.neu":          {"en": "Signing in again no longer works", "es": "Ya no se puede volver a entrar", "fr": "Impossible de se reconnecter"},
	"mitbewohner.da.dateien":       {"en": "Files stay on the box", "es": "Los archivos se quedan en la caja", "fr": "Les fichiers restent sur la box"},
	"mitbewohner.da.fotos":         {"en": "Photos stay", "es": "Las fotos se quedan", "fr": "Les photos restent"},
	"mitbewohner.da.kalender":      {"en": "The calendar stays", "es": "El calendario se queda", "fr": "Le calendrier reste"},
	"mitbewohner.dazu":             {"en": "The password vault has its own password and stays open.", "es": "La caja fuerte de contraseñas tiene su propia contraseña y sigue abierta.", "fr": "Le coffre à mots de passe a son propre mot de passe et reste ouvert."},
	"mitbewohner.wartet":           {"en": "Waits for your approval in the inbox. Nothing changes until then.", "es": "Espera tu aprobación en la bandeja. Hasta entonces no cambia nada.", "fr": "Attend ton accord dans la boîte de réception. D'ici là, rien ne change."},
	"gaeste.ja":                    {"en": "Yes", "es": "Sí", "fr": "Oui"},
	"gaeste.nein":                  {"en": "No", "es": "No", "fr": "Non"},
	"antwort.app":                  {"en": "%s has answered. What should be taken?", "es": "%s ha respondido. ¿Qué quieres aceptar?", "fr": "%s a répondu. Que veux-tu reprendre ?"},
	"antwort.uebernehmen":          {"en": "Take", "es": "Aceptar", "fr": "Reprendre"},
	"gaeste.nie":                   {"en": "not used yet", "es": "todavía sin usar", "fr": "pas encore utilisée"},
	"gaeste.beenden":               {"en": "End", "es": "Terminar", "fr": "Terminer"},
	"gaeste.beendet-gerade":        {"en": "Ending …", "es": "Terminando …", "fr": "Fin …"},
	"gaeste.beenden.frage":         {"en": "End the invitation for %s? The link stops working at once.", "es": "¿Terminar la invitación para %s? El enlace dejará de funcionar al instante.", "fr": "Mettre fin à l'invitation pour %s ? Le lien ne fonctionnera plus immédiatement."},
	"gaeste.beendet":               {"en": "The invitation for %s has ended. The link no longer works.", "es": "La invitación para %s ha terminado. El enlace ya no funciona.", "fr": "L'invitation pour %s est terminée. Le lien ne fonctionne plus."},
	"gaeste.fehler.leer":           {"en": "Choose at least one room or device.", "es": "Elige al menos una habitación o un aparato.", "fr": "Choisis au moins une pièce ou un appareil."},
	"gaeste.fehler.datum":          {"en": "Choose a date from today on.", "es": "Elige una fecha a partir de hoy.", "fr": "Choisis une date à partir d'aujourd'hui."},
	"gaeste.fehler.name":           {"en": "The name may have at most 40 characters.", "es": "El nombre puede tener como máximo 40 caracteres.", "fr": "Le nom peut avoir au plus 40 caractères."},
	"gaeste.fehler.viele":          {"en": "30 invitations are already open. End one of them first.", "es": "Ya hay 30 invitaciones abiertas. Termina primero una de ellas.", "fr": "30 invitations sont déjà ouvertes. Termines-en d'abord une."},
	"gaeste.fehler.fremd":          {"en": "This invitation no longer exists. Reload the page.", "es": "Esta invitación ya no existe. Recarga la página.", "fr": "Cette invitation n'existe plus. Recharge la page."},
	"gaeste.fehler.speichern":      {"en": "Homes could not save the invitation. Try again; if it stays so, the reason is in Homes' log.", "es": "Homes no pudo guardar la invitación. Vuelve a intentarlo; si sigue igual, el motivo está en el registro de Homes.", "fr": "Homes n'a pas pu enregistrer l'invitation. Réessaie ; si cela persiste, la raison est dans le journal de Homes."},
	"gaeste.ha-weg":                {"en": "Home Assistant is not answering right now, so the list of devices is missing. Try again in a minute.", "es": "Home Assistant no responde ahora mismo, por eso falta la lista de aparatos. Vuelve a intentarlo en un minuto.", "fr": "Home Assistant ne répond pas pour le moment, la liste des appareils manque donc. Réessaie dans une minute."},
	"gaeste.nichts":                {"en": "Home Assistant knows no light, socket, blind or music a guest could switch.", "es": "Home Assistant no conoce ninguna luz, enchufe, persiana ni música que un invitado pueda encender.", "fr": "Home Assistant ne connaît aucune lumière, prise, volet ou musique qu'un invité pourrait allumer."},
	"gaeste.zeile":                 {"en": "Lights for guests, with a link", "es": "Luz para invitados, con un enlace", "fr": "De la lumière pour les invités, avec un lien"},
	"scan.wie":                     {"en": "What is in the feeder?", "es": "¿Qué hay en el alimentador?", "fr": "Qu'y a-t-il dans le chargeur ?"},
	"scan.wie.mehrere":             {"en": "Several documents", "es": "Varios documentos", "fr": "Plusieurs documents"},
	"scan.wie.eins":                {"en": "All one document", "es": "Todo un documento", "fr": "Tout en un document"},
	"scan.titel":                   {"en": "Title, if you like", "es": "Título, si quieres", "fr": "Titre, si tu veux"},
	"gaeste.offen.1":               {"en": "invitation open", "es": "invitación abierta", "fr": "invitation ouverte"},
	"gaeste.offen.n":               {"en": "invitations open", "es": "invitaciones abiertas", "fr": "invitations ouvertes"},

	"netzlaufwerk.was":              {"en": "With the network drive you open your files and the household's right on your computer or phone. You sign in with your name and a password of your own, which you set here.", "es": "Con la unidad de red abres tus archivos y los de la casa directamente en el ordenador o el móvil. Entras con tu nombre y una contraseña propia, que eliges aquí.", "fr": "Avec le lecteur réseau, tu ouvres tes fichiers et ceux de la maison directement sur l'ordinateur ou le téléphone. Tu te connectes avec ton nom et un mot de passe à toi, que tu choisis ici."},
	"netzlaufwerk.keins":            {"en": "No password yet – until you set one, you cannot open the network drive.", "es": "Aún no hay contraseña: hasta que elijas una, no puedes abrir la unidad de red.", "fr": "Pas encore de mot de passe : tant que tu n'en choisis pas, tu ne peux pas ouvrir le lecteur réseau."},
	"netzlaufwerk.regel":            {"en": "At least 8 characters. It may be the same as your family account's password if you like – then you only remember one. Devices already connected ask for the new one.", "es": "Al menos 8 caracteres. Puede ser la misma que la de tu cuenta familiar, si quieres: así solo recuerdas una. Los dispositivos ya conectados piden la nueva.", "fr": "Au moins 8 caractères. Il peut être le même que celui de ton compte familial, si tu veux : tu n'en retiens qu'un. Les appareils déjà connectés demandent le nouveau."},
	"netzlaufwerk.nicht-frei":       {"en": "Your account may not use the network drive: it is for the family and the admins. A new account is added after a few minutes.", "es": "Tu cuenta no puede usar la unidad de red: es para la familia y los administradores. Una cuenta nueva se añade en unos minutos.", "fr": "Ton compte n'a pas accès au lecteur réseau : il est réservé à la famille et aux admins. Un nouveau compte est ajouté après quelques minutes."},
	"netzlaufwerk.gibts-nicht":      {"en": "This box has no network drive.", "es": "Esta box no tiene unidad de red.", "fr": "Cette box n'a pas de lecteur réseau."},
	"netzlaufwerk.ungleich":         {"en": "The two passwords are not the same. Please try again.", "es": "Las dos contraseñas no son iguales. Inténtalo otra vez.", "fr": "Les deux mots de passe sont différents. Réessaie."},
	"netzlaufwerk.laenge":           {"en": "The password needs 8 to 128 characters, on one line.", "es": "La contraseña necesita de 8 a 128 caracteres, en una línea.", "fr": "Le mot de passe doit avoir de 8 à 128 caractères, sur une ligne."},
	"netzlaufwerk.weg":              {"en": "The network drive is not answering right now. Try again later.", "es": "La unidad de red no responde ahora. Inténtalo más tarde.", "fr": "Le lecteur réseau ne répond pas pour le moment. Réessaie plus tard."},
	"netzlaufwerk.unbestaetigt":     {"en": "Handed over, but the network drive has not confirmed it. Look again in a moment.", "es": "Entregada, pero la unidad de red no la ha confirmado. Vuelve a mirar en un momento.", "fr": "Transmis, mais le lecteur réseau ne l'a pas confirmé. Regarde à nouveau dans un instant."},
	"netzlaufwerk.nur-admin":        {"en": "Only an admin can change another person's password.", "es": "Solo un administrador puede cambiar la contraseña de otra persona.", "fr": "Seul un admin peut changer le mot de passe d'une autre personne."},
	"netzlaufwerk.sag-es":           {"en": "Tell the person the new password; they can change it here afterwards.", "es": "Dile a la persona la contraseña nueva; después puede cambiarla aquí.", "fr": "Donne le nouveau mot de passe à la personne ; elle pourra ensuite le changer ici."},
	"netzlaufwerk.gespeichert":      {"en": "Saved. The new password works from now on.", "es": "Guardada. La nueva contraseña vale desde ahora.", "fr": "Enregistré. Le nouveau mot de passe est valable dès maintenant."},
	"netzlaufwerk.gespeichert-fuer": {"en": "Saved for %s.", "es": "Guardada para %s.", "fr": "Enregistré pour %s."},
	"netzlaufwerk.entfernt":         {"en": "The password of %s is removed; the person sets a new one here.", "es": "La contraseña de %s se ha quitado; la persona elige aquí una nueva.", "fr": "Le mot de passe de %s est supprimé ; la personne en choisit un nouveau ici."},
	"netzlaufwerk.verbinden":        {"en": "How to connect", "es": "Cómo conectarte", "fr": "Comment te connecter"},
	"netzlaufwerk.name":             {"en": "User name", "es": "Nombre de usuario", "fr": "Nom d'utilisateur"},
	"netzlaufwerk.windows":          {"en": "Explorer, in the address bar at the top:", "es": "Explorador, arriba en la barra de direcciones:", "fr": "Explorateur, en haut dans la barre d'adresse :"},
	"netzlaufwerk.mac":              {"en": "Finder → Go → Connect to Server:", "es": "Finder → Ir → Conectarse al servidor:", "fr": "Finder → Aller → Se connecter au serveur :"},
	"netzlaufwerk.handy":            {"en": "Phone", "es": "Móvil", "fr": "Téléphone"},
	"netzlaufwerk.handy-wie":        {"en": "In a file app that opens network drives (SMB 3), as the server:", "es": "En una app de archivos que abra unidades de red (SMB 3), como servidor:", "fr": "Dans une app de fichiers qui ouvre les lecteurs réseau (SMB 3), comme serveur :"},
	"netzlaufwerk.nur-hier":         {"en": "This only works at home on the Wi-Fi or with the VPN on.", "es": "Solo funciona en casa con el wifi o con la VPN activada.", "fr": "Cela ne marche qu'à la maison en Wi-Fi ou avec le VPN activé."},
	"netzlaufwerk.dort":             {"en": "What you find there", "es": "Qué encuentras allí", "fr": "Ce que tu y trouves"},
	"netzlaufwerk.meine":            {"en": "Only for you. Nobody else can open it on the network drive, not even an admin. Next to it, if you have them, are „Meine Fotos“ (your photos) and „Mein bisheriger Ordner“ (your folder until now), also only for you.", "es": "Solo para ti. Nadie más puede abrirlo en la unidad de red, tampoco un administrador. Al lado, si los tienes, están „Meine Fotos“ (tus fotos) y „Mein bisheriger Ordner“ (tu carpeta de antes), también solo para ti.", "fr": "Seulement pour toi. Personne d'autre ne peut l'ouvrir sur le lecteur réseau, pas même un admin. À côté, si tu en as, il y a „Meine Fotos“ (tes photos) et „Mein bisheriger Ordner“ (ton dossier d'avant), eux aussi seulement pour toi."},
	"netzlaufwerk.gemeinsam":        {"en": "For everyone at home. What you put here, everyone can open, change and delete.", "es": "Para todos en casa. Lo que pongas aquí, todos pueden abrirlo, cambiarlo y borrarlo.", "fr": "Pour toute la maison. Ce que tu mets ici, tout le monde peut l'ouvrir, le modifier et le supprimer."},
	"netzlaufwerk.papierkorb":       {"en": "What you delete stays here for 30 days, as long as there is room. What you overwrite does not.", "es": "Lo que borras se queda aquí 30 días, mientras haya sitio. Lo que sobrescribes, no.", "fr": "Ce que tu supprimes reste ici 30 jours, tant qu'il y a de la place. Ce que tu écrases, non."},
	"netzlaufwerk.ehrlich":          {"en": "Whoever runs the box itself can read all files directly on its disk.", "es": "Quien administra la propia box puede leer todos los archivos directamente en su disco.", "fr": "La personne qui gère la box elle-même peut lire tous les fichiers directement sur son disque."},
	"netzlaufwerk.alt":              {"en": "Connected differently before?", "es": "¿Antes te conectabas de otra forma?", "fr": "Connecté autrement avant ?"},
	"netzlaufwerk.alt-wie":          {"en": "With the old access you only see „Gemeinsam“. Disconnect the old connection and connect again with your name. On Windows: right-click the drive → Disconnect, then restart the computer.", "es": "Con el acceso antiguo solo ves „Gemeinsam“. Quita la conexión antigua y conéctate de nuevo con tu nombre. En Windows: clic derecho en la unidad → Desconectar, y reinicia el ordenador.", "fr": "Avec l'ancien accès, tu ne vois que „Gemeinsam“. Coupe l'ancienne connexion et reconnecte-toi avec ton nom. Sous Windows : clic droit sur le lecteur → Déconnecter, puis redémarre l'ordinateur."},
	"netzlaufwerk.seit":             {"en": "Password since %s", "es": "Contraseña desde %s", "fr": "Mot de passe depuis %s"},
	"netzlaufwerk.seit-kurz":        {"en": "since %s", "es": "desde %s", "fr": "depuis %s"},
	"netzlaufwerk.noch-keins":       {"en": "none yet", "es": "aún ninguna", "fr": "pas encore"},
	"netzlaufwerk.festlegen":        {"en": "Set password", "es": "Elegir contraseña", "fr": "Choisir un mot de passe"},
	"netzlaufwerk.aendern":          {"en": "Change password", "es": "Cambiar contraseña", "fr": "Changer le mot de passe"},
	"netzlaufwerk.neues":            {"en": "New password", "es": "Contraseña nueva", "fr": "Nouveau mot de passe"},
	"netzlaufwerk.familie":          {"en": "The family's passwords", "es": "Contraseñas de la familia", "fr": "Mots de passe de la famille"},
	"netzlaufwerk.entfernen":        {"en": "Remove", "es": "Quitar", "fr": "Supprimer"},
	"netzlaufwerk.entfernen-laeuft": {"en": "Removing …", "es": "Quitando …", "fr": "Suppression …"},
	"netzlaufwerk.entfernen-von":    {"en": "Remove the password of %s", "es": "Quitar la contraseña de %s", "fr": "Supprimer le mot de passe de %s"},
	"netzlaufwerk.entfernen-frage":  {"en": "Remove the network drive password of %s? The person can then no longer open the network drive.", "es": "¿Quitar la contraseña de la unidad de red de %s? La persona ya no podrá abrirla.", "fr": "Supprimer le mot de passe du lecteur réseau de %s ? La personne ne pourra plus l'ouvrir."},
	"netzlaufwerk.fuer-jemand":      {"en": "Set a new one for someone", "es": "Poner una nueva para alguien", "fr": "En choisir un nouveau pour quelqu'un"},
	"netzlaufwerk.fuer":             {"en": "For", "es": "Para", "fr": "Pour"},
	"netzlaufwerk.feld":             {"en": "New password for the network drive", "es": "Contraseña nueva para la unidad de red", "fr": "Nouveau mot de passe pour le lecteur réseau"},
	"netzlaufwerk.nochmal":          {"en": "Once more", "es": "Otra vez", "fr": "Encore une fois"},
	"netzlaufwerk.speichern":        {"en": "Save password", "es": "Guardar contraseña", "fr": "Enregistrer le mot de passe"},
	"netzlaufwerk.speichert":        {"en": "Saving …", "es": "Guardando …", "fr": "Enregistre …"},
}
