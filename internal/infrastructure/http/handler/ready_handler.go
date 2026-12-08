package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Pinger interface {
	PingContext(ctx context.Context) error
}

type ReadyHandler struct {
	db Pinger
}

func NewReadyHandler(db Pinger) *ReadyHandler {
	return &ReadyHandler{db: db}
}

type readyResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

func (h *ReadyHandler) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 1*time.Second)
	defer cancel()

	checks := map[string]string{
		"database": "ok",
	}
	status := "ok"
	code := http.StatusOK

	if err := h.db.PingContext(ctx); err != nil {
		checks["database"] = "error"
		status = "degraded"
		code = http.StatusServiceUnavailable
	}

	c.JSON(code, readyResponse{
		Status: status,
		Checks: checks,
	})
}
