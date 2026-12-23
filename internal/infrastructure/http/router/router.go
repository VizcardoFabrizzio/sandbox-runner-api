package router

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/handler"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/middleware"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/platform/metrics"
)

type Dependencies struct {
	Log                *slog.Logger
	DB                 handler.Pinger
	Executor           handler.Executor
	History            handler.ExecutionGetter
	MaxBodyBytes       int64
	DefaultTimeoutMS   int
	APIKey             string
	RateLimitPerMinute int
	MaxConcurrency     int
	Metrics            *metrics.Metrics
}

func New(deps Dependencies) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestLogger(deps.Log))
	r.Use(middleware.Metrics(deps.Metrics))

	ready := handler.NewReadyHandler(deps.DB)
	executions := handler.NewExecutionHandler(deps.Executor, deps.MaxBodyBytes)
	history := handler.NewExecutionHistoryHandler(deps.History)
	languages := handler.NewLanguageHandler(deps.DefaultTimeoutMS)
	metricsHandler := handler.NewMetricsHandler(deps.Metrics.Handler())

	r.GET("/health", handler.Health)
	r.GET("/ready", ready.Ready)
	r.GET("/metrics", middleware.APIKey(deps.APIKey), metricsHandler.Metrics)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	api.Use(middleware.APIKey(deps.APIKey))
	api.Use(middleware.RateLimit(deps.RateLimitPerMinute, deps.Metrics))
	api.POST("/executions", middleware.ConcurrencyLimit(deps.MaxConcurrency, deps.Metrics), executions.Execute)
	api.GET("/executions/:id", history.Get)
	api.GET("/languages", languages.List)

	return r
}
