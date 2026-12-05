package sale

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type SaleRepository interface {
	CreateCompleted(ctx context.Context, input Sale) (Sale, error)
	GetByID(ctx context.Context, id string) (Sale, error)
	GetByIdempotencyKey(ctx context.Context, key string) (Sale, error)
	List(ctx context.Context) ([]Sale, error)
	Void(ctx context.Context, saleID, userId, reason string) error
}

type PgSaleRepository struct {
	db *sql.DB
}

func NewSaleRepository(db *sql.DB) *PgSaleRepository {
	return &PgSaleRepository{db: db}
}

func (r *PgSaleRepository) CreateCompleted(ctx context.Context, input Sale) (Sale, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Sale{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	var saleID string

	const q = `
		INSERT INTO sales (
			idempotency_key,
			payment_method,
			total_amount,
			notes,
			created_by
		)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (idempotency_key) DO NOTHING
		RETURNING id`
	err = tx.QueryRowContext(
		ctx,
		q,
		input.IdempotencyKey,
		input.PaymentMethod,
		input.TotalAmount,
		input.Notes,
		input.CreatedBy,
	).Scan(&saleID)

	if errors.Is(err, sql.ErrNoRows) {
		if rbErr := tx.Rollback(); rbErr != nil {
			return Sale{}, fmt.Errorf("rollback duplicate checkout: %w", rbErr)
		}

		existing, getErr := r.GetByIdempotencyKey(ctx, input.IdempotencyKey)
		if getErr != nil {
			return Sale{}, getErr
		}

		return existing, nil
	}

	if err != nil {
		return Sale{}, fmt.Errorf("insert sale: %w", err)
	}

	input.ID = saleID

	if err := r.insertSparepartItems(
		ctx,
		tx,
		saleID,
		input.Items,
	); err != nil {
		return Sale{}, err
	}

	if err := r.insertOperationItems(
		ctx,
		tx,
		saleID,
		input.Items,
	); err != nil {
		return Sale{}, err
	}

	if err := tx.Commit(); err != nil {
		return Sale{}, fmt.Errorf("commit sale: %w", err)
	}

	return r.GetByID(ctx, saleID)
}

type DBTX interface {
	ExecContext(
		context.Context,
		string,
		...any,
	) (sql.Result, error)

	QueryContext(
		context.Context,
		string,
		...any,
	) (*sql.Rows, error)

	QueryRowContext(
		context.Context,
		string,
		...any,
	) *sql.Row
}

func (r *PgSaleRepository) insertSparepartItems(ctx context.Context, tx DBTX, saleID string, items []SaleItem) error {
	for _, item := range items {
		if item.ItemType != ItemTypeSparepart {
			continue
		}

		if item.SparepartID == nil {
			return ErrItemIDRequired
		}

		const q = `
			INSERT INTO sale_sparepart_items (
				sale_id,
				sparepart_id,
				name,
				qty,
				unit_price
			)
			VALUES ($1, $2, $3, $4, $5)`

		_, err := tx.ExecContext(
			ctx,
			q,
			saleID,
			*item.SparepartID,
			item.Name,
			item.Qty,
			item.UnitPrice,
		)

		if err != nil {
			return fmt.Errorf("insert sparepart item: %w", err)
		}
	}

	return nil
}

func (r *PgSaleRepository) insertOperationItems(ctx context.Context, tx DBTX, saleID string, items []SaleItem) error {
	for _, item := range items {
		if item.ItemType != ItemTypeOperation {
			continue
		}

		if item.OperationID == nil {
			return ErrItemIDRequired
		}

		const q = `
			INSERT INTO sale_operation_items (
				sale_id,
				operation_id,
				name,
				qty,
				unit_price
			)
			VALUES ($1, $2, $3, $4, $5)`

		_, err := tx.ExecContext(
			ctx,
			q,
			saleID,
			*item.OperationID,
			item.Name,
			item.Qty,
			item.UnitPrice,
		)

		if err != nil {
			return fmt.Errorf("insert operation item: %w", err)
		}
	}

	return nil
}

func (r *PgSaleRepository) GetByID(ctx context.Context, id string) (Sale, error) {
	const q = `
		SELECT
			id,
			idempotency_key,
			payment_method,
			total_amount,
			notes,
			sold_at,
			voided_at,
			voided_by,
			void_reason,
			created_at,
			created_by
		FROM sales
		WHERE id = $1`

	row := r.db.QueryRowContext(ctx, q, id)

	s, err := scanSale(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Sale{}, ErrSaleNotFound
	}
	if err != nil {
		return Sale{}, fmt.Errorf("get sale: %w", err)
	}

	if err := r.loadItems(ctx, r.db, &s); err != nil {
		return Sale{}, err
	}

	return s, nil
}

func (r *PgSaleRepository) GetByIdempotencyKey(ctx context.Context, key string) (Sale, error) {
	const q = `
		SELECT
			id,
			idempotency_key,
			payment_method,
			total_amount,
			notes,
			sold_at,
			voided_at,
			voided_by,
			void_reason,
			created_at,
			created_by
		FROM sales
		WHERE idempotency_key = $1`

	row := r.db.QueryRowContext(ctx, q, key)

	s, err := scanSale(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Sale{}, ErrSaleNotFound
	}
	if err != nil {
		return Sale{}, fmt.Errorf(
			"get sale by idempotency key: %w",
			err,
		)
	}

	if err := r.loadItems(ctx, r.db, &s); err != nil {
		return Sale{}, err
	}

	return s, nil
}

func (r *PgSaleRepository) loadItems(ctx context.Context, db DBTX, s *Sale) error {
	rows, err := db.QueryContext(ctx, `
        SELECT
            id,
            sale_id,
            'sparepart' AS item_type,
            sparepart_id,
            NULL::uuid AS operation_id,
            name,
            qty,
            unit_price,
            subtotal
        FROM sale_sparepart_items
        WHERE sale_id = $1

        UNION ALL

        SELECT
            id,
            sale_id,
            'operation' AS item_type,
            NULL::uuid AS sparepart_id,
            operation_id,
            name,
            qty,
            unit_price,
            subtotal
        FROM sale_operation_items
        WHERE sale_id = $1
    `, s.ID)
	if err != nil {
		return fmt.Errorf("query sale items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item SaleItem
		var id string
		var saleID string
		var sparepartID sql.NullString
		var operationID sql.NullString

		err := rows.Scan(
			&id,
			&saleID,
			&item.ItemType,
			&sparepartID,
			&operationID,
			&item.Name,
			&item.Qty,
			&item.UnitPrice,
			&item.Subtotal,
		)
		if err != nil {
			return fmt.Errorf("scan sale item: %w", err)
		}

		item.ID = id
		item.SaleID = saleID

		if sparepartID.Valid {
			item.SparepartID = &sparepartID.String
		}
		if operationID.Valid {
			item.OperationID = &operationID.String
		}

		s.Items = append(s.Items, item)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate sale items: %w", err)
	}

	return nil
}

func (r *PgSaleRepository) List(ctx context.Context) ([]Sale, error) {
	const q = `
		SELECT
			id,
			idempotency_key,
			payment_method,
			total_amount,
			notes,
			sold_at,
			voided_at,
			voided_by,
			void_reason,
			created_at,
			created_by
		FROM sales
		ORDER BY sold_at, id DESC
	`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list sales: %w", err)
	}
	defer rows.Close()

	result := make([]Sale, 0)

	for rows.Next() {
		s, err := scanSale(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSale(row rowScanner) (Sale, error) {
	var s Sale

	var id string
	var key string
	var voidedBy sql.NullString
	var voidedAt sql.NullTime
	var voidReason sql.NullString

	err := row.Scan(
		&id,
		&key,
		&s.PaymentMethod,
		&s.TotalAmount,
		&s.Notes,
		&s.SoldAt,
		&voidedAt,
		&voidedBy,
		&voidReason,
		&s.CreatedAt,
		&s.CreatedBy,
	)
	if err != nil {
		return Sale{}, err
	}

	s.ID = id
	s.IdempotencyKey = key

	if voidedAt.Valid {
		s.VoidedAt = &voidedAt.Time
	}
	if voidedBy.Valid {
		s.VoidedBy = &voidedBy.String
	}
	if voidReason.Valid {
		s.VoidReason = &voidReason.String
	}

	s.Items = make([]SaleItem, 0)

	return s, nil
}

func (r *PgSaleRepository) Void(ctx context.Context, saleID, userID, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ErrVoidReasonRequired
	}

	const q = `
		UPDATE sales
		SET
			voided_at = now(),
			voided_by = $2,
			void_reason = $3
		WHERE id = $1
			AND voided_at IS NULL`
	result, err := r.db.ExecContext(ctx, q, saleID, userID, reason)
	if err != nil {
		return fmt.Errorf("void sale: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected rows: %w", err)
	}

	if affected == 0 {
		var exists bool

		const q = `
			SELECT EXISTS (
				SELECT 1
				FROM sales
				WHERE id = $1
			)`
		err := r.db.QueryRowContext(ctx, q, saleID).Scan(&exists)

		if err != nil {
			return fmt.Errorf("check sale existence: %w", err)
		}

		if !exists {
			return ErrSaleNotFound
		}

		return ErrSaleVoided
	}

	return nil
}
