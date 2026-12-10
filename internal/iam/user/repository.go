package user

import (
	"context"
	"database/sql"
	"errors"

	"github.com/wunlight/amigo/internal/shared/postgres"
)

type Repository interface {
	GetByID(ctx context.Context, id string) (UserRecord, error)
	GetByUsername(ctx context.Context, username string) (UserRecord, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetByID(ctx context.Context, id string) (UserRecord, error) {
	const query = `
		SELECT id, username, password_hash
		FROM users
		WHERE id = $1
		  AND is_active = TRUE`
	var userRec UserRecord

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&userRec.ID,
		&userRec.Username,
		&userRec.PasswordHash,
	)
	if err != nil {
		return UserRecord{}, mapError(err)
	}

	return userRec, nil
}

func (r *repository) GetByUsername(ctx context.Context, username string) (UserRecord, error) {
	const query = `
		SELECT id, username, password_hash
		FROM users
		WHERE username = $1
		  AND is_active = TRUE`
	var userRec UserRecord

	err := r.db.QueryRowContext(ctx, query, username).Scan(
		&userRec.ID,
		&userRec.Username,
		&userRec.PasswordHash,
	)
	if err != nil {
		return UserRecord{}, mapError(err)
	}

	return userRec, nil
}

func mapError(err error) error {
	err = postgres.MapError(err)

	switch {
	case errors.Is(err, postgres.ErrNotFound):
		return ErrNotFound
	default:
		return err
	}
}
