package repository

import (
	"context"
	"errors"

	"github.com/SakthikumarGurunathan/infrapilot-ai/services/core-service/internal/model"
)

var (
	ErrNotFound  = errors.New("server not found")
	ErrDuplicate = errors.New("server hostname already exists")
)

type ServerRepository interface {
	Create(ctx context.Context, server model.Server) error

	GetAll(ctx context.Context) ([]model.Server, error)

	GetByID(ctx context.Context, id string) (model.Server, error)

	Update(ctx context.Context, server model.Server) error

	Delete(ctx context.Context, id string) error
}
