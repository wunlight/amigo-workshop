package catalog

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type SparepartRepository interface {
	Create(ctx context.Context, sp Sparepart) (Sparepart, error)
	List(ctx context.Context) ([]Sparepart, error)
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

func (r *PgSparepartRepository) List(ctx context.Context) ([]Sparepart, error) {
	const q = `
		SELECT
		  id, name, default_price, is_active, created_at, updated_at
		FROM spareparts
		WHERE is_active = TRUE
		ORDER BY name ASC`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, mapDBError(err)
	}
	defer rows.Close()

	spareparts := make([]Sparepart, 0)

	for rows.Next() {
		sp, err := scanSparepart(rows)
		if err != nil {
			return nil, err
		}

		spareparts = append(spareparts, sp)
	}

	return spareparts, nil
}

func (r *PgSparepartRepository) GetByID(ctx context.Context, id string) (Sparepart, error) {
	const q = `
		SELECT
			id, name, default_price, is_active, created_at, updated_at
		FROM spareparts
		WHERE id = $1 AND is_active = TRUE`

	return scanSparepart(r.db.QueryRowContext(ctx, q, id))
}

func (r *PgSparepartRepository) Update(ctx context.Context, id string, sp Sparepart) (Sparepart, error) {
	const q = `
		UPDATE spareparts
		SET
		  name = COALESCE($2, name),
			default_price = COALESCE($3, default_price),
			updated_at = NOW()
		WHERE id = $1 AND is_active = TRUE
		RETURNING id, name, default_price, is_active, created_at, updated_at`

	row := r.db.QueryRowContext(ctx, q, id, sp.Name, sp.DefaultPrice)
	return scanSparepart(row)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSparepart(row rowScanner) (Sparepart, error) {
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
