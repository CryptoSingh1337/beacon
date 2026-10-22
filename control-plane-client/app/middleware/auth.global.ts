interface MiddlewareOptions {
  unauthenticatedOnly: boolean
  navigateAuthenticatedTo?: string
  navigateUnauthenticatedTo?: string
}

declare module '#app' {
  interface PageMeta {
    auth?: boolean | MiddlewareOptions
  }
}

export default defineNuxtRouteMiddleware((to) => {
  if (to.meta.auth === false || !to.matched.length) {
    return
  }

  const { loggedIn } = useUserSession()
  const {
    unauthenticatedOnly,
    navigateAuthenticatedTo = '/dashboard',
    navigateUnauthenticatedTo = '/login'
  }: MiddlewareOptions = typeof to.meta.auth === 'object' ? to.meta.auth : { unauthenticatedOnly: false }
  const redirect = useCookie<string | null>('redirect', { maxAge: 60 * 60, sameSite: 'lax' })

  if (loggedIn.value && redirect.value) {
    const path = redirect.value
    redirect.value = null
    return navigateTo(path)
  }

  if (unauthenticatedOnly && loggedIn.value) {
    return navigateTo(navigateAuthenticatedTo)
  }

  if (!unauthenticatedOnly && !loggedIn.value) {
    redirect.value = to.fullPath
    return navigateTo(navigateUnauthenticatedTo)
  }
})
