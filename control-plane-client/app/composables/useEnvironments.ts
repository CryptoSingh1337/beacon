export function useEnvironments() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function environmentsQuery(projectKey: string) {
    return { key: environmentsKey(projectKey), query: () => fetchAllPages(query => requestFetch(`/api/projects/${projectKey}/environments`, { query })) }
  }

  function createEnvironment(projectKey: string, body: EnvironmentInput) {
    return requestFetch(`/api/projects/${projectKey}/environments`, { method: 'POST', body, headers })
  }

  function updateEnvironment(projectKey: string, environmentId: number, body: EnvironmentUpdateInput) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}`, { method: 'PUT', body, headers })
  }

  function deleteEnvironment(projectKey: string, environmentId: number) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}`, { method: 'DELETE', headers })
  }

  return { environmentsQuery, createEnvironment, updateEnvironment, deleteEnvironment }
}
