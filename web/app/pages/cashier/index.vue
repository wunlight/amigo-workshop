<script setup lang="ts">
import { useCartStore } from '~/stores/cart.store'

definePageMeta({
  alias: ['/'],
})

const { data: operations } = useFetch<Operation[]>('/api/v1/operations', {
  key: 'operations',
  default: () => [],
})

const { data: spareparts } = useFetch<Sparepart[]>('/api/v1/spareparts', {
  key: 'spareparts',
  default: () => [],
})

const cart = useCartStore()

const addItemToCart = (data: Operation | Sparepart, type: 'operation' | 'sparepart') => {
  const cartLine: CartLine = {
    lineId: crypto.randomUUID(),
    refId: data.id,
    type: type,
    name: data.name,
    unitPrice: data.default_price,
    qty: 1,
  }
  cart.addItem(cartLine)
}
</script>

<template>
  <div class="grid grid-cols-4 h-svh overflow-hidden">
    <div class="col-span-3 min-h-0">
      <div class="flex flex-col gap-3 p-3 min-h-0 h-full">
        <div class="flex items-center justify-between">
          <h6 class="font-medium text-2xl">Operations</h6>
          <button class="h-8! text-slate-50 bg-blue-500 hover:bg-blue-600">
            <span class="icon-[tabler--plus]"></span>
            <span>Add New Operation</span>
          </button>
        </div>
        <hr />
        <div class="flex gap-3 overflow-x-auto">
          <OperationCatalogCard
            v-for="item in operations"
            :key="item.id"
            :data="item"
            :is-in-cart="cart.isInCart(item.id)"
            @add-item="addItemToCart"
            @remove-item="cart.removeItem"
          />
        </div>
        <div></div>
        <div class="flex items-center justify-between">
          <h6 class="font-medium text-2xl">Spareparts</h6>
          <button class="h-8! text-slate-50 bg-blue-500 hover:bg-blue-600">
            <span class="icon-[tabler--plus]"></span>
            <span>Add New Sparepart</span>
          </button>
        </div>
        <hr />
        <div class="grid grid-cols-4 gap-3 min-h-0 overflow-y-auto">
          <SparepartCatalogCard
            v-for="item in spareparts"
            :key="item.id"
            :data="item"
            :qty="cart.getItemQty(item.id)"
            :is-in-cart="cart.isInCart(item.id)"
            @add-item="addItemToCart"
            @inc-qty="cart.incQty"
            @dec-qty="cart.decQty"
          />
        </div>
      </div>
    </div>
    <div class="col-span-1 min-h-0">
      <div class="flex flex-col p-3 min-h-0 h-full bg-slate-100 border-l border-slate-300">
        <div class="flex items-center">
          <h6 class="font-medium text-xl mr-auto">Transaction Cart</h6>
          <button
            v-if="cart.items.length > 0"
            class="justify-center px-0! size-7! text-slate-700 border border-slate-300"
            @click="cart.clearCart"
          >
            <span class="icon-[tabler--trash]"></span>
          </button>
        </div>
        <hr class="my-3" />
        <div class="flex flex-col gap-1.5 min-h-0 h-full overflow-y-auto">
          <CartItem
            v-for="item in cart.items"
            :key="item.lineId"
            :data="item"
            :qty="cart.getItemQty(item.refId)"
            @remove-item="cart.removeItem"
            @inc-qty="cart.incQty"
            @dec-qty="cart.decQty"
          />
        </div>
        <hr class="my-3" />
        <div class="flex flex-col gap-1.5">
          <div class="flex justify-between text-sm text-slate-500">
            <p>Total</p>
            <p>Rp. {{ cart.getOperationAmount.toLocaleString('id-ID') }}</p>
          </div>
          <div class="flex justify-between text-sm text-slate-500">
            <p>Total</p>
            <p>Rp. {{ cart.getSparepartAmount.toLocaleString('id-ID') }}</p>
          </div>
          <div class="flex justify-between font-medium">
            <p>Grand Total</p>
            <p>Rp. {{ cart.getGrandTotal.toLocaleString('id-ID') }}</p>
          </div>
        </div>
        <hr class="my-3" />
        <button class="shrink-0 justify-center text-slate-50 bg-blue-500 hover:bg-blue-600">
          <span>Checkout</span>
        </button>
      </div>
    </div>
  </div>
</template>
