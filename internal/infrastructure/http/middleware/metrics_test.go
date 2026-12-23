package middleware

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type httpRequestMetric struct {
	method   string
	route    string
	status   int
	duration time.Duration
}

type fakeMetrics struct {
	mu                  sync.Mutex
	httpRequests        []httpRequestMetric
	rateLimited         int
	concurrencyRejected int
	started             int
	finished            []finishedMetric
	runnerErrors        int
	persistenceErrors   int
}

type finishedMetric struct {
	language   string
	status     string
	durationMS int64
	truncated  bool
}

func (f *fakeMetrics) ObserveHTTPRequest(method, route string, status int, duration time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.httpRequests = append(f.httpRequests, httpRequestMetric{
		method:   method,
		route:    route,
		status:   status,
		duration: duration,
	})
}

func (f *fakeMetrics) RateLimited() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rateLimited++
}

func (f *fakeMetrics) ConcurrencyRejected() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.concurrencyRejected++
}

func (f *fakeMetrics) ExecutionStarted() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.started++
}

func (f *fakeMetrics) ExecutionFinished(language, status string, durationMS int64, truncated bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.finished = append(f.finished, finishedMetric{
		language:   language,
		status:     status,
		durationMS: durationMS,
		truncated:  truncated,
	})
}

func (f *fakeMetrics) RunnerError() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.runnerErrors++
}

func (f *fakeMetrics) PersistenceError() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.persistenceErrors++
}

func (f *fakeMetrics) lastHTTPRequest(t *testing.T) httpRequestMetric {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.httpRequests) == 0 {
		t.Fatal("expected an HTTP request metric")
	}
	return f.httpRequests[len(f.httpRequests)-1]
}

func TestMetricsMiddlewareUsesRoutePattern(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fm := &fakeMetrics{}
	r := gin.New()
	r.Use(Metrics(fm))
	r.GET("/users/:id", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/users/123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	got := fm.lastHTTPRequest(t)
	if got.method != http.MethodGet {
		t.Fatalf("expected method GET, got %q", got.method)
	}
	if got.route != "/users/:id" {
		t.Fatalf("expected route pattern %q, got %q", "/users/:id", got.route)
	}
	if got.status != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, got.status)
	}
}

func TestMetricsMiddlewareLabelsUnmatchedRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fm := &fakeMetrics{}
	r := gin.New()
	r.Use(Metrics(fm))

	req := httptest.NewRequest(http.MethodGet, "/missing/123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	got := fm.lastHTTPRequest(t)
	if got.route != "unmatched" {
		t.Fatalf("expected route %q, got %q", "unmatched", got.route)
	}
	if got.status != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, got.status)
	}
}

func TestMetricsMiddlewareSkipsMetricsEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fm := &fakeMetrics{}
	r := gin.New()
	r.Use(Metrics(fm))
	r.GET("/metrics", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if len(fm.httpRequests) != 0 {
		t.Fatalf("expected no metrics for /metrics, got %d", len(fm.httpRequests))
	}
}
