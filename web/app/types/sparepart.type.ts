export interface Sparepart {
  id: string
  name: string
  default_price: number
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface SparepartForm {
  name: string
  default_price: number
}
