package api

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"

	"modelflow-orchestrator/internal/core"
	"modelflow-orchestrator/internal/inference"
)

type Router struct {
	engine   *gin.Engine
	handler  *InferenceHandler
	logger   *zap.Logger
}

func NewRouter(registry core.Registry, client *inference.Client, logger *zap.Logger, scheduler core.Scheduler) *Router {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()

	engine.Use(gin.Recovery())
	engine.Use(requestLogger(logger))

	handler := NewInferenceHandler(registry, client, logger, scheduler)

	return &Router{
		engine:  engine,
		handler: handler,
		logger:  logger,
	}
}

func (r *Router) SetupRoutes() {
	r.engine.GET("/health", r.handler.Health)

	r.engine.GET("/metrics", gin.WrapH(promhttp.Handler()))

	internal := r.engine.Group("/internal")
	{
		internal.POST("/register", r.handler.RegisterInstance)
		internal.DELETE("/register/:id", r.handler.UnregisterInstance)
		internal.GET("/instances", r.handler.ListInstances)
	}

	r.engine.POST("/infer", r.handler.Infer)
}

func (r *Router) Engine() *gin.Engine {
	return r.engine
}

func requestLogger(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}