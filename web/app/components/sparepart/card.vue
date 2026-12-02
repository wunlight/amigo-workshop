<script setup lang="ts">
defineProps<{
  name: string
  defaultPrice: number
}>()
</script>

<template>
  <div class="flex items-center gap-3 p-3 bg-slate-50 border border-slate-300 rounded-md">
    <div class="flex flex-col gap-1.5 w-full">
      <h6 class="font-medium text-lg">{{name}}</h6>
      <p class="text-sm text-slate-500">Rp. {{defaultPrice.toLocaleString('id-ID')}}</p>
    </div>
    <button class="shrink-0 aspect-square hover:bg-slate-200">
      <span class="icon-[tabler--dots-vertical]"></span>
    </button>
  </div>
</template>
