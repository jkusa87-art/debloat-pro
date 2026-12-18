package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSessionGuard(t *testing.T) {
	port = defaultPort
	sessionCode = strings.Repeat("a", 32)
	sessionExpires = time.Now().Add(time.Hour)
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/hello", api(handleHello))
	mux.HandleFunc("/v2/shell", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	h := guard(mux)
	cases := []struct {
		name, method, path, host, origin, code string
		status                                 int
	}{
		{"discovery", "GET", "/v1/hello", "127.0.0.1:8766", "https://jkusa87-art.github.io", "", 200},
		{"no-code", "POST", "/v2/shell", "127.0.0.1:8766", "https://jkusa87-art.github.io", "", 401},
		{"bad-code", "POST", "/v2/shell", "127.0.0.1:8766", "https://jkusa87-art.github.io", strings.Repeat("b", 32), 401},
		{"valid", "POST", "/v2/shell", "127.0.0.1:8766", "https://jkusa87-art.github.io", sessionCode, 200},
		{"legacy", "POST", "/v1/shell", "127.0.0.1:8766", "https://jkusa87-art.github.io", sessionCode, 404},
		{"origin", "POST", "/v2/shell", "127.0.0.1:8766", "https://elsewhere.test", sessionCode, 403},
		{"host", "POST", "/v2/shell", "elsewhere.test:8766", "https://jkusa87-art.github.io", sessionCode, 403},
		{"preflight", "OPTIONS", "/v2/shell", "127.0.0.1:8766", "https://jkusa87-art.github.io", "", 204},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(c.method, "http://"+c.host+c.path, nil)
			r.Header.Set("Origin", c.origin)
			r.Header.Set("X-Debloat-Pro", "1")
			r.Header.Set("X-Debloat-Session", c.code)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != c.status {
				t.Fatalf("got %d want %d", w.Code, c.status)
			}
			if strings.Contains(w.Body.String(), sessionCode) {
				t.Fatal("session code leaked")
			}
			if c.name == "discovery" && (!strings.Contains(w.Body.String(), `"authenticated":false`) || strings.Contains(w.Body.String(), "adbVersion")) {
				t.Fatal(w.Body.String())
			}
			if c.name == "preflight" && !strings.Contains(w.Header().Get("Access-Control-Allow-Headers"), "X-Debloat-Session") {
				t.Fatal("missing CORS header")
			}
		})
	}
	sessionExpires = time.Now().Add(-time.Second)
	if validSession(sessionCode) {
		t.Fatal("expired session accepted")
	}
}
