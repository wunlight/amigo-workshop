import { defineStore } from 'pinia'

interface State {
  items: CartLine[]
}

export const useCartStore = defineStore('cart', {
  state: (): State => ({
    items: [],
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
    },

    removeItem(id: string) {
      const idx = this.items.findIndex((item) => item.refId === id)
      if (idx > -1) {
        this.items.splice(idx, 1)
      }
      if (this.items.length <= 0) this.clearCart()
    },

    clearCart() {
      this.items = []
    },

    incQty(id: string) {
      const item = this.getItem(id)
      if (!item) return

      item.qty++
    },

    decQty(id: string) {
      const item = this.getItem(id)
      if (!item) return

      if (item.qty > 1) item.qty--
      else this.removeItem(id)
    },

    updatePrice(id: string, newPrice: number) {
      const item = this.getItem(id)
      if (!item) return
      item.unitPrice = newPrice
    },
  },
})
