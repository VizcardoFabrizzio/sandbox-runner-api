package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type LanguageHandler struct {
	defaultTimeoutMS int
}

func NewLanguageHandler(defaultTimeoutMS int) *LanguageHandler {
	return &LanguageHandler{defaultTimeoutMS: defaultTimeoutMS}
}

type languagesResponse struct {
	Languages []languageInfo `json:"languages"`
}

type languageInfo struct {
	Name             string `json:"name"`
	Version          string `json:"version"`
	DefaultTimeoutMS int    `json:"default_timeout_ms"`
}

// List godoc
// @Summary List supported languages
// @Description Returns the languages available for execution.
// @Tags languages
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} languagesResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 429 {object} response.ErrorResponse
// @Router /api/v1/languages [get]
func (h *LanguageHandler) List(c *gin.Context) {
	c.JSON(http.StatusOK, languagesResponse{
		Languages: []languageInfo{
			{Name: "python", Version: "3.12", DefaultTimeoutMS: h.defaultTimeoutMS},
			{Name: "bash", Version: "5.2", DefaultTimeoutMS: h.defaultTimeoutMS},
			{Name: "go", Version: "1.27", DefaultTimeoutMS: h.defaultTimeoutMS},
		},
	})
}
