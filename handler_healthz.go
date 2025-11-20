package main

import "net/http"

func handlerHealthz(w http.ResponseWriter, r *http.Request) {
	type healthMsg struct {
		Health string
	}
	respondWithJson(w, 200, healthMsg{
		Health: "Green",
	})
}
