package sparepart

import (
	"context"
	"database/sql"
	"errors"

	"github.com/wunlight/amigo/internal/shared/postgres"
)

type Repository interface {
	Insert(ctx context.Context, payload SparepartPayload) (SparepartRecord, error)
	List(ctx context.Context, search string) ([]SparepartRecord, error)
	GetByID(ctx context.Context, id string) (SparepartRecord, error)
	Update(ctx context.Context, id string, payload SparepartPayload) (SparepartRecord, error)
	Activate(ctx context.Context, id string) (SparepartRecord, error)
	Deactivate(ctx context.Context, id string) (SparepartRecord, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Insert(ctx context.Context, payload SparepartPayload) (SparepartRecord, error) {
	const query = `
		INSERT INTO spareparts (name, default_price)
		VALUES ($1, $2)
		RETURNING
			id, name, default_price, is_active, created_at, updated_at`
	var spRec SparepartRecord

	if err := r.db.QueryRowContext(ctx, query, payload.Name, payload.DefaultPrice).Scan(
		&spRec.ID,
		&spRec.Name,
		&spRec.DefaultPrice,
		&spRec.IsActive,
		&spRec.CreatedAt,
		&spRec.UpdatedAt,
	); err != nil {
		return SparepartRecord{}, mapError(err)
	}

	return spRec, nil
}

func (r *repository) List(ctx context.Context, search string) ([]SparepartRecord, error) {
	query := `
		SELECT
			id, name, default_price, is_active, created_at, updated_at
		FROM spareparts
		WHERE is_active = TRUE
		  AND ($1 = '' OR name ILIKE '%' || $1 || '%')
    ORDER BY name ASC`

	rows, err := r.db.QueryContext(ctx, query, search)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	spareparts := make([]SparepartRecord, 0)

	for rows.Next() {
		var sp SparepartRecord
		if err := rows.Scan(
			&sp.ID,
			&sp.Name,
			&sp.DefaultPrice,
			&sp.IsActive,
			&sp.CreatedAt,
			&sp.UpdatedAt,
		); err != nil {
			return nil, mapError(err)
		}

		spareparts = append(spareparts, sp)
	}

	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}

	return spareparts, nil
}

func (r *repository) GetByID(ctx context.Context, id string) (SparepartRecord, error) {
	const query = `
		SELECT
			id, name, default_price, is_active, created_at, updated_at
		FROM spareparts
		WHERE id = $1
		  AND is_active = TRUE`
	var spRec SparepartRecord

	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&spRec.ID,
		&spRec.Name,
		&spRec.DefaultPrice,
		&spRec.IsActive,
		&spRec.CreatedAt,
		&spRec.UpdatedAt,
	); err != nil {
		return SparepartRecord{}, mapError(err)
	}

	return spRec, nil
}

func (r *repository) Update(ctx context.Context, id string, payload SparepartPayload) (SparepartRecord, error) {
	const query = `
		UPDATE spareparts
		SET
		  name = COALESCE($2, name),
			default_price = COALESCE($3, default_price),
			updated_at = NOW()
		WHERE id = $1
		  AND is_active = TRUE
		RETURNING
		  id, name, default_price, is_active, created_at, updated_at`
	var spRec SparepartRecord

	if err := r.db.QueryRowContext(ctx, query, id, payload.Name, payload.DefaultPrice).Scan(
		&spRec.ID,
		&spRec.Name,
		&spRec.DefaultPrice,
		&spRec.IsActive,
		&spRec.CreatedAt,
		&spRec.UpdatedAt,
	); err != nil {
		return SparepartRecord{}, mapError(err)
	}

	return spRec, nil
}

func (r *repository) Activate(ctx context.Context, id string) (SparepartRecord, error) {
	const query = `
		UPDATE spareparts
		SET
			is_active = TRUE,
			updated_at = NOW()
		WHERE id = $1
		  AND is_active = FALSE
		RETURNING
			id, name, default_price, is_active, created_at, updated_at`

	var spRec SparepartRecord

	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&spRec.ID,
		&spRec.Name,
		&spRec.DefaultPrice,
		&spRec.IsActive,
		&spRec.CreatedAt,
		&spRec.UpdatedAt,
	); err != nil {
		return SparepartRecord{}, mapError(err)
	}

	return spRec, nil
}

func (r *repository) Deactivate(ctx context.Context, id string) (SparepartRecord, error) {
	const query = `
		UPDATE spareparts
		SET
			is_active = FALSE,
			updated_at = NOW()
		WHERE id = $1
		  AND is_active = TRUE
		RETURNING
			id, name, default_price, is_active, created_at, updated_at`

	var spRec SparepartRecord

	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&spRec.ID,
		&spRec.Name,
		&spRec.DefaultPrice,
		&spRec.IsActive,
		&spRec.CreatedAt,
		&spRec.UpdatedAt,
	); err != nil {
		return SparepartRecord{}, mapError(err)
	}

	return spRec, nil
}

func mapError(err error) error {
	err = postgres.MapError(err)

	switch {
	case errors.Is(err, postgres.ErrConflict):
		return ErrConflict
	case errors.Is(err, postgres.ErrNotFound):
		return ErrNotFound
	default:
		return err
	}
}
