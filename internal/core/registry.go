package core

import (
	"context"
	"sync"
	"sync/atomic"
)

type ModelInstance struct {
	ID             string
	Addr           string
	ModelID        string
	Weight         int
	IsHealthy      bool
	ActiveRequests int64
}

type Registry interface {
	PickInstance(ctx context.Context, modelID string) (*ModelInstance, error)
	UpdateStatus(ctx context.Context, instanceID string, healthy bool)
	Register(ctx context.Context, inst *ModelInstance)
	Unregister(ctx context.Context, instanceID string) error
	GetInstance(ctx context.Context, instanceID string) (*ModelInstance, error)
	ListInstances(ctx context.Context, modelID string) []*ModelInstance
}

type modelRegistry struct {
	mu        sync.RWMutex
	instances map[string]*ModelInstance
}

func NewRegistry() Registry {
	return &modelRegistry{
		instances: make(map[string]*ModelInstance),
	}
}

func (r *modelRegistry) Register(ctx context.Context, inst *ModelInstance) {
	r.mu.Lock()
	defer r.mu.Unlock()
	inst.IsHealthy = true
	inst.ActiveRequests = 0
	r.instances[inst.ID] = inst
}

func (r *modelRegistry) Unregister(ctx context.Context, instanceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.instances, instanceID)
	return nil
}

func (r *modelRegistry) UpdateStatus(ctx context.Context, instanceID string, healthy bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if inst, ok := r.instances[instanceID]; ok {
		inst.IsHealthy = healthy
	}
}

func (r *modelRegistry) GetInstance(ctx context.Context, instanceID string) (*ModelInstance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	inst, ok := r.instances[instanceID]
	if !ok {
		return nil, ErrInstanceNotFound
	}
	return inst, nil
}

func (r *modelRegistry) PickInstance(ctx context.Context, modelID string) (*ModelInstance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var candidates []*ModelInstance
	for _, inst := range r.instances {
		if inst.ModelID == modelID && inst.IsHealthy {
			candidates = append(candidates, inst)
		}
	}

	if len(candidates) == 0 {
		return nil, ErrNoHealthyInstance
	}

	var best *ModelInstance
	var minLoad int64 = 1<<63 - 1
	for _, inst := range candidates {
		load := atomic.LoadInt64(&inst.ActiveRequests)
		if load < minLoad {
			minLoad = load
			best = inst
		}
	}

	atomic.AddInt64(&best.ActiveRequests, 1)
	return best, nil
}

func (r *modelRegistry) ListInstances(ctx context.Context, modelID string) []*ModelInstance {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*ModelInstance
	for _, inst := range r.instances {
		if inst.ModelID == modelID {
			result = append(result, inst)
		}
	}
	return result
}

func (r *modelRegistry) IncrementRequest(instanceID string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if inst, ok := r.instances[instanceID]; ok {
		atomic.AddInt64(&inst.ActiveRequests, 1)
	}
}

func (r *modelRegistry) DecrementRequest(instanceID string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if inst, ok := r.instances[instanceID]; ok {
		atomic.AddInt64(&inst.ActiveRequests, -1)
	}
}