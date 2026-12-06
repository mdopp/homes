// Package assistent is the house's assistant as the family addresses it, set
// once for the whole box in Laib: its name (box.yml assistant: → HOMES_ASSISTANT)
// and the phrase every speaker wakes on (wakeword: → HOMES_WAKEWORD). The name
// appears where a sentence says how to address it („Sag Homes: Merk dir …“);
// the pages wear the house's own palette.
package assistent

import (
	"cmp"
	"strings"
)

// Default is the name when Laib sets none, DefaultWake the wake phrase:
// okay_nabu, a Voice PE's own default and Laib's (laib ADR 0030, 2026-12-04).
const Default, DefaultWake = "Homes", "Okay Nabu"

var name, wake = Default, DefaultWake

// Name is the assistant's name.
func Name() string { return name }

// Wake is the phrase every voice satellite listens for, as the family says it.
func Wake() string { return wake }

// Set sets the name and the wake phrase once at start; blank is the default.
func Set(n, w string) {
	name, wake = cmp.Or(strings.TrimSpace(n), Default), cmp.Or(strings.TrimSpace(w), DefaultWake)
}

// What Homes says when the assistant does not answer (the Sprechen field
// and the app's Sprechen tile alike), in the name of the one who is silent.

// Stumm: no answer at all.
func Stumm(name string) string {
	return name + " antwortet gerade nicht. Versuch es gleich noch einmal."
}

// Langsam: no first word within two and a half minutes.
func Langsam(name string) string {
	return name + " hat nach zweieinhalb Minuten noch nicht geantwortet. Vielleicht passiert es trotzdem noch: schau nach, bevor du es noch einmal schickst."
}

// Abgebrochen: a reply that stopped in the middle; what came is shown, and this.
func Abgebrochen(name string) string {
	return name + " ist mit der Antwort nicht fertig geworden; hier bricht sie ab."
}
