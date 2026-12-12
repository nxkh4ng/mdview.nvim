package main

import (
	"net/http"

	"mdview.nvim/render"
)

func handleChromaCSS() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Write([]byte(render.ChromaCSS()))
	}
}
