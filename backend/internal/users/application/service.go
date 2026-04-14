package application

import (
	"context"

	"github.com/nonot/go-stack-tpl/backend/internal/users/domain"
	"github.com/nonot/go-stack-tpl/backend/internal/users/ports"
)

type Service struct {
	repository ports.Repository
	cache      ports.Cache
	metrics    ports.MetricsRecorder
}

func NewService(repository ports.Repository, cache ports.Cache, metrics ports.MetricsRecorder) *Service {
	return &Service{
		repository: repository,
		cache:      cache,
		metrics:    metrics,
	}
}

func (s *Service) List(ctx context.Context) ([]domain.User, error) {
	users, err := s.repository.List(ctx)
	s.metrics.ObserveUserOperation("list", err == nil)
	return users, err
}

func (s *Service) Get(ctx context.Context, id string) (*domain.User, error) {
	user, hit, err := s.cache.Get(ctx, id)
	if err != nil {
		s.metrics.ObserveUserCache("error")
	} else if hit {
		s.metrics.ObserveUserCache("hit")
		s.metrics.ObserveUserOperation("get", true)
		user.CacheHit = true
		return user, nil
	} else {
		s.metrics.ObserveUserCache("miss")
	}

	user, err = s.repository.GetByID(ctx, id)
	if err != nil {
		s.metrics.ObserveUserOperation("get", false)
		return nil, err
	}

	user.CacheHit = false
	_ = s.cache.Set(ctx, user)
	s.metrics.ObserveUserOperation("get", true)
	return user, nil
}

func (s *Service) Create(ctx context.Context, input ports.CreateUserInput) (*domain.User, error) {
	user, err := s.repository.Create(ctx, input)
	if err != nil {
		s.metrics.ObserveUserOperation("create", false)
		return nil, err
	}

	user.CacheHit = false
	_ = s.cache.Set(ctx, user)
	s.metrics.ObserveUserOperation("create", true)
	return user, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	err := s.repository.Delete(ctx, id)
	if err != nil {
		s.metrics.ObserveUserOperation("delete", false)
		return err
	}

	_ = s.cache.Delete(ctx, id)
	s.metrics.ObserveUserOperation("delete", true)
	return nil
}
