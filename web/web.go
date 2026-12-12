// Package web builds the HTTP handler for the local preview server: SSE,
// content and scroll endpoints, syntax-highlight CSS, local files and the
// embedded static assets.
package web

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"time"

	"mdview.nvim/broker"
	"mdview.nvim/render"
)

//go:embed static/*
var staticFiles embed.FS

// Config configures the HTTP handler.
type Config struct {
	MaxBodyMB     int
	RenderTimeout time.Duration
}

// New returns the full HTTP handler: API routes, /ping and static files.
func New(hub *broker.Broker, renderer *render.Renderer, cfg Config) http.Handler {
	token := newToken()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /events", handleSSE(hub))
	mux.HandleFunc("POST /content", handleContent(renderer, hub, cfg.MaxBodyMB, cfg.RenderTimeout))
	mux.HandleFunc("POST /scroll", handleScroll(hub, cfg.MaxBodyMB))
	mux.HandleFunc("GET /chroma.css", handleChromaCSS())
	mux.Handle("GET /local/", requireLocalOnly(handleLocalFiles(), token))
	mux.HandleFunc("GET /ping", handlePing)

	subDir, err := fs.Sub(staticFiles, "static")
	if err != nil {
		// Unreachable: static/* is embedded at build time.
		panic("web: cannot find static folder: " + err.Error())
	}
	mux.Handle("GET /", http.FileServer(http.FS(subDir)))

	return withSessionCookie(mux, token)
}

func handlePing(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"status":"ok"}`)
}
