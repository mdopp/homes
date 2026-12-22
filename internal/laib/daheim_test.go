package laib

import (
	"context"
	"testing"

	"github.com/mdopp/homes/internal/daheim"
)

// The scanner is a device of the house: an order without the permission to
// act on it (ADR 0009) is refused before Laib is asked.
func TestAScanOrderNeedsThePermission(t *testing.T) {
	c := &Client{URL: "http://127.0.0.1:1", Token: "t"}
	if _, err := c.ScanOrder(context.Background(), "start", "", ""); err != daheim.ErrDraussen {
		t.Errorf("without the permission: %v", err)
	}
	if _, err := c.ScanOrder(daheim.Erlaubt(context.Background()), "start", "", ""); err == nil || err == daheim.ErrDraussen {
		t.Errorf("with it Laib is asked: %v", err)
	}
}
