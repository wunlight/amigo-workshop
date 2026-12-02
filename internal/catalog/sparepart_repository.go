package catalog

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type SparepartRepository interface {
	Create(ctx context.Context, sp Sparepart) (Sparepart, error)
	GetByID(ctx context.Context, id string) (Sparepart, error)
	Update(ctx context.Context, id string, sp Sparepart) (Sparepart, error)
}

type PgSparepartRepository struct {
	db *sql.DB
}

func NewSparepartRepo(db *sql.DB) *PgSparepartRepository {
	return &PgSparepartRepository{db: db}
}

func (r *PgSparepartRepository) Create(ctx context.Context, sp Sparepart) (Sparepart, error) {
	const q = `
		INSERT INTO spareparts (name, default_price)
		VALUES ($1, $2)
		RETURNING id, name, default_price, is_active, created_at, updated_at`

	row := r.db.QueryRowContext(ctx, q, sp.Name, sp.DefaultPrice)
	return scanSparepart(row)
}

func (r *PgSparepartRepository) GetByID(ctx context.Context, id string) (Sparepart, error) {
	const q = `
		SELECT
			id, name, default_price, is_active, created_at, updated_at
		FROM spareparts
		WHERE id = $1`

	return scanSparepart(r.db.QueryRowContext(ctx, q, id))
}

func (r *PgSparepartRepository) Update(ctx context.Context, id string, sp Sparepart) (Sparepart, error) {
	const q = `
		UPDATE spareparts
		SET
		  name = COALESCE($2, name),
			default_price = COALESCE($3, default_price),
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, default_price, is_active, created_at, updated_at`

	row := r.db.QueryRowContext(ctx, q, id, sp.Name, sp.DefaultPrice)
	return scanSparepart(row)
}

func scanSparepart(row *sql.Row) (Sparepart, error) {
	var sp Sparepart
	err := row.Scan(
		&sp.ID,
		&sp.Name,
		&sp.DefaultPrice,
		&sp.IsActive,
		&sp.CreatedAt,
		&sp.UpdatedAt,
	)
	if err != nil {
		return Sparepart{}, mapDBError(err)
	}
	return sp, nil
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
