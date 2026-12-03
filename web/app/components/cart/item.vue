<script setup lang="ts"></script>

<template>
  <div class="flex p-3 bg-slate-50 border border-slate-300 rounded-md">
    <div class="self-center space-y-0.5 w-full">
      <h6 class="line-clamp-1 font-medium">Item Name</h6>
      <p class="text-sm text-slate-500">Rp. 999.999</p>
    </div>
    <div class="space-y-1">
      <p class="font-medium text-right">Rp. 999.999</p>
      <div class="flex items-center gap-1.5">
        <button
          class="justify-center px-0! size-6! text-red-500 hover:bg-red-100 border border-red-500"
        >
          <span class="icon-[tabler--trash]"></span>
        </button>
        <div class="flex h-6 border border-slate-300 rounded-md">
          <button class="justify-center px-0! aspect-square! h-full! hover:bg-slate-200">
            <span class="icon-[tabler--minus]"></span>
          </button>
          <input
            type="number"
            class="px-1! h-full! w-9 text-center text-sm border-y-0! rounded-none!"
          />
          <button class="justify-center px-0! aspect-square! h-full! hover:bg-slate-200">
            <span class="icon-[tabler--plus]"></span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
