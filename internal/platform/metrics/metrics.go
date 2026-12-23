package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	registry            *prometheus.Registry
	runner              string
	httpRequests        *prometheus.CounterVec
	httpDuration        *prometheus.HistogramVec
	executions          *prometheus.CounterVec
	executionDuration   *prometheus.HistogramVec
	timeouts            *prometheus.CounterVec
	truncated           *prometheus.CounterVec
	runnerErrors        *prometheus.CounterVec
	inflight            prometheus.Gauge
	rateLimited         prometheus.Counter
	concurrencyRejected prometheus.Counter
	persistenceErrors   prometheus.Counter
}

func New(runner string) *Metrics {
	registry := prometheus.NewRegistry()

	m := &Metrics{
		registry: registry,
		runner:   runner,
		httpRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "sandbox_http_requests_total",
			Help: "Total number of HTTP requests.",
		}, []string{"method", "route", "status"}),
		httpDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "sandbox_http_request_duration_ms",
			Help:    "HTTP request duration in milliseconds.",
			Buckets: []float64{5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000},
		}, []string{"method", "route", "status"}),
		executions: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "sandbox_executions_total",
			Help: "Total number of finished code executions.",
		}, []string{"language", "status"}),
		executionDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "sandbox_execution_duration_ms",
			Help:    "Code execution duration in milliseconds.",
			Buckets: []float64{5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000},
		}, []string{"language"}),
		timeouts: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "sandbox_execution_timeouts_total",
			Help: "Total number of code executions that timed out.",
		}, []string{"language"}),
		truncated: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "sandbox_output_truncated_total",
			Help: "Total number of code executions with truncated output.",
		}, []string{"language"}),
		runnerErrors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "sandbox_runner_errors_total",
			Help: "Total number of runner errors.",
		}, []string{"runner"}),
		inflight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "sandbox_inflight_executions",
			Help: "Number of code executions currently running.",
		}),
		rateLimited: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "sandbox_rate_limited_total",
			Help: "Total number of requests rejected by the rate limit.",
		}),
		concurrencyRejected: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "sandbox_concurrency_rejected_total",
			Help: "Total number of executions rejected by the concurrency limit.",
		}),
		persistenceErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "sandbox_persistence_errors_total",
			Help: "Total number of execution persistence errors.",
		}),
	}

	registry.MustRegister(
		m.httpRequests,
		m.httpDuration,
		m.executions,
		m.executionDuration,
		m.timeouts,
		m.truncated,
		m.runnerErrors,
		m.inflight,
		m.rateLimited,
		m.concurrencyRejected,
		m.persistenceErrors,
	)

	return m
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

func (m *Metrics) ObserveHTTPRequest(method, route string, status int, duration time.Duration) {
	statusLabel := strconv.Itoa(status)
	m.httpRequests.WithLabelValues(method, route, statusLabel).Inc()
	m.httpDuration.WithLabelValues(method, route, statusLabel).Observe(float64(duration) / float64(time.Millisecond))
}

func (m *Metrics) RateLimited() {
	m.rateLimited.Inc()
}

func (m *Metrics) ConcurrencyRejected() {
	m.concurrencyRejected.Inc()
}

func (m *Metrics) ExecutionStarted() {
	m.inflight.Inc()
}

func (m *Metrics) ExecutionFinished(language, status string, durationMS int64, truncated bool) {
	m.inflight.Dec()
	m.executions.WithLabelValues(language, status).Inc()
	m.executionDuration.WithLabelValues(language).Observe(float64(durationMS))

	if status == "timeout" {
		m.timeouts.WithLabelValues(language).Inc()
	}
	if truncated {
		m.truncated.WithLabelValues(language).Inc()
	}
}

func (m *Metrics) RunnerError() {
	m.runnerErrors.WithLabelValues(m.runner).Inc()
}

func (m *Metrics) PersistenceError() {
	m.persistenceErrors.Inc()
}
