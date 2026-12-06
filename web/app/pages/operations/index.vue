<script setup lang="ts">
import type { Operation, OperationForm } from '~/types/operation.type'

definePageMeta({
  middleware: ['auth'],
})

const {
  data: operations,
  pending,
  error,
  refresh,
} = useFetch<Operation[]>('/api/v1/operations', {
  key: 'operations',
  default: () => [],
})

const createDefaultForm = (): OperationForm => ({
  name: '',
  default_price: 0,
})

const form = ref<OperationForm>(createDefaultForm())
const formIdCtx = ref<string | null>(null)
const showForm = ref(false)

const resetForm = (initialValue?: OperationForm) => {
  form.value = initialValue ?? createDefaultForm()
}

const openForm = async (id?: string) => {
  resetForm()
  formIdCtx.value = null

  if (!id) {
    showForm.value = true
    return
  }

  try {
    const operation = await $fetch<Operation>(`/api/v1/operations/${id}`)

    resetForm({
      name: operation.name,
      default_price: operation.default_price,
    })

    formIdCtx.value = id
    showForm.value = true
  } catch (e) {
    console.error(e)
    showForm.value = false
  }
}

const closeForm = () => {
  showForm.value = false
  resetForm()
}

const submitForm = async () => {
  const payload = form.value
  if (formIdCtx.value) {
    const updatedOperation = await $fetch<Operation>(`/api/v1/operations/${formIdCtx.value}`, {
      method: 'PUT',
      body: payload,
    })
    const index = operations.value?.findIndex((sp) => sp.id === updatedOperation.id)
    if (index !== undefined && index !== -1) {
      operations.value![index] = updatedOperation
    }
  } else {
    const newOperation = await $fetch<Operation>('/api/v1/operations', {
      method: 'POST',
      body: payload,
    })
    operations.value?.push(newOperation)
  }
  closeForm()
}
</script>

<template>
  <div class="flex flex-col mx-auto py-6 w-full max-w-7xl">
    <div class="flex items-center justify-between">
      <h6 class="font-medium text-2xl">Operations</h6>
      <div class="flex gap-3">
        <button
          v-if="!pending && !error && operations.length > 0"
          class="hover:bg-slate-50 border border-slate-300"
          @click="refresh()"
        >
          <span class="icon-[tabler--refresh]"></span>
        </button>
        <button class="text-slate-50 bg-blue-500 hover:bg-blue-600" @click="openForm()">
          <span class="icon-[tabler--plus]"></span>
          <span>Add New Operation</span>
        </button>
      </div>
    </div>
    <hr class="my-4.5" />

    <div v-if="pending" class="text-center">Loading...</div>
    <div v-else-if="error" class="flex flex-col items-center gap-3">
      <span>Failed to load operations.</span>
      <button class="hover:bg-slate-50 border border-slate-300" @click="refresh()">Retry</button>
    </div>
    <div v-else-if="operations?.length <= 0" class="text-center">No operation found.</div>
    <div v-else class="grid grid-cols-5 gap-3">
      <OperationCard
        v-for="sp in operations"
        :key="sp.id"
        :name="sp.name"
        :default-price="sp.default_price"
        @edit-actions="openForm(sp.id)"
      />
    </div>

    <UiDialog v-model="showForm">
      <div class="flex flex-col p-4 bg-slate-50 border border-slate-300 shadow rounded-md">
        <div class="flex items-center justify-between gap-3">
          <h6 class="font-medium text-xl">Operation Form</h6>
          <button class="hover:bg-slate-200" @click="closeForm">
            <span class="icon-[tabler--x]"></span>
          </button>
        </div>
        <hr class="my-4" />
        <OperationForm v-model="form" />
        <hr class="my-4" />
        <div class="flex justify-end gap-3">
          <button class="text-slate-700 border border-slate-300" @click="closeForm">Cancel</button>
          <button class="text-slate-50 bg-blue-500 hover:bg-blue-600" @click="submitForm">
            Submit
          </button>
        </div>
      </div>
    </UiDialog>
  </div>
</template>
