package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/response"
)

func writeBindError(c *gin.Context, err error) {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		response.WriteError(c, http.StatusRequestEntityTooLarge, "code_too_large", "request body exceeds the maximum size")
		return
	}

	response.WriteError(c, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
}

func writeExecutionError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, entity.ErrEmptyCode):
		response.WriteError(c, http.StatusUnprocessableEntity, "validation_error", "code is required")
	case errors.Is(err, entity.ErrCodeTooLarge):
		response.WriteError(c, http.StatusRequestEntityTooLarge, "code_too_large", "code exceeds the maximum size")
	case errors.Is(err, entity.ErrUnsupportedLanguage):
		response.WriteError(c, http.StatusUnprocessableEntity, "unsupported_language", "unsupported language; use: python, bash, go")
	case errors.Is(err, entity.ErrExecutionNotFound):
		response.WriteError(c, http.StatusNotFound, "execution_not_found", "execution not found")
	case errors.Is(err, entity.ErrRunnerUnavailable):
		response.WriteError(c, http.StatusServiceUnavailable, "runner_unavailable", "runner is not available")
	default:
		response.WriteError(c, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
