export interface CartLine {
  lineId: string
  refId: string // sparepart / operation ID
  type: 'operation' | 'sparepart'
  name: string
  unitPrice: number
  qty: number
}

export interface Cart {
  spareparts: CartLine[]
  operations: CartLine[]
}
