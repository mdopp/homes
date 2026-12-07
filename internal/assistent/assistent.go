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

// ZuLange: the assistant worked, but no answer came within the whole wait.
func ZuLange(name string) string {
	return name + " hat zehn Minuten daran gearbeitet und ist nicht fertig geworden. Stell die Frage bitte kürzer oder einfacher noch einmal."
}

// Lang is what a long turn's sheet says, once it runs half a minute:
// whether leaving is fine depends on Homes telling the answer on (nachricht).
func Lang(nachricht bool) string {
	if nachricht {
		return "Das ist eine längere Recherche – du kannst die App verlassen, die Antwort kommt als Nachricht."
	}
	return "Das ist eine längere Recherche – die Antwort erscheint hier, sobald sie da ist."
}

// Nachgereicht is the message with a long turn's answer the person left:
// what they asked, then the answer (or why there is none).
func Nachgereicht(name, frage, antwort string) string {
	if r := []rune(frage); len(r) > 120 {
		frage = string(r[:119]) + "…"
	}
	s := name + " zu deiner Frage „" + frage + "“:\n\n" + antwort
	const rest = " … Den Rest liest du in der Homes-App unter Sprechen."
	if r := []rune(s); len(r) > 1000 { // bote-notify's most
		s = string(r[:1000-len([]rune(rest))]) + rest
	}
	return s
}

// Abgebrochen: a reply that stopped in the middle; what came is shown, and this.
func Abgebrochen(name string) string {
	return name + " ist mit der Antwort nicht fertig geworden; hier bricht sie ab."
}
