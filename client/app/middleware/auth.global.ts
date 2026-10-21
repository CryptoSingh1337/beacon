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

  if (unauthenticatedOnly && loggedIn.value) {
    return navigateTo(navigateAuthenticatedTo)
  }

  if (!unauthenticatedOnly && !loggedIn.value) {
    return navigateTo(navigateUnauthenticatedTo)
  }
})
