<script setup lang="ts">
import type { OrderResponse, PaginatedSalesResponse } from '@/types/sales.type'

definePageMeta({
  middleware: ['auth'],
})

const showDialog = ref<boolean>(false)
const dialogType = ref<'detail' | 'void' | null>(null)

const transactionDetail = ref<OrderResponse | null>(null)
const voidReason = ref<string>('')

const currentPage = ref(1)
const prevPage = ref<number | null>(null)
const nextPage = ref<number | null>(null)
const total = ref(0)

const {
  data: salesData,
  pending,
  error,
  refresh,
} = useFetch<PaginatedSalesResponse>('/api/sales', {
  key: 'sales',
  default: () => ({ data: [], prev_page: null, next_page: null, total: 0 }),
  query: {
    page: currentPage,
    limit: 15,
  },
  watch: [currentPage],
})

const transactions = computed(() => salesData.value?.data || [])

watch(
  () => salesData.value,
  (newData) => {
    if (newData) {
      prevPage.value = newData.prev_page
      nextPage.value = newData.next_page
      total.value = newData.total
    }
  },
  { immediate: true },
)

const closeDialog = () => {
  showDialog.value = false
  dialogType.value = null
  transactionDetail.value = null
  voidReason.value = ''
}

const voidTransaction = async () => {
  if (!transactionDetail.value?.id || !voidReason.value.trim()) return
  try {
    await $fetch(`/api/sales/${transactionDetail.value.id}/void`, {
      method: 'POST',
      body: { reason: voidReason.value.trim() },
    })
    closeDialog()
    await refresh()
  } catch (e) {
    console.error('Void failed:', e)
  }
}

const showTransactionDetail = async (id: string) => {
  if (!id) return
  const res = await $fetch<OrderResponse>(`/api/sales/${id}`)
  if (!res) return
  showDialog.value = true
  dialogType.value = 'detail'
  transactionDetail.value = res
}

const goToPrevPage = () => {
  if (prevPage.value) {
    currentPage.value = prevPage.value
  }
}

const goToNextPage = () => {
  if (nextPage.value) {
    currentPage.value = nextPage.value
  }
}
</script>

<template>
  <div class="flex flex-col gap-6 mx-auto py-6 w-full max-w-7xl">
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

      <div class="flex justify-end items-center gap-1.5">
        <button
          class="hover:bg-slate-100 disabled:opacity-50 disabled:cursor-not-allowed"
          :disabled="!prevPage"
          @click="goToPrevPage"
        >
          <span class="icon-[tabler--chevron-left]"></span>
        </button>
        <span class="text-sm text-slate-600">
          Page {{ currentPage }} / {{ total > 0 ? Math.ceil(total / 15) : 1 }}
        </span>
        <button
          class="hover:bg-slate-100 disabled:opacity-50 disabled:cursor-not-allowed"
          :disabled="!nextPage"
          @click="goToNextPage"
        >
          <span class="icon-[tabler--chevron-right]"></span>
        </button>
      </div>
    </div>

    <UiDialog v-model="showDialog">
      <div class="flex flex-col gap-3 p-3 bg-white border border-slate-300 rounded-lg">
        <template v-if="dialogType === 'detail'">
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
          <hr />
          <div class="flex gap-3">
            <button
              v-if="!transactionDetail?.voided_at"
              class="text-red-500 border border-red-500 hover:bg-red-100"
              @click="dialogType = 'void'"
            >
              <span>Void Transaction</span>
            </button>
            <div v-else class="flex gap-1 text-slate-500 text-sm">
              <span class="">Already voided</span>
              <span>|</span>
              <span class="line-clamp-2">{{transactionDetail?.void_reason}}</span>
            </div>
          </div>
        </template>
        <template v-else-if="dialogType === 'void'">
          <div class="flex items-center justify-between gap-3">
            <h6 class="text-xl">Void Transaction</h6>
            <button class="hover:bg-slate-100" @click="closeDialog">
              <span class="icon-[tabler--x]"></span>
            </button>
          </div>
          <hr />
          <textarea
            cols="32"
            rows="4"
            id="void_reason"
            class="p-3 border border-slate-300 rounded-md"
            v-model="voidReason"
            placeholder="Enter void reason..."
          ></textarea>
          <hr />
          <div class="flex justify-end gap-3">
            <button class="text-slate-700 hover:bg-slate-100 border border-slate-300" @click="dialogType = 'detail'">Cancel</button>
            <button class="text-red-500 hover:bg-red-100 border border-red-500" @click="voidTransaction">Void</button>
          </div>
        </template>
      </div>
    </UiDialog>
  </div>
</template>
