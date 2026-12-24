package texte

import (
	"strconv"
	"time"
)

// The days and months as the family says them, on the pages and in the app.
var (
	Wochentage = [...]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}
	Monate     = [...]string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"}
)

// VorTagen is how many calendar days t lies before now, in loc: 0 today, 1
// yesterday, -1 tomorrow.
func VorTagen(t, now time.Time, loc *time.Location) int {
	y, m, d := t.In(loc).Date()
	ny, nm, nd := now.In(loc).Date()
	return int(time.Date(ny, nm, nd, 12, 0, 0, 0, time.UTC).Sub(time.Date(y, m, d, 12, 0, 0, 0, time.UTC)).Hours() / 24)
}

// Tag says a day the family way, relative to now: heute, morgen,
// gestern, else "Fr 16.10.".
func Tag(t, now time.Time, loc *time.Location) string {
	switch VorTagen(t, now, loc) {
	case 0:
		return "heute"
	case -1:
		return "morgen"
	case 1:
		return "gestern"
	}
	t = t.In(loc)
	return Wochentage[t.Weekday()][:2] + " " + t.Format("02.01.")
}

// Datum is a day in words: "4. November 2026".
func Datum(t time.Time, loc *time.Location) string {
	t = t.In(loc)
	return strconv.Itoa(t.Day()) + ". " + Monate[t.Month()-1] + " " + strconv.Itoa(t.Year())
}

// Wann is a moment as „heute, 06:30“ or the day's words.
func Wann(t, now time.Time, loc *time.Location) string {
	day := Datum(t, loc)
	if VorTagen(t, now, loc) == 0 {
		day = "heute"
	}
	return day + ", " + t.In(loc).Format("15:04")
}
