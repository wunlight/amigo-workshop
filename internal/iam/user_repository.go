package iam

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type UserRepository interface {
	GetByID(ctx context.Context, id string) (User, error)
	GetByUsername(ctx context.Context, username string) (User, error)
}

type PgUserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *PgUserRepository {
	return &PgUserRepository{db: db}
}

func (r *PgUserRepository) GetByID(ctx context.Context, id string) (User, error) {
	const q = `
		SELECT id, username, password_hash
		FROM users
		WHERE id = $1
		  AND is_active = TRUE`

	return scanUser(r.db.QueryRowContext(ctx, q, id))
}

func (r *PgUserRepository) GetByUsername(ctx context.Context, username string) (User, error) {
	const q = `
		SELECT id, username, password_hash
		FROM users
		WHERE username = $1
		  AND is_active = TRUE`

	return scanUser(r.db.QueryRowContext(ctx, q, username))
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(row rowScanner) (User, error) {
	var us User
	err := row.Scan(
		&us.ID,
		&us.Username,
		&us.PasswordHash,
	)
	if err != nil {
		return User{}, mapDBError(err)
	}
	return us, nil
}

func mapDBError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "22P02": // invalid format
			return ErrNotFound
		case "23505": // unique violation
			return ErrConflict
		}
	}
	return err
}
