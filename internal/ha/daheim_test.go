package ha

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/daheim"
)

// Every method of the client, called by a path without the permission to act
// on the house (ADR 0009): Home Assistant hears nothing but readings. A new
// method that changes something is held by do and send, or turns this red.
func TestNoMethodActsWithoutThePermission(t *testing.T) {
	var heard []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.Method != "GET" && !strings.HasPrefix(r.URL.Path, "/api/stt/") { // speech to words changes nothing
			heard = append(heard, r.Method+" "+r.URL.Path+" "+string(b))
		}
		w.Write([]byte("{}"))
	}))
	defer srv.Close()
	draussen := daheim.NachAdresse(httptest.NewRequest("POST", "/napi/ha/call", nil))
	call := func(c *Client, ctx context.Context) {
		v := reflect.ValueOf(c)
		for i := range v.NumMethod() {
			m := v.Method(i)
			name := v.Type().Method(i).Name
			if strings.HasPrefix(name, "Subscribe") { // reads until ctx ends
				continue
			}
			args := []reflect.Value{reflect.ValueOf(ctx)}
			for j := 1; j < m.Type().NumIn(); j++ {
				a := reflect.New(m.Type().In(j)).Elem()
				if a.Kind() == reflect.String {
					a.SetString("light.flur")
				}
				args = append(args, a)
			}
			if m.Type().IsVariadic() {
				args = args[:len(args)-1]
			}
			m.Call(args)
		}
	}
	for _, ctx := range []context.Context{context.Background(), draussen} {
		call(&Client{URL: srv.URL, Token: "t"}, ctx)
	}
	if len(heard) != 0 {
		t.Errorf("acted without the permission: %q", heard)
	}
	call(&Client{URL: srv.URL, Token: "t"}, daheim.Erlaubt(context.Background()))
	if len(heard) < 6 {
		t.Errorf("with the permission the methods did not act, so this proves nothing: %q", heard)
	}
}

// The WebSocket commands that change something, all of them: each is held by
// send. A command this does not know is held too, and named here.
func TestTheCommandsThatChangeSomething(t *testing.T) {
	re, urls := regexp.MustCompile(`(?:"type": *|\{)"([a-z_]+/[a-z_/]+)"`), 0
	var changes []string
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f)
		urls += strings.Count(string(b), "c.URL")
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			if !liest(m[1]) && !slices.Contains(changes, m[1]) {
				changes = append(changes, m[1])
			}
		}
	}
	slices.Sort(changes)
	// config_entries/flow/progress and zeroconf/subscribe_discovery only list what was found; held all the same, Homes Setup asks it at home
	want := []string{"config/area_registry/create", "config/device_registry/update", "config/entity_registry/update", "config/label_registry/create",
		"config_entries/flow/progress", "config_entries/ignore_flow", "tag/create", "tag/delete", "tag/update", "zeroconf/subscribe_discovery"}
	if !slices.Equal(changes, want) {
		t.Errorf("commands that change something: %v, want %v", changes, want)
	}
	if urls != 4 {
		t.Errorf("Home Assistant's address is used in %d places, want 4: do, the speech, the picture, the WebSocket; another way to it needs daheim.Pruefen", urls)
	}
	for _, typ := range want {
		if _, err := (&wsConn{ctx: context.Background()}).send(map[string]any{"type": typ}); err != daheim.ErrDraussen {
			t.Errorf("%s without the permission: %v", typ, err)
		}
	}
}
