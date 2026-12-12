package main

import (
	"net/http"

	"mdview.nvim/broker"
	"mdview.nvim/render"
)

func setupRoutes(mux *http.ServeMux, hub *broker.Broker, renderer *render.Renderer, maxBodySize, renderTimeout int) {
	mux.HandleFunc("GET /events", handleSSE(hub))
	mux.HandleFunc("POST /content", handleContent(renderer, hub, maxBodySize, renderTimeout))
	mux.HandleFunc("POST /scroll", handleScroll(hub, maxBodySize))
	mux.HandleFunc("GET /chroma.css", handleChromaCSS())
	mux.HandleFunc("GET /local/", handleLocalFiles())
}
