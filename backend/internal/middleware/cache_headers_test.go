package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(h http.Handler, auth string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestPrivateResponseHeaders_authenticatedGetsNoStore(t *testing.T) {
	h := PrivateResponseHeaders(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }))
	rec := serve(h, "Bearer t")
	if got := rec.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if v := strings.Join(rec.Header().Values("Vary"), ","); !strings.Contains(v, "Authorization") {
		t.Fatalf("Vary = %q", v)
	}
}

func TestPrivateResponseHeaders_anonymousUntouched(t *testing.T) {
	h := PrivateResponseHeaders(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.WriteHeader(http.StatusOK)
	}))
	rec := serve(h, "")
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=60" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if rec.Header().Get("Vary") != "" {
		t.Fatalf("anonymous response must not get Vary")
	}
}

func TestPrivateResponseHeaders_handlerChoiceWins(t *testing.T) {
	h := PrivateResponseHeaders(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "private, max-age=60")
		w.WriteHeader(http.StatusOK)
	}))
	if got := serve(h, "Bearer t").Header().Get("Cache-Control"); got != "private, max-age=60" {
		t.Fatalf("Cache-Control = %q", got)
	}
}
