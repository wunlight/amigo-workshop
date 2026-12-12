package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/wunlight/amigo/internal/shared/postgres"
)

type Repository interface {
	CreateCompleted(ctx context.Context, input OrderRecord) (OrderRecord, error)
	GetByID(ctx context.Context, id string) (OrderRecord, error)
	GetByIdempotencyKey(ctx context.Context, key string) (OrderRecord, error)
	List(ctx context.Context, params PaginationParams) ([]OrderRecord, int64, error)
	Void(ctx context.Context, orderID, userID, reason string) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateCompleted(ctx context.Context, input OrderRecord) (OrderRecord, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return OrderRecord{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	var orderID string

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
	).Scan(&orderID)

	if errors.Is(err, sql.ErrNoRows) {
		if rbErr := tx.Rollback(); rbErr != nil {
			return OrderRecord{}, fmt.Errorf("rollback duplicate checkout: %w", rbErr)
		}

		existing, getErr := r.GetByIdempotencyKey(ctx, input.IdempotencyKey)
		if getErr != nil {
			return OrderRecord{}, getErr
		}

		return existing, nil
	}

	if err != nil {
		return OrderRecord{}, fmt.Errorf("insert sale: %w", err)
	}

	if err := r.insertSparepartItems(ctx, tx, orderID, input.Items); err != nil {
		return OrderRecord{}, err
	}

	if err := r.insertOperationItems(ctx, tx, orderID, input.Items); err != nil {
		return OrderRecord{}, err
	}

	if err := tx.Commit(); err != nil {
		return OrderRecord{}, fmt.Errorf("commit sale: %w", err)
	}

	return r.GetByID(ctx, orderID)
}

type DBTX interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (r *repository) insertSparepartItems(ctx context.Context, tx DBTX, orderID string, items []OrderItemRecord) error {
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
			orderID,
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

func (r *repository) insertOperationItems(ctx context.Context, tx DBTX, orderID string, items []OrderItemRecord) error {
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
			orderID,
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

func (r *repository) GetByID(ctx context.Context, id string) (OrderRecord, error) {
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

	o, err := scanOrder(row)
	if errors.Is(err, sql.ErrNoRows) {
		return OrderRecord{}, ErrOrderNotFound
	}
	if err != nil {
		return OrderRecord{}, fmt.Errorf("get sale: %w", err)
	}

	if err := r.loadItems(ctx, r.db, &o); err != nil {
		return OrderRecord{}, err
	}

	return o, nil
}

func (r *repository) GetByIdempotencyKey(ctx context.Context, key string) (OrderRecord, error) {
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

	o, err := scanOrder(row)
	if errors.Is(err, sql.ErrNoRows) {
		return OrderRecord{}, ErrOrderNotFound
	}
	if err != nil {
		return OrderRecord{}, fmt.Errorf("get sale by idempotency key: %w", err)
	}

	if err := r.loadItems(ctx, r.db, &o); err != nil {
		return OrderRecord{}, err
	}

	return o, nil
}

func (r *repository) loadItems(ctx context.Context, db DBTX, o *OrderRecord) error {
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
		WHERE sale_id = $1`,
		o.ID)
	if err != nil {
		return fmt.Errorf("query sale items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item OrderItemRecord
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

		o.Items = append(o.Items, item)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate sale items: %w", err)
	}

	return nil
}

func (r *repository) List(ctx context.Context, params PaginationParams) ([]OrderRecord, int64, error) {
	whereClause := ""
	args := []any{}
	argIndex := 1

	if params.StartDate != nil {
		whereClause += fmt.Sprintf(" WHERE sold_at >= $%d", argIndex)
		args = append(args, *params.StartDate)
		argIndex++
	}

	if params.EndDate != nil {
		if whereClause == "" {
			whereClause += " WHERE "
		} else {
			whereClause += " AND "
		}
		whereClause += fmt.Sprintf(" sold_at < $%d", argIndex)
		args = append(args, *params.EndDate)
		argIndex++
	}

	orderClause := " ORDER BY sold_at DESC, id DESC"

	countQuery := "SELECT COUNT(*) FROM sales" + whereClause
	var total int64
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count sales: %w", err)
	}

	limit := params.Limit
	if limit <= 0 {
		limit = 15
	}
	page := params.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	selectQuery := fmt.Sprintf(`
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
		%s
		%s
		LIMIT $%d OFFSET $%d
	`, whereClause, orderClause, argIndex, argIndex+1)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list sales: %w", err)
	}
	defer rows.Close()

	result := make([]OrderRecord, 0)

	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, o)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return result, total, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanOrder(row rowScanner) (OrderRecord, error) {
	var o OrderRecord

	var id string
	var key string
	var voidedBy sql.NullString
	var voidedAt sql.NullTime
	var voidReason sql.NullString

	err := row.Scan(
		&id,
		&key,
		&o.PaymentMethod,
		&o.TotalAmount,
		&o.Notes,
		&o.SoldAt,
		&voidedAt,
		&voidedBy,
		&voidReason,
		&o.CreatedAt,
		&o.CreatedBy,
	)
	if err != nil {
		return OrderRecord{}, err
	}

	o.ID = id
	o.IdempotencyKey = key

	if voidedAt.Valid {
		o.VoidedAt = &voidedAt.Time
	}
	if voidedBy.Valid {
		o.VoidedBy = &voidedBy.String
	}
	if voidReason.Valid {
		o.VoidReason = &voidReason.String
	}

	o.Items = make([]OrderItemRecord, 0)

	return o, nil
}

func (r *repository) Void(ctx context.Context, orderID, userID, reason string) error {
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
	result, err := r.db.ExecContext(ctx, q, orderID, userID, reason)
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
		err := r.db.QueryRowContext(ctx, q, orderID).Scan(&exists)

		if err != nil {
			return fmt.Errorf("check sale existence: %w", err)
		}

		if !exists {
			return ErrOrderNotFound
		}

		return ErrOrderVoided
	}

	return nil
}

func mapError(err error) error {
	err = postgres.MapError(err)

	switch {
	case errors.Is(err, postgres.ErrNotFound):
		return ErrOrderNotFound
	default:
		return err
	}
}
