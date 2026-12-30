package buecher_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/buecher/buecherfake"
)

// Eine Reihe zeigt das Bild, das jemand in ihren Ordner gelegt hat, sonst das
// von außen, sonst das Cover des ersten Bandes, der eins hat. Nach außen wird
// je Reihe einmal gefragt; wer nicht antwortet, wird später noch einmal gefragt.
func TestReihenbild(t *testing.T) {
	regal, dir := t.TempDir(), t.TempDir()
	ton := buecherfake.MP3(60, "")
	var b bytes.Buffer
	png.Encode(&b, image.NewGray(image.Rect(0, 0, 4, 4)))
	lege(t, regal, map[string][]byte{"B/Mondkatzen/001 - Los/1.mp3": ton, "B/Mondkatzen/002 - Hinauf/1.mp3": ton, "B/Mondkatzen/002 - Hinauf/cover.png": b.Bytes()})
	jetzt := time.Now()
	fragen, antwort, fehler := 0, []byte(nil), errors.New("away")
	auf := func() *buecher.Regal {
		r := buecher.Open(regal, dir)
		r.Now = func() time.Time { return jetzt }
		r.Aussen = func(_ context.Context, name string) ([]byte, error) {
			if fragen++; name != "Mondkatzen" {
				t.Errorf("asked for %q", name)
			}
			return antwort, fehler
		}
		return r
	}
	r := auf()
	bs, err := r.Alle()
	if err != nil {
		t.Fatal(err)
	}
	id := buecher.Reihen(bs)[0].ID
	bild := func(was string, will string, sicher bool, gefragt int) {
		t.Helper()
		raw, s, err := r.Reihenbild(t.Context(), id)
		art := "none"
		switch {
		case bytes.HasPrefix(raw, []byte{0xFF, 0xD8}):
			art = "volume"
		case raw != nil:
			art = string(raw)
		}
		if art != will || s != sicher || fragen != gefragt || (will == "none") != errors.Is(err, buecher.ErrKeinBild) {
			t.Errorf("%s: %s %v after %d questions, %v", was, art, s, fragen, err)
		}
	}
	bild("nobody answers", "volume", false, 1)
	bild("not asked at once again", "volume", false, 1)
	jetzt = jetzt.Add(11 * time.Minute)
	fehler = buecher.ErrKeinBild
	bild("they have none", "volume", true, 2)
	bild("which is remembered", "volume", true, 2)
	jetzt = jetzt.Add(31 * 24 * time.Hour)
	antwort, fehler = []byte("theirs"), nil
	bild("a month later", "theirs", true, 3)
	r = auf()
	bild("kept over a new start", "theirs", true, 3)
	lege(t, regal, map[string][]byte{"B/Mondkatzen/cover.jpg": []byte("ours")})
	bild("laid beside the volumes", "ours", true, 3)
	if _, _, err := r.Reihenbild(t.Context(), "x"); err != buecher.ErrKeinBuch {
		t.Errorf("no series: %v", err)
	}
}

// Für jedes Hörbuch ohne Cover wird einmal gefragt; was gefunden wird, ist
// danach sein Cover. Wer eins hat, nach dem wird nicht gefragt.
func TestBilderHolen(t *testing.T) {
	regal, dir := t.TempDir(), t.TempDir()
	ton := buecherfake.MP3(60, "")
	var b bytes.Buffer
	png.Encode(&b, image.NewGray(image.Rect(0, 0, 4, 4)))
	lege(t, regal, map[string][]byte{"B/Los/1.mp3": ton, "B/Hinauf/1.mp3": ton, "B/Mit/1.mp3": ton, "B/Mit/cover.png": b.Bytes()})
	r := buecher.Open(regal, dir)
	ctx, ende := context.WithCancel(t.Context())
	gefragt := map[string]int{}
	r.AussenCover = func(_ context.Context, x buecher.Buch) ([]byte, error) {
		gefragt[x.Titel]++
		if len(gefragt) == 2 {
			defer ende()
		}
		if x.Titel == "Los" {
			return b.Bytes(), nil
		}
		return nil, buecher.ErrKeinBild
	}
	r.BilderHolen(ctx, 0)
	if len(gefragt) != 2 || gefragt["Los"] != 1 || gefragt["Hinauf"] != 1 {
		t.Errorf("asked for %v", gefragt)
	}
	bs, _ := r.Alle()
	for _, x := range bs {
		raw, err := r.Titelbild(x.ID)
		if da := bytes.HasPrefix(raw, []byte{0xFF, 0xD8}); da != (x.Titel != "Hinauf") || !da && !errors.Is(err, buecher.ErrKeinBild) {
			t.Errorf("%s: %v %v", x.Titel, da, err)
		}
	}
}
