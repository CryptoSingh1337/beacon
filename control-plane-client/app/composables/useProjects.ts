export function useProjects() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function projectsQuery() {
    return { key: projectsKey, query: () => fetchAllPages(query => requestFetch('/api/projects', { query })) }
  }

  function projectAccessQuery() {
    return { key: projectAccessKey, query: () => requestFetch('/api/projects/access') }
  }

  function createProject(organizationKey: string, body: ProjectInput) {
    return requestFetch(`/api/organizations/${organizationKey}/projects`, { method: 'POST', body, headers })
  }

  function updateProject(projectKey: string, body: ProjectInput) {
    return requestFetch(`/api/projects/${projectKey}`, { method: 'PUT', body, headers })
  }

  function deleteProject(projectKey: string) {
    return requestFetch(`/api/projects/${projectKey}`, { method: 'DELETE', headers })
  }

  return { projectsQuery, projectAccessQuery, createProject, updateProject, deleteProject }
}

export function useProjectAccess() {
  const { projectAccessQuery } = useProjects()
  const query = useQuery(projectAccessQuery())

  const projects = computed(() => Object.fromEntries((query.data.value ?? []).map(access => [access.project_id, access])))

  function roles(projectId: number) {
    const access = projects.value[projectId]
    const names = access?.roles ?? []
    return (access?.owner && !names.includes('OWNER') ? ['OWNER', ...names] : names).map(roleLabel).join(', ')
  }

  function owner(projectId: number) {
    return projects.value[projectId]?.owner ?? false
  }

  function can(project: Project, action: Action, environmentKey?: string) {
    const access = projects.value[project.id]
    if (!access) {
      return false
    }
    const resource = environmentKey ? `project/${project.key}/environment/${environmentKey}` : `project/${project.key}`
    return access.owner || allows(access.statements, action, resource)
  }

  return { ...query, roles, owner, can }
}
