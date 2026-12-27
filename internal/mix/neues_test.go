package mix

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Asked again after half a day; no answer keeps the last and waits a while.
func TestGemerkte(t *testing.T) {
	var g gemerkte[int]
	n, fehlt := 0, error(nil)
	frag := func(context.Context) ([]int, error) { n++; return []int{n}, fehlt }
	now := time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		nach  time.Duration
		fehlt error
		want  int
		err   bool
	}{{0, nil, 1, false}, {time.Hour, nil, 1, false}, {13 * time.Hour, errors.New("down"), 1, true}, {13*time.Hour + time.Minute, nil, 1, false}, {14 * time.Hour, nil, 3, false}} {
		fehlt = c.fehlt
		if got, err := g.holen(context.Background(), now.Add(c.nach), frag); len(got) != 1 || got[0] != c.want || (err != nil) != c.err {
			t.Errorf("after %v: %v %v", c.nach, got, err)
		}
	}
}
