export function useEnvironments() {
  const requestFetch = useRequestFetch()

  function environmentsQuery(projectKey: string) {
    return { key: environmentsKey(projectKey), query: () => requestFetch(`/api/projects/${projectKey}/environments`) }
  }

  function createEnvironment(projectKey: string, body: EnvironmentInput) {
    return requestFetch(`/api/projects/${projectKey}/environments`, { method: 'POST', body })
  }

  function updateEnvironment(projectKey: string, environmentId: number, body: EnvironmentInput) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}`, { method: 'PUT', body })
  }

  function deleteEnvironment(projectKey: string, environmentId: number) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}`, { method: 'DELETE' })
  }

  return { environmentsQuery, createEnvironment, updateEnvironment, deleteEnvironment }
}
