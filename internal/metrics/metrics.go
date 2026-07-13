package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	registry             *prometheus.Registry
	requestsTotal        *prometheus.CounterVec
	requestDuration      *prometheus.HistogramVec
	activeConnections    prometheus.Gauge
	websocketConnections prometheus.Gauge
	websocketMessages    prometheus.Counter
	panicsTotal          prometheus.Counter
	rateLimitedTotal     prometheus.Counter
	droppedConnections   prometheus.Counter
	up                   prometheus.Gauge
	requestInFlight      prometheus.Gauge
}

func New() *Metrics {
	registry := prometheus.NewRegistry()
	metrics := &Metrics{
		registry: registry,
		requestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "internetstatus_http_requests_total",
			Help: "Total number of HTTP requests.",
		}, []string{"method", "path", "status"}),
		requestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "internetstatus_http_request_duration_seconds",
			Help:    "HTTP request latency.",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "path"}),
		activeConnections: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "internetstatus_active_connections",
			Help: "Current active TCP connections.",
		}),
		websocketConnections: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "internetstatus_websocket_connections",
			Help: "Current active WebSocket connections.",
		}),
		websocketMessages: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "internetstatus_websocket_messages_total",
			Help: "Total WebSocket messages processed.",
		}),
		panicsTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "internetstatus_panics_total",
			Help: "Total panics recovered by middleware.",
		}),
		rateLimitedTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "internetstatus_rate_limited_total",
			Help: "Total rate-limited requests.",
		}),
		droppedConnections: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "internetstatus_dropped_connections_total",
			Help: "Total connections dropped due to connection limit.",
		}),
		up: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "internetstatus_up",
			Help: "Whether the service is healthy.",
		}),
		requestInFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "internetstatus_http_requests_in_flight",
			Help: "Current in-flight HTTP requests.",
		}),
	}

	registry.MustRegister(
		metrics.requestsTotal,
		metrics.requestDuration,
		metrics.activeConnections,
		metrics.websocketConnections,
		metrics.websocketMessages,
		metrics.panicsTotal,
		metrics.rateLimitedTotal,
		metrics.droppedConnections,
		metrics.up,
		metrics.requestInFlight,
		prometheus.NewGoCollector(),
		prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}),
	)
	metrics.up.Set(1)
	return metrics
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

func (m *Metrics) ObserveRequest(method, path string, status int, started time.Time) {
	m.requestsTotal.WithLabelValues(method, path, strconv.Itoa(status)).Inc()
	m.requestDuration.WithLabelValues(method, path).Observe(time.Since(started).Seconds())
}

func (m *Metrics) IncPanic() {
	m.panicsTotal.Inc()
}

func (m *Metrics) IncRateLimited() {
	m.rateLimitedTotal.Inc()
}

func (m *Metrics) IncDroppedConnections() {
	m.droppedConnections.Inc()
}

func (m *Metrics) SetActiveConnections(n int64) {
	m.activeConnections.Set(float64(n))
}

func (m *Metrics) SetWebsocketConnections(n int64) {
	m.websocketConnections.Set(float64(n))
}

func (m *Metrics) IncWebsocketMessage() {
	m.websocketMessages.Inc()
}

func (m *Metrics) IncInFlight() {
	m.requestInFlight.Inc()
}

func (m *Metrics) DecInFlight() {
	m.requestInFlight.Dec()
}

func (m *Metrics) SetUp(up bool) {
	if up {
		m.up.Set(1)
		return
	}
	m.up.Set(0)
}
