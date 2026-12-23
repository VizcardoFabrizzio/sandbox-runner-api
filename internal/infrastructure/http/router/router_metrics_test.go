package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMetricsEndpointRequiresAPIKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := testRouter(fakeExecutor{}, 10, 2)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assertErrorCode(t, w, http.StatusUnauthorized, "unauthorized")
}

func TestMetricsEndpointExposesHTTPMetrics(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := testRouter(fakeExecutor{}, 10, 2)

	healthReq := httptest.NewRequest(http.MethodGet, "/health", nil)
	healthW := httptest.NewRecorder()
	r.ServeHTTP(healthW, healthReq)
	if healthW.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, healthW.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	req.Header.Set("X-API-Key", "dev-key")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, `sandbox_http_requests_total{method="GET",route="/health",status="200"} 1`) {
		t.Fatalf("expected health request metric:\n%s", body)
	}
	if strings.Contains(body, `route="/metrics"`) {
		t.Fatalf("metrics endpoint must not record itself:\n%s", body)
	}
}
