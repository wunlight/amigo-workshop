<script setup lang="ts">
const emit = defineEmits<{
  'open': []
  'close': []
}>()

const isOpen = ref(false)

const triggerRef = ref<HTMLElement | null>(null)
const popoverRef = ref<HTMLElement | null>(null)

const position = ref({
  top: 0,
  left: 0,
})

function updatePosition() {
  if (!triggerRef.value) return

  const rect = triggerRef.value.getBoundingClientRect()

  position.value = {
    top: rect.bottom + 8,
    left: rect.left,
  }
}

async function toggle() {
  isOpen.value = !isOpen.value

  if (isOpen.value) {
    await nextTick()
    updatePosition()
  }
}

function handleClickOutside(event: MouseEvent) {
  const target = event.target as Node

  if (triggerRef.value?.contains(target) || popoverRef.value?.contains(target)) {
    return
  }

  isOpen.value = false
}

function handlePositionChange() {
  if (isOpen.value) {
    updatePosition()
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  window.addEventListener('resize', handlePositionChange)
  window.addEventListener('scroll', handlePositionChange, true)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
  window.removeEventListener('resize', handlePositionChange)
  window.removeEventListener('scroll', handlePositionChange, true)
})

watch(isOpen, (newVal) => {
  if (newVal) {
    emit('open')
  } else {
    emit('close')
  }
})

const popoverStyle = computed(() => ({
  position: 'fixed' as const,
  top: `${position.value.top}px`,
  left: `${position.value.left}px`,
}))
</script>

<template>
  <div>
    <div ref="triggerRef">
      <slot name="trigger" :is-open="isOpen" :toggle="toggle" />
    </div>

    <Teleport to="body">
      <div v-if="isOpen" ref="popoverRef" class="popover" :style="popoverStyle">
        <slot :close="() => isOpen = false" />
      </div>
    </Teleport>
  </div>
</template>
