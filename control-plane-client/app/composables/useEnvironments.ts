export function useEnvironments() {
  const requestFetch = useRequestFetch()

  function listEnvironments(projectId: number) {
    return requestFetch(`/api/projects/${projectId}/environments`)
  }

  function createEnvironment(projectId: number, body: EnvironmentInput) {
    return requestFetch(`/api/projects/${projectId}/environments`, { method: 'POST', body })
  }

  function updateEnvironment(projectId: number, environmentId: number, body: EnvironmentInput) {
    return requestFetch(`/api/projects/${projectId}/environments/${environmentId}`, { method: 'PUT', body })
  }

  function deleteEnvironment(projectId: number, environmentId: number) {
    return requestFetch(`/api/projects/${projectId}/environments/${environmentId}`, { method: 'DELETE' })
  }

  return { listEnvironments, createEnvironment, updateEnvironment, deleteEnvironment }
}
