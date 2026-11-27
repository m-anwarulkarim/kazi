package middleware

import (
	"bufio"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
)

type hijackableRecorder struct {
	*httptest.ResponseRecorder
	hijacked bool
}

func (h *hijackableRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	h.hijacked = true
	return nil, nil, nil
}

func TestMiddlewaresPreserveHijackerForWebSockets(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Fatalf("ResponseWriter %T does not implement http.Hijacker", w)
		}
		if _, _, err := hj.Hijack(); err != nil {
			t.Fatalf("Hijack failed: %v", err)
		}
		rc := http.NewResponseController(w)
		if _, _, err := rc.Hijack(); err != nil {
			t.Fatalf("ResponseController.Hijack failed: %v", err)
		}
	})

	wrapped := ZapLogger(zap.NewNop())(PrometheusMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusSizeWriter{ResponseWriter: w, statusCode: http.StatusOK}
		handler.ServeHTTP(sw, r)
	})))
	rec := &hijackableRecorder{ResponseRecorder: httptest.NewRecorder()}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/ws", nil)
	wrapped.ServeHTTP(rec, req)

	if !rec.hijacked {
		t.Fatal("expected underlying Hijack to be invoked")
	}
}
