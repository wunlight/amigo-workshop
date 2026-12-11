<script setup lang="ts">
const {
  data: transactions,
  pending,
  error,
  refresh,
} = useFetch('/api/sales', {
  key: 'sales',
  default: () => [],
})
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
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in transactions" :key="item.id">
            <td>{{ formatDate(item.sold_at) }}</td>
            <td>{{ item.payment_method }}</td>
            <td>{{ item.total_amount }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
