<template>
  <div class="flex flex-col mx-auto py-6 max-w-7xl">
    <div class="flex items-center justify-between">
      <h6 class="font-medium text-2xl">Spareparts</h6>
      <button class="text-slate-50 bg-blue-500 hover:bg-blue-600">
        <span class="icon-[tabler--plus]"></span>
        <span>Add New Sparepart</span>
      </button>
    </div>
    <hr class="my-4.5 border-slate-300">
    <div class="grid grid-cols-5 gap-3">
      <SparepartCard name="Name" :default-price="999999" />
    </div>
  </div>
</template>