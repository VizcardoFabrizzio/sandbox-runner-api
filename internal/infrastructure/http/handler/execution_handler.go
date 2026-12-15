package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/application/usecase"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

type Executor interface {
	Execute(ctx context.Context, input usecase.ExecuteSnippetInput) (entity.Result, error)
}

type ExecutionHandler struct {
	executor     Executor
	maxBodyBytes int64
}

func NewExecutionHandler(executor Executor, maxBodyBytes int64) *ExecutionHandler {
	return &ExecutionHandler{
		executor:     executor,
		maxBodyBytes: maxBodyBytes,
	}
}

type executeRequest struct {
	Language  string `json:"language"`
	Code      string `json:"code"`
	TimeoutMS int    `json:"timeout_ms"`
	MemoryMB  int    `json:"memory_mb"`
}

type executeResponse struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	ExitCode   int    `json:"exit_code"`
	DurationMS int64  `json:"duration_ms"`
	CPUUserMS  int64  `json:"cpu_user_ms"`
	CPUSysMS   int64  `json:"cpu_sys_ms"`
	MaxRSSKB   int64  `json:"max_rss_kb"`
	TimedOut   bool   `json:"timed_out"`
	Truncated  bool   `json:"truncated"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Execute godoc
// @Summary Execute a code snippet
// @Description Runs a code snippet with the selected language and resource limits.
// @Tags executions
// @Accept json
// @Produce json
// @Param request body executeRequest true "Execution request"
// @Success 200 {object} executeResponse
// @Failure 400 {object} errorResponse
// @Failure 413 {object} errorResponse
// @Failure 422 {object} errorResponse
// @Failure 503 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /api/v1/executions [post]
func (h *ExecutionHandler) Execute(c *gin.Context) {
	if h.maxBodyBytes > 0 {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxBodyBytes)
	}

	var req executeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c, err)
		return
	}

	result, err := h.executor.Execute(c.Request.Context(), usecase.ExecuteSnippetInput{
		Language:  req.Language,
		Code:      req.Code,
		TimeoutMS: req.TimeoutMS,
		MemoryMB:  req.MemoryMB,
	})
	if err != nil {
		writeExecutionError(c, err)
		return
	}

	c.JSON(http.StatusOK, executeResponse{
		ID:         result.ID,
		Status:     string(result.Status),
		Stdout:     result.Stdout,
		Stderr:     result.Stderr,
		ExitCode:   result.ExitCode,
		DurationMS: result.DurationMS,
		CPUUserMS:  result.CPUUserMS,
		CPUSysMS:   result.CPUSysMS,
		MaxRSSKB:   result.MaxRSSKB,
		TimedOut:   result.TimedOut,
		Truncated:  result.Truncated,
	})
}

func writeBindError(c *gin.Context, err error) {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		writeError(c, http.StatusRequestEntityTooLarge, "code_too_large", "request body exceeds the maximum size")
		return
	}

	writeError(c, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
}

func writeExecutionError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, entity.ErrEmptyCode):
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "code is required")
	case errors.Is(err, entity.ErrCodeTooLarge):
		writeError(c, http.StatusRequestEntityTooLarge, "code_too_large", "code exceeds the maximum size")
	case errors.Is(err, entity.ErrUnsupportedLanguage):
		writeError(c, http.StatusUnprocessableEntity, "unsupported_language", "unsupported language; use: python, bash, go")
	case errors.Is(err, entity.ErrRunnerUnavailable):
		writeError(c, http.StatusServiceUnavailable, "runner_unavailable", "runner is not available")
	default:
		writeError(c, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}

func writeError(c *gin.Context, status int, code string, message string) {
	c.JSON(status, errorResponse{
		Error: errorBody{
			Code:    code,
			Message: message,
		},
	})
}
