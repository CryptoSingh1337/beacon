export default defineNuxtPlugin(() => {
  const { loggedIn } = useUserSession()
  const queryCache = useQueryCache()

  watch(loggedIn, (signedIn) => {
    if (!signedIn) {
      queryCache.caches.clear()
    }
  })
})
