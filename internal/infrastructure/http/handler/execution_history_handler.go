package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

type ExecutionGetter interface {
	Execute(ctx context.Context, id string) (entity.Execution, error)
}

type ExecutionHistoryHandler struct {
	getter ExecutionGetter
}

func NewExecutionHistoryHandler(getter ExecutionGetter) *ExecutionHistoryHandler {
	return &ExecutionHistoryHandler{getter: getter}
}

type executionHistoryResponse struct {
	ID         string `json:"id"`
	Language   string `json:"language"`
	Status     string `json:"status"`
	ExitCode   int    `json:"exit_code"`
	DurationMS int64  `json:"duration_ms"`
	CPUUserMS  int64  `json:"cpu_user_ms"`
	CPUSysMS   int64  `json:"cpu_sys_ms"`
	MaxRSSKB   int64  `json:"max_rss_kb"`
	CodeSHA256 string `json:"code_sha256"`
	Truncated  bool   `json:"truncated"`
	CreatedAt  string `json:"created_at"`
}

// Get godoc
// @Summary Get an execution by ID
// @Description Returns execution metadata by ID. Code and output are not stored.
// @Tags executions
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Execution ID"
// @Success 200 {object} executionHistoryResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 429 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/executions/{id} [get]
func (h *ExecutionHistoryHandler) Get(c *gin.Context) {
	execution, err := h.getter.Execute(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeExecutionError(c, err)
		return
	}

	c.JSON(http.StatusOK, executionHistoryResponse{
		ID:         execution.ID,
		Language:   string(execution.Language),
		Status:     string(execution.Status),
		ExitCode:   execution.ExitCode,
		DurationMS: execution.DurationMS,
		CPUUserMS:  execution.CPUUserMS,
		CPUSysMS:   execution.CPUSysMS,
		MaxRSSKB:   execution.MaxRSSKB,
		CodeSHA256: execution.CodeSHA256,
		Truncated:  execution.Truncated,
		CreatedAt:  execution.CreatedAt.UTC().Format(time.RFC3339),
	})
}
