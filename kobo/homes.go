package main

import (
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"net/http"
	"time"
)

//go:embed wurzeln.pem
var wurzeln []byte // the Kobo's own list is of 2016

// gebaut is when this was built: a Kobo whose battery was empty thinks it is
// 1970, and every certificate would be of the future.
var gebaut = "2026-12-29"

func zeit(now time.Time) time.Time {
	if b, err := time.Parse(time.DateOnly, gebaut); err == nil && now.Before(b) {
		return b
	}
	return now
}

func klient() *http.Client {
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(wurzeln)
	return &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool, Time: func() time.Time { return zeit(time.Now()) }}}}
}

// antwortet: Homes is there when it refuses this display, which it does not know yet.
func antwortet(c *http.Client, server string) (int, error) {
	r, err := c.Get(server + "/napi/anzeige/bild.png")
	if err != nil {
		return 0, err
	}
	r.Body.Close()
	return r.StatusCode, nil
}
