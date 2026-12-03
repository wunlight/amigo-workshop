export type PaymentMethod = 'CASH' | 'TRANSFER' | 'QRIS'

export interface CheckoutForm {
  paymentMethod: PaymentMethod
  notes: string
}

export interface SparepartItemPayload {
  sparepart_id: string
  name: string
  qty: number
  unit_price: number
}

export interface OperationItemPayload {
  operation_id: string
  name: string
  qty: number
  unit_price: number
}

export interface CheckoutPayload {
  idempotency_key: string
  payment_method: PaymentMethod
  notes: string
  spareparts: SparepartItemPayload[]
  operations: OperationItemPayload[]
}
