<script setup lang="ts">
const form = defineModel<ReceiptForm>({ required: true })
</script>

<template>
  <form class="flex flex-col gap-3">
    <div class="flex flex-col gap-1">
      <label for="phone">Phone Number</label>
      <input v-model="form.phone" type="text" placeholder="Enter phone number to send receipt" />
    </div>
  </form>
</template>
