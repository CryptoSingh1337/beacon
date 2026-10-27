export function usePolicies() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function policiesQuery(projectKey: string) {
    return { key: policiesKey(projectKey), query: () => fetchAllPages(query => requestFetch(`/api/projects/${projectKey}/policies`, { query })) }
  }

  function createPolicy(projectKey: string, body: PolicyInput) {
    return requestFetch(`/api/projects/${projectKey}/policies`, { method: 'POST', body, headers })
  }

  function updatePolicy(projectKey: string, policyId: number, body: PolicyUpdateInput) {
    return requestFetch(`/api/projects/${projectKey}/policies/${policyId}`, { method: 'PUT', body, headers })
  }

  function deletePolicy(projectKey: string, policyId: number) {
    return requestFetch(`/api/projects/${projectKey}/policies/${policyId}`, { method: 'DELETE', headers })
  }

  return { policiesQuery, createPolicy, updatePolicy, deletePolicy }
}
