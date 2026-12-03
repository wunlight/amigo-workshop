<script setup lang="ts">
defineProps<{
  name: string
  defaultPrice: number
}>()

const emit = defineEmits<{
  'edit-actions': []
}>()
</script>

<template>
  <div class="flex items-center gap-3 p-3 bg-slate-50 border border-slate-300 rounded-md">
    <div class="flex flex-col gap-1.5 w-full">
      <h6 class="font-medium text-lg">{{ name }}</h6>
      <p class="text-sm text-slate-500">Rp. {{ defaultPrice.toLocaleString('id-ID') }}</p>
    </div>
    <UiPopover>
      <template #trigger="{ toggle }">
        <button class="shrink-0 hover:bg-slate-200" @click="toggle">
          <span class="icon-[tabler--dots-vertical]"></span>
        </button>
      </template>
      <template #default>
        <div class="flex gap-1.5 p-1.5 bg-white border border-slate-300 shadow-md rounded-md">
          <button class="bg-amber-100" @click="emit('edit-actions')">
            <span class="icon-[tabler--pencil]"></span>
          </button>
        </div>
      </template>
    </UiPopover>
  </div>
</template>
