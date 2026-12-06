import { defineStore } from 'pinia'

interface PendingCheckout {
  payload: CheckoutPayload
  createdAt: number
}

interface State {
  items: CartLine[]
  pendingCheckout: PendingCheckout | null
}

const CART_STORAGE_KEY = 'cart'
const CHECKOUT_STORAGE_KEY = 'pending-checkout'

export const useCartStore = defineStore('cart', {
  state: (): State => ({
    items: [],
    pendingCheckout: null,
  }),

  getters: {
    isInCart: (state) => (id: string) => state.items.some((item) => item.refId === id),

    getItem: (state) => (id: string) => state.items.find((item) => item.refId === id),

    getItemQty: (state) => (id: string) => state.items.find((item) => item.refId === id)?.qty ?? 0,

    getSparepartAmount: (state) =>
      state.items
        .filter((item) => item.type === 'sparepart')
        .reduce((acc, item) => acc + item.unitPrice * item.qty, 0),

    getOperationAmount: (state) =>
      state.items
        .filter((item) => item.type === 'operation')
        .reduce((acc, item) => acc + item.unitPrice * item.qty, 0),

    getGrandTotal: (state) => state.items.reduce((acc, next) => acc + next.unitPrice * next.qty, 0),
  },

  actions: {
    addItem(data: CartLine) {
      if (this.isInCart(data.refId)) {
        return
      }
      this.items.push(data)
      this.persistCart()
    },

    removeItem(id: string) {
      const idx = this.items.findIndex((item) => item.refId === id)
      if (idx > -1) {
        this.items.splice(idx, 1)
      }
      this.persistCart()
    },

    clearCart() {
      this.items = []
      localStorage.removeItem(CART_STORAGE_KEY)
    },

    persistCart() {
      localStorage.setItem(CART_STORAGE_KEY, JSON.stringify(this.items))
    },

    restoreCart() {
      const raw = localStorage.getItem(CART_STORAGE_KEY)
      if (!raw) return

      try {
        this.items = JSON.parse(raw) as CartLine[]
      } catch {
        localStorage.removeItem(CART_STORAGE_KEY)
        this.items = []
      }
    },

    incQty(id: string) {
      const item = this.getItem(id)
      if (!item) return

      item.qty++
      this.persistCart()
    },

    decQty(id: string) {
      const item = this.getItem(id)
      if (!item) return

      if (item.qty > 1) item.qty--
      else this.removeItem(id)
      this.persistCart()
    },

    updatePrice(id: string, newPrice: number) {
      const item = this.getItem(id)
      if (!item) return

      item.unitPrice = newPrice
      this.persistCart()
    },

    async checkout(paymentMethod: PaymentMethod, notes: string): Promise<CheckoutResponse> {
      if (!this.pendingCheckout) {
        if (this.items.length <= 0) {
          throw new Error('Cart is empty')
        }

        const payload: CheckoutPayload = {
          idempotency_key: crypto.randomUUID(),
          payment_method: paymentMethod,
          notes,
          spareparts: this.items
            .filter((item) => item.type === 'sparepart')
            .map((item) => ({
              sparepart_id: item.refId,
              name: item.name,
              qty: item.qty,
              unit_price: item.unitPrice,
            })),
          operations: this.items
            .filter((item) => item.type === 'operation')
            .map((item) => ({
              operation_id: item.refId,
              name: item.name,
              qty: item.qty,
              unit_price: item.unitPrice,
            })),
          created_by: '9ec21fd2-32a6-4029-91e7-0f7a3a144c11',
        }

        this.pendingCheckout = {
          payload,
          createdAt: Date.now(),
        }

        localStorage.setItem(CHECKOUT_STORAGE_KEY, JSON.stringify(this.pendingCheckout))
      }

      return await $fetch<CheckoutResponse>('/api/v1/sales', {
        method: 'POST',
        body: this.pendingCheckout.payload,
      })
    },

    restoreCheckout() {
      const raw = localStorage.getItem(CHECKOUT_STORAGE_KEY)
      if (!raw) return null

      try {
        const pending = JSON.parse(raw) as PendingCheckout
        this.pendingCheckout = pending
        return pending.payload
      } catch {
        localStorage.removeItem(CHECKOUT_STORAGE_KEY)
        this.pendingCheckout = null
        return null
      }
    },

    completeCheckout() {
      this.clearCart()
      this.pendingCheckout = null
      localStorage.removeItem(CHECKOUT_STORAGE_KEY)
    },
  },
})
