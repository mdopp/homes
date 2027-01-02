package haapp

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// Schluessel is the key called name, made once and kept in dir.
func Schluessel(dir, name string) (string, error) {
	datei := path.Join(dir, name+".key")
	b, err := os.ReadFile(datei)
	if err == nil && len(bytes.TrimSpace(b)) >= 20 {
		return string(bytes.TrimSpace(b)), nil
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	k := rand.Text() + rand.Text()
	return k, os.WriteFile(datei, []byte(k), 0o600)
}

// NurAssistent is the assistant's door: its one path, with its key (next
// checks it), and nobody's name.
func NurAssistent(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != AssistentPfad {
			http.NotFound(w, r)
			return
		}
		r = r.Clone(r.Context())
		for _, k := range append(fremde, "X-Forwarded-For") {
			r.Header.Del(k)
		}
		next.ServeHTTP(w, r)
	})
}

// Melden tells Home Assistant where its service (the assistant, or Homes' own
// integration) finds Homes and with which key. Home Assistant asks an admin
// before it uses it.
func Melden(ctx context.Context, service, wo, key string) {
	rechner, err := os.Hostname()
	if err != nil {
		return
	}
	b, _ := json.Marshal(map[string]any{"service": service, "config": map[string]string{"url": "http://" + rechner + ":" + wo, "token": key}})
	for warte := 2 * time.Second; warte < 5*time.Minute; warte *= 3 {
		r, _ := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(os.Getenv("HOMES_HA_URL"), "/core")+"/discovery", bytes.NewReader(b))
		r.Header.Set("Authorization", "Bearer "+os.Getenv("SUPERVISOR_TOKEN"))
		r.Header.Set("Content-Type", "application/json")
		a, err := draht.Do(r)
		if err == nil {
			a.Body.Close()
			if a.StatusCode == http.StatusOK {
				return
			}
			err = errors.New(a.Status)
		}
		protokoll.Printf("homes: ha-app: telling Home Assistant what Homes can do: %v", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(warte):
		}
	}
}
