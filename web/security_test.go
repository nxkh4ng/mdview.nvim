package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mdview.nvim/broker"
	"mdview.nvim/render"
)

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestHostIsLocal(t *testing.T) {
	tests := []struct {
		host string
		want bool
	}{
		{"127.0.0.1:8080", true},
		{"localhost:8080", true},
		{"[::1]:8080", true},
		{"::1", true},
		{"192.168.1.5:1234", true},
		{"evil.com:8080", false},
		{"127.0.0.1.nip.io", false},
		{"", false},
	}

	for _, tt := range tests {
		if got := hostIsLocal(tt.host); got != tt.want {
			t.Errorf("hostIsLocal(%q) = %v, want %v", tt.host, got, tt.want)
		}
	}
}

func TestRequireLocalOnly_RejectsBadHost(t *testing.T) {
	h := requireLocalOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), "tok")

	req := httptest.NewRequest(http.MethodGet, "/local/x", nil)
	req.Host = "evil.com"
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "tok"})
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403 for non-local host, got %d", w.Code)
	}
}

func TestRequireLocalOnly_RejectsMissingCookie(t *testing.T) {
	h := requireLocalOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), "tok")

	req := httptest.NewRequest(http.MethodGet, "/local/x", nil)
	req.Host = "127.0.0.1:1234"
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403 without cookie, got %d", w.Code)
	}
}

func TestRequireLocalOnly_RejectsWrongCookie(t *testing.T) {
	h := requireLocalOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), "tok")

	req := httptest.NewRequest(http.MethodGet, "/local/x", nil)
	req.Host = "127.0.0.1:1234"
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "stale"})
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403 for wrong cookie, got %d", w.Code)
	}
}

func TestRequireLocalOnly_AllowsValid(t *testing.T) {
	h := requireLocalOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), "tok")

	req := httptest.NewRequest(http.MethodGet, "/local/x", nil)
	req.Host = "127.0.0.1:1234"
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "tok"})
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204 for valid cookie, got %d", w.Code)
	}
}

func TestRequireLocalOnly_ServesFileWithValidCookie(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "asset.txt")
	if err := os.WriteFile(file, []byte("asset-body"), 0o644); err != nil {
		t.Fatal(err)
	}

	h := requireLocalOnly(handleLocalFiles(), "tok")

	req := httptest.NewRequest(http.MethodGet, "/local/"+file, nil)
	req.Host = "127.0.0.1:1234"
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "tok"})
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid cookie, got %d", w.Code)
	}
	if w.Body.String() != "asset-body" {
		t.Errorf("expected file body, got %q", w.Body.String())
	}
}

func TestWithSessionCookie_SetsWhenMissing(t *testing.T) {
	h := withSessionCookie(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), "tok")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	c := findCookie(w.Result().Cookies(), sessionCookie)
	if c == nil {
		t.Fatal("expected session cookie to be set")
	}
	if c.Value != "tok" {
		t.Errorf("expected token %q, got %q", "tok", c.Value)
	}
	if !c.HttpOnly {
		t.Error("expected HttpOnly cookie")
	}
	if c.SameSite != http.SameSiteStrictMode {
		t.Errorf("expected SameSite=Strict, got %v", c.SameSite)
	}
}

func TestWithSessionCookie_RefreshesStale(t *testing.T) {
	h := withSessionCookie(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), "new-token")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "old-token"})
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	c := findCookie(w.Result().Cookies(), sessionCookie)
	if c == nil || c.Value != "new-token" {
		t.Errorf("expected stale cookie refreshed to new-token, got %+v", c)
	}
}

func TestWithSessionCookie_KeepsValid(t *testing.T) {
	h := withSessionCookie(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), "tok")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "tok"})
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if c := findCookie(w.Result().Cookies(), sessionCookie); c != nil {
		t.Errorf("expected no Set-Cookie for valid cookie, got %+v", c)
	}
}

func TestNew_LocalRequiresCookie(t *testing.T) {
	h := New(broker.New(), render.New(), Config{MaxBodyMB: 10, RenderTimeout: 10 * time.Second})

	req := httptest.NewRequest(http.MethodGet, "/local/etc/hosts", nil)
	req.Host = "127.0.0.1:1234"
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403 for /local without cookie, got %d", w.Code)
	}
}

func TestNew_IndexSetsCookie(t *testing.T) {
	h := New(broker.New(), render.New(), Config{MaxBodyMB: 10, RenderTimeout: 10 * time.Second})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "127.0.0.1:1234"
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for index, got %d", w.Code)
	}
	if c := findCookie(w.Result().Cookies(), sessionCookie); c == nil {
		t.Error("expected index response to set the session cookie")
	}
}
