// Package broker fans out server-sent events (SSE) to connected browser
// clients and remembers the latest event of each type for replay on connect.
package broker

import (
	"encoding/json"
	"sync"
)

const clientBuffer = 64

// Event is the JSON payload sent to the browser over SSE. It matches
// static/app.js: type "content" carries html, type "scroll" carries
// cursor_line.
type Event struct {
	Type       string `json:"type"`
	HTML       string `json:"html"` // always present; empty clears the preview
	CursorLine int    `json:"cursor_line,omitempty"`
}

// Event types understood by the browser.
const (
	TypeContent = "content"
	TypeScroll  = "scroll"
)

type client struct {
	events chan string
}

// Broker fans events out to subscribers and keeps the latest event per type.
type Broker struct {
	mu      sync.RWMutex
	clients map[*client]struct{}
	latest  map[string]string // key = Event.Type
}

// New returns an empty Broker.
func New() *Broker {
	return &Broker{
		clients: make(map[*client]struct{}),
		latest:  make(map[string]string),
	}
}

// Subscribe registers a new client and returns its event channel plus an
// unsubscribe function. The channel is closed by unsubscribe.
func (b *Broker) Subscribe() (<-chan string, func()) {
	c := &client{events: make(chan string, clientBuffer)}

	b.mu.Lock()
	b.clients[c] = struct{}{}
	b.mu.Unlock()

	return c.events, func() { b.remove(c) }
}

func (b *Broker) remove(c *client) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, ok := b.clients[c]; !ok {
		return
	}
	delete(b.clients, c)
	close(c.events)
}

// Publish stores ev as the latest event of its type and broadcasts it to all
// subscribers. Slow clients that cannot keep up are skipped, not blocked on.
func (b *Broker) Publish(ev Event) {
	msg, err := json.Marshal(ev)
	if err != nil {
		return // Event only holds string and int fields; marshal cannot fail.
	}
	s := string(msg)

	b.mu.Lock()
	defer b.mu.Unlock()

	b.latest[ev.Type] = s
	for c := range b.clients {
		select {
		case c.events <- s:
		default:
			// Client slow, skip (never block the publisher).
		}
	}
}

// Latest returns the most recent event JSON of the given type, or "" if none.
func (b *Broker) Latest(typ string) string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	return b.latest[typ]
}
