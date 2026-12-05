package middleware

import (
	"bufio"
	"errors"
	"net"
	"net/http"
)

// PrivateResponseHeaders stops browsers and shared caches (proxies, CDNs) from storing or reusing
// responses that belong to one signed-in user.
//
// Any request that carries credentials gets "Cache-Control: private, no-store" and
// "Vary: Authorization, Cookie" unless the handler chose its own Cache-Control. Anonymous requests
// are left alone, so public endpoints keep whatever caching they declare. API responses were never
// cached by default, so this costs no speed; it makes the rule explicit and safe.
func PrivateResponseHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			next.ServeHTTP(&privateHeaderWriter{ResponseWriter: w}, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type privateHeaderWriter struct {
	http.ResponseWriter
	wrote bool
}

func (p *privateHeaderWriter) apply() {
	if p.wrote {
		return
	}
	p.wrote = true
	h := p.Header()
	if h.Get("Cache-Control") == "" {
		h.Set("Cache-Control", "private, no-store")
	}
	h.Add("Vary", "Authorization")
	h.Add("Vary", "Cookie")
}

func (p *privateHeaderWriter) WriteHeader(code int) {
	p.apply()
	p.ResponseWriter.WriteHeader(code)
}

func (p *privateHeaderWriter) Write(b []byte) (int, error) {
	p.apply()
	return p.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController (and WebSocket/SSE upgrades) reach the real writer.
func (p *privateHeaderWriter) Unwrap() http.ResponseWriter { return p.ResponseWriter }

// Flush keeps streaming endpoints working.
func (p *privateHeaderWriter) Flush() {
	p.apply()
	if f, ok := p.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Hijack keeps WebSocket upgrades working when this wrapper is in the chain.
func (p *privateHeaderWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hj, ok := p.ResponseWriter.(http.Hijacker); ok {
		return hj.Hijack()
	}
	return nil, nil, errors.New("response writer does not support hijacking")
}
