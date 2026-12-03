<script setup lang="ts">
const form = defineModel<SparepartForm>({ required: true })
</script>

<template>
  <form class="flex flex-col gap-3">
    <div class="flex flex-col gap-1">
      <label for="name" class="text-sm text-slate-500">Name</label>
      <input v-model="form.name" type="text" placeholder="Enter sparepart name" id="name" />
    </div>
    <div class="flex flex-col gap-1">
      <label for="default_price" class="text-sm text-slate-500">Default Price</label>
      <input
        v-model.number="form.default_price"
        type="number"
        placeholder="Enter sparepart default price"
        id="default_price"
      />
    </div>
  </form>
</template>
