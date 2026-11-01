export function useAccountModal() {
  const route = useRoute()
  const router = useRouter()

  const section = computed(() => typeof route.query.account === 'string' ? route.query.account : undefined)

  function open(value = 'profile') {
    return router.replace({ query: { ...route.query, account: value } })
  }

  function close() {
    const query = { ...route.query }
    delete query.account
    return router.replace({ query })
  }

  return { section, open, close }
}
