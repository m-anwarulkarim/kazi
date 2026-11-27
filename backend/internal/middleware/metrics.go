package middleware

import (
	"bufio"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	httpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "kazi_http_requests_total",
		Help: "Total HTTP requests",
	}, []string{"method", "path", "status"})

	httpRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "kazi_http_request_duration_seconds",
		Help:    "HTTP request duration in seconds",
		Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
	}, []string{"method", "path"})

	httpActiveRequests = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "kazi_http_active_requests",
		Help: "Currently active HTTP requests",
	})

	aiRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "kazi_ai_requests_total",
		Help: "Total AI requests by feature",
	}, []string{"feature"})

	ordersCreatedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "kazi_orders_created_total",
		Help: "Total orders created by type",
	}, []string{"order_type"})

	activeWebSocketConnections = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "kazi_active_websocket_connections",
		Help: "Active WebSocket tracking connections",
	})
)

func RecordAIRequest(feature string) {
	aiRequestsTotal.WithLabelValues(feature).Inc()
}

func RecordOrderCreated(orderType string) {
	if orderType == "" {
		orderType = "food"
	}
	ordersCreatedTotal.WithLabelValues(orderType).Inc()
}

func SetActiveWebSocketConnections(count float64) {
	activeWebSocketConnections.Set(count)
}

func PrometheusMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		httpActiveRequests.Inc()

		ww := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(ww, r)

		httpActiveRequests.Dec()
		duration := time.Since(start).Seconds()

		routePattern := chi.RouteContext(r.Context()).RoutePattern()
		if routePattern == "" {
			routePattern = r.URL.Path
		}

		httpRequestsTotal.WithLabelValues(r.Method, routePattern, strconv.Itoa(ww.status)).Inc()
		httpRequestDuration.WithLabelValues(r.Method, routePattern).Observe(duration)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *statusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return hijackResponseWriter(w.ResponseWriter)
}

func (w *statusWriter) Flush() {
	flushResponseWriter(w.ResponseWriter)
}
