package metrics

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMetricsExposesExpectedValues(t *testing.T) {
	m := New("local")

	m.ObserveHTTPRequest("GET", "/health", 200, 50*time.Millisecond)
	m.RateLimited()
	m.ConcurrencyRejected()
	m.ExecutionStarted()
	m.ExecutionFinished("python", "completed", 42, false)
	m.ExecutionStarted()
	m.ExecutionFinished("python", "timeout", 5000, true)
	m.RunnerError()
	m.PersistenceError()

	body := scrape(t, m)

	expected := []string{
		`sandbox_http_requests_total{method="GET",route="/health",status="200"} 1`,
		`sandbox_http_request_duration_ms_count{method="GET",route="/health",status="200"} 1`,
		`sandbox_rate_limited_total 1`,
		`sandbox_concurrency_rejected_total 1`,
		`sandbox_executions_total{language="python",status="completed"} 1`,
		`sandbox_executions_total{language="python",status="timeout"} 1`,
		`sandbox_execution_duration_ms_count{language="python"} 2`,
		`sandbox_execution_timeouts_total{language="python"} 1`,
		`sandbox_output_truncated_total{language="python"} 1`,
		`sandbox_runner_errors_total{runner="local"} 1`,
		`sandbox_persistence_errors_total 1`,
		`sandbox_inflight_executions 0`,
	}

	for _, line := range expected {
		if !strings.Contains(body, line) {
			t.Fatalf("expected metrics output to contain %q:\n%s", line, body)
		}
	}
}

func TestMetricsTracksInflightExecutions(t *testing.T) {
	m := New("docker")

	m.ExecutionStarted()

	body := scrape(t, m)
	if !strings.Contains(body, "sandbox_inflight_executions 1") {
		t.Fatalf("expected one in-flight execution:\n%s", body)
	}

	m.ExecutionFinished("go", "completed", 10, false)
}

func TestMetricsRegistriesAreIsolated(t *testing.T) {
	first := New("local")
	second := New("local")

	first.ExecutionStarted()
	first.ExecutionFinished("python", "completed", 10, false)

	body := scrape(t, second)
	if strings.Contains(body, `sandbox_executions_total{language="python",status="completed"}`) {
		t.Fatalf("expected isolated registry without executions:\n%s", body)
	}
}

func scrape(t *testing.T, m *Metrics) string {
	t.Helper()

	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()
	m.Handler().ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	return w.Body.String()
}
