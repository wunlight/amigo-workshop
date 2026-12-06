export default defineEventHandler((event) => {
  const config = useRuntimeConfig()
  const url = getRequestURL(event)

  const cookie = getRequestHeader(event, 'cookie')

  console.log('[Proxy]', {
    path: url.pathname,
    hasCookie: Boolean(cookie),
    hasAccessToken: Boolean(getCookie(event, 'access_token')),
  })

  const target = new URL(
    url.pathname + url.search,
    config.apiBase,
  )

  return proxyRequest(event, target.toString())
})