package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/response"
)

const apiKeyHeader = "X-API-Key"

func APIKey(expected string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader(apiKeyHeader)
		if key == "" || key != expected {
			response.WriteError(c, http.StatusUnauthorized, "unauthorized", "missing or invalid api key")
			c.Abort()
			return
		}

		c.Next()
	}
}
