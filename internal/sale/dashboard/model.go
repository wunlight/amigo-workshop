package dashboard

import "time"

type SalesSummary struct {
	TotalRevenue       int64 `json:"total_revenue"`
	TotalTransactions  int64 `json:"total_transactions"`
	AverageTransaction int64 `json:"average_transactions"`
	TotalItemsSold     int64 `json:"total_items_sold"`
}

type ChartInterval string

const (
	ChartIntervalHour ChartInterval = "hour"
	ChartIntervalDay  ChartInterval = "day"
)

type SalesOverview struct {
	Period       time.Time `json:"period"`
	TotalRevenue int64     `json:"total_revenue"`
	Transactions int64     `json:"transactions"`
}

type PaymentMethod string

const (
	PaymentCash     PaymentMethod = "CASH"
	PaymentTransfer PaymentMethod = "TRANSFER"
	PaymentQRIS     PaymentMethod = "QRIS"
)

type PaymentMethodSummary struct {
	PaymentMethod PaymentMethod `json:"payment_method"`
	Transactions  int64         `json:"transactions"`
	TotalRevenue  int64         `json:"total_revenue"`
}

type RecentTransaction struct {
	ID            string        `json:"id"`
	SoldAt        time.Time     `json:"sold_at"`
	PaymentMethod PaymentMethod `json:"payment_method"`
	TotalAmount   int64         `json:"total_amount"`
}

type TopSellingItem struct {
	ItemID       string `json:"item_id"`
	Name         string `json:"name"`
	TotalQty     int64  `json:"total_qty"`
	TotalRevenue int64  `json:"total_revenue"`
}

type DashboardResponse struct {
	Summary            SalesSummary           `json:"summary"`
	SalesOverview      []SalesOverview        `json:"sales_overview"`
	PaymentMethods     []PaymentMethodSummary `json:"payment_methods"`
	RecentTransactions []RecentTransaction    `json:"recent_transactions"`
	TopOperations      []TopSellingItem       `json:"top_operations"`
	TopSpareparts      []TopSellingItem       `json:"top_spareparts"`
}
