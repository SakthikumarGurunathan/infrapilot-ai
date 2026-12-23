package repository

import (
	"context"
	"strings"
	"sync"

	"github.com/SakthikumarGurunathan/infrapilot-ai/services/core-service/internal/model"
)

type MemoryServerRepository struct {
	mu      sync.RWMutex
	servers map[string]model.Server
}

func NewMemoryServerRepository() *MemoryServerRepository {
	return &MemoryServerRepository{
		servers: make(map[string]model.Server),
	}
}

func (r *MemoryServerRepository) Create(
	ctx context.Context,
	server model.Server,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existing := range r.servers {
		if strings.EqualFold(existing.Hostname, server.Hostname) {
			return ErrDuplicate
		}
	}

	r.servers[server.ID] = server
	return nil
}

func (r *MemoryServerRepository) GetAll(
	ctx context.Context,
) ([]model.Server, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	servers := make([]model.Server, 0, len(r.servers))

	for _, server := range r.servers {
		servers = append(servers, server)
	}

	return servers, nil
}

func (r *MemoryServerRepository) GetByID(
	ctx context.Context,
	id string,
) (model.Server, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	server, exists := r.servers[id]
	if !exists {
		return model.Server{}, ErrNotFound
	}

	return server, nil
}

func (r *MemoryServerRepository) Update(
	ctx context.Context,
	server model.Server,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.servers[server.ID]; !exists {
		return ErrNotFound
	}

	for id, existing := range r.servers {
		if id != server.ID && strings.EqualFold(existing.Hostname, server.Hostname) {
			return ErrDuplicate
		}
	}

	r.servers[server.ID] = server
	return nil
}

func (r *MemoryServerRepository) Delete(
	ctx context.Context,
	id string,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.servers[id]; !exists {
		return ErrNotFound
	}

	delete(r.servers, id)
	return nil
}
