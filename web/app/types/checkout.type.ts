export type PaymentMethod = 'CASH' | 'TRANSFER' | 'QRIS'

export interface CartLine {
  lineId: string
  refId: string // sparepart / operation ID
  name: string
  unitPrice: number
  qty: number
}

export interface Cart {
  spareparts: CartLine[]
  operations: CartLine[]
}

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
  sold_at: string
  spareparts: SparepartItemPayload[]
  operations: OperationItemPayload[]
}
