package pages

import (
	"time"
)

// MixPath is „Musik für dich“ (owner 2026-12-25), under Hören: the
// person's mix of the household's own music, in their own Jellyfin account.

const (
	saysMixWas    = "Homes mischt dir jeden Montag 40 Lieder aus eurer Sammlung: von deinen Bands, von ähnlichen und was du oft hörst."
	saysMixWahl   = "Tippe ein paar Bands an. Nach jeder kommen passendere dazu."
	saysMixFremd  = "Für ähnliche Bands fragt die Box bei MusicBrainz und ListenBrainz nach der Band, nie mit deinem Namen."
	saysMixOhne   = "Diese Band haben wir nicht gefunden. Schreib den Namen so, wie er auf dem Album steht."
	saysMixSuche  = "Die Bandsuche im Internet antwortet gerade nicht. Versuch es in einer Minute noch einmal."
	saysMixWunsch = "Der Wunsch ließ sich gerade nicht aufschreiben. Versuch es in ein paar Minuten noch einmal."
	saysMixLeer   = "Jellyfin hat gerade keine Bands gezeigt. Lade die Seite in ein paar Minuten neu."
	saysMixWo     = "Die Playlists liegen in deinem Jellyfin-Konto, nur du siehst sie. Symfonium zeigt sie nach dem nächsten Abgleich, wenn es dort Playlists vom Server übernimmt."
	saysMixAus    = "Dein Mix wird nicht mehr erneuert. Die Playlists bleiben, bis du sie in deiner Musik-App löschst."
	saysMixNichts = "Daraus wird noch kein Mix: Von diesen Bands und den ähnlichen ist zu wenig in eurer Sammlung. Tippe noch ein paar an."
	saysMixKonto  = "Du hast noch kein Konto in Jellyfin. Melde dich dort einmal an, dann geht es hier weiter."
	saysMixDown   = "Jellyfin hat gerade nicht geantwortet. Dein bisheriger Mix ist noch da. Versuch es in ein paar Minuten noch einmal."
	saysMixSpeich = "Dein Mix lässt sich gerade nicht lesen. Versuch es später noch einmal; hilft das nicht, sag dem Admin Bescheid."
	saysMixPerson = "Diese Seite mischt aus dem, was du hörst; dafür musst du angemeldet sein."
	mixWait       = 55 * time.Second // the page's script gives up after 60
)
