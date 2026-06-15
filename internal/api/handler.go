package api

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"modelflow-orchestrator/internal/core"
	"modelflow-orchestrator/internal/inference"
	"modelflow-orchestrator/internal/metrics"
)

var semaphore = make(chan struct{}, 1000)

type InferenceHandler struct {
	registry  core.Registry
	client    *inference.Client
	logger    *zap.Logger
	scheduler core.Scheduler
}

func NewInferenceHandler(registry core.Registry, client *inference.Client, logger *zap.Logger, scheduler core.Scheduler) *InferenceHandler {
	return &InferenceHandler{
		registry:  registry,
		client:    client,
		logger:    logger,
		scheduler: scheduler,
	}
}

func (h *InferenceHandler) Infer(c *gin.Context) {
	semaphore <- struct{}{}
	defer func() { <-semaphore }()

	metrics.ActiveInferenceTasks.Inc()
	defer metrics.ActiveInferenceTasks.Dec()

	var req inference.InferenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	start := time.Now()

	inst, err := h.scheduler.Schedule(ctx, req.ModelID)
	if err != nil {
		h.logger.Error("Failed to schedule inference",
			zap.String("model_id", req.ModelID),
			zap.Error(err))
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "no healthy instance available"})
		return
	}
	defer h.scheduler.Release(ctx, inst.ID)

	resp, err := h.client.Infer(ctx, inst.Addr, &req)
	if err != nil {
		h.logger.Error("Inference failed",
			zap.String("instance_id", inst.ID),
			zap.String("model_id", req.ModelID),
			zap.Error(err))
		metrics.InstanceErrorRate.WithLabelValues(inst.ID, "inference_error").Inc()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "inference failed"})
		return
	}

	latency := time.Since(start).Seconds()
	metrics.RequestLatency.WithLabelValues(req.ModelID, inst.ID).Observe(latency)

	c.JSON(http.StatusOK, resp)
}

func (h *InferenceHandler) RegisterInstance(c *gin.Context) {
	var req struct {
		ID      string `json:"id" binding:"required"`
		Addr    string `json:"addr" binding:"required"`
		ModelID string `json:"model_id" binding:"required"`
		Weight  int    `json:"weight"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	inst := &core.ModelInstance{
		ID:      req.ID,
		Addr:    req.Addr,
		ModelID: req.ModelID,
		Weight:  req.Weight,
	}

	h.registry.Register(c.Request.Context(), inst)
	metrics.RegistryInstances.Inc()
	metrics.InstanceHealthy.WithLabelValues(inst.ID, inst.ModelID).Set(1)

	h.logger.Info("Instance registered",
		zap.String("instance_id", inst.ID),
		zap.String("model_id", inst.ModelID),
		zap.String("addr", inst.Addr))

	c.JSON(http.StatusOK, gin.H{"status": "registered"})
}

func (h *InferenceHandler) UnregisterInstance(c *gin.Context) {
	instanceID := c.Param("id")

	if err := h.registry.Unregister(c.Request.Context(), instanceID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "instance not found"})
		return
	}

	metrics.RegistryInstances.Dec()
	metrics.InstanceHealthy.WithLabelValues(instanceID, "").Set(0)

	h.logger.Info("Instance unregistered", zap.String("instance_id", instanceID))
	c.JSON(http.StatusOK, gin.H{"status": "unregistered"})
}

func (h *InferenceHandler) ListInstances(c *gin.Context) {
	modelID := c.Query("model_id")
	instances := h.registry.ListInstances(c.Request.Context(), modelID)

	result := make([]map[string]interface{}, len(instances))
	for i, inst := range instances {
		result[i] = map[string]interface{}{
			"id":              inst.ID,
			"addr":            inst.Addr,
			"model_id":        inst.ModelID,
			"weight":          inst.Weight,
			"is_healthy":      inst.IsHealthy,
			"active_requests": inst.ActiveRequests,
		}
	}

	c.JSON(http.StatusOK, gin.H{"instances": result})
}

func (h *InferenceHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

func parseIntParam(c *gin.Context, name string, defaultVal int) int {
	if val := c.Param(name); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}

func AcquireSemaphore() {
	semaphore <- struct{}{}
}

func ReleaseSemaphore() {
	<-semaphore
}

func GetActiveRequests(ctx context.Context, registry core.Registry, instanceID string) (int64, error) {
	inst, err := registry.GetInstance(ctx, instanceID)
	if err != nil {
		return 0, err
	}
	return inst.ActiveRequests, nil
}