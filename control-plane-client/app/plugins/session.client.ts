export default defineNuxtPlugin((nuxtApp) => {
  const { loggedIn, fetch: fetchSession } = useUserSession()
  const { notifyFailure } = useNotify()
  const overlay = useOverlay()
  const router = useRouter()
  const queryCache = useQueryCache()
  const mutationCache = useMutationCache()
  let checkingSession = false

  async function leaveIfSessionEnded(error: unknown) {
    if ((error as { status?: number }).status !== 401 || !loggedIn.value || checkingSession) {
      return
    }
    checkingSession = true
    await fetchSession()
    checkingSession = false
    if (!loggedIn.value) {
      notifyFailure(error)
      overlay.closeAll()
      const { path, query } = router.currentRoute.value
      await nuxtApp.runWithContext(() => navigateTo({ path, query, force: true }))
    }
  }

  watch(loggedIn, (signedIn) => {
    if (!signedIn) {
      queryCache.caches.clear()
    }
  })

  queryCache.$onAction(({ name, onError }) => {
    if (name === 'fetch') {
      onError(leaveIfSessionEnded)
    }
  })

  mutationCache.$onAction(({ name, onError }) => {
    if (name === 'mutate') {
      onError(leaveIfSessionEnded)
    }
  })
})
