export default defineNuxtRouteMiddleware(async () => {
  const authStore = useAuthStore()

  if (authStore.isLoggedIn) {
    return
  }

  try {
    const res = await $fetch<MeResponse>('/api/v1/auth/me')
    authStore.setState(res.id, res.username)
  } catch (e) {
    authStore.clearState()
    return navigateTo('/auth/login', {
      replace: true,
    })
  }
})
