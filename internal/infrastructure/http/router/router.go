package router

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/handler"
)

type Dependencies struct {
	Log              *slog.Logger
	DB               handler.Pinger
	Executor         handler.Executor
	MaxBodyBytes     int64
	DefaultTimeoutMS int
}

func New(deps Dependencies) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(requestLogger(logOrDefault(deps.Log)))

	ready := handler.NewReadyHandler(deps.DB)
	executions := handler.NewExecutionHandler(deps.Executor, deps.MaxBodyBytes)
	languages := handler.NewLanguageHandler(deps.DefaultTimeoutMS)

	r.GET("/health", handler.Health)
	r.GET("/ready", ready.Ready)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	api.POST("/executions", executions.Execute)
	api.GET("/languages", languages.List)

	return r
}

func logOrDefault(log *slog.Logger) *slog.Logger {
	if log == nil {
		return slog.Default()
	}
	return log
}

func requestLogger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		log.Info("request completed",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}
}
