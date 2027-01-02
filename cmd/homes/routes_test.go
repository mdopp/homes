package main

import "net/http"

// routes is Homes' whole surface (tabelle), each route behind its class's guard.
func routes(s site) http.Handler {
	vorn, _ := haGetrennt(tabelle(s))
	return aufstellen(s, vorn)
}
