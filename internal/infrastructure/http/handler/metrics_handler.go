package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type MetricsHandler struct {
	handler http.Handler
}

func NewMetricsHandler(handler http.Handler) *MetricsHandler {
	return &MetricsHandler{handler: handler}
}

// Metrics godoc
// @Summary Prometheus metrics
// @Description Exposes API and execution metrics in Prometheus text format.
// @Tags metrics
// @Produce plain
// @Security ApiKeyAuth
// @Success 200 {string} string "Prometheus metrics"
// @Failure 401 {object} response.ErrorResponse
// @Router /metrics [get]
func (h *MetricsHandler) Metrics(c *gin.Context) {
	h.handler.ServeHTTP(c.Writer, c.Request)
}
