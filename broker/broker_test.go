package broker

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"
)

func readEvent(t *testing.T, ch <-chan string) Event {
	t.Helper()

	select {
	case msg, ok := <-ch:
		if !ok {
			t.Fatal("channel closed")
		}
		var ev Event
		if err := json.Unmarshal([]byte(msg), &ev); err != nil {
			t.Fatalf("invalid event JSON %q: %v", msg, err)
		}
		return ev
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for event")
		return Event{}
	}
}

func TestNew_Empty(t *testing.T) {
	b := New()

	if len(b.clients) != 0 {
		t.Errorf("expected 0 clients, got %d", len(b.clients))
	}
	if len(b.latest) != 0 {
		t.Errorf("expected empty latest map, got %d entries", len(b.latest))
	}
}

func TestSubscribe_Single(t *testing.T) {
	b := New()
	ch, unsub := b.Subscribe()
	defer unsub()

	if ch == nil {
		t.Fatal("expected non-nil channel")
	}
	if len(b.clients) != 1 {
		t.Errorf("expected 1 client, got %d", len(b.clients))
	}
}

func TestSubscribe_Multiple(t *testing.T) {
	b := New()

	ch1, u1 := b.Subscribe()
	defer u1()
	ch2, u2 := b.Subscribe()
	defer u2()
	ch3, u3 := b.Subscribe()
	defer u3()

	if len(b.clients) != 3 {
		t.Errorf("expected 3 clients, got %d", len(b.clients))
	}
	if ch1 == ch2 || ch2 == ch3 || ch1 == ch3 {
		t.Error("each Subscribe should return a distinct channel")
	}
}

func TestUnsubscribe_Removes(t *testing.T) {
	b := New()
	ch, unsub := b.Subscribe()
	unsub()

	if len(b.clients) != 0 {
		t.Errorf("expected 0 clients after unsubscribe, got %d", len(b.clients))
	}
	if _, ok := <-ch; ok {
		t.Error("expected closed channel after unsubscribe")
	}
}

func TestUnsubscribe_Twice(t *testing.T) {
	b := New()
	_, unsub := b.Subscribe()

	unsub()
	unsub() // must not panic
}

func TestPublish_SingleClient(t *testing.T) {
	b := New()
	ch, unsub := b.Subscribe()
	defer unsub()

	b.Publish(Event{Type: TypeScroll, CursorLine: 1})
	b.Publish(Event{Type: TypeScroll, CursorLine: 2})

	if ev := readEvent(t, ch); ev.CursorLine != 1 || ev.Type != TypeScroll {
		t.Errorf("expected scroll line 1, got %+v", ev)
	}
	if ev := readEvent(t, ch); ev.CursorLine != 2 {
		t.Errorf("expected scroll line 2, got %+v", ev)
	}
}

func TestPublish_MultipleClients(t *testing.T) {
	b := New()

	ch1, u1 := b.Subscribe()
	defer u1()
	ch2, u2 := b.Subscribe()
	defer u2()
	ch3, u3 := b.Subscribe()
	defer u3()

	b.Publish(Event{Type: TypeContent, HTML: "<p>hi</p>"})

	for i, ch := range []<-chan string{ch1, ch2, ch3} {
		ev := readEvent(t, ch)
		if ev.Type != TypeContent {
			t.Errorf("client %d: expected content event, got %q", i, ev.Type)
		}
		if ev.HTML != "<p>hi</p>" {
			t.Errorf("client %d: expected html, got %q", i, ev.HTML)
		}
	}
}

func TestPublish_SlowClientNotBlock(t *testing.T) {
	b := New()
	_, unsub := b.Subscribe()
	defer unsub()

	// Fill the client buffer without draining it.
	for range clientBuffer {
		b.Publish(Event{Type: TypeScroll, CursorLine: 1})
	}

	done := make(chan struct{})
	go func() {
		b.Publish(Event{Type: TypeScroll, CursorLine: 2})
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish blocked on slow client")
	}
}

func TestPublish_AfterUnsubscribe(t *testing.T) {
	b := New()
	_, unsub := b.Subscribe()
	unsub()

	b.Publish(Event{Type: TypeScroll, CursorLine: 1}) // must not panic
}

func TestPublish_NoClients(t *testing.T) {
	b := New()

	b.Publish(Event{Type: TypeContent, HTML: "nobody"}) // must not panic
}

func TestLatest_Content(t *testing.T) {
	b := New()
	b.Publish(Event{Type: TypeContent, HTML: "<p>hi</p>"})

	var ev Event
	if err := json.Unmarshal([]byte(b.Latest(TypeContent)), &ev); err != nil {
		t.Fatalf("invalid latest JSON: %v", err)
	}
	if ev.Type != TypeContent {
		t.Errorf("expected type content, got %q", ev.Type)
	}
	if ev.HTML != "<p>hi</p>" {
		t.Errorf("expected html, got %q", ev.HTML)
	}
}

func TestLatest_Scroll(t *testing.T) {
	b := New()
	b.Publish(Event{Type: TypeScroll, CursorLine: 42})

	var ev Event
	if err := json.Unmarshal([]byte(b.Latest(TypeScroll)), &ev); err != nil {
		t.Fatalf("invalid latest JSON: %v", err)
	}
	if ev.CursorLine != 42 {
		t.Errorf("expected cursor_line 42, got %d", ev.CursorLine)
	}
}

func TestLatest_EmptyHTMLPresent(t *testing.T) {
	b := New()
	b.Publish(Event{Type: TypeContent, HTML: ""})

	// The html field must stay present so the browser clears the preview
	// instead of assigning undefined to innerHTML.
	if got := b.Latest(TypeContent); !strings.Contains(got, `"html":""`) {
		t.Errorf("expected empty html field present, got %q", got)
	}
}

func TestLatest_Overwrite(t *testing.T) {
	b := New()
	b.Publish(Event{Type: TypeContent, HTML: "first"})
	b.Publish(Event{Type: TypeContent, HTML: "second"})

	var ev Event
	if err := json.Unmarshal([]byte(b.Latest(TypeContent)), &ev); err != nil {
		t.Fatalf("invalid latest JSON: %v", err)
	}
	if ev.HTML != "second" {
		t.Errorf("expected latest html second, got %q", ev.HTML)
	}
}

func TestLatest_Empty(t *testing.T) {
	b := New()

	if got := b.Latest(TypeContent); got != "" {
		t.Errorf("expected empty latest, got %q", got)
	}
}

func TestLatest_SurvivesUnsubscribe(t *testing.T) {
	b := New()
	b.Publish(Event{Type: TypeContent, HTML: "stored"})

	_, unsub := b.Subscribe()
	unsub()

	if b.Latest(TypeContent) == "" {
		t.Error("latest should survive unsubscribe")
	}
}

func TestLatest_IndependentPerType(t *testing.T) {
	b := New()
	b.Publish(Event{Type: TypeContent, HTML: "<p>hi</p>"})
	b.Publish(Event{Type: TypeScroll, CursorLine: 5})

	if b.Latest(TypeContent) == "" || b.Latest(TypeScroll) == "" {
		t.Fatal("expected latest for both types")
	}
}

func TestConcurrent_PublishSubscribe(t *testing.T) {
	b := New()

	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			ch, unsub := b.Subscribe()
			defer unsub()

			b.Publish(Event{Type: TypeContent, HTML: "x"})

			select {
			case <-ch:
			case <-time.After(time.Second):
				t.Error("timeout waiting for own publish")
			}
		})
	}
	wg.Wait()
}
