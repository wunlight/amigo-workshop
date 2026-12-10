<script setup lang="ts">
const authStore = useAuthStore()
const toast = useToast()

const handleLogout = async () => {
  await $fetch('/api/auth/logout', {
    method: 'POST',
    credentials: 'include',
  }).finally(() => {
    authStore.clearState()
    toast.info('Logged out!', 'Goodbye')
    navigateTo('/auth/login')
  })
}
</script>

<template>
  <div class="flex flex-col min-h-0 h-svh overflow-hidden">
    <div
      class="flex items-center justify-between px-4.5 py-1 bg-slate-100 border-b border-slate-300"
    >
      <nav>
        <ul class="flex">
          <li>
            <NuxtLink to="/dashboard" v-slot="{ isExactActive }">
              <button
                class="hover:underline hover:text-blue-500"
                :class="{ 'text-blue-500': isExactActive }"
              >
                Dashboard
              </button>
            </NuxtLink>
          </li>
          <li>
            <NuxtLink to="/" v-slot="{ isExactActive }">
              <button
                class="hover:underline hover:text-blue-500"
                :class="{ 'text-blue-500': isExactActive }"
              >
                Cashier
              </button>
            </NuxtLink>
          </li>
          <li>
            <NuxtLink to="/operations" v-slot="{ isExactActive }">
              <button
                class="hover:underline hover:text-blue-500"
                :class="{ 'text-blue-500': isExactActive }"
              >
                Operations
              </button>
            </NuxtLink>
          </li>
          <li>
            <NuxtLink to="/spareparts" v-slot="{ isExactActive }">
              <button
                class="hover:underline hover:text-blue-500"
                :class="{ 'text-blue-500': isExactActive }"
              >
                Spareparts
              </button>
            </NuxtLink>
          </li>
        </ul>
      </nav>

      <div class="flex items-center gap-3">
        <span>{{ authStore.username }}</span>
        <button class="hover:text-red-500 hover:bg-red-200" @click="handleLogout">
          <span class="icon-[tabler--logout]"></span>
        </button>
      </div>
    </div>
    <slot />
  </div>
</template>
