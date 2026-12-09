<script setup lang="ts">
import type { DashboardResponse } from '~/types/sales.type';

const { data } = useFetch<DashboardResponse>('/api/v1/dashboard', {
  key: 'dashboard',
})

const salesOverviewLabels = computed(() =>
  (data.value?.sales_overview ?? []).map((item) =>
    new Intl.DateTimeFormat('id-ID', {
      day: 'numeric',
      month: 'short',
    }).format(new Date(item.period))
  )
)

const salesOverviewData = computed(() =>
  (data.value?.sales_overview ?? []).map(
    (item) => item.total_revenue
  )
)

const paymentMethodLabels = computed<string[]>(() =>
  (data.value?.payment_methods ?? []).map((item) => {
    const labels: Record<PaymentMethod, string> = {
      CASH: 'Cash',
      TRANSFER: 'Transfer',
      QRIS: "QRIS"
    }

    return labels[item.payment_method]
  })
)

const paymentMethodData = computed<number[]>(() =>
  (data.value?.payment_methods ?? []).map(
    (item) => item.total_revenue
  )
)
</script>

<template>
  <div class="flex flex-col gap-3 mx-auto py-6 w-full max-w-7xl">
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
            Rp. {{ data?.summary.total_revenue ? Number(data.summary.total_revenue).toLocaleString('id-ID') : 0 }}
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
            Rp. {{ data?.summary.average_transactions ? Number(data.summary.average_transactions).toLocaleString('id-ID') : 0 }}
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

      <div class="col-span-3 p-3 bg-slate-50 border border-slate-300 rounded-lg">
        <UiBarChart :labels="salesOverviewLabels" :data="salesOverviewData" label="Revenue" />
    </div>
    <div class="p-3 bg-slate-50 border border-slate-300 rounded-lg">
      <UiDoughnutChart :labels="paymentMethodLabels" :data="paymentMethodData" />
    </div>
    </div>

  </div>
</template>
