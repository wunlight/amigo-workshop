<script setup lang="ts">
const form = defineModel<CheckoutForm>({ required: true })
</script>

<template>
  <form class="flex flex-col gap-3">
    <div class="flex flex-col gap-1">
      <label class="text-sm text-slate-500">Payment Method</label>
      <div class="flex gap-1.5 p-1.5 bg-slate-200 border border-slate-300 rounded-md">
        <label
          class="flex-1 py-1 text-center rounded-md cursor-pointer transition-colors"
          :class="
            form.paymentMethod === 'CASH'
              ? 'bg-slate-50 text-slate-950 shadow-sm'
              : 'text-slate-700 hover:bg-slate-100'
          "
        >
          <span>Cash</span>
          <input
            v-model="form.paymentMethod"
            value="CASH"
            type="radio"
            name="payment_method"
            id="cash"
            class="sr-only"
          />
        </label>
        <label
          class="flex-1 py-1 text-center rounded-md cursor-pointer transition-colors"
          :class="
            form.paymentMethod === 'TRANSFER'
              ? 'bg-slate-50 text-slate-950 shadow-sm'
              : 'text-slate-700 hover:bg-slate-100'
          "
        >
          <span>Transfer</span>
          <input
            v-model="form.paymentMethod"
            value="TRANSFER"
            type="radio"
            name="payment_method"
            id="transfer"
            class="sr-only"
          />
        </label>
      </div>
    </div>
    <div class="flex flex-col gap-1">
      <label for="notes">Notes</label>
      <textarea
        v-model="form.notes"
        :cols="36"
        :rows="5"
        id="notes"
        class="p-3 border border-slate-300 focus:outline-blue-500 rounded-md"
      />
    </div>
  </form>
</template>
