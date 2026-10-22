export function useProjects() {
  const requestFetch = useRequestFetch()

  function listProjects() {
    return requestFetch('/api/projects')
  }

  function listProjectAccess() {
    return requestFetch('/api/projects/access')
  }

  function createProject(body: ProjectInput) {
    return requestFetch('/api/projects', { method: 'POST', body })
  }

  function updateProject(id: number, body: ProjectInput) {
    return requestFetch(`/api/projects/${id}`, { method: 'PUT', body })
  }

  function deleteProject(id: number) {
    return requestFetch(`/api/projects/${id}`, { method: 'DELETE' })
  }

  return { listProjects, listProjectAccess, createProject, updateProject, deleteProject }
}
