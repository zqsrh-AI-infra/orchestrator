package core

import (
	"context"

	"go.uber.org/zap"
)

type Scheduler interface {
	Schedule(ctx context.Context, modelID string) (*ModelInstance, error)
	Release(ctx context.Context, instanceID string)
}

type leastLoadScheduler struct {
	registry Registry
	logger   *zap.Logger
}

func NewScheduler(registry Registry, logger *zap.Logger) Scheduler {
	return &leastLoadScheduler{
		registry: registry,
		logger:   logger,
	}
}

func (s *leastLoadScheduler) Schedule(ctx context.Context, modelID string) (*ModelInstance, error) {
	inst, err := s.registry.PickInstance(ctx, modelID)
	if err != nil {
		s.logger.Error("Failed to schedule instance",
			zap.String("model_id", modelID),
			zap.Error(err))
		return nil, err
	}

	s.logger.Debug("Scheduled instance",
		zap.String("instance_id", inst.ID),
		zap.String("model_id", modelID),
		zap.Int64("active_requests", inst.ActiveRequests))

	return inst, nil
}

func (s *leastLoadScheduler) Release(ctx context.Context, instanceID string) {
	if inst, err := s.registry.GetInstance(ctx, instanceID); err == nil {
		inst.ActiveRequests--
		if inst.ActiveRequests < 0 {
			inst.ActiveRequests = 0
		}
		s.logger.Debug("Released instance",
			zap.String("instance_id", instanceID),
			zap.Int64("active_requests", inst.ActiveRequests))
	}
}