declare module '#app' {
  interface PageMeta {
    auth?: boolean | { unauthenticatedOnly: boolean }
  }
}

export default defineNuxtRouteMiddleware(async (to) => {
  if (to.meta.auth === false || !to.matched.length) {
    return
  }

  const { loggedIn, ready, fetch: fetchSession } = useUserSession()
  const unauthenticatedOnly = typeof to.meta.auth === 'object' && to.meta.auth.unauthenticatedOnly
  const redirect = useCookie<string | null>('redirect', { maxAge: 60 * 60, sameSite: 'lax' })

  if (!ready.value) {
    await fetchSession()
  }

  if (loggedIn.value && redirect.value) {
    const path = redirect.value
    redirect.value = null
    return navigateTo(path)
  }

  if (unauthenticatedOnly && loggedIn.value) {
    return navigateTo('/dashboard')
  }

  if (!unauthenticatedOnly && !loggedIn.value) {
    redirect.value = to.fullPath
    return navigateTo('/login')
  }
})
