package middleware

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/response"
)

func assertErrorCode(t *testing.T, w *httptest.ResponseRecorder, expectedStatus int, expectedCode string) {
	t.Helper()

	if w.Code != expectedStatus {
		t.Fatalf("expected status %d, got %d", expectedStatus, w.Code)
	}

	var res response.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if res.Error.Code != expectedCode {
		t.Fatalf("expected error code %q, got %q", expectedCode, res.Error.Code)
	}
}
