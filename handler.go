package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"mdview.nvim/broker"
	"mdview.nvim/render"
)

type ContentRequest struct {
	Content string `json:"content"`
	BaseDir string `json:"base_dir"`
}

type ScrollRequest struct {
	CursorLine int `json:"cursor_line"`
}

func handleContent(renderer *render.Renderer, hub *broker.Broker, maxBodySize, renderTimeout int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Read all body from request
		r.Body = http.MaxBytesReader(w, r.Body, int64(maxBodySize)*1024*1024)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "cannot read body", http.StatusBadRequest)
			return
		}

		// Parse JSON into ContentRequest
		var req ContentRequest
		if err = json.Unmarshal(body, &req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), time.Duration(renderTimeout)*time.Second)
		defer cancel()

		htmlData, err := renderer.Render(ctx, []byte(req.Content), req.BaseDir)
		if err != nil {
			http.Error(w, "cannot render markdown", http.StatusInternalServerError)
			return
		}

		hub.Publish(broker.Event{Type: broker.TypeContent, HTML: string(htmlData)})

		w.WriteHeader(http.StatusNoContent)
	}
}

func handleScroll(hub *broker.Broker, maxBodySize int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, int64(maxBodySize)*1024*1024)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "cannot read body", http.StatusBadRequest)
			return
		}

		var req ScrollRequest
		if err = json.Unmarshal(body, &req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		hub.Publish(broker.Event{Type: broker.TypeScroll, CursorLine: req.CursorLine})

		w.WriteHeader(http.StatusNoContent)
	}
}

func handleSSE(hub *broker.Broker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// SSE required headers
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		// Use Flusher for push data --> browser instant
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		events, unsubscribe := hub.Subscribe()
		defer unsubscribe()

		if c := hub.Latest(broker.TypeContent); c != "" {
			fmt.Fprintln(w, "data:", c)
			fmt.Fprintln(w)
		}
		if s := hub.Latest(broker.TypeScroll); s != "" {
			fmt.Fprintln(w, "data:", s)
			fmt.Fprintln(w)
		}
		flusher.Flush()

		// Loop read event from client channel,
		// write to response
		for {
			select {
			case event, ok := <-events:
				if !ok {
					return
				}
				fmt.Fprintln(w, "data:", event)
				fmt.Fprintln(w)
				flusher.Flush()
			case <-r.Context().Done():
				// Browser close tab or disconnect
				return
			}
		}
	}
}

func handleLocalFiles() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filePath, ok := strings.CutPrefix(r.URL.Path, "/local/")
		if !ok {
			http.NotFound(w, r)
			return
		}
		filePath = filepath.FromSlash(filePath)
		filePath = filepath.Clean(filePath)

		if !filepath.IsAbs(filePath) {
			filePath = filepath.Join("/", filePath)
		}

		http.ServeFile(w, r, filePath)
	}
}
