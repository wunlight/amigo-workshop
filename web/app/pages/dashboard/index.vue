<script setup lang="ts">
const { data } = useFetch<SalesSummary>('/api/v1/dashboard', {
  key: 'dashboard',
})
</script>

<template>
  <div class="flex flex-col mx-auto py-6 w-full max-w-7xl">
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
            Rp. {{ data?.total_revenue.toLocaleString('id-ID') ?? 0 }}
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
          <p class="font-medium text-2xl">{{ data?.total_transactions ?? 0 }}</p>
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
            Rp. {{ data?.average_transactions.toLocaleString('id-ID') ?? 0 }}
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
          <p class="font-medium text-2xl">{{ data?.total_items_sold ?? 0 }}</p>
          <p class="text-xs text-slate-500">Today</p>
        </div>
      </div>
    </div>
  </div>
</template>
