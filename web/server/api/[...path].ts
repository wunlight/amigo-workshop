export default defineEventHandler((e) => {
  const config = useRuntimeConfig()
  const url = getRequestURL(e)

  const target = new URL(url.pathname + url.search, config.apiBase)

  return proxyRequest(e, target.toString())
})
