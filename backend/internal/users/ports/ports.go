package ports

import (
	"context"

	"github.com/nonot/go-stack-tpl/backend/internal/users/domain"
)

type CreateUserInput struct {
	Email       string
	DisplayName string
}

type Repository interface {
	List(ctx context.Context) ([]domain.User, error)
	GetByID(ctx context.Context, id string) (*domain.User, error)
	Create(ctx context.Context, input CreateUserInput) (*domain.User, error)
	Delete(ctx context.Context, id string) error
}

type Cache interface {
	Get(ctx context.Context, id string) (*domain.User, bool, error)
	Set(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id string) error
}

type MetricsRecorder interface {
	ObserveUserOperation(operation string, success bool)
	ObserveUserCache(result string)
}
