export type PaymentMethod = 'CASH' | 'TRANSFER' | 'QRIS'

export interface CheckoutForm {
  paymentMethod: PaymentMethod
  notes: string
}

export interface CheckoutItemPayload {
  item_type: 'operation' | 'sparepart'
  item_id: string
  name: string
  qty: number
  unit_price: number
}

export interface CheckoutPayload {
  idempotency_key: string
  payment_method: PaymentMethod
  notes: string
  items: CheckoutItemPayload[]
}

export interface CheckoutResponse {
  id: string
  idempotency_key: string
  payment_method: PaymentMethod
  total_amount: number
  notes: string
  items: CheckoutItemResponse[]
  sold_at: string
  voided_at: string
  voided_by: string
  void_reason: string
  created_at: string
  created_by: string
}

export interface CheckoutItemResponse {
  id: string
  sale_id: string
  item_type: 'operation' | 'sparepart'
  sparepart_id: string | null
  operation_id: string | null
  name: string
  qty: number
  unit_price: number
  subtotal: number
}

export interface ReceiptForm {
  phone: string
  checkoutResponse: CheckoutResponse | null
}
