<script setup lang="ts">
const props = defineProps<{
  data: CartLine
  qty: number
}>()

const emit = defineEmits<{
  'remove-item': [id: string]
  'inc-qty': [id: string]
  'dec-qty': [id: string]
  'update-price': [id: string, newPrice: number]
}>()

const newPrice = ref<number>(props.data.unitPrice)

const handleUpdatePrice = (close: () => void) => {
  if (newPrice.value < 0) return
  emit('update-price', props.data.refId, newPrice.value)
  close()
}
</script>

<template>
  <div class="flex p-3 bg-slate-50 border border-slate-300 rounded-md">
    <div class="self-center space-y-0.5 w-full">
      <h6 class="line-clamp-1 font-medium">{{ data.name }}</h6>
      <UiPopover @open="newPrice = data.unitPrice">
        <template #trigger="{ toggle }">
          <p class="text-sm text-slate-500 cursor-pointer" @click="toggle">
            Rp. {{ data.unitPrice.toLocaleString('id-ID') }}
          </p>
        </template>

        <template #default="{ close }">
          <div class="p-1.5 bg-white border border-slate-300 rounded-md">
            <input
              v-model.number="newPrice"
              min="0"
              type="number"
              class="w-48"
              @keydown.enter="handleUpdatePrice(close)"
            />
          </div>
        </template>
      </UiPopover>
    </div>
    <div class="space-y-1">
      <p class="cursor-pointer font-medium text-right">
        Rp. {{ (data.unitPrice * data.qty).toLocaleString('id-ID') }}
      </p>
      <div class="flex items-center gap-1.5">
        <button
          class="justify-center px-0! size-6! text-red-500 hover:bg-red-100 border border-red-500"
          @click="emit('remove-item', data.refId)"
        >
          <span class="icon-[tabler--trash]"></span>
        </button>
        <div class="flex h-6 border border-slate-300 rounded-md">
          <button
            class="justify-center px-0! aspect-square! h-full! hover:bg-slate-200"
            @click="emit('dec-qty', data.refId)"
          >
            <span class="icon-[tabler--minus]"></span>
          </button>
          <input
            :value="qty"
            type="number"
            class="px-0! h-full! w-7 text-center text-sm border-y-0! rounded-none!"
          />
          <button
            class="justify-center px-0! aspect-square! h-full! hover:bg-slate-200"
            @click="emit('inc-qty', data.refId)"
          >
            <span class="icon-[tabler--plus]"></span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
