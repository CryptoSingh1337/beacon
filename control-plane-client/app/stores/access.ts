export const useAccessStore = defineStore('access', () => {
  const { listProjectAccess, getProjectAccess } = useProjects()
  const { loggedIn } = useUserSession()

  const projects = ref<Record<number, ProjectAccess>>({})

  async function loadAll() {
    const accesses = await listProjectAccess()
    projects.value = Object.fromEntries(accesses.map(access => [access.project_id, access]))
  }

  async function load(projectId: number) {
    projects.value[projectId] = await getProjectAccess(projectId)
  }

  function role(projectId: number) {
    return projects.value[projectId]?.role
  }

  function can(projectId: number, permission: Permission) {
    return projects.value[projectId]?.permissions.includes(permission) ?? false
  }

  watch(loggedIn, (signedIn) => {
    if (!signedIn) {
      projects.value = {}
    }
  })

  return { projects, loadAll, load, role, can }
})

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useAccessStore, import.meta.hot))
}
