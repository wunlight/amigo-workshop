<script setup lang="ts">
import type { DashboardResponse } from '~/types/sales.type'

definePageMeta({
  middleware: ['auth'],
})

const { data } = useFetch<DashboardResponse>('/api/dashboard', {
  key: 'dashboard',
})

const salesOverviewLabels = computed(() =>
  (data.value?.sales_overview ?? []).map((item) =>
    new Intl.DateTimeFormat('id-ID', {
      day: 'numeric',
      month: 'short',
    }).format(new Date(item.period)),
  ),
)

const salesOverviewData = computed(() =>
  (data.value?.sales_overview ?? []).map((item) => item.total_revenue),
)

const paymentMethodLabels = computed<string[]>(() =>
  (data.value?.payment_methods ?? []).map((item) => {
    const labels: Record<PaymentMethod, string> = {
      CASH: 'Cash',
      TRANSFER: 'Transfer',
      QRIS: 'QRIS',
    }

    return labels[item.payment_method]
  }),
)

const paymentMethodData = computed<number[]>(() =>
  (data.value?.payment_methods ?? []).map((item) => item.total_revenue),
)
</script>

<template>
  <div class="flex flex-col gap-3 mx-auto py-6 w-full max-w-7xl overflow-y-auto">
    <div class="grid grid-cols-4 gap-3">
      <div class="flex items-center gap-3 p-3 bg-slate-50 border border-slate-300 rounded-md">
        <div
          class="grid place-content-center shrink-0 size-9 text-slate-700 bg-slate-300 rounded-full"
        >
          <span class="icon-[tabler--coin]"></span>
        </div>
        <div class="flex flex-col gap-1">
          <p class="text-sm text-slate-500">Total Revenue</p>
          <p class="font-medium text-2xl">
            Rp.
            {{
              data?.summary.total_revenue
                ? Number(data.summary.total_revenue).toLocaleString('id-ID')
                : 0
            }}
          </p>
          <p class="text-xs text-slate-500">Today</p>
        </div>
      </div>
      <div class="flex items-center gap-3 p-3 bg-slate-50 border border-slate-300 rounded-md">
        <div
          class="grid place-content-center shrink-0 size-9 text-slate-700 bg-slate-300 rounded-full"
        >
          <span class="icon-[tabler--receipt]"></span>
        </div>
        <div class="flex flex-col gap-1">
          <p class="text-sm text-slate-500">Total Transactions</p>
          <p class="font-medium text-2xl">{{ data?.summary.total_transactions ?? 0 }}</p>
          <p class="text-xs text-slate-500">Today</p>
        </div>
      </div>
      <div class="flex items-center gap-3 p-3 bg-slate-50 border border-slate-300 rounded-md">
        <div
          class="grid place-content-center shrink-0 size-9 text-slate-700 bg-slate-300 rounded-full"
        >
          <span class="icon-[tabler--calculator]"></span>
        </div>
        <div class="flex flex-col gap-1">
          <p class="text-sm text-slate-500">Average Sale</p>
          <p class="font-medium text-2xl">
            Rp.
            {{
              data?.summary.average_transactions
                ? Number(data.summary.average_transactions).toLocaleString('id-ID')
                : 0
            }}
          </p>
          <p class="text-xs text-slate-500">Per Transaction</p>
        </div>
      </div>
      <div class="flex items-center gap-3 p-3 bg-slate-50 border border-slate-300 rounded-md">
        <div
          class="grid place-content-center shrink-0 size-9 text-slate-700 bg-slate-300 rounded-full"
        >
          <span class="icon-[tabler--package]"></span>
        </div>
        <div class="flex flex-col gap-1">
          <p class="text-sm text-slate-500">Total Items Sold</p>
          <p class="font-medium text-2xl">{{ data?.summary.total_items_sold ?? 0 }}</p>
          <p class="text-xs text-slate-500">Today</p>
        </div>
      </div>

      <div class="col-span-3 flex flex-col gap-3 p-3 bg-slate-50 border border-slate-300 rounded-lg">
        <h6 class="font-medium text-lg">Weekly Revenue</h6>
        <UiBarChart :labels="salesOverviewLabels" :data="salesOverviewData" label="Revenue" />
      </div>
      <div class="p-3 bg-slate-50 border border-slate-300 rounded-lg">
        <h6 class="font-medium text-lg">Payment Method</h6>
        <UiDoughnutChart :labels="paymentMethodLabels" :data="paymentMethodData" />
      </div>
      <div
        class="col-span-2 flex flex-col gap-3 p-3 bg-slate-50 border border-slate-300 rounded-lg"
      >
        <h6 class="font-medium text-lg">Top Operations</h6>
        <table>
          <thead>
            <tr>
              <th>Name</th>
              <th>Total Qty</th>
              <th>Total Revenue</th>
            </tr>
          </thead>
          <tbody>
            <template v-if="data && data.top_operations.length > 0">
              <tr v-for="item in data.top_operations" :key="item.item_id">
                <td>{{ item.name }}</td>
                <td>{{ item.total_qty }}</td>
                <td>{{ item.total_revenue }}</td>
              </tr>
            </template>
            <tr v-else>
              <td colspan="3" class="text-center">
                <span class="text-slate-500">No Operation Sold Today.</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div
        class="col-span-2 flex flex-col gap-3 p-3 bg-slate-50 border border-slate-300 rounded-lg"
      >
        <h6 class="font-medium text-lg">Top Spareparts</h6>
        <table>
          <thead>
            <tr>
              <th>Name</th>
              <th>Total Qty</th>
              <th>Total Revenue</th>
            </tr>
          </thead>
          <tbody>
            <template v-if="data && data.top_spareparts.length > 0">
            <tr v-for="item in data?.top_spareparts" :key="item.item_id">
              <td>{{ item.name }}</td>
              <td>{{ item.total_qty }}</td>
              <td>{{ item.total_revenue }}</td>
            </tr>
            </template>
            <tr v-else>
              <td colspan="3" class="text-center">
                <span class="text-slate-500">No Sparepart Sold Today.</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div
        class="col-span-2 flex flex-col gap-3 p-3 bg-slate-50 border border-slate-300 rounded-lg"
      >
        <h6 class="font-medium text-lg">Recent Transactions</h6>
        <table>
          <thead>
            <tr>
              <th>Sold At</th>
              <th>Payment Method</th>
              <th>Total Amount</th>
            </tr>
          </thead>
          <tbody>
            <template v-if="data && data.recent_transactions.length > 0">
              <tr v-for="item in data?.recent_transactions" :key="item.id">
                <td>{{ formatDate(item.sold_at) }}</td>
                <td>{{ item.payment_method }}</td>
                <td>{{ item.total_amount }}</td>
              </tr>
            </template>
            <tr v-else>
              <td colspan="3" class="text-center">
                <span class="text-slate-500">No Recent Transactions.</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
