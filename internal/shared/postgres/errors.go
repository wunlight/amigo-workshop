package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrInvalidInput = errors.New("invalid input")
	ErrConstraint   = errors.New("constraint violation")
	ErrUnavailable  = errors.New("database unavailable")
	ErrTimeout      = errors.New("database timeout")
	ErrInternal     = errors.New("database error")
)

func MapError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return errors.Join(ErrTimeout, err)
	}

	if errors.Is(err, context.Canceled) {
		return err
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case "23505":
			return errors.Join(ErrConflict, err)
		case "23503":
			return errors.Join(ErrConstraint, err)
		case "23502":
			return errors.Join(ErrInvalidInput, err)
		case "23514":
			return errors.Join(ErrInvalidInput, err)
		case "23P01":
			return errors.Join(ErrConflict, err)
		case "22P02":
			return errors.Join(ErrInvalidInput, err)
		case "22003":
			return errors.Join(ErrInvalidInput, err)
		case "22001":
			return errors.Join(ErrInvalidInput, err)
		case "22007":
			return errors.Join(ErrInvalidInput, err)
		case "08000", "08003", "08006":
			return errors.Join(ErrUnavailable, err)
		case "40001":
			return errors.Join(ErrConflict, err)
		case "40P01":
			return errors.Join(ErrConflict, err)
		}
	}

	return err
}
