<script setup lang="ts">
defineProps<{
  data: Sparepart
  qty: number
  isInCart: boolean
}>()

const emit = defineEmits<{
  'add-item': [data: Sparepart, type: 'sparepart']
  'inc-qty': [id: string]
  'dec-qty': [id: string]
}>()
</script>

<template>
  <div class="flex items-center gap-3 p-3 bg-slate-50 border border-slate-300 rounded-md">
    <div class="space-y-0.5 w-full">
      <h6 class="line-clamp-1 font-medium">{{ data.name }}</h6>
      <p class="text-sm text-slate-500">Rp. {{ data.default_price.toLocaleString('id-ID') }}</p>
    </div>
    <div v-if="isInCart" class="flex flex-col shrink-0 w-7 border border-slate-300 rounded-md">
      <button
        class="justify-center px-0! h-7! hover:bg-slate-200"
        @click="emit('inc-qty', data.id)"
      >
        <span class="icon-[tabler--plus]"></span>
      </button>
      <input
        :value="qty"
        type="number"
        class="px-0! h-7! text-center text-sm border-x-0! rounded-none!"
      />
      <button
        class="justify-center px-0! h-7! hover:bg-slate-200"
        @click="emit('dec-qty', data.id)"
      >
        <span class="icon-[tabler--minus]"></span>
      </button>
    </div>
    <button
      v-else
      class="shrink-0 justify-center px-0! size-7! text-slate-50 bg-blue-500 hover:bg-blue-600"
      @click="emit('add-item', data, 'sparepart')"
    >
      <span class="icon-[tabler--plus]"></span>
    </button>
  </div>
</template>
