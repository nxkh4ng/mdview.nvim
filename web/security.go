package web

import (
	"crypto/rand"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
)

const sessionCookie = "mdview_session"

// newToken returns a random per-process secret used to authorise local file
// serving. It changes on every run, so a stale value never grants access.
func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		// No safe fallback for a security token.
		panic("web: cannot generate session token: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// withSessionCookie sets the session cookie when it is missing or still holds
// a value from a previous run.
func withSessionCookie(next http.Handler, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(sessionCookie); err != nil || c.Value != token {
			http.SetCookie(w, &http.Cookie{
				Name:     sessionCookie,
				Value:    token,
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteStrictMode,
			})
		}
		next.ServeHTTP(w, r)
	})
}

// requireLocalOnly guards local file serving. The request must carry the
// session cookie and use a loopback/IP host, so another site or a rebinding
// domain cannot read files through /local/.
func requireLocalOnly(next http.Handler, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hostIsLocal(r.Host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		c, err := r.Cookie(sessionCookie)
		if err != nil || c.Value != token {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// hostIsLocal reports whether host is "localhost" or an IP literal. DNS
// rebinding relies on a domain name, which is rejected here.
func hostIsLocal(host string) bool {
	name := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		name = h
	}
	name = strings.Trim(name, "[]")
	return name == "localhost" || net.ParseIP(name) != nil
}
