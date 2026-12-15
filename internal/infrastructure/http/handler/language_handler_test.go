package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestListLanguages(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewLanguageHandler(3000)
	r := gin.New()
	r.GET("/api/v1/languages", h.List)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/languages", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var res languagesResponse
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if len(res.Languages) != 3 {
		t.Fatalf("expected 3 languages, got %d", len(res.Languages))
	}

	if res.Languages[0].Name != "python" || res.Languages[0].DefaultTimeoutMS != 3000 {
		t.Fatalf("unexpected first language: %+v", res.Languages[0])
	}
	if res.Languages[1].Name != "bash" {
		t.Fatalf("unexpected second language: %+v", res.Languages[1])
	}
	if res.Languages[2].Name != "go" || res.Languages[2].Version != "1.27" {
		t.Fatalf("unexpected third language: %+v", res.Languages[2])
	}
}
