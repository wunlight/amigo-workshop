<script setup lang="ts">
import { useToastStore, type ToastSeverity } from '~/stores/toast.store';

const toast = useToastStore()

const severityClasses: Record<ToastSeverity, string> = {
  success: 'border-green-500 text-green-700',
  info: 'border-blue-500 text-blue-700',
  warn: 'border-yellow-500 text-yellow-700',
  error: 'border-red-500 text-red-700',
}

const severityIcons: Record<ToastSeverity, string> = {
  success: 'icon-[tabler--circle-check]',
  info: 'icon-[tabler--info-circle]',
  warn: 'icon-[tabler--alert-triangle]',
  error: 'icon-[tabler--alert-circle]',
}
</script>

<template>
  <div class="fixed top-4 right-4 z-100 flex flex-col gap-3 w-90 max-w-[calc(100vw-2rem)] pointer-events-none">
    <TransitionGroup name="toast">
      <div
        v-for="item in toast.messages"
        :key="item.id"
        class="flex items-start gap-3 p-3 bg-white border border-slate-200 border-l-4 rounded-md shadow-lg pointer-events-auto"
        :class="severityClasses[item.severity]"
      >
        <span
          class="text-xl shrink-0"
          :class="severityIcons[item.severity]"
        />

        <div class="flex-1 min-w-0">
          <p class="font-medium text-sm text-slate-800">
            {{ item.summary }}
          </p>

          <p v-if="item.detail" class="text-sm text-slate-500 mt-1">
            {{ item.detail }}
          </p>
        </div>

        <button
          class="shrink-0 text-slate-400 hover:text-slate-700"
          @click="toast.remove(item.id)"
        >
          <span class="icon-[tabler--x]" />
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>

<style scoped>
.toast-enter-active {
  transition:
    transform 300ms ease,
    opacity 300ms ease;
}

.toast-enter-from {
  opacity: 0;
  transform: translateX(30px);
}

.toast-enter-to {
  opacity: 1;
  transform: translateX(0);
}

.toast-leave-active {
  transition:
    transform 250ms ease,
    opacity 250ms ease;
}

.toast-leave-to {
  opacity: 0;
  transform: translateY(-20px);
}

.toast-move {
  transition: transform 300ms ease;
}

.toast-leave-active {
  position: absolute;
  right: 0;
  left: 0;
}
</style>