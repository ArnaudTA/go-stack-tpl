package service

import (
	"context"
	"errors"

	"time"

	"go.uber.org/zap"

	"github.com/ia-generative/backend/internal/cache"
	"github.com/ia-generative/backend/internal/config"
	"github.com/ia-generative/backend/internal/model"
	"github.com/ia-generative/backend/internal/repository"
)

type DummyService struct {
	repo     *repository.DummyRepository
	cache    *cache.Redis
	emailSvc *EmailService
	logger   *zap.Logger
	cfg      *config.Config
}

var ErrHardwareAttestationRequired = errors.New("hardware attestation required")

func NewDummyService(repo *repository.DummyRepository, cache *cache.Redis, logger *zap.Logger, cfg *config.Config) *DummyService {
	return &DummyService{repo: repo, cache: cache, logger: logger, cfg: cfg}
}

// NewDummyServiceWithConfig crée un DummyService avec la configuration complète (email, etc.)
func NewDummyServiceWithConfig(repo *repository.DummyRepository, cache *cache.Redis, emailSvc *EmailService, logger *zap.Logger, cfg *config.Config) *DummyService {
	return &DummyService{
		repo:     repo,
		cache:    cache,
		emailSvc: emailSvc,
		logger:   logger,
		cfg:      cfg,
	}
}

// ─── Enrollment Policy Engine ────────────────────────────────────────────────

// TimestampRequest contient la requête pour obtenir un timestamp.
type TimestampRequest struct {
	UserID string
}

func (s *DummyService) Timestamp(ctx context.Context, req *TimestampRequest) string {
	now := time.Now()

	if req.UserID != "" {
		s.logger.Info("Received timestamp request", zap.String("user_id", req.UserID), zap.Time("timestamp", now))
		s.TouchLastSeen(ctx, req.UserID)
	}

	return now.Format(time.RFC3339)
}

func (s *DummyService) TouchLastSeen(ctx context.Context, UserID string) error {
	user := &model.User{
		ID:       UserID,
		LastSeen: time.Now(),
	}
	if err := s.repo.Upsert(ctx, user); err != nil {
		return err
	}
	_ = s.cache.SetUser(ctx, UserID, user)
	return nil
}

// helper
func stringOrDefault(s *string, def string) string {
	if s != nil && *s != "" {
		return *s
	}
	return def
}
