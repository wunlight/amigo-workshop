<script setup lang="ts">
interface Sparepart {
  id: string
  name: string
  default_price: number
  is_active: boolean
  created_at: string
  updated_at: string
}

const { data: spareparts, pending, error, refresh } = useFetch<Sparepart[]>('/api/v1/spareparts', {
  key: 'spareparts',
  default: () => []
})
</script>

<template>
  <div class="flex flex-col mx-auto py-6 max-w-7xl">
    <div class="flex items-center justify-between">
      <h6 class="font-medium text-2xl">Spareparts</h6>
      <button class="text-slate-50 bg-blue-500 hover:bg-blue-600">
        <span class="icon-[tabler--plus]"></span>
        <span>Add New Sparepart</span>
      </button>
    </div>
    <hr class="my-4.5 border-slate-300">

    <div v-if="pending" class="text-center">Loading...</div>
    <div v-else-if="error" class="flex flex-col items-center gap-3">
      <span>Failed to load spareparts.</span>
      <button class="hover:bg-slate-50 border border-slate-300" @click="refresh()">Retry</button>
    </div>
    <div v-else-if="spareparts?.length <= 0" class="text-center">No sparepart found.</div>
    <div v-else class="grid grid-cols-5 gap-3">
      <SparepartCard v-for="sp in spareparts" :key="sp.id" :name="sp.name" :default-price="sp.default_price" />
    </div>
  </div>
</template>