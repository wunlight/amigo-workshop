<script setup lang="ts">
definePageMeta({
  layout: "auth"
})

const authStore = useAuthStore()

const createLoginForm = (): LoginForm => {
  return {
    username: '',
    password: '',
  }
}

const form = ref<LoginForm>(createLoginForm())
const showPassword = ref(false)

const handleLogin = async () => {
  const formValue = form.value
  if (!formValue.username || !formValue.password) {
    return
  }

  await $fetch<LoginResponse>('/api/v1/auth/login', {
    method: 'POST',
    body: formValue,
  }).then((res) => {
    authStore.setState(res.id, res.username)
    navigateTo('/', { replace: true })
  })
}
</script>

<template>
  <div class="grid place-content-center h-full">
    <div class="flex flex-col gap-3 p-4.5 bg-slate-50 border border-slate-300 rounded-md">
      <div class="flex flex-col gap-1">
        <label for="username" class="text-sm text-slate-500">Username</label>
        <input
          v-model="form.username"
          type="text"
          placeholder="Enter your username"
          id="username"
        />
      </div>
      <div class="flex flex-col gap-1">
        <label for="password" class="text-sm text-slate-500">Password</label>
        <input
          v-model="form.password"
          :type="showPassword ? 'text' : 'password'"
          placeholder="Enter your password"
          id="password"
        />
      </div>
      <div class="h-3"></div>
      <button
        class="justify-center text-slate-50 bg-blue-500 hover:bg-blue-600"
        @click="handleLogin"
      >
        <span>Login</span>
      </button>
    </div>
  </div>
</template>
