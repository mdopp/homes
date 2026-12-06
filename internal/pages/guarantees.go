package pages

import (
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/laib"
)

// adminOnlyService are the services the family does not use itself: one of
// them red is the admins' (Box), not a line on the family's Start (haus#173).
var adminOnlyService = map[string]bool{"llama": true, "werkstatt": true, "usage-metrics": true, "whoami": true, "esphome": true, "beets": true}

// familyLabel is a service in the family's lines: Laib's name for it and
// what it is, „Immich (Fotos)“ (owner 2026-10-27: the same names as Laib's page).
func familyLabel(s laib.Service) string {
	if d := strings.TrimSpace(s.Beschreibung); d != "" && d != s.Titel() {
		return s.Titel() + " (" + d + ")"
	}
	return s.Titel()
}

// when says a time the family way: heute 03:12, gestern 18:40, 09.10. 07:00.
func when(t time.Time) string {
	if t.IsZero() {
		return "unbekannt"
	}
	t = t.Local()
	now := time.Now()
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	switch {
	case !t.Before(today):
		return "heute " + t.Format("15:04")
	case !t.Before(today.Add(-24 * time.Hour)):
		return "gestern " + t.Format("15:04")
	}
	return t.Format("02.01. 15:04")
}

// backupWords says when the last backup was, the way the family says it:
// von heute Nacht, von gestern Abend, von Samstagabend, vom 1. Oktober.
func backupWords(at, now time.Time, loc *time.Location) string {
	at = at.In(loc)
	part := "Abend"
	switch h := at.Hour(); {
	case h < 5, h >= 23:
		part = "Nacht"
	case h < 10:
		part = "Morgen"
	case h < 12:
		part = "Vormittag"
	case h < 14:
		part = "Mittag"
	case h < 18:
		part = "Nachmittag"
	}
	switch d := daysAgo(at, now, loc); {
	case d <= 0:
		return "von heute " + part
	case d == 1:
		return "von gestern " + part
	case d == 2:
		return "von vorgestern " + part
	case d <= 6:
		return "von " + weekdays[at.Weekday()] + strings.ToLower(part)
	}
	return "vom " + strconv.Itoa(at.Day()) + ". " + months[at.Month()-1]
}
