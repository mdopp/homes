package abruf

import (
	"context"
	"errors"
	"net/netip"
	"testing"
)

// An address a speaker is to fetch is the internet's, also behind its name.
func TestOeffentlich(t *testing.T) {
	names := map[string][]string{
		"cdn.example.org": {"93.184.216.34"}, "heim.example.org": {"192.168.178.1"}, "beides.example.org": {"93.184.216.34", "10.0.0.1"},
		"ula.example.org": {"93.184.216.34", "fd00::1"}, "v6.example.org": {"2606:2800:220:1::1"},
	}
	f := Fetcher{Lookup: func(_ context.Context, h string) (as []netip.Addr, _ error) {
		for _, a := range names[h] {
			as = append(as, netip.MustParseAddr(a))
		}
		return as, nil
	}}
	for adresse, want := range map[string]error{
		"https://cdn.example.org/folge.mp3?x=1": nil, "http://cdn.example.org/a": nil,
		"https://heim.example.org/a": ErrPrivate, "https://beides.example.org/a": ErrPrivate, "https://ula.example.org/a": ErrPrivate,
		"https://v6.example.org/a": ErrPrivate, "http://192.168.178.1/a": ErrPrivate, "http://127.0.0.1:13378/api": ErrPrivate,
		"http://drucker.local/a": ErrPrivate, "http://nas/a": ErrPrivate, "http://[::1]/a": ErrPrivate,
		"file:///etc/passwd": ErrNoAddress, "media-source://x": ErrNoAddress, "https://u:p@cdn.example.org/a": ErrNoAddress, "": ErrNoAddress,
	} {
		if err := f.Oeffentlich(t.Context(), adresse); !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", adresse, err, want)
		}
	}
}
