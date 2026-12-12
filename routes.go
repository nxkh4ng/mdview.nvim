package main

import (
	"net/http"

	"mdview.nvim/render"
)

func setupRoutes(mux *http.ServeMux, broker *Broker, renderer *render.Renderer, maxBodySize, renderTimeout int) {
	mux.HandleFunc("GET /events", handleSSE(broker))
	mux.HandleFunc("POST /content", handleContent(renderer, broker, maxBodySize, renderTimeout))
	mux.HandleFunc("POST /scroll", handleScroll(broker, maxBodySize))
	mux.HandleFunc("GET /chroma.css", handleChromaCSS())
	mux.HandleFunc("GET /local/", handleLocalFiles())
}
