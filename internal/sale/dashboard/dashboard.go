package dashboard

type SalesSummary struct {
	TotalRevenue       int64 `json:"total_revenue"`
	TotalTransactions  int64 `json:"total_transactions"`
	AverageTransaction int64 `json:"average_transactions"`
	TotalItemsSold     int64 `json:"total_items_sold"`
}
