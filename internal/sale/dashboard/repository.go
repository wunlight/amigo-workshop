package dashboard

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Repository interface {
	GetSalesSummary(ctx context.Context, start time.Time, end time.Time) (SalesSummary, error)
	GetSalesOverview(ctx context.Context, start time.Time, end time.Time, interval ChartInterval) ([]SalesOverview, error)
	GetPaymentMethods(ctx context.Context, start time.Time, end time.Time) ([]PaymentMethodSummary, error)
	GetRecentTransactions(ctx context.Context, start time.Time, end time.Time, limit int) ([]RecentTransaction, error)
	GetTopOperations(ctx context.Context, start time.Time, end time.Time, limit int) ([]TopSellingItem, error)
	GetTopSpareparts(ctx context.Context, start time.Time, end time.Time, limit int) ([]TopSellingItem, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *repository {
	return &repository{db: db}
}

func (r *repository) GetSalesSummary(ctx context.Context, start time.Time, end time.Time) (SalesSummary, error) {
	const q = `
		WITH filtered_sales AS (
    SELECT id, total_amount
    FROM sales
    WHERE
			sold_at >= $1
			AND sold_at < $2
			AND voided_at IS NULL
		),
		sales_summary AS (
			SELECT
				COUNT(*) AS total_transactions,
				COALESCE(SUM(total_amount), 0) AS total_revenue
			FROM filtered_sales
		),
		items_summary AS (
			SELECT
				COALESCE(
					(
						SELECT SUM(i.qty)
						FROM sale_sparepart_items i
						JOIN filtered_sales s ON s.id = i.sale_id
					), 0
				)
				+
				COALESCE(
					(
						SELECT SUM(i.qty)
						FROM sale_operation_items i
						JOIN filtered_sales s ON s.id = i.sale_id
					), 0
				) AS total_items_sold
		)
		SELECT
			s.total_revenue,
			s.total_transactions,
			i.total_items_sold
		FROM sales_summary s
		CROSS JOIN items_summary i;`

	var summary SalesSummary

	err := r.db.QueryRowContext(ctx, q, start, end).Scan(
		&summary.TotalRevenue,
		&summary.TotalTransactions,
		&summary.TotalItemsSold,
	)
	if err != nil {
		return SalesSummary{}, err
	}

	if summary.TotalTransactions > 0 {
		summary.AverageTransaction =
			summary.TotalRevenue / summary.TotalTransactions
	}

	return summary, nil
}

func (r *repository) GetSalesOverview(ctx context.Context, start time.Time, end time.Time, interval ChartInterval) ([]SalesOverview, error) {
	const q = `
		WITH buckets AS (
			SELECT generate_series(
				date_trunc($3, $1::timestamptz, 'Asia/Jakarta'),
				date_trunc(
					$3,
					$2::timestamptz - INTERVAL '1 microsecond',
					'Asia/Jakarta'
				),
				CASE
					WHEN $3 = 'hour' THEN INTERVAL '1 hour'
					ELSE INTERVAL '1 day'
				END
			) AS period
		),
		sales_aggregate AS (
			SELECT
				date_trunc($3, sold_at, 'Asia/Jakarta') AS period,
				SUM(total_amount) AS total_revenue,
				COUNT(*) AS transactions
			FROM sales
			WHERE
				sold_at >= $1
				AND sold_at < $2
				AND voided_at IS NULL
			GROUP BY 1
		)
		SELECT
			b.period,
			COALESCE(s.total_revenue, 0),
			COALESCE(s.transactions, 0)
		FROM buckets b
		LEFT JOIN sales_aggregate s ON s.period = b.period
		ORDER BY b.period ASC`

	rows, err := r.db.QueryContext(ctx, q, start, end, string(interval))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]SalesOverview, 0)

	for rows.Next() {
		var item SalesOverview

		if err := rows.Scan(
			&item.Period,
			&item.TotalRevenue,
			&item.Transactions,
		); err != nil {
			return nil, err
		}

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *repository) GetPaymentMethods(ctx context.Context, start time.Time, end time.Time) ([]PaymentMethodSummary, error) {
	const q = `
		WITH payment_methods AS (
			SELECT unnest(ARRAY[
				'CASH',
				'TRANSFER',
				'QRIS'
			]::TEXT[]) AS payment_method
		),
		payment_summary AS (
			SELECT
				payment_method,
				COUNT(*) AS transactions,
				SUM(total_amount) AS total_revenue
			FROM sales
			WHERE
				sold_at >= $1
				AND sold_at < $2
				AND voided_at IS NULL
			GROUP BY payment_method
		)
		SELECT
			pm.payment_method,
			COALESCE(ps.transactions, 0),
			COALESCE(ps.total_revenue, 0)
		FROM payment_methods pm
		LEFT JOIN payment_summary ps
			ON ps.payment_method = pm.payment_method
		ORDER BY pm.payment_method`

	rows, err := r.db.QueryContext(ctx, q, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]PaymentMethodSummary, 0, 3)

	for rows.Next() {
		var item PaymentMethodSummary

		if err := rows.Scan(
			&item.PaymentMethod,
			&item.Transactions,
			&item.TotalRevenue,
		); err != nil {
			return nil, err
		}

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *repository) GetRecentTransactions(ctx context.Context, start time.Time, end time.Time, limit int) ([]RecentTransaction, error) {
	const q = `
		SELECT
			id,
			sold_at,
			payment_method,
			total_amount
		FROM sales
		WHERE
			sold_at >= $1
			AND sold_at < $2
			AND voided_at IS NULL
		ORDER BY sold_at DESC, id DESC
		LIMIT $3`

	rows, err := r.db.QueryContext(
		ctx, q, start, end, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]RecentTransaction, 0)

	for rows.Next() {
		var item RecentTransaction

		if err := rows.Scan(
			&item.ID,
			&item.SoldAt,
			&item.PaymentMethod,
			&item.TotalAmount,
		); err != nil {
			return nil, err
		}

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *repository) getTopSellingItems(ctx context.Context, start time.Time, end time.Time, limit int, table string, itemIDColumn string) ([]TopSellingItem, error) {
	q := fmt.Sprintf(`
		SELECT
			i.%s AS item_id,
			i.name,
			SUM(i.qty)::BIGINT AS total_qty,
			SUM(
				i.qty::BIGINT * i.unit_price::BIGINT
			) AS total_revenue
		FROM %s i
		JOIN sales s ON s.id = i.sale_id
		WHERE
			s.sold_at >= $1
			AND s.sold_at < $2
			AND s.voided_at IS NULL
		GROUP BY i.%s, i.name
		ORDER BY
			total_qty DESC,
			total_revenue DESC,
			i.name ASC
		LIMIT $3`,
		itemIDColumn,
		table,
		itemIDColumn,
	)

	rows, err := r.db.QueryContext(
		ctx, q, start, end, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]TopSellingItem, 0)

	for rows.Next() {
		var item TopSellingItem

		if err := rows.Scan(
			&item.ItemID,
			&item.Name,
			&item.TotalQty,
			&item.TotalRevenue,
		); err != nil {
			return nil, err
		}

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *repository) GetTopOperations(ctx context.Context, start time.Time, end time.Time, limit int) ([]TopSellingItem, error) {
	return r.getTopSellingItems(
		ctx,
		start,
		end,
		limit,
		"sale_operation_items",
		"operation_id",
	)
}

func (r *repository) GetTopSpareparts(ctx context.Context, start time.Time, end time.Time, limit int) ([]TopSellingItem, error) {
	return r.getTopSellingItems(
		ctx,
		start,
		end,
		limit,
		"sale_sparepart_items",
		"sparepart_id",
	)
}
