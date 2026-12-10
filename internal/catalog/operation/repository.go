package operation

import (
	"context"
	"database/sql"
	"errors"

	"github.com/wunlight/amigo/internal/shared/postgres"
)

type Repository interface {
	Insert(ctx context.Context, payload OperationPayload) (OperationRecord, error)
	List(ctx context.Context, search string) ([]OperationRecord, error)
	GetByID(ctx context.Context, id string) (OperationRecord, error)
	Update(ctx context.Context, id string, payload OperationPayload) (OperationRecord, error)
	Activate(ctx context.Context, id string) (OperationRecord, error)
	Deactivate(ctx context.Context, id string) (OperationRecord, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *repository {
	return &repository{db: db}
}

func (r *repository) Insert(ctx context.Context, payload OperationPayload) (OperationRecord, error) {
	const query = `
		INSERT INTO operations (name, default_price)
		VALUES ($1, $2)
		RETURNING
			id, name, default_price, is_active, created_at, updated_at`
	var opRec OperationRecord

	if err := r.db.QueryRowContext(ctx, query, payload.Name, payload.DefaultPrice).Scan(
		&opRec.ID,
		&opRec.Name,
		&opRec.DefaultPrice,
		&opRec.IsActive,
		&opRec.CreatedAt,
		&opRec.UpdatedAt,
	); err != nil {
		return OperationRecord{}, mapError(err)
	}

	return opRec, nil
}

func (r *repository) List(ctx context.Context, search string) ([]OperationRecord, error) {
	query := `
		SELECT
			id, name, default_price, is_active, created_at, updated_at
		FROM operations
		WHERE is_active = TRUE
		  AND ($1 = '' OR name ILIKE '%' || $1 || '%')
    ORDER BY name ASC`

	query += ` ORDER BY name ASC`

	rows, err := r.db.QueryContext(ctx, query, search)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	operations := make([]OperationRecord, 0)

	for rows.Next() {
		var op OperationRecord
		if err := rows.Scan(
			&op.ID,
			&op.Name,
			&op.DefaultPrice,
			&op.IsActive,
			&op.CreatedAt,
			&op.UpdatedAt,
		); err != nil {
			return nil, mapError(err)
		}

		operations = append(operations, op)
	}

	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}

	return operations, nil
}

func (r *repository) GetByID(ctx context.Context, id string) (OperationRecord, error) {
	const query = `
		SELECT
			id, name, default_price, is_active, created_at, updated_at
		FROM operations
		WHERE id = $1
		  AND is_active = TRUE`
	var opRec OperationRecord

	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&opRec.ID,
		&opRec.Name,
		&opRec.DefaultPrice,
		&opRec.IsActive,
		&opRec.CreatedAt,
		&opRec.UpdatedAt,
	); err != nil {
		return OperationRecord{}, mapError(err)
	}

	return opRec, nil
}

func (r *repository) Update(ctx context.Context, id string, payload OperationPayload) (OperationRecord, error) {
	const query = `
		UPDATE operations
		SET
		  name = COALESCE($2, name),
			default_price = COALESCE($3, default_price),
			updated_at = NOW()
		WHERE id = $1
		  AND is_active = TRUE
		RETURNING
		  id, name, default_price, is_active, created_at, updated_at`
	var opRec OperationRecord

	if err := r.db.QueryRowContext(ctx, query, id, payload.Name, payload.DefaultPrice).Scan(
		&opRec.ID,
		&opRec.Name,
		&opRec.DefaultPrice,
		&opRec.IsActive,
		&opRec.CreatedAt,
		&opRec.UpdatedAt,
	); err != nil {
		return OperationRecord{}, mapError(err)
	}

	return opRec, nil
}

func (r *repository) Activate(ctx context.Context, id string) (OperationRecord, error) {
	const query = `
		UPDATE operations
		SET
			is_active = TRUE,
			updated_at = NOW()
		WHERE id = $1
		  AND is_active = FALSE
		RETURNING
			id, name, default_price, is_active, created_at, updated_at`

	var opRec OperationRecord

	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&opRec.ID,
		&opRec.Name,
		&opRec.DefaultPrice,
		&opRec.IsActive,
		&opRec.CreatedAt,
		&opRec.UpdatedAt,
	); err != nil {
		return OperationRecord{}, mapError(err)
	}

	return opRec, nil
}

func (r *repository) Deactivate(ctx context.Context, id string) (OperationRecord, error) {
	const query = `
		UPDATE operations
		SET
			is_active = FALSE,
			updated_at = NOW()
		WHERE id = $1
		  AND is_active = TRUE
		RETURNING
			id, name, default_price, is_active, created_at, updated_at`

	var opRec OperationRecord

	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&opRec.ID,
		&opRec.Name,
		&opRec.DefaultPrice,
		&opRec.IsActive,
		&opRec.CreatedAt,
		&opRec.UpdatedAt,
	); err != nil {
		return OperationRecord{}, mapError(err)
	}

	return opRec, nil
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
