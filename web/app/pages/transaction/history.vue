<script setup lang="ts">
import type { RecentTransaction, OrderResponse } from '@/types/sales.type'

const {
  data: transactions,
  pending,
  error,
  refresh,
} = useFetch<RecentTransaction[]>('/api/sales', {
  key: 'sales',
  default: () => [],
})

const showDialog = ref<boolean>(false)
const transactionDetail = ref<OrderResponse | null>(null)

const closeDialog = () => {
  showDialog.value = false
  transactionDetail.value = null
}

const showTransactionDetail = async (id: string) => {
  if (!id) return
  const res = await $fetch<OrderResponse>(`/api/sales/${id}`)
  if (!res) return
  showDialog.value = true
  transactionDetail.value = res
}
</script>

<template>
  <div class="flex flex-col mx-auto py-6 w-full max-w-7xl">
    <div class="flex flex-col gap-3 p-3 bg-white border border-slate-300 rounded-lg">
      <table class="w-full">
        <thead>
          <tr>
            <th>Sold At</th>
            <th>Payment Method</th>
            <th>Total Amount</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in transactions" :key="item.id">
            <td>{{ formatDate(item.sold_at) }}</td>
            <td>{{ item.payment_method }}</td>
            <td>Rp. {{ item.total_amount.toLocaleString('id-ID') }}</td>
            <td>
              <div class="flex justify-end gap-3">
                <button class="hover:bg-slate-100" @click="showTransactionDetail(item.id)">
                  <span class="icon-[tabler--eye]"></span>
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <UiDialog v-model="showDialog">
      <div class="flex flex-col gap-3 p-3 bg-white border border-slate-300 rounded-lg">
        <div class="flex items-center justify-between gap-3">
          <h6 class="text-xl">Transaction Details</h6>
          <button class="hover:bg-slate-100" @click="closeDialog">
            <span class="icon-[tabler--x]"></span>
          </button>
        </div>
        
        <template v-if="transactionDetail">
          <hr />
          <div class="flex flex-col gap-1.5">
            <div class="grid grid-cols-3 gap-1.5 text-sm">
              <p class="inline-flex gap-0.5 text-slate-500">
                Date & Time <span class="ml-auto">:</span>
              </p>
              <p class="col-span-2 font-medium">
                {{ transactionDetail.sold_at ? formatDate(transactionDetail.sold_at) : '-' }}
              </p>
            </div>
            <div class="grid grid-cols-3 gap-1.5 text-sm">
              <p class="inline-flex gap-0.5 text-slate-500">
                Total Amount <span class="ml-auto">:</span>
              </p>
              <p class="col-span-2 font-medium">
                Rp.
                {{
                  transactionDetail.total_amount
                    ? transactionDetail.total_amount.toLocaleString('id-ID')
                    : '-'
                }}
              </p>
            </div>
            <div class="grid grid-cols-3 gap-1.5 text-sm">
              <p class="inline-flex gap-0.5 text-slate-500">
                Payment Method <span class="ml-auto">:</span>
              </p>
              <p class="col-span-2 font-medium">{{ transactionDetail.payment_method }}</p>
            </div>
          </div>
          <hr />

          <template v-if="transactionDetail.items?.length > 0">
            <table>
              <thead>
                <tr>
                  <th>Item Name</th>
                  <th>Qty</th>
                  <th>Unit Price</th>
                  <th>Subtotal</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="item in transactionDetail.items" :key="item.id">
                  <td>{{ item.name }}</td>
                  <td>{{ item.qty }}</td>
                  <td>Rp. {{ item.unit_price.toLocaleString('id-ID') }}</td>
                  <td>Rp. {{ item.subtotal.toLocaleString('id-ID') }}</td>
                </tr>
              </tbody>
            </table>
          </template>
        </template>
        <!-- <hr />
        <div class="flex gap-3">
          <button class="text-red-500 border border-red-500 hover:bg-red-100">
            <span>Void Transaction</span>
          </button>
        </div> -->
      </div>
    </UiDialog>
  </div>
</template>
