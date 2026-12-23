package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/application/port"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/response"
)

func ConcurrencyLimit(limit int, metrics port.Metrics) gin.HandlerFunc {
	sem := make(chan struct{}, limit)

	return func(c *gin.Context) {
		select {
		case sem <- struct{}{}:
			defer func() {
				<-sem
			}()
			c.Next()
		default:
			metrics.ConcurrencyRejected()
			response.WriteError(c, http.StatusTooManyRequests, "too_many_requests", "too many concurrent executions")
			c.Abort()
		}
	}
}
