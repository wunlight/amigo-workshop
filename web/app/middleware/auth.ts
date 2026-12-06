export default defineNuxtRouteMiddleware(async () => {
  const authStore = useAuthStore()

  if (authStore.isAuthenticated) {
    return
  }

  if (authStore.isUnauthenticated) {
    return navigateTo('/auth/login', { replace: true })
  }

  try {
    const res = await useRequestFetch()<MeResponse>('/api/v1/auth/me', {
      method: "GET",
      credentials: "include",
    })
    authStore.setState(res.id, res.username)
  } catch (e) {
    authStore.clearState()
    return navigateTo('/auth/login', {
      replace: true,
    })
  }
})
