<script setup lang="ts">
defineProps<{
  data: Operation
  isInCart: boolean
}>()

const emit = defineEmits<{
  'add-item': [data: Operation, type: 'operation']
  'remove-item': [id: string]
}>()
</script>

<template>
  <div class="flex shrink-0 items-center p-3 w-56 bg-slate-50 border border-slate-300 rounded-md">
    <div class="space-y-0.5 w-full">
      <h6 class="line-clamp-1 font-medium">{{ data.name }}</h6>
      <p class="text-sm text-slate-500">Rp. {{ data.default_price.toLocaleString('id-ID') }}</p>
    </div>
    <button
      v-if="isInCart"
      class="shrink-0 justify-center px-0! size-7! text-red-500 hover:bg-red-100 border border-red-500"
      @click="emit('remove-item', data.id)"
    >
      <span class="icon-[tabler--trash]"></span>
    </button>
    <button
      v-else
      class="shrink-0 justify-center px-0! size-7! text-slate-50 bg-blue-500 hover:bg-blue-600"
      @click="emit('add-item', data, 'operation')"
    >
      <span class="icon-[tabler--plus]"></span>
    </button>
  </div>
</template>
