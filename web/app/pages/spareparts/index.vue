<script setup lang="ts">
import type { Sparepart, SparepartForm } from '~/types/sparepart.type'

definePageMeta({
  middleware: ['auth'],
})

const {
  data: spareparts,
  pending,
  error,
  refresh,
} = useFetch<Sparepart[]>('/api/v1/spareparts', {
  key: 'spareparts',
  default: () => [],
})

const createDefaultForm = (): SparepartForm => ({
  name: '',
  default_price: 0,
})

const form = ref<SparepartForm>(createDefaultForm())
const formIdCtx = ref<string | null>(null)
const showForm = ref(false)

const resetForm = (initialValue?: SparepartForm) => {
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
    const sparepart = await $fetch<Sparepart>(`/api/v1/spareparts/${id}`)

    resetForm({
      name: sparepart.name,
      default_price: sparepart.default_price,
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
    const updatedSparepart = await $fetch<Sparepart>(`/api/v1/spareparts/${formIdCtx.value}`, {
      method: 'PUT',
      body: payload,
    })
    const index = spareparts.value?.findIndex((sp) => sp.id === updatedSparepart.id)
    if (index !== undefined && index !== -1) {
      spareparts.value![index] = updatedSparepart
    }
  } else {
    const newSparepart = await $fetch<Sparepart>('/api/v1/spareparts', {
      method: 'POST',
      body: payload,
    })
    spareparts.value?.push(newSparepart)
  }
  closeForm()
}
</script>

<template>
  <div class="flex flex-col mx-auto py-6 w-full max-w-7xl">
    <div class="flex items-center justify-between">
      <h6 class="font-medium text-2xl">Spareparts</h6>
      <div class="flex gap-3">
        <button
          v-if="!pending && !error && spareparts.length > 0"
          class="hover:bg-slate-50 border border-slate-300"
          @click="refresh()"
        >
          <span class="icon-[tabler--refresh]"></span>
        </button>
        <button class="text-slate-50 bg-blue-500 hover:bg-blue-600" @click="openForm()">
          <span class="icon-[tabler--plus]"></span>
          <span>Add New Sparepart</span>
        </button>
      </div>
    </div>
    <hr class="my-4.5" />

    <div v-if="pending" class="text-center">Loading...</div>
    <div v-else-if="error" class="flex flex-col items-center gap-3">
      <span>Failed to load spareparts.</span>
      <button class="hover:bg-slate-50 border border-slate-300" @click="refresh()">Retry</button>
    </div>
    <div v-else-if="spareparts?.length <= 0" class="text-center">No sparepart found.</div>
    <div v-else class="grid grid-cols-5 gap-3">
      <SparepartCard
        v-for="sp in spareparts"
        :key="sp.id"
        :name="sp.name"
        :default-price="sp.default_price"
        @edit-actions="openForm(sp.id)"
      />
    </div>

    <UiDialog v-model="showForm">
      <div class="flex flex-col p-4 bg-slate-50 border border-slate-300 shadow rounded-md">
        <div class="flex items-center justify-between gap-3">
          <h6 class="font-medium text-xl">Sparepart Form</h6>
          <button class="hover:bg-slate-200" @click="closeForm">
            <span class="icon-[tabler--x]"></span>
          </button>
        </div>
        <hr class="my-4" />
        <SparepartForm v-model="form" />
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
