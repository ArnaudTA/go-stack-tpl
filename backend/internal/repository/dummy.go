package repository

import (
	"context"
	"errors"

	"github.com/jmoiron/sqlx"

	"github.com/ia-generative/backend/internal/model"
)

var ErrNotFound = errors.New("not found")

type DummyRepository struct {
	db *sqlx.DB
}

func NewDummyRepository(db *sqlx.DB) *DummyRepository {
	return &DummyRepository{db: db}
}

func (r *DummyRepository) Upsert(ctx context.Context, d *model.User) error {
	// Simule une opération d'upsert
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO users (user_id, last_seen)
		VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET last_seen = EXCLUDED.last_seen
	`, d.ID, d.LastSeen)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
