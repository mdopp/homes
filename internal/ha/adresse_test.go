package ha_test

import (
	"context"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

func TestWhereAnAppliancesIs(t *testing.T) {
	f := hafake.New("tok")
	defer f.Close()
	c := &ha.Client{URL: f.URL, Token: "tok"}
	ctx := daheim.Erlaubt(context.Background())
	if wo := c.Adresse(ctx, "OFEN-1"); wo != "192.168.1.9" {
		t.Errorf("%q: the private address of exactly this one", wo)
	}
	if wo := c.Adresse(context.Background(), "OFEN-1"); wo != "" {
		t.Errorf("asked from outside: %q", wo)
	}
	kurz, ab := context.WithTimeout(ctx, 300*time.Millisecond)
	defer ab()
	if wo := c.Adresse(kurz, "OFEN"); wo != "" {
		t.Errorf("another one's: %q", wo)
	}
}
