package dashboard

import (
	"context"
	"database/sql"
	"time"
)

type Repository interface {
	GetSalesSummary(ctx context.Context, start time.Time, end time.Time) (SalesSummary, error)
}

type PgSaleRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) PgSaleRepository {
	return PgSaleRepository{db: db}
}

func (r *PgSaleRepository) GetSalesSummary(ctx context.Context, start time.Time, end time.Time) (SalesSummary, error) {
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
