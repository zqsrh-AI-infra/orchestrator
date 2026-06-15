package core

import (
	"context"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
)

type HealthChecker struct {
	registry      Registry
	logger        *zap.Logger
	client        *http.Client
	failCount     map[string]int
	failCountMu   sync.Mutex
	checkInterval time.Duration
	maxFailures   int
}

func NewHealthChecker(registry Registry, logger *zap.Logger) *HealthChecker {
	return &HealthChecker{
		registry: registry,
		logger:   logger,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
		failCount:     make(map[string]int),
		checkInterval: 5 * time.Second,
		maxFailures:   2,
	}
}

func (h *HealthChecker) Start(ctx context.Context) {
	h.logger.Info("Health checker started")
	ticker := time.NewTicker(h.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			h.checkAll(ctx)
		case <-ctx.Done():
			h.logger.Info("Health checker stopped")
			return
		}
	}
}

func (h *HealthChecker) checkAll(ctx context.Context) {
	h.logger.Debug("Running health check cycle")

	healthyCount := 0
	unhealthyCount := 0

	for _, inst := range h.registry.ListInstances(ctx, "") {
		healthy, err := h.ping(ctx, inst.Addr)
		if err != nil {
			h.logger.Warn("Health check failed",
				zap.String("instance_id", inst.ID),
				zap.String("addr", inst.Addr),
				zap.Error(err))
		}

		if healthy {
			h.failCountMu.Lock()
			h.failCount[inst.ID] = 0
			h.failCountMu.Unlock()

			if !inst.IsHealthy {
				h.registry.UpdateStatus(ctx, inst.ID, true)
				h.logger.Info("Instance marked healthy",
					zap.String("instance_id", inst.ID))
			}
			healthyCount++
		} else {
			h.failCountMu.Lock()
			h.failCount[inst.ID]++
			failCount := h.failCount[inst.ID]
			h.failCountMu.Unlock()

			if failCount >= h.maxFailures && inst.IsHealthy {
				h.registry.UpdateStatus(ctx, inst.ID, false)
				h.logger.Warn("Instance marked unhealthy",
					zap.String("instance_id", inst.ID),
					zap.Int("fail_count", failCount))
			}
			unhealthyCount++
		}
	}

	h.logger.Debug("Health check cycle completed",
		zap.Int("healthy", healthyCount),
		zap.Int("unhealthy", unhealthyCount))
}

func (h *HealthChecker) ping(ctx context.Context, addr string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr+"/health", nil)
	if err != nil {
		return false, err
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}