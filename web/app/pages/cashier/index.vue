<script setup lang="ts">
import { useCartStore } from '~/stores/cart.store'

definePageMeta({
  alias: ['/'],
})

// const { data: operations } = useFetch<Operation[]>('/api/v1/operations', {
//   key: 'operations',
//   default: () => []
// })

const { data: spareparts } = useFetch<Sparepart[]>('/api/v1/spareparts', {
  key: 'spareparts',
  default: () => [],
})

const cart = useCartStore()

const addSparepart = (data: Sparepart) => {
  const cartLine: CartLine = {
    lineId: crypto.randomUUID(),
    refId: data.id,
    name: data.name,
    unitPrice: data.default_price,
    qty: 1,
  }
  cart.addItem(cartLine)
}
</script>

<template>
  <div class="grid grid-cols-4 h-svh overflow-hidden">
    <div class="col-span-3">
      <div class="grid grid-cols-4 gap-3 p-3">
        <div
          v-for="item in spareparts"
          :key="item.id"
          class="flex items-center p-3 bg-slate-50 border border-slate-300 rounded-md"
        >
          <div class="space-y-0.5 w-full">
            <h6 class="line-clamp-1 font-medium">{{ item.name }}</h6>
            <p class="text-sm text-slate-500">
              Rp. {{ item.default_price.toLocaleString('id-ID') }}
            </p>
          </div>
          <div
            v-if="cart.isInCart(item.id)"
            class="flex flex-col shrink-0 w-7 border border-slate-300 rounded-md"
          >
            <button
              class="justify-center px-0! h-7! hover:bg-slate-200"
              @click="cart.incQty(item.id)"
            >
              <span class="icon-[tabler--plus]"></span>
            </button>
            <input type="number" class="px-1! h-7! text-center text-sm border-x-0! rounded-none!" />
            <button
              class="justify-center px-0! h-7! hover:bg-slate-200"
              @click="cart.decQty(item.id)"
            >
              <span class="icon-[tabler--minus]"></span>
            </button>
          </div>
          <button
            v-else
            class="shrink-0 justify-center px-0! size-7! text-slate-50 bg-blue-500 hover:bg-blue-600"
            @click="addSparepart(item)"
          >
            <span class="icon-[tabler--plus]"></span>
          </button>
        </div>
      </div>
    </div>
    <div class="col-span-1 min-h-0">
      <div class="flex flex-col p-3 min-h-0 h-full bg-slate-100 border-l border-slate-300">
        <h6 class="font-medium text-xl">Transaction Cart</h6>
        <hr class="my-3" />
        <div class="flex flex-col gap-1.5 min-h-0 h-full overflow-y-auto">
          <CartItem v-for="item in cart.items" :key="item.lineId" :data="item" />
        </div>
        <hr class="my-3" />
        <div class="flex flex-col gap-1.5">
          <div class="flex justify-between text-sm text-slate-500">
            <p>Total Operations</p>
            <p>Rp. 999.999</p>
          </div>
          <div class="flex justify-between text-sm text-slate-500">
            <p>Total Spareparts</p>
            <p>Rp. 999.999</p>
          </div>
          <div class="flex justify-between font-medium">
            <p>Grand Total</p>
            <p>Rp. 999.999</p>
          </div>
        </div>
        <hr class="my-3" />
        <button class="shrink-0 justify-center text-white bg-blue-500 hover:bg-blue-600">
          <span>Checkout</span>
        </button>
      </div>
    </div>
  </div>
</template>
