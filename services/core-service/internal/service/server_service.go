package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/SakthikumarGurunathan/infrapilot-ai/services/core-service/internal/model"
	"github.com/SakthikumarGurunathan/infrapilot-ai/services/core-service/internal/repository"
)

type ServerService struct {
	repo repository.ServerRepository
}

func NewServerService(
	repo repository.ServerRepository,
) *ServerService {
	return &ServerService{
		repo: repo,
	}
}

func (s *ServerService) CreateServer(
	ctx context.Context,
	req model.CreateServerRequest,
) (model.Server, error) {

	now := time.Now().UTC()

	server := model.Server{
		ID:        uuid.NewString(),
		Hostname:  req.Hostname,
		IPAddress: req.IPAddress,
		Status:    "unknown",
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.Create(ctx, server); err != nil {
		return model.Server{}, err
	}

	return server, nil
}

func (s *ServerService) GetAllServers(
	ctx context.Context,
) ([]model.Server, error) {
	return s.repo.GetAll(ctx)
}

func (s *ServerService) GetServerByID(
	ctx context.Context,
	id string,
) (model.Server, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ServerService) UpdateServer(
	ctx context.Context,
	id string,
	req model.UpdateServerRequest,
) (model.Server, error) {
	server, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return model.Server{}, err
	}

	server.Hostname = req.Hostname
	server.IPAddress = req.IPAddress
	server.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, server); err != nil {
		return model.Server{}, err
	}
	return server, nil
}

func (s *ServerService) DeleteServer(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
