package catalog

import (
	"context"
	"database/sql"
)

type OperationRepository interface {
	Create(ctx context.Context, sp Operation) (Operation, error)
	List(ctx context.Context) ([]Operation, error)
	GetByID(ctx context.Context, id string) (Operation, error)
	Update(ctx context.Context, id string, sp Operation) (Operation, error)
}

type PgOperationRepository struct {
	db *sql.DB
}

func NewOperationRepo(db *sql.DB) *PgOperationRepository {
	return &PgOperationRepository{db: db}
}

func (r *PgOperationRepository) Create(ctx context.Context, sp Operation) (Operation, error) {
	const q = `
		INSERT INTO operations (name, default_price)
		VALUES ($1, $2)
		RETURNING id, name, default_price, is_active, created_at, updated_at`

	row := r.db.QueryRowContext(ctx, q, sp.Name, sp.DefaultPrice)
	return scanOperation(row)
}

func (r *PgOperationRepository) List(ctx context.Context) ([]Operation, error) {
	const q = `
		SELECT
		  id, name, default_price, is_active, created_at, updated_at
		FROM operations
		WHERE is_active = TRUE
		ORDER BY name ASC`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, mapDBError(err)
	}
	defer rows.Close()

	operations := make([]Operation, 0)

	for rows.Next() {
		sp, err := scanOperation(rows)
		if err != nil {
			return nil, err
		}

		operations = append(operations, sp)
	}

	return operations, nil
}

func (r *PgOperationRepository) GetByID(ctx context.Context, id string) (Operation, error) {
	const q = `
		SELECT
			id, name, default_price, is_active, created_at, updated_at
		FROM operations
		WHERE id = $1 AND is_active = TRUE`

	return scanOperation(r.db.QueryRowContext(ctx, q, id))
}

func (r *PgOperationRepository) Update(ctx context.Context, id string, sp Operation) (Operation, error) {
	const q = `
		UPDATE operations
		SET
		  name = COALESCE($2, name),
			default_price = COALESCE($3, default_price),
			updated_at = NOW()
		WHERE id = $1 AND is_active = TRUE
		RETURNING id, name, default_price, is_active, created_at, updated_at`

	row := r.db.QueryRowContext(ctx, q, id, sp.Name, sp.DefaultPrice)
	return scanOperation(row)
}

func scanOperation(row rowScanner) (Operation, error) {
	var sp Operation
	err := row.Scan(
		&sp.ID,
		&sp.Name,
		&sp.DefaultPrice,
		&sp.IsActive,
		&sp.CreatedAt,
		&sp.UpdatedAt,
	)
	if err != nil {
		return Operation{}, mapDBError(err)
	}
	return sp, nil
}
