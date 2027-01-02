package main

import "net/http"

// routes is Homes' whole surface (tabelle), each route behind its class's guard.
func routes(s site) http.Handler {
	rs, _ := haGetrennt(s, tabelle(s))
	return aufstellen(s, rs)
}
