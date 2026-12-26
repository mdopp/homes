package main

import (
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/pages"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/podcasts"
	"github.com/mdopp/homes/internal/radio"
)

// demoGastMusik is what a guest may be given to play (ADR 0007): three
// invented stations and two of Anna's playlists.
func demoGastMusik(h *ha.Client, pods *podcasts.Service, dir string) *pages.GastMusik {
	strom := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Header().Set("Content-Type", "audio/mpeg") }))
	ordner := filepath.Join(dir, "radio")
	if err := os.MkdirAll(ordner, 0o700); err != nil {
		log.Fatal(err)
	}
	liste := "#EXTM3U\n"
	for i, n := range []string{"Welle Nord", "Radio Morgenrot", "Kanal Jazz"} {
		liste += "#EXTINF:-1," + n + "\n" + strom.URL + "/" + string(rune('a'+i)) + "\n"
	}
	if err := os.WriteFile(filepath.Join(ordner, "sender.m3u"), []byte(liste), 0o600); err != nil {
		log.Fatal(err)
	}
	r := radio.Open(ordner)
	r.Fetch, r.Verzeichnis = abruf.Fetcher{AllowPrivate: true}, strom.URL
	return &pages.GastMusik{Boxen: &player.Lautsprecher{HA: h, Fetch: r.Fetch, Sender: r.Ist}, Radio: r, Pods: pods,
		Alles: func(context.Context, string) ([]jellyfin.Stueck, error) { return nil, nil }, // offered; the demo has no songs
		Listen: func(context.Context, string) ([]jellyfin.Playlist, error) {
			return []jellyfin.Playlist{{ID: "sommer", Name: "Sommerfest", Lieder: []string{"a", "b"}}, {ID: "essen", Name: "Beim Essen", Lieder: []string{"c"}}}, nil
		}}
}
