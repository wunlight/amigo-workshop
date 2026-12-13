<script setup lang="ts">
interface Props {
  receipt: CheckoutResponse | null
}

defineProps<Props>()

const form = defineModel<ReceiptForm>({ required: true })
</script>

<template>
  <form class="flex flex-col gap-3">
    <div class="p-1.5 h-full max-h-64 text-slate-700 bg-slate-300 rounded-md overflow-auto">
      <pre>{{ receipt ? generateReceiptMsg(receipt) : '-' }}</pre>
    </div>
    <div class="flex flex-col gap-1">
      <label for="phone">Phone Number</label>
      <input v-model="form.phone" type="text" placeholder="Enter phone number to send receipt" />
    </div>
  </form>
</template>
