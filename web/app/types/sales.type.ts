export interface SalesSummary {
  total_revenue: number
  total_transactions: number
  average_transactions: number
  total_items_sold: number
}

export interface SalesOverview {
  period: string
  total_revenue: number
  transactions: number
}

export interface PaymentMethodSummary {
  payment_method: PaymentMethod
  transactions: number
  total_revenue: number
}

export interface RecentTransaction {
  id: string
  sold_at: string
  payment_method: PaymentMethod
  total_amount: number
}

export interface TopSellingItem {
  item_id: string
  name: string
  total_qty: number
  total_revenue: number
}

export interface DashboardResponse {
  summary: SalesSummary
  sales_overview: SalesOverview[]
  payment_methods: PaymentMethodSummary[]
  recent_transactions: RecentTransaction[]
  top_operations: TopSellingItem[]
  top_spareparts: TopSellingItem[]
}

export interface OrderItemResponse {
  id: string
  name: string
  qty: number
  unit_price: number
  subtotal: number
}

export interface OrderResponse {
  id: string
  sold_at: string
  payment_method: PaymentMethod
  total_amount: number
  items: OrderItemResponse[]
  voided_at?: string | null
  voided_by?: string | null
  void_reason?: string | null
}

export interface PaginatedSalesResponse {
  data: RecentTransaction[]
  prev_page: number | null
  next_page: number | null
  total: number
}
