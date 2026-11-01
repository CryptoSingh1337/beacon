export type SettingsTarget = 'project' | 'organization'

export function useSettingsModal() {
  const route = useRoute()
  const router = useRouter()

  const target = computed(() => typeof route.query.settings === 'string' ? route.query.settings : undefined)

  function open(value: SettingsTarget) {
    return router.replace({ query: { ...route.query, settings: value } })
  }

  function close() {
    const query = { ...route.query }
    delete query.settings
    return router.replace({ query })
  }

  return { target, open, close }
}
