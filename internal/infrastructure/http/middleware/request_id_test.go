package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/platform/requestid"
)

func TestRequestIDGeneratesID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var ginID any
	var contextID string

	r := gin.New()
	r.Use(RequestID())
	r.GET("/test", func(c *gin.Context) {
		ginID, _ = c.Get("request_id")
		contextID = requestid.FromContext(c.Request.Context())
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	id := w.Header().Get("X-Request-ID")
	if id == "" {
		t.Fatal("expected X-Request-ID header to be set")
	}
	if _, err := uuid.Parse(id); err != nil {
		t.Fatalf("expected generated UUID, got %q: %v", id, err)
	}
	if ginID != id {
		t.Fatalf("expected gin request_id %q, got %v", id, ginID)
	}
	if contextID != id {
		t.Fatalf("expected context request_id %q, got %q", id, contextID)
	}
}

func TestRequestIDKeepsIncomingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var contextID string

	r := gin.New()
	r.Use(RequestID())
	r.GET("/test", func(c *gin.Context) {
		contextID = requestid.FromContext(c.Request.Context())
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Request-ID", "client-request-123")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	id := w.Header().Get("X-Request-ID")
	if id != "client-request-123" {
		t.Fatalf("expected request id %q, got %q", "client-request-123", id)
	}
	if contextID != "client-request-123" {
		t.Fatalf("expected context request_id %q, got %q", "client-request-123", contextID)
	}
}
